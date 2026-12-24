// Vikunja is a to-do list application to facilitate your life.
// Copyright 2018-present Vikunja and contributors. All rights reserved.
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program.  If not, see <https://www.gnu.org/licenses/>.

package migration

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"code.vikunja.io/api/pkg/config"
	"code.vikunja.io/api/pkg/files"
	"code.vikunja.io/api/pkg/log"
	"code.vikunja.io/api/pkg/utils"
)

const (
	errorBodyLogLimit  = 4096
	errorBodyReadLimit = 1 << 20
)

// ErrRedirectRefused is what a client's CheckRedirect policy returns when it refuses a redirect.
var ErrRedirectRefused = fmt.Errorf("%w: redirect refused", utils.ErrDoNotRetry)

func truncateForLog(body []byte) string {
	if len(body) > errorBodyLogLimit {
		return string(body[:errorBodyLogLimit])
	}
	return string(body)
}

// Per decoded source API response; a var so tests can lower it.
var MaxResponseBytes int64 = 64 << 20

// Anything above files.maxsize would be skipped on import anyway.
func MaxDownloadSize() int64 {
	return config.MaxFileReadSize()
}

// SkipUTF8BOM drops a leading byte order mark. Editors on Windows add one when
// re-saving an export and Go's json decoder chokes on it.
func SkipUTF8BOM(r io.Reader) *bufio.Reader {
	br := bufio.NewReader(r)
	if b, err := br.Peek(3); err == nil && bytes.Equal(b, []byte{0xEF, 0xBB, 0xBF}) {
		_, _ = br.Discard(3)
	}
	return br
}

// Pass a client with a redirect policy when the headers carry credentials: go replays them across hosts.
func DownloadFileWithHeadersLimited(hc *http.Client, url string, headers http.Header, maxBytes int64) (*bytes.Buffer, error) {
	buf := &bytes.Buffer{}
	if _, err := downloadTo(buf, hc, url, headers, maxBytes); err != nil {
		return nil, err
	}
	return buf, nil
}

func downloadTo(dst io.Writer, hc *http.Client, url string, headers http.Header, maxBytes int64) (int64, error) {
	resp, err := getFile(hc, url, headers)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("could not download %s: %w", url, NewErrUpstreamRequestFailed("upstream", resp.StatusCode, ""))
	}

	return copyLimited(dst, resp.Body, maxBytes)
}

func copyLimited(dst io.Writer, src io.Reader, maxBytes int64) (int64, error) {
	read, err := io.Copy(dst, io.LimitReader(src, maxBytes+1))
	if err != nil {
		return read, err
	}
	if read > maxBytes {
		return read, files.ErrFileIsTooLarge{Size: uint64(read)} //nolint:gosec // read is never negative
	}

	return read, nil
}

func getFile(hc *http.Client, url string, headers http.Header) (*http.Response, error) {
	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}

	for key, h := range headers {
		for _, hh := range h {
			req.Header.Add(key, hh)
		}
	}

	return hc.Do(req) //nolint:bodyclose,gosec // Caller closes the body, SSRF protection is handled by the SSRF-safe client
}

// ExchangeOAuthCode returns the access token for the authorization code in form.
// service and tokenName only show up in errors.
func ExchangeOAuthCode(service, tokenName, tokenURL string, form url.Values) (accessToken string, err error) {
	hc := utils.NewSSRFSafeHTTPClient()

	var resp *http.Response
	err = utils.RetryWithBackoff("HTTP POST "+tokenURL, func() error {
		req, err := http.NewRequestWithContext(context.Background(), http.MethodPost, tokenURL, strings.NewReader(form.Encode()))
		if err != nil {
			return err
		}

		req.Header.Add("Content-Type", "application/x-www-form-urlencoded")

		resp, err = hc.Do(req) //nolint:bodyclose,gosec // Closed below, URL is from migration provider API
		if err != nil {
			return err
		}

		// Retry on 5xx status codes, include response body in error
		if resp.StatusCode >= 500 {
			bodyBytes, _ := io.ReadAll(io.LimitReader(resp.Body, errorBodyLogLimit))
			resp.Body.Close()
			return NewErrUpstreamRequestFailed("upstream", resp.StatusCode, string(bodyBytes))
		}

		return nil
	})
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		bodyBytes, _ := io.ReadAll(io.LimitReader(resp.Body, errorBodyReadLimit))
		log.Debugf("[Migration] HTTP POST %s returned %d: %s", tokenURL, resp.StatusCode, truncateForLog(bodyBytes))
		return "", fmt.Errorf("could not get %s: %w", tokenName, NewErrUpstreamRequestFailed(service, resp.StatusCode, string(bodyBytes)))
	}

	token := struct {
		AccessToken string `json:"access_token"`
	}{}
	if err := decodeJSONLimited(resp.Body, &token, MaxResponseBytes); err != nil {
		return "", err
	}
	if token.AccessToken == "" {
		return "", fmt.Errorf("could not get %s: the %s response has no token", tokenName, service)
	}
	return token.AccessToken, nil
}

var ErrResponseTooLarge = errors.New("response body was too large")

func decodeJSONLimited(body io.Reader, out any, maxBytes int64) error {
	limited := &io.LimitedReader{R: body, N: maxBytes + 1}
	if err := json.NewDecoder(limited).Decode(out); err != nil {
		if limited.N <= 0 {
			return ErrResponseTooLarge
		}
		return err
	}
	// json.Decode can succeed having consumed the whole limit, e.g. on trailing whitespace
	if limited.N <= 0 {
		return ErrResponseTooLarge
	}
	return nil
}
