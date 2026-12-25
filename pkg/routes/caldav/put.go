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
	"fmt"
	"net/http"

	caldavpkg "code.vikunja.io/api/pkg/caldav"
	"code.vikunja.io/api/pkg/user"

	"github.com/labstack/echo/v5"
)

func putTask(c *echo.Context, u *user.User, t taskTarget) error {
	parsed, err := readTodo(c, u, t)
	if err != nil {
		return err
	}
	result, err := caldavpkg.PutObject(c.Request().Context(), t.collection.calendar, u, t.uid, parsed, preconditionsOf(c.Request().Header))
	if err != nil {
		return err
	}
	return writePutResult(c, result)
}

// Deliberate legacy support: the body's UID names the object.
func putCollection(c *echo.Context, u *user.User, t collectionTarget) error {
	parsed, err := readTodo(c, u, t)
	if err != nil {
		return err
	}
	result, err := caldavpkg.PutCollectionObject(c.Request().Context(), t.calendar, u, parsed, preconditionsOf(c.Request().Header))
	if err != nil {
		return err
	}
	return writePutResult(c, result)
}

func readTodo(c *echo.Context, u *user.User, t target) (*caldavpkg.ParsedTodo, error) {
	body, err := readBody(c, u, t, caldavpkg.MaxVCalendarSize)
	if err != nil {
		return nil, err
	}
	parsed, err := caldavpkg.ParseTaskFromVTODO(string(body))
	if err != nil {
		// RFC 4791 §5.3.2.1: a body that is no storable VTODO is a 403, unless it broke a size limit (first error wins).
		return nil, fmt.Errorf("%w: %w", err, errForbidden)
	}
	return parsed, nil
}

func writePutResult(c *echo.Context, result caldavpkg.PutResult) error {
	if result.ETag != "" {
		c.Response().Header().Set("ETag", result.ETag)
	}
	if result.Created {
		return c.NoContent(http.StatusCreated)
	}
	return c.NoContent(http.StatusNoContent)
}
