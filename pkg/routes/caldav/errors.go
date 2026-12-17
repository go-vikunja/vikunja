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
	"encoding/xml"
	"errors"
	"net/http"

	caldavpkg "code.vikunja.io/api/pkg/caldav"
	"code.vikunja.io/api/pkg/log"
	"code.vikunja.io/api/pkg/models"
	"code.vikunja.io/api/pkg/richtext"

	"github.com/labstack/echo/v5"
)

var (
	errForbidden     = caldavpkg.NewStatusError(http.StatusForbidden, "forbidden")
	errMalformedBody = caldavpkg.NewStatusError(http.StatusBadRequest, "malformed request body")
	errBodyTooLarge  = caldavpkg.NewStatusError(http.StatusRequestEntityTooLarge, "request body too large")
)

type preconditionError struct {
	precondition xml.Name
	reason       string
}

func (e preconditionError) Error() string {
	return "caldav: " + e.precondition.Local + ": " + e.reason
}

// answerPreconditions is the one place CalDAV answers differently from the app's error handler.
func answerPreconditions(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c *echo.Context) error {
		err := next(c)
		precondition, failed := failedPrecondition(err)
		if !failed {
			return err
		}
		log.Debugf("[CALDAV] %s %s: %v", c.Request().Method, c.Request().URL.Path, err)
		return writeDAVError(c, http.StatusForbidden, precondition)
	}
}

func failedPrecondition(err error) (xml.Name, bool) {
	var (
		failed     preconditionError
		validation models.ValidationHTTPError
		empty      models.ErrTaskCannotBeEmpty
	)
	switch {
	case errors.As(err, &failed):
		return failed.precondition, true
	case errors.Is(err, caldavpkg.ErrUIDConflict):
		return calDAVName("no-uid-conflict"), true
	// RFC 4791 §5.3.2.1: the app answers a body it refuses with 412 or 400, which a client reads as a failed If-Match or its own mistake.
	case errors.Is(err, caldavpkg.ErrMissingUID),
		errors.As(err, &validation),
		errors.As(err, &empty),
		errors.Is(err, richtext.ErrTooManyTableCells), errors.Is(err, richtext.ErrMarkdownTooLarge), errors.Is(err, richtext.ErrInvalidMarkdown):
		return calDAVName("valid-calendar-object-resource"), true
	case errors.Is(err, caldavpkg.ErrInvalidSyncToken):
		return davName("valid-sync-token"), true
	}
	return xml.Name{}, false
}
