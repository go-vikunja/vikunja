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
	"bytes"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"reflect"
	"strconv"
	"strings"

	"code.vikunja.io/api/pkg/db"

	caldav2 "code.vikunja.io/api/pkg/caldav"
	"code.vikunja.io/api/pkg/log"
	"code.vikunja.io/api/pkg/models"
	"code.vikunja.io/api/pkg/user"
	"github.com/labstack/echo/v5"
	"github.com/samedi/caldav-go"
	"github.com/samedi/caldav-go/data"
	"github.com/samedi/caldav-go/lib"
)

func getBasicAuthUserFromContext(c *echo.Context) (*user.User, error) {
	u, is := c.Get("userBasicAuth").(*user.User)
	if !is {
		return &user.User{}, fmt.Errorf("user is not user element, is %s", reflect.TypeOf(c.Get("userBasicAuth")))
	}
	return u, nil
}

var (
	entryOptions  = handle(resolveEntry, serveOptions)
	entryGet      = handle(resolveEntry, getEmptyCalendar)
	entryPropfind = handle(resolveEntry, propfindEntry)

	principalOptions  = handle(resolvePrincipal, serveOptions)
	principalGet      = handle(resolvePrincipal, getEmptyCalendar)
	principalPropfind = handle(resolvePrincipal, propfindPrincipal)

	homeSetOptions  = handle(resolveHomeSet, serveOptions)
	homeSetPropfind = handle(resolveHomeSet, propfindHomeSet)

	collectionOptions  = handle(resolveCollection, serveOptions)
	collectionGet      = handle(resolveCollection, getCollection)
	collectionPut      = handle(resolveCollection, putCollection)
	collectionPropfind = handle(resolveCollection, propfindCollection)

	taskOptions  = handle(resolveTask, serveOptions)
	taskGet      = handle(resolveTask, getTask)
	taskPut      = handle(resolveTask, putTask)
	taskDelete   = handle(resolveTask, deleteTask)
	taskPropfind = handle(resolveTask, propfindTask)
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
		if err := caldav2.CheckRead(calendar, u); err != nil {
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

// Per request, never through caldav-go's setup globals: those let concurrent
// requests of different users answer each other with the wrong storage.
func caldavConfig(storage data.Storage, principalPath string) caldav.Config {
	return caldav.Config{
		Storage: storage,
		// caldav-go renders current-user-principal as "/<name>/", so pass the path
		// without surrounding slashes or the href ends up with a double slash.
		User:                &data.CalUser{Name: strings.Trim(principalPath, "/")},
		SupportedComponents: []string{lib.VCALENDAR, lib.VTODO},
	}
}

// ProjectHandler returns all tasks from a project
func ProjectHandler(c *echo.Context) error {
	project, err := getProjectFromParam(c)
	if err != nil && models.IsErrProjectDoesNotExist(err) {
		return c.String(http.StatusNotFound, "Project not found")
	}
	if err != nil {
		return err
	}

	u, err := getBasicAuthUserFromContext(c)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Internal server error").Wrap(err)
	}

	storage := &VikunjaCaldavProjectStorage{
		project: project,
		user:    u,
	}

	body, _ := io.ReadAll(c.Request().Body)
	// Restore the io.ReadCloser to its original state
	c.Request().Body = io.NopCloser(bytes.NewBuffer(body))

	logRequest(c.Request().Header, body)

	projectNotFound := func() error { return c.String(http.StatusNotFound, "Project not found") }

	if c.Request().Method == http.MethodPut && strings.HasPrefix(string(body), `BEGIN:VCALENDAR`) {
		s := db.NewSession()
		canRead, err := storage.canReadCollection(s)
		s.Close()
		if err != nil {
			return echo.NewHTTPError(http.StatusInternalServerError, "internal server error").Wrap(err)
		}
		if !canRead {
			return projectNotFound()
		}

		if err := checkCalendarBody(string(body)); err != nil {
			return err
		}

		parsed, err := caldav2.ParseTaskFromVTODO(string(body))
		if err != nil {
			log.Warningf("[CALDAV] Failed to parse task: %v", err)
			return models.ErrInvalidData{Message: "Invalid task"}
		}
		storage.task = parsed.Task
	}

	// RFC 6578: intercept sync-collection REPORT before caldav-go sees it.
	// caldav-go returns 412 (empty body) for unknown REPORT types, which causes
	// iOS to silently stop syncing after the initial account add.
	if c.Request().Method == "REPORT" && strings.Contains(string(body), "sync-collection") {
		log.Debugf("[CALDAV] sync-collection REPORT for project %d by user %s", storage.project.ID, u.Username)
		return handleSyncCollectionReport(c, string(body), storage)
	}

	// caldav-go has no PROPPATCH dispatch case and falls back to a blanket 501;
	// intercept it here, same as the sync-collection REPORT above. The home-set
	// root (project.ID == 0) still falls through to that 501, unhandled for now.
	if c.Request().Method == "PROPPATCH" && storage.project.ID != 0 {
		log.Debugf("[CALDAV] PROPPATCH for project %d by user %s", storage.project.ID, u.Username)
		return handlePropPatch(c, string(body), storage.project, u, propPatchCollection)
	}

	// caldav-go advertises PUT and DELETE unconditionally; a collection the user cannot
	// write to always answers those with 403, so clients would retry forever.
	if c.Request().Method == http.MethodOptions && storage.project.ID != 0 {
		s := db.NewSession()
		defer s.Close()

		canWrite, err := denyArchived(storage.project.CanWrite(s, u))
		if err != nil {
			return echo.NewHTTPError(http.StatusInternalServerError, "internal server error").Wrap(err)
		}

		if !canWrite {
			// getProjectFromParam does no permission check, so answering 200 here
			// would leak which project and filter ids exist.
			can, err := storage.canReadCollection(s)
			if err != nil {
				return echo.NewHTTPError(http.StatusInternalServerError, "internal server error").Wrap(err)
			}
			if !can {
				return c.String(http.StatusNotFound, "Project not found")
			}

			// A pseudo collection cannot be written to as a collection, but PUT and DELETE
			// of the tasks it aggregates go through to their real projects.
			if !models.IsPseudoProjectID(storage.project.ID) {
				log.Debugf("[CALDAV] OPTIONS for read-only project %d by user %s", storage.project.ID, u.Username)
				c.Response().Header().Set("DAV", "1, 3, calendar-access")
				c.Response().Header().Set("Allow", "GET, HEAD, OPTIONS, PROPFIND, REPORT")
				return c.NoContent(http.StatusOK)
			}
		}
	}

	response := caldav.HandleRequestWithConfig(c.Request(), caldavConfig(storage, ProjectHomeSetPath))
	response.Write(c.Response())
	return nil
}

// TaskHandler is the handler which manages updating/deleting a single task
func TaskHandler(c *echo.Context) error {
	project, err := getProjectFromParam(c)

	// A task resource has no settable properties; it gets a 207 refusal
	// rather than caldav-go's blanket 501 (see ProjectHandler).
	if c.Request().Method == "PROPPATCH" {
		if err != nil && models.IsErrProjectDoesNotExist(err) {
			return c.String(http.StatusNotFound, "Project not found")
		}
		if err != nil {
			return err
		}

		u, err := getBasicAuthUserFromContext(c)
		if err != nil {
			return echo.NewHTTPError(http.StatusInternalServerError, "Internal server error").Wrap(err)
		}

		body, err := io.ReadAll(c.Request().Body)
		if err != nil {
			return echo.NewHTTPError(http.StatusBadRequest, "Could not read request body").Wrap(err)
		}
		c.Request().Body = io.NopCloser(bytes.NewBuffer(body))

		return handlePropPatch(c, string(body), project, u, propPatchTask)
	}

	if err != nil {
		return err
	}

	u, err := getBasicAuthUserFromContext(c)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Internal server error").Wrap(err)
	}

	// Whether c.Param("task") arrives decoded depends on router config and on which
	// bytes were escaped; the escaped path is unambiguous, so decode that instead.
	esc := c.Request().URL.EscapedPath()
	seg := esc[strings.LastIndex(esc, "/")+1:]
	taskUID, err := url.PathUnescape(strings.TrimSuffix(seg, ".ics"))
	if err != nil {
		return c.String(http.StatusNotFound, "Task not found")
	}

	storage := &VikunjaCaldavProjectStorage{
		project: project,
		task:    &models.Task{UID: taskUID},
		user:    u,
	}
	projectNotFound := func() error { return models.ErrProjectDoesNotExist{ID: project.ID} }

	if c.Request().Method == http.MethodPut {
		body, err := io.ReadAll(io.LimitReader(c.Request().Body, caldav2.MaxVCalendarSize+1))
		if err != nil {
			return echo.NewHTTPError(http.StatusBadRequest, "Could not read request body").Wrap(err)
		}
		if err := checkCalendarBody(string(body)); err != nil {
			return storage.rejectBody(err, projectNotFound)
		}
		c.Request().Body = io.NopCloser(bytes.NewBuffer(body))
	}

	response := caldav.HandleRequestWithConfig(c.Request(), caldavConfig(storage, principalPathForUser(u.Username)))
	response.Write(c.Response())
	return nil
}

// PrincipalHandler handles all request to principal resources
func PrincipalHandler(c *echo.Context) error {
	u, err := getBasicAuthUserFromContext(c)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Internal server error").Wrap(err)
	}

	if !isWellKnownPath(c.Request().URL.Path) && !isOwnPrincipalPath(c.Request().URL.Path, u.Username) {
		return c.String(http.StatusNotFound, "Not found")
	}

	storage := &VikunjaCaldavProjectStorage{
		user:        u,
		isPrincipal: true,
	}

	// Try to parse a task from the request payload
	body, _ := io.ReadAll(c.Request().Body)
	// Restore the io.ReadCloser to its original state
	c.Request().Body = io.NopCloser(bytes.NewBuffer(body))

	logRequest(c.Request().Header, body)

	response := caldav.HandleRequestWithConfig(c.Request(), caldavConfig(storage, principalPathForUser(u.Username)))
	response.Write(c.Response())
	return nil
}

const maxLoggedBodySize = 4096

func logRequest(header http.Header, body []byte) {
	if len(body) > maxLoggedBodySize {
		body = body[:maxLoggedBodySize]
	}
	log.Debugf("[CALDAV] Request Body: %s", body)
	log.Debugf("[CALDAV] Request Headers: %v", log.SafeHeaders(header))
}

// EntryHandler handles all request to principal resources
func EntryHandler(c *echo.Context) error {
	u, err := getBasicAuthUserFromContext(c)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Internal server error").Wrap(err)
	}

	storage := &VikunjaCaldavProjectStorage{
		user:    u,
		isEntry: true,
	}

	// Try to parse a task from the request payload
	body, _ := io.ReadAll(c.Request().Body)
	// Restore the io.ReadCloser to its original state
	c.Request().Body = io.NopCloser(bytes.NewBuffer(body))

	logRequest(c.Request().Header, body)

	response := caldav.HandleRequestWithConfig(c.Request(), caldavConfig(storage, principalPathForUser(u.Username)))
	response.Write(c.Response())
	return nil
}

// Body checks precede caldav-go's access checks, so an unreadable collection must answer like a missing one.
func (vcls *VikunjaCaldavProjectStorage) rejectBody(checkErr error, notFound func() error) error {
	if vcls.project.ID == 0 {
		return checkErr
	}

	s := db.NewSession()
	defer s.Close()
	canRead, err := vcls.canReadCollection(s)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "internal server error").Wrap(err)
	}
	if !canRead {
		return notFound()
	}
	return checkErr
}

func checkCalendarBody(body string) error {
	err := caldav2.CheckVCalendarLimits(body)
	switch {
	case errors.Is(err, caldav2.ErrVCalendarTooLarge):
		return echo.NewHTTPError(http.StatusRequestEntityTooLarge, err.Error())
	case err != nil:
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	return nil
}

func getProjectFromParam(c *echo.Context) (project *models.ProjectWithTasksAndBuckets, err error) {
	param := c.Param("project")
	if param == "" {
		return &models.ProjectWithTasksAndBuckets{}, nil
	}

	s := db.NewSession()
	defer s.Close()

	intParam, err := strconv.ParseInt(param, 10, 64)
	if err != nil {
		// The project ID given is not an integer, it cannot exist
		return nil, models.ErrProjectDoesNotExist{}
	}

	if intParam == models.FavoritesPseudoProjectID {
		return &models.ProjectWithTasksAndBuckets{Project: models.FavoritesPseudoProject}, nil
	}

	if intParam < models.FavoritesPseudoProjectID {
		var sf *models.SavedFilter
		sf, err = models.GetSavedFilterSimpleByID(s, models.GetSavedFilterIDFromProjectID(intParam))
		if err != nil {
			return nil, err
		}

		project = &models.ProjectWithTasksAndBuckets{Project: *sf.ToProject()}
		return
	}

	p, err := models.GetProjectSimpleByID(s, intParam)
	if err != nil {
		return nil, err
	}

	project = &models.ProjectWithTasksAndBuckets{Project: *p}
	return
}
