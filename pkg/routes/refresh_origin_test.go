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

package routes

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"code.vikunja.io/api/pkg/config"

	"github.com/labstack/echo/v5"
	"github.com/stretchr/testify/assert"
)

func TestMatchCORSPattern(t *testing.T) {
	origins := []string{"http://localhost:*", "https://app.example.com"}

	matched, wildcard := matchCORSPattern("http://localhost:1234", origins)
	assert.True(t, matched)
	assert.True(t, wildcard)

	matched, wildcard = matchCORSPattern("https://app.example.com", origins)
	assert.True(t, matched)
	assert.False(t, wildcard)

	matched, _ = matchCORSPattern("http://evil.example", origins)
	assert.False(t, matched)

	// An exact entry wins over a wildcard that also matches.
	_, wildcard = matchCORSPattern("http://localhost:4173", []string{"http://localhost:*", "http://localhost:4173"})
	assert.False(t, wildcard)
}

func TestRefreshOriginGuard(t *testing.T) {
	origEnable, origOrigins, origURL := config.CorsEnable.GetBool(), config.CorsOrigins.GetStringSlice(), config.ServicePublicURL.GetString()
	t.Cleanup(func() {
		config.CorsEnable.Set(origEnable)
		config.CorsOrigins.Set(origOrigins)
		config.ServicePublicURL.Set(origURL)
	})
	config.CorsEnable.Set(true)
	config.CorsOrigins.Set([]string{"http://localhost:*", "http://127.0.0.1:*", "http://localhost:4173"})
	config.ServicePublicURL.Set("https://vikunja.example.com/")

	for name, tt := range map[string]struct {
		host, origin string
		cors         bool
		allowed      bool
	}{
		"no origin":                  {"localhost:3456", "", true, true},
		"same origin on localhost":   {"localhost:3456", "http://localhost:3456", true, true},
		"other localhost port":       {"localhost:3456", "http://localhost:1234", true, false},
		"other loopback ip port":     {"127.0.0.1:3456", "http://127.0.0.1:1234", true, false},
		"exact configured origin":    {"localhost:3456", "http://localhost:4173", true, true},
		"public url origin":          {"localhost:3456", "https://vikunja.example.com", true, true},
		"origin matching no pattern": {"localhost:3456", "http://evil.example", true, true},
		"cors disabled":              {"localhost:3456", "http://localhost:1234", false, true},
	} {
		t.Run(name, func(t *testing.T) {
			config.CorsEnable.Set(tt.cors)
			req := httptest.NewRequest(http.MethodPost, "/", nil)
			req.Host = tt.host
			if tt.origin != "" {
				req.Header.Set("Origin", tt.origin)
			}
			c := echo.New().NewContext(req, httptest.NewRecorder())

			reached := false
			err := refreshOriginGuard()(func(*echo.Context) error {
				reached = true
				return nil
			})(c)

			assert.Equal(t, tt.allowed, reached)
			assert.Equal(t, tt.allowed, err == nil)
		})
	}
}
