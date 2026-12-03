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
	"time"

	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/log"
	"code.vikunja.io/api/pkg/models"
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

// GetOwner is GetCalendar's Owner, without the ETag aggregate.
func GetOwner(cal Calendar, a web.Auth) (*user.User, error) {
	s := db.NewReadSession()
	defer s.Close()
	if err := checkRead(s, cal, a); err != nil {
		return nil, err
	}
	return cal.Owner(s, a)
}

func ListCalendars(a web.Auth) ([]*CalendarInfo, error) {
	s := db.NewReadSession()
	defer s.Close()

	result, _, _, err := (&models.Project{}).ReadAll(s, a, "", 0, 0)
	if err != nil {
		return nil, err
	}
	projects, ok := result.([]*models.Project)
	if !ok {
		return nil, fmt.Errorf("unexpected project result type %T", result)
	}

	calendars := make([]Calendar, 0, len(projects))
	for _, p := range projects {
		calendars = append(calendars, calendarOf(p))
	}
	batched, err := projectsTasksUpdated(s, calendars)
	if err != nil {
		return nil, err
	}

	infos := make([]*CalendarInfo, 0, len(calendars))
	for _, cal := range calendars {
		updated, isBatched := batched[cal]
		if !isBatched {
			var err error
			updated, err = cal.TasksUpdated(s, a)
			if models.IsErrInvalidFilter(err) {
				// A saved filter that no longer validates must not hide the other calendars.
				log.Errorf("[CALDAV] Skipping calendar %d in the listing: %v", cal.Project().ID, err)
				continue
			}
			if err != nil {
				return nil, err
			}
		}
		info, err := describeUpdated(s, cal, a, updated)
		if err != nil {
			return nil, err
		}
		infos = append(infos, info)
	}
	return infos, nil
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
