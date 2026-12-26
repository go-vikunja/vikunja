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

package models

import (
	"testing"

	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/user"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"xorm.io/builder"
)

func TestTask_SetLabelsByTitle(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	s := db.NewSession()
	defer s.Close()
	const foreignTitle = "Label #6 - private, attached only to private task"

	require.NoError(t, (&Task{ID: 1}).SetLabelsByTitle(s, &user.User{ID: 1}, []string{foreignTitle}))
	require.NoError(t, s.Commit())

	db.AssertMissing(t, "label_tasks", map[string]interface{}{
		"task_id":  1,
		"label_id": 6,
	})
	created := &Label{}
	has, err := s.Where(builder.Eq{
		"title":         foreignTitle,
		"created_by_id": 1,
	}).Get(created)
	require.NoError(t, err)
	require.True(t, has)
	db.AssertExists(t, "label_tasks", map[string]interface{}{
		"task_id":  1,
		"label_id": created.ID,
	}, false)
}

// CalDAV answers a PUT with an ETag made from the task in memory.
func TestTask_SetLabelsByTitleKeepsUpdatedInSync(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	s := db.NewSession()
	defer s.Close()
	task, err := GetTaskByIDSimple(s, 1)
	require.NoError(t, err)
	before := task.Updated

	require.NoError(t, task.SetLabelsByTitle(s, &user.User{ID: 1}, nil))
	require.NoError(t, s.Commit())

	stored, err := GetTaskByIDSimple(s, 1)
	require.NoError(t, err)
	assert.True(t, stored.Updated.After(before))
	assert.Equal(t, stored.Updated.Unix(), task.Updated.Unix())
}
