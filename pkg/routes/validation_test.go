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
	"testing"

	"github.com/asaskevich/govalidator"
	"github.com/stretchr/testify/assert"
)

func TestHTTPURLValidator(t *testing.T) {
	for _, tc := range []struct {
		in    string
		valid bool
	}{
		{"https://github.com/a/b/pull/1", true},
		{"  HTTP://Example.com:8080/x?q=1#f  ", true},
		{"github.com/a/b", false},
		{"javascript://alert(1)", false},
		{"https:///path", false},
		{"https://exa mple.com/", false},
		{"https://User:Pw@Example.com/", false},
		{"https://github.com@evil.example/", false},
	} {
		assert.Equal(t, tc.valid, govalidator.TagMap["http_url"](tc.in), tc.in)
	}
}
