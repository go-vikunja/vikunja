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

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
)

var principalHandlers = map[string]echo.HandlerFunc{
	http.MethodOptions: principalOptions,
	http.MethodGet:     principalGet,
	http.MethodHead:    principalGet,
	echo.PROPFIND:      principalPropfind,
}

// RegisterRoutes serves CalDAV on the /dav group and its RFC 6764 bootstrap on the /.well-known group.
func RegisterRoutes(dav, wellKnown *echo.Group) {
	wellKnown.Use(middleware.BasicAuth(BasicAuth))
	registerRoute(wellKnown, principalMethodNotAllowed, principalHandlers, "/caldav", "/caldav/")

	dav.Use(middleware.BasicAuth(BasicAuth), answerPreconditions)
	// THIS is the entry point for caldav clients, otherwise projects will show up double
	registerRoute(dav, entryMethodNotAllowed, map[string]echo.HandlerFunc{
		http.MethodOptions: entryOptions,
		http.MethodGet:     entryGet,
		http.MethodHead:    entryGet,
		echo.PROPFIND:      entryPropfind,
	}, "", "/")
	registerRoute(dav, principalMethodNotAllowed, principalHandlers, "/principals/*", "/principals/*/")
	registerRoute(dav, homeSetMethodNotAllowed, map[string]echo.HandlerFunc{
		http.MethodOptions: homeSetOptions,
		echo.PROPFIND:      homeSetPropfind,
	}, "/projects", "/projects/")
	registerRoute(dav, collectionMethodNotAllowed, map[string]echo.HandlerFunc{
		http.MethodOptions: collectionOptions,
		http.MethodGet:     collectionGet,
		http.MethodHead:    collectionGet,
		http.MethodPut:     collectionPut,
		echo.PROPFIND:      collectionPropfind,
		"PROPPATCH":        collectionPropPatch,
		echo.REPORT:        collectionReport,
	}, "/projects/:project", "/projects/:project/")
	registerRoute(dav, taskMethodNotAllowed, map[string]echo.HandlerFunc{
		http.MethodOptions: taskOptions,
		http.MethodGet:     taskGet,
		http.MethodHead:    taskGet,
		http.MethodPut:     taskPut,
		http.MethodDelete:  taskDelete,
		echo.PROPFIND:      taskPropfind,
		"PROPPATCH":        taskPropPatch,
		echo.REPORT:        taskReport,
	}, "/projects/:project/:task")
}

// Apple clients append a slash, hence two paths; notAllowed is a group route as the router's own 405 skips BasicAuth.
func registerRoute(g *echo.Group, notAllowed echo.HandlerFunc, handlers map[string]echo.HandlerFunc, paths ...string) {
	for _, path := range paths {
		for method, handler := range handlers {
			g.Add(method, path, handler)
		}
		g.Any(path, notAllowed)
	}
}
