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
	"net/http"

	"code.vikunja.io/api/pkg/web"
)

type clientError struct {
	code    int
	message string
}

func (e clientError) Error() string { return e.message }
func (e clientError) HTTPError() web.HTTPError {
	return web.HTTPError{HTTPCode: http.StatusBadRequest, Code: e.code, Message: e.message}
}

var (
	ErrInvalidCredentials = clientError{14301, "Kaneo rejected the API key."}
	ErrInvalidConfig      = clientError{14302, "Enter a Kaneo instance URL and API key."}
	ErrNoKaneo            = clientError{14303, "The URL did not return a Kaneo workspace list."}
	ErrHostNotAllowed     = clientError{14304, "The Kaneo instance resolves to a private or local address blocked by Vikunja's outgoing request settings."}
	ErrUnreachable        = clientError{14305, "Vikunja could not reach the Kaneo instance."}
)
