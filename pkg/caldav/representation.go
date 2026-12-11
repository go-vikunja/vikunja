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
	"strconv"
	"time"

	"code.vikunja.io/api/pkg/models"
	"code.vikunja.io/api/pkg/utils"
)

// updated has only second precision, so it cannot tell two writes in one second apart (#4536).
func TaskETag(t *models.Task) string {
	return `"` + strconv.FormatInt(t.ID, 10) + `-` + utils.Sha256Hex(RenderTask(t))[:16] + `"`
}

// The ctag and sync-token derive from this, so a purge must move it too.
func CalendarETag(p *models.Project, tasksUpdated time.Time) string {
	latest := p.Updated
	if tasksUpdated.After(latest) {
		latest = tasksUpdated
	}

	etag := strconv.FormatInt(p.ID, 10) + "-" + strconv.FormatInt(latest.Unix(), 10)
	if !p.LastPurgedAt.IsZero() {
		etag += ";purge=" + strconv.FormatInt(p.LastPurgedAt.Unix(), 10)
	}
	return `"` + etag + `"`
}

func RenderTask(t *models.Task) string {
	return RenderCalendar(&models.Project{}, []*models.Task{t})
}

func RenderCalendar(p *models.Project, tasks []*models.Task) string {
	withComments := make([]*models.TaskWithComments, 0, len(tasks))
	for _, t := range tasks {
		withComments = append(withComments, &models.TaskWithComments{Task: *t})
	}
	return GetCaldavTodosForTasks(&models.ProjectWithTasksAndBuckets{Project: *p}, withComments)
}
