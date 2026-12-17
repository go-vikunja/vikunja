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
	"context"
	"fmt"
	"time"

	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/log"
	"code.vikunja.io/api/pkg/models"
	"code.vikunja.io/api/pkg/user"
	"code.vikunja.io/api/pkg/web"
	"code.vikunja.io/api/pkg/web/handler"

	"xorm.io/xorm"
)

type CalendarInfo struct {
	Calendar Calendar
	// nil when the owning user no longer exists
	Owner *user.User
	// The ctag and sync-token derive from it.
	ETag string
	// Only set when ListCalendars is asked for it.
	Access *Access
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

// A user, not any auth: ReadAll gives link shares no MaxPermission.
func ListCalendars(u *user.User, withAccess bool) ([]*CalendarInfo, error) {
	s := db.NewReadSession()
	defer s.Close()

	lister := &models.Project{}
	if withAccess {
		lister.Expand = models.ProjectExpandableRights
	}
	result, _, _, err := lister.ReadAll(s, u, "", 0, 0)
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

	instanceAdmin := withAccess && models.IsInstanceAdmin(s, u)
	infos := make([]*CalendarInfo, 0, len(calendars))
	for _, cal := range calendars {
		updated, isBatched := batched[cal]
		if !isBatched {
			var err error
			updated, err = cal.TasksUpdated(s, u)
			if models.IsErrInvalidFilter(err) {
				// A saved filter that no longer validates must not hide the other calendars.
				log.Errorf("[CALDAV] Skipping calendar %d in the listing: %v", cal.Project().ID, err)
				continue
			}
			if err != nil {
				return nil, err
			}
		}
		info, err := describeUpdated(s, cal, u, updated)
		if err != nil {
			return nil, err
		}
		if withAccess {
			access, err := listedAccess(s, cal, u, instanceAdmin)
			if err != nil {
				return nil, err
			}
			info.Access = &access
		}
		infos = append(infos, info)
	}
	return infos, nil
}

// listedAccess is GetAccess for a calendar ReadAll listed, which proved read access and left out archived projects.
func listedAccess(s *xorm.Session, cal Calendar, u *user.User, instanceAdmin bool) (Access, error) {
	project, isProject := cal.(*projectCalendar)
	if !isProject {
		return calendarAccess(s, cal, u)
	}
	p := project.project
	canWrite := instanceAdmin ||
		(p.MaxPermission != nil && *p.MaxPermission >= models.PermissionWrite && !p.IsArchived)
	return Access{
		WriteObjects:  canWrite,
		CreateObjects: canWrite,
		SetColor:      canWrite,
	}, nil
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

// CanSetColor answers ErrNotFound when the auth cannot read the calendar.
func CanSetColor(cal Calendar, a web.Auth) (bool, error) {
	s := db.NewReadSession()
	defer s.Close()
	return canSetColor(s, cal, a)
}

func canSetColor(s *xorm.Session, cal Calendar, a web.Auth) (bool, error) {
	if err := checkRead(s, cal, a); err != nil {
		return false, err
	}
	return cal.CanUpdate(s, a)
}

// SetCalendarColor stores hex as the calendar's colour; empty clears it.
func SetCalendarColor(ctx context.Context, cal Calendar, a web.Auth, hex string) error {
	return handler.DoUpdate(ctx, &colorUpdate{
		cal: cal,
		hex: hex,
	}, a)
}

type colorUpdate struct {
	*models.Project
	cal Calendar
	hex string
}

func (u *colorUpdate) CanUpdate(s *xorm.Session, a web.Auth) (bool, error) {
	return canSetColor(s, u.cal, a)
}

func (u *colorUpdate) Update(s *xorm.Session, a web.Auth) error {
	project, err := models.GetProjectSimpleByID(s, u.cal.Project().ID)
	if err != nil {
		return err
	}
	// iOS re-sends the colour on every launch; an update would move the ctag and fire webhooks.
	if project.HexColor == u.hex {
		return nil
	}
	// ReadOne fills in the favourite state, which Update would otherwise reset.
	if err := project.ReadOne(s, a); err != nil {
		return err
	}
	project.HexColor = u.hex
	return project.Update(s, a)
}
