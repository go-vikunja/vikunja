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
	"net/url"
	"strconv"
	"strings"

	caldavpkg "code.vikunja.io/api/pkg/caldav"
	"code.vikunja.io/api/pkg/user"

	"github.com/labstack/echo/v5"
)

type target interface{ isTarget() }

type entryTarget struct{}

type principalTarget struct {
	href string
}

type homeSetTarget struct{}

// Loaded without a permission check.
type collectionTarget struct {
	calendar caldavpkg.Calendar
}

type taskTarget struct {
	collection collectionTarget
	uid        string
}

func (entryTarget) isTarget()      {}
func (principalTarget) isTarget()  {}
func (homeSetTarget) isTarget()    {}
func (collectionTarget) isTarget() {}
func (taskTarget) isTarget()       {}

// targetCalendar is nil for the entry, the principal and the home set.
func targetCalendar(t target) caldavpkg.Calendar {
	switch t := t.(type) {
	case collectionTarget:
		return t.calendar
	case taskTarget:
		return t.collection.calendar
	}
	return nil
}

func resolveEntry(*echo.Context, *user.User) (entryTarget, error) {
	return entryTarget{}, nil
}

func resolvePrincipal(c *echo.Context, u *user.User) (principalTarget, error) {
	path := c.Request().URL.Path
	if isWellKnownPath(path) {
		return principalTarget{href: path}, nil
	}
	if !isOwnPrincipalPath(path, u.Username) {
		return principalTarget{}, caldavpkg.ErrNotFound
	}
	return principalTarget{href: principalPathForUser(u.Username)}, nil
}

// RFC 6764 bootstrap.
func isWellKnownPath(path string) bool {
	return strings.TrimSuffix(path, "/") == "/.well-known/caldav"
}

// Sub-paths and foreign usernames 404 instead of serving the user's own principal, a username oracle.
func isOwnPrincipalPath(path, username string) bool {
	rest := strings.TrimPrefix(strings.TrimPrefix(path, PrincipalBasePath), "/")
	return strings.TrimSuffix(rest, "/") == username
}

func resolveHomeSet(*echo.Context, *user.User) (homeSetTarget, error) {
	return homeSetTarget{}, nil
}

func resolveCollection(c *echo.Context, _ *user.User) (collectionTarget, error) {
	calendar, err := loadCalendar(c.Param("project"))
	if err != nil {
		return collectionTarget{}, err
	}
	return collectionTarget{calendar: calendar}, nil
}

func resolveTask(c *echo.Context, u *user.User) (taskTarget, error) {
	// /dav/projects//<uid>.ics routes here too, with an empty project param.
	collection, err := resolveCollection(c, u)
	if err != nil {
		return taskTarget{}, err
	}

	// Whether c.Param("task") arrives decoded depends on the router; the escaped path is unambiguous.
	esc := c.Request().URL.EscapedPath()
	seg := esc[strings.LastIndex(esc, "/")+1:]
	uid, err := url.PathUnescape(strings.TrimSuffix(seg, ".ics"))
	if err != nil || !isStorableUID(uid) {
		return taskTarget{}, caldavpkg.ErrNotFound
	}

	return taskTarget{
		collection: collection,
		uid:        uid,
	}, nil
}

func loadCalendar(param string) (caldavpkg.Calendar, error) {
	id, err := strconv.ParseInt(param, 10, 64)
	if err != nil {
		return nil, caldavpkg.ErrNotFound
	}
	return caldavpkg.LoadCalendar(id)
}
