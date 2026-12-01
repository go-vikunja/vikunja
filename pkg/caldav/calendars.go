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
	"time"

	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/user"
	"code.vikunja.io/api/pkg/web"

	"xorm.io/xorm"
)

type CalendarInfo struct {
	Calendar Calendar
	// nil when the owning user no longer exists
	Owner *user.User
	// The ctag and sync-token derive from it.
	ETag string
}

// GetCalendar describes cal without loading its tasks.
func GetCalendar(cal Calendar, a web.Auth) (*CalendarInfo, error) {
	s := db.NewReadSession()
	defer s.Close()
	if err := checkRead(s, cal, a); err != nil {
		return nil, err
	}
	return describe(s, cal, a)
}

func describe(s *xorm.Session, cal Calendar, a web.Auth) (*CalendarInfo, error) {
	updated, err := cal.TasksUpdated(s, a)
	if err != nil {
		return nil, err
	}
	return describeUpdated(s, cal, a, updated)
}

func describeUpdated(s *xorm.Session, cal Calendar, a web.Auth, tasksUpdated time.Time) (*CalendarInfo, error) {
	owner, err := cal.Owner(s, a)
	if err != nil {
		return nil, err
	}
	return &CalendarInfo{
		Calendar: cal,
		Owner:    owner,
		ETag:     CalendarETag(cal.Project(), tasksUpdated),
	}, nil
}
