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
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

const maxRedirects = 10

// RedirectPolicy refuses cross-host and https-downgrade redirects, since go replays credentials on them.
func RedirectPolicy(origin *url.URL) func(*http.Request, []*http.Request) error {
	return func(req *http.Request, via []*http.Request) error {
		if !SameHost(req.URL, origin) {
			return fmt.Errorf("%w: redirected to another host", ErrRedirectRefused)
		}
		return CheckDowngradeAndHops(req, via, origin)
	}
}

func CheckDowngradeAndHops(req *http.Request, via []*http.Request, origin *url.URL) error {
	if origin.Scheme == "https" && req.URL.Scheme != "https" {
		return fmt.Errorf("%w: redirected to a non-https url", ErrRedirectRefused)
	}
	return CheckHops(via)
}

func CheckHops(via []*http.Request) error {
	if len(via) >= maxRedirects {
		return fmt.Errorf("%w: too many redirects", ErrRedirectRefused)
	}
	return nil
}

func SameHost(a, b *url.URL) bool {
	return strings.EqualFold(hostWithoutDefaultPort(a), hostWithoutDefaultPort(b))
}

func hostWithoutDefaultPort(u *url.URL) string {
	if (u.Scheme == "https" && u.Port() == "443") || (u.Scheme == "http" && u.Port() == "80") {
		return u.Hostname()
	}
	return u.Host
}
