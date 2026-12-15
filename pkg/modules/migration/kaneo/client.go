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

package kaneo

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"code.dny.dev/ssrf"
	"code.vikunja.io/api/pkg/modules/migration"
	"code.vikunja.io/api/pkg/utils"
)

// Kaneo's per-API-key limit: apiKey rateLimit in apps/api/src/auth.ts.
const (
	kaneoLimit  = 100
	kaneoWindow = time.Minute
)

type keyWindow struct {
	count int
	last  time.Time
}

// Kaneo resets a key's count only after a full idle window (apps/api/src/utils/api-key-usage.ts), so a steady rate still hits it.
var kaneoLimits = struct {
	sync.Mutex
	m      map[string]*keyWindow
	pruned time.Time
}{m: map[string]*keyWindow{}}

type client struct {
	now            func() time.Time
	sleep          func(context.Context, time.Duration) error
	limitKey       string
	baseURL, token string
	assetPath      string
	http           *http.Client
	budget         *migration.ImportBudget
}

func newClient(rawURL, token string) (*client, error) {
	if strings.TrimSpace(rawURL) == "" || strings.TrimSpace(token) == "" {
		return nil, ErrInvalidConfig
	}
	u, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil || u.Hostname() == "" || (u.Scheme != "https" && u.Scheme != "http") {
		return nil, ErrNoKaneo
	}
	u.User = nil
	u.Fragment = ""
	u.RawQuery = ""
	u.ForceQuery = false
	u.Path = strings.TrimRight(strings.TrimSuffix(strings.TrimRight(u.Path, "/"), "/api"), "/") + "/api"
	u.RawPath = ""
	hc := utils.NewSSRFSafeHTTPClient()
	hc.CheckRedirect = migration.RedirectPolicy(u)
	// The recorded fixtures decode 72 entities for 87 items; 4 per item leaves headroom (a comment alone is 2).
	return &client{
		now:       time.Now,
		sleep:     migration.SleepContext,
		limitKey:  utils.Sha256Hex(u.String() + "\x00" + token),
		baseURL:   u.String(),
		assetPath: u.Path + "/asset/",
		token:     token,
		http:      hc,
		budget:    migration.NewImportBudget(4<<20, 128<<20, migration.MaxItems()*4),
	}, nil
}

func (c *client) do(req *http.Request) (*http.Response, error) {
	if err := c.wait(req.Context()); err != nil {
		return nil, err
	}
	req.Header.Set("X-Api-Key", c.token)
	resp, err := c.http.Do(req) //nolint:gosec // Uses the SSRF-safe transport.
	if err != nil {
		switch {
		case req.Context().Err() != nil:
			return nil, req.Context().Err()
		case errors.Is(err, ssrf.ErrProhibitedIP):
			return nil, ErrHostNotAllowed
		case errors.Is(err, migration.ErrRedirectRefused):
			return nil, ErrNoKaneo
		default:
			return nil, err
		}
	}
	switch resp.StatusCode {
	case http.StatusUnauthorized, http.StatusForbidden:
		resp.Body.Close()
		return nil, ErrInvalidCredentials
	case http.StatusTooManyRequests:
		if delay := migration.RetryAfter(resp.Header.Get("Retry-After")); delay > 0 {
			c.block(delay)
		}
	}
	return resp, nil
}

func (c *client) request(ctx context.Context, path string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+path, nil)
	if err != nil {
		return nil, err
	}
	for failures, throttled := 0, 0; ; {
		resp, err := c.do(req)
		if err != nil {
			return nil, err
		}
		if resp.StatusCode == http.StatusOK {
			return resp, nil
		}
		resp.Body.Close()
		switch {
		case resp.StatusCode == http.StatusTooManyRequests && throttled < 5 && migration.RetryAfter(resp.Header.Get("Retry-After")) > 0:
			throttled++
		case resp.StatusCode >= 500 && failures < 3:
			if err := c.sleep(ctx, time.Second<<failures); err != nil {
				return nil, err
			}
			failures++
		default:
			return nil, migration.NewErrUpstreamRequestFailed("kaneo", resp.StatusCode, "")
		}
	}
}

func (c *client) wait(ctx context.Context) error {
	for {
		kaneoLimits.Lock()
		now := c.now()
		if now.Sub(kaneoLimits.pruned) >= kaneoWindow {
			for k, w := range kaneoLimits.m {
				if now.Sub(w.last) >= kaneoWindow {
					delete(kaneoLimits.m, k)
				}
			}
			kaneoLimits.pruned = now
		}
		w := kaneoLimits.m[c.limitKey]
		if w == nil || now.Sub(w.last) >= kaneoWindow {
			w = &keyWindow{}
			kaneoLimits.m[c.limitKey] = w
		}
		if w.count < kaneoLimit {
			w.count++
			w.last = now
			kaneoLimits.Unlock()
			return nil
		}
		d := w.last.Add(kaneoWindow).Sub(now)
		kaneoLimits.Unlock()
		if err := c.sleep(ctx, d); err != nil {
			return err
		}
	}
}

func (c *client) block(d time.Duration) {
	kaneoLimits.Lock()
	defer kaneoLimits.Unlock()
	kaneoLimits.m[c.limitKey] = &keyWindow{
		count: kaneoLimit,
		last:  c.now().Add(d - kaneoWindow),
	}
}

func (c *client) get(ctx context.Context, path string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+path, nil)
	if err != nil {
		return err
	}
	reader := migration.JSONReader{
		Do:    c.do,
		Sleep: c.sleep,
	}
	endpoint, _, _ := strings.Cut(path, "?")
	err = reader.FetchReadOnly(req, "kaneo "+endpoint, func(body io.Reader) error {
		return c.budget.Decode(body, out)
	})
	var network net.Error
	if errors.As(err, &network) && ctx.Err() == nil {
		return ErrUnreachable
	}
	return err
}

func (c *client) workspaces(ctx context.Context) ([]workspace, error) {
	var result []workspace
	err := c.get(ctx, "/workspace", &result)
	if err != nil {
		var upstream *migration.ErrUpstreamRequestFailed
		var syntax *json.SyntaxError
		var shape *json.UnmarshalTypeError
		if (errors.As(err, &upstream) && upstream.StatusCode == http.StatusNotFound) || errors.As(err, &syntax) || errors.As(err, &shape) || errors.Is(err, io.ErrUnexpectedEOF) {
			return nil, ErrNoKaneo
		}
		return nil, err
	}
	if result == nil {
		return nil, ErrNoKaneo
	}
	for _, ws := range result {
		if ws.ID == "" || ws.Name == "" || ws.Slug == "" {
			return nil, ErrNoKaneo
		}
	}
	return result, nil
}
