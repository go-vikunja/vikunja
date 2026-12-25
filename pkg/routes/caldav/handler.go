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
	"io"
	"net/http"
	"reflect"

	caldavpkg "code.vikunja.io/api/pkg/caldav"
	"code.vikunja.io/api/pkg/log"
	"code.vikunja.io/api/pkg/user"
	"github.com/labstack/echo/v5"
)

func getBasicAuthUserFromContext(c *echo.Context) (*user.User, error) {
	u, is := c.Get("userBasicAuth").(*user.User)
	if !is {
		return &user.User{}, fmt.Errorf("user is not user element, is %s", reflect.TypeOf(c.Get("userBasicAuth")))
	}
	return u, nil
}

var (
	entryOptions          = handle(resolveEntry, serveOptions)
	entryGet              = handle(resolveEntry, getEmptyCalendar)
	entryPropfind         = handle(resolveEntry, propfindEntry)
	entryMethodNotAllowed = handle(resolveEntry, methodNotAllowed)

	principalOptions          = handle(resolvePrincipal, serveOptions)
	principalGet              = handle(resolvePrincipal, getEmptyCalendar)
	principalPropfind         = handle(resolvePrincipal, propfindPrincipal)
	principalMethodNotAllowed = handle(resolvePrincipal, methodNotAllowed)

	homeSetOptions          = handle(resolveHomeSet, serveOptions)
	homeSetPropfind         = handle(resolveHomeSet, propfindHomeSet)
	homeSetMethodNotAllowed = handle(resolveHomeSet, methodNotAllowed)

	collectionOptions          = handle(resolveCollection, serveOptions)
	collectionGet              = handle(resolveCollection, getCollection)
	collectionPut              = handle(resolveCollection, putCollection)
	collectionPropfind         = handle(resolveCollection, propfindCollection)
	collectionPropPatch        = handle(resolveCollection, propPatchCollection)
	collectionReport           = handle(resolveCollection, reportCollection)
	collectionMethodNotAllowed = handle(resolveCollection, methodNotAllowed)

	taskOptions          = handle(resolveTask, serveOptions)
	taskGet              = handle(resolveTask, getTask)
	taskPut              = handle(resolveTask, putTask)
	taskDelete           = handle(resolveTask, deleteTask)
	taskPropfind         = handle(resolveTask, propfindTask)
	taskPropPatch        = handle(resolveTask, propPatchTask)
	taskReport           = handle(resolveTask, reportTask)
	taskMethodNotAllowed = handle(resolveTask, methodNotAllowed)
)

func handle[T target](resolve func(*echo.Context, *user.User) (T, error), serve func(*echo.Context, *user.User, T) error) echo.HandlerFunc {
	return func(c *echo.Context) error {
		u, err := getBasicAuthUserFromContext(c)
		if err != nil {
			return err
		}
		t, err := resolve(c, u)
		if err != nil {
			return err
		}
		return serve(c, u, t)
	}
}

const maxPropRequestBodySize = 64 * 1024

// Access is decided first, in its own session: a bad body must not turn a 404 into a 400, nor hold a connection.
func readBody(c *echo.Context, u *user.User, t target, limit int) ([]byte, error) {
	if calendar := targetCalendar(t); calendar != nil {
		if err := caldavpkg.CheckRead(calendar, u); err != nil {
			return nil, err
		}
	}
	return readBoundedBody(c, limit)
}

// A missing object answers 404 whatever the body holds.
func readObjectBody(c *echo.Context, u *user.User, t taskTarget, limit int) (*taskResource, []byte, error) {
	object, err := objectResource(u, t)
	if err != nil {
		return nil, nil, err
	}
	body, err := readBoundedBody(c, limit)
	if err != nil {
		return nil, nil, err
	}
	return object, body, nil
}

func readBoundedBody(c *echo.Context, limit int) ([]byte, error) {
	body, err := io.ReadAll(io.LimitReader(c.Request().Body, int64(limit)+1))
	if err != nil {
		return nil, fmt.Errorf("%w: %w", errMalformedBody, err)
	}
	logRequest(c.Request().Header, body)
	if len(body) > limit {
		return nil, errBodyTooLarge
	}
	return body, nil
}

const maxLoggedBodySize = 4096

func logRequest(header http.Header, body []byte) {
	if len(body) > maxLoggedBodySize {
		body = body[:maxLoggedBodySize]
	}
	log.Debugf("[CALDAV] Request Body: %s", body)
	log.Debugf("[CALDAV] Request Headers: %v", log.SafeHeaders(header))
}
