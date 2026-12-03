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

package caldav

import (
	"net/http"

	caldavpkg "code.vikunja.io/api/pkg/caldav"
	"code.vikunja.io/api/pkg/user"

	"github.com/labstack/echo/v5"
)

func deleteTask(c *echo.Context, u *user.User, t taskTarget) error {
	err := caldavpkg.DeleteObject(c.Request().Context(), t.collection.calendar, u, t.uid, preconditionsOf(c.Request().Header))
	if err != nil {
		return err
	}
	return c.NoContent(http.StatusNoContent)
}

func preconditionsOf(h http.Header) caldavpkg.Preconditions {
	return caldavpkg.Preconditions{
		IfMatch:     parseETags(h, "If-Match"),
		IfNoneMatch: parseETags(h, "If-None-Match"),
	}
}
