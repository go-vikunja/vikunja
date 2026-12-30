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
	"strings"
	"time"

	caldavpkg "code.vikunja.io/api/pkg/caldav"
	"code.vikunja.io/api/pkg/user"

	"github.com/labstack/echo/v5"
)

const (
	contentTypeCollection = "text/calendar"
	contentTypeTask       = "text/calendar; component=vcalendar"
)

func getEmptyCalendar[T target](c *echo.Context, _ *user.User, _ T) error {
	return writeCalendar(c, contentTypeTask, "", time.Time{}, "")
}

func getCollection(c *echo.Context, u *user.User, t collectionTarget) error {
	calendar := t.calendar
	info, err := caldavpkg.GetCalendar(calendar, u)
	if err != nil {
		return err
	}
	project := calendar.Project()
	if answered, err := writeValidators(c, contentTypeCollection, info.ETag, project.Updated); answered {
		return err
	}

	tasks, err := caldavpkg.ListObjects(calendar, u)
	if err != nil {
		return err
	}
	// RFC 5545 §3.6 requires a VCALENDAR to hold a component.
	var body string
	if len(tasks) > 0 {
		body = caldavpkg.RenderCalendar(project.Title, tasks)
	}
	return c.Blob(http.StatusOK, contentTypeCollection, []byte(body))
}

func getTask(c *echo.Context, u *user.User, t taskTarget) error {
	task, err := caldavpkg.GetObject(t.collection.calendar, u, t.uid)
	if err != nil {
		return err
	}
	content := caldavpkg.RenderTask(task)
	return writeCalendar(c, contentTypeTask, caldavpkg.RenderedETag(content), task.Updated, content)
}

func writeCalendar(c *echo.Context, contentType, etag string, modified time.Time, body string) error {
	if answered, err := writeValidators(c, contentType, etag, modified); answered {
		return err
	}
	return c.Blob(http.StatusOK, contentType, []byte(body))
}

func writeValidators(c *echo.Context, contentType, etag string, modified time.Time) (answered bool, err error) {
	h := c.Response().Header()
	h.Set("ETag", etag)
	if etag != "" && notModified(c.Request().Header, etag) {
		return true, c.NoContent(http.StatusNotModified)
	}
	h.Set("Last-Modified", lastModified(modified))
	if c.Request().Method == http.MethodHead {
		h.Set("Content-Type", contentType)
		return true, c.NoContent(http.StatusOK)
	}
	return false, nil
}

func notModified(h http.Header, etag string) bool {
	return parseETags(h, "If-None-Match").MatchesWeak(etag)
}

// parseETags reads the lists of every name header (RFC 9110 §13.1.1, §13.1.2).
func parseETags(h http.Header, name string) caldavpkg.ETags {
	var etags caldavpkg.ETags
	for _, value := range h.Values(name) {
		for _, tag := range strings.Split(value, ",") {
			switch tag = strings.TrimSpace(tag); tag {
			case "":
			case "*":
				etags.Any = true
			default:
				etags.Tags = append(etags.Tags, tag)
			}
		}
	}
	return etags
}

// http.TimeFormat always says GMT, whatever location the time is in.
func lastModified(t time.Time) string {
	return t.UTC().Format(http.TimeFormat)
}
