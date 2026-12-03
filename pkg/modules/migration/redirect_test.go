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
	"net/http"
	"net/url"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRedirectPolicy(t *testing.T) {
	newReq := func(target string) *http.Request {
		req, err := http.NewRequest(http.MethodGet, target, nil) //nolint:noctx // no request is sent
		require.NoError(t, err)
		return req
	}

	origin := func(target string) *url.URL {
		u, err := url.Parse(target)
		require.NoError(t, err)
		return u
	}

	policy := RedirectPolicy(origin("https://app.example.com"))
	require.NoError(t, policy(newReq("https://APP.example.com/api/users/me"), nil), "the host compare is case insensitive")
	require.NoError(t, policy(newReq("https://app.example.com:443/api/users/me"), nil), "the default port is not a different host")
	require.ErrorIs(t, policy(newReq("http://app.example.com/api/users/me"), nil), ErrRedirectRefused, "https must not be downgraded")
	require.ErrorIs(t, policy(newReq("https://evil.example.com/api/users/me"), nil), ErrRedirectRefused)
	require.ErrorIs(t, policy(newReq("https://app.example.com/"), make([]*http.Request, 10)), ErrRedirectRefused)

	policy = RedirectPolicy(origin("http://app.example.com:80"))
	require.NoError(t, policy(newReq("http://app.example.com/api/users/me"), nil))
}
