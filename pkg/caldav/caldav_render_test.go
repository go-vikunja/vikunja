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
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	"code.vikunja.io/api/pkg/models"

	"github.com/stretchr/testify/assert"
)

func taskWithReminders(count, titleLength int) *models.Task {
	reminders := make([]*models.TaskReminder, count)
	for i := range reminders {
		reminders[i] = &models.TaskReminder{Reminder: time.Unix(int64(1_700_000_000+i*60), 0)}
	}
	return &models.Task{
		UID:       "uid",
		Title:     strings.Repeat("a", titleLength),
		Updated:   time.Unix(1_700_000_000, 0),
		Reminders: reminders,
	}
}

func TestRenderTaskAllocatesLinearly(t *testing.T) {
	task := taskWithReminders(500, 1000)

	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	out := RenderTask(task)
	runtime.ReadMemStats(&after)

	assert.Equal(t, 500, strings.Count(out, "BEGIN:VALARM"))
	assert.Less(t, after.TotalAlloc-before.TotalAlloc, uint64(10*len(out)))
}

func BenchmarkRenderTaskReminders(b *testing.B) {
	for _, count := range []int{100, 200, 400} {
		task := taskWithReminders(count, 1000)
		b.Run(strconv.Itoa(count), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				RenderTask(task)
			}
		})
	}
}
