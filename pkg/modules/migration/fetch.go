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
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"syscall"
	"time"

	"code.dny.dev/ssrf"
	"code.vikunja.io/api/pkg/utils"
)

// JSONReader retries a single read, including the response body, under one attempt limit.
type JSONReader struct {
	Do    func(*http.Request) (*http.Response, error)
	Sleep func(context.Context, time.Duration) error
}

func (r JSONReader) FetchReadOnly(req *http.Request, operation string, decode func(io.Reader) error) error {
	const attempts = 3
	sleep := r.Sleep
	if sleep == nil {
		sleep = SleepContext
	}
	ctx := req.Context()
	for attempt := 1; ; attempt++ {
		if err := ctx.Err(); err != nil {
			return err
		}
		if attempt > 1 && req.Body != nil {
			body, err := req.GetBody()
			if err != nil {
				return err
			}
			req = req.Clone(ctx)
			req.Body = body
		}
		delay, err := r.attempt(req, operation, decode)
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if attempt == attempts || !retryableRead(err) || (req.Body != nil && req.GetBody == nil) {
			return err
		}
		if err := sleep(ctx, max(delay, utils.RetryBaseDelay<<(attempt-1))); err != nil {
			return err
		}
	}
}

func (r JSONReader) attempt(req *http.Request, operation string, decode func(io.Reader) error) (time.Duration, error) {
	resp, err := r.Do(req)
	if err != nil {
		// A url.Error includes the entire query, which can carry credentials.
		var u *url.Error
		if errors.As(err, &u) {
			err = u.Err
		}
		return 0, fmt.Errorf("%s: %w", operation, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return RetryAfter(resp.Header.Get("Retry-After")), NewErrUpstreamRequestFailed(operation, resp.StatusCode, "")
	}

	body := &io.LimitedReader{
		R: resp.Body,
		N: MaxResponseBytes + 1,
	}
	err = decode(body)
	if body.N == 0 {
		return 0, ErrResponseTooLarge
	}
	if err == nil {
		return 0, nil
	}
	return 0, fmt.Errorf("%s (HTTP %d, %d bytes read): %w", operation, resp.StatusCode, MaxResponseBytes+1-body.N, err)
}

func SleepContext(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-timer.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func RetryAfter(value string) time.Duration {
	if seconds, err := strconv.ParseUint(value, 10, 64); err == nil {
		return time.Duration(min(seconds, 60)) * time.Second
	}
	if t, err := http.ParseTime(value); err == nil {
		return max(0, min(time.Until(t), time.Minute))
	}
	return 0
}

func retryableRead(err error) bool {
	if err == nil || errors.Is(err, context.Canceled) || errors.Is(err, utils.ErrDoNotRetry) || errors.Is(err, ssrf.ErrProhibitedIP) {
		return false
	}
	var upstream *ErrUpstreamRequestFailed
	if errors.As(err, &upstream) {
		return upstream.StatusCode == http.StatusTooManyRequests || (upstream.StatusCode >= 500 && upstream.StatusCode < 600)
	}
	var syntax *json.SyntaxError
	if errors.As(err, &syntax) {
		// json.Unmarshal reports truncation as a SyntaxError instead of io.ErrUnexpectedEOF.
		return syntax.Error() == "unexpected end of JSON input"
	}
	var network net.Error
	return errors.Is(err, io.ErrUnexpectedEOF) || errors.Is(err, io.EOF) ||
		errors.Is(err, syscall.ECONNRESET) || errors.Is(err, syscall.ECONNREFUSED) ||
		errors.Is(err, syscall.EPIPE) || (errors.As(err, &network) && network.Timeout())
}

func DecodeResponse(out any) func(io.Reader) error {
	return func(body io.Reader) error {
		return json.NewDecoder(body).Decode(out)
	}
}
