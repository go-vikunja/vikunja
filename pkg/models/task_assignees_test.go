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
	"context"
	"testing"

	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/events"
	"code.vikunja.io/api/pkg/user"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"xorm.io/builder"
)

// TestTaskAssignee_DoerHasDisplayName guards against the regression in #2720: the doer attached to
// notification events was built straight from the JWT (id + username only), so notifications and
// emails rendered the auto-generated username instead of the user's display Name. The dispatch sites
// now resolve the full user from the database, so the doer must carry the display Name even when the
// acting auth object only has id + username (as GetUserFromClaims produces).
func TestTaskAssignee_DoerHasDisplayName(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	s := db.NewSession()
	defer s.Close()

	// Mimics the partial user GetUserFromClaims builds from a JWT: id + username, no Name.
	// user12 has the display name "Name with spaces" in the fixtures and owns project 23.
	doer := &user.User{ID: 12, Username: "user12"}
	require.Equal(t, "user12", doer.GetName(), "the auth doer must start without a display name")

	task := &Task{Title: "assign me", ProjectID: 23}
	require.NoError(t, task.Create(s, doer))

	events.ClearDispatchedEvents()

	ta := &TaskAssginee{TaskID: task.ID, UserID: 12}
	require.NoError(t, ta.Create(s, doer))
	require.NoError(t, s.Commit())

	events.DispatchPending(context.Background(), s)

	dispatched := events.GetDispatchedEvents((&TaskAssigneeCreatedEvent{}).Name())
	require.Len(t, dispatched, 1)
	ev := dispatched[0].(*TaskAssigneeCreatedEvent)
	require.NotNil(t, ev.Doer)
	require.Equal(t, "Name with spaces", ev.Doer.GetName(),
		"notification doer must carry the display Name, not the username")
}

func TestTaskAssignee_CreateSubscribesProjectSubscriber(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	s := db.NewSession()
	defer s.Close()

	creator := &user.User{ID: 1}
	task := &Task{
		Title:     "Assigned",
		ProjectID: 1,
	}
	require.NoError(t, task.Create(s, creator))
	_, err := s.Insert(&ProjectUser{
		UserID:     2,
		ProjectID:  1,
		Permission: PermissionRead,
	})
	require.NoError(t, err)
	_, err = s.Insert(&Subscription{
		EntityType: SubscriptionEntityProject,
		EntityID:   1,
		UserID:     2,
	})
	require.NoError(t, err)

	require.NoError(t, (&TaskAssginee{TaskID: task.ID, UserID: 2}).Create(s, creator))
	require.NoError(t, s.Commit())

	db.AssertExists(t, "subscriptions", map[string]interface{}{
		"entity_type": SubscriptionEntityTask,
		"entity_id":   task.ID,
		"user_id":     2,
		"muted":       false,
	}, false)
	db.AssertCount(t, "subscriptions", builder.Eq{
		"entity_type": SubscriptionEntityTask,
		"entity_id":   task.ID,
		"user_id":     2,
	}, 1)
}

// TestDoerFromAuth_DisabledUser ensures resolving the event doer keeps working when acting on behalf
// of a disabled account (e.g. user deletion deletes that user's tasks). The full user is still
// returned with its display name, the disabled status error is swallowed.
func TestDoerFromAuth_DisabledUser(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	s := db.NewSession()
	defer s.Close()

	// user17 is disabled in the fixtures.
	_, err := user.GetUserByID(s, 17)
	require.Error(t, err, "fixture user17 is expected to be disabled")
	require.True(t, user.IsErrAccountDisabled(err))

	doer := doerFromAuth(s, &user.User{ID: 17, Username: "user17"})
	require.NotNil(t, doer)
	require.Equal(t, int64(17), doer.ID)
}

// Guards assignee email disclosure (GHSA-8wvg-r2j4-3737).
func TestTaskAssigneeReadAll_BlanksEmails(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	s := db.NewSession()
	defer s.Close()

	doer := &user.User{ID: 1}
	ta := &TaskAssginee{TaskID: 30}

	result, _, total, err := ta.ReadAll(s, doer, "", 1, -1)
	require.NoError(t, err)
	require.EqualValues(t, 2, total)

	assignees, ok := result.([]*user.User)
	require.True(t, ok, "ReadAll must return a []*user.User, got %T", result)
	usernames := []string{}
	for _, a := range assignees {
		require.Empty(t, a.Email, "assignee email must be blanked")
		usernames = append(usernames, a.Username)
	}
	require.ElementsMatch(t, []string{"user1", "user2"}, usernames)

	result, _, total, err = ta.ReadAll(s, doer, "user2", 1, -1)
	require.NoError(t, err)
	require.EqualValues(t, 1, total)
	assignees, ok = result.([]*user.User)
	require.True(t, ok)
	require.Len(t, assignees, 1)
	require.Equal(t, "user2", assignees[0].Username)
	require.Empty(t, assignees[0].Email)
}

func TestBulkAssignees_CreateAnnouncesRemovals(t *testing.T) {
	for name, tt := range map[string]struct {
		assignees []*user.User
		removed   int
		updates   int
	}{
		"everyone": {
			removed: 2,
			updates: 1,
		},
		"one": {
			assignees: []*user.User{{ID: 1}},
			removed:   1,
			updates:   1,
		},
		"everyone but with a new assignee": {
			assignees: []*user.User{{ID: 3}},
			removed:   2,
			updates:   1,
		},
		"nobody": {
			assignees: []*user.User{
				{ID: 1},
				{ID: 2},
			},
		},
	} {
		t.Run(name, func(t *testing.T) {
			db.LoadAndAssertFixtures(t)
			events.ClearDispatchedEvents()
			s := db.NewSession()
			defer s.Close()
			_, err := s.Insert(&ProjectUser{
				UserID:    3,
				ProjectID: 1,
			})
			require.NoError(t, err)
			before, err := GetTaskByIDSimple(s, 30)
			require.NoError(t, err)

			bulk := &BulkAssignees{
				TaskID:    30,
				Assignees: tt.assignees,
			}
			require.NoError(t, bulk.Create(s, &user.User{ID: 1}))
			require.NoError(t, s.Commit())
			events.DispatchPending(context.Background(), s)

			after, err := GetTaskByIDSimple(s, 30)
			require.NoError(t, err)
			assert.Equal(t, tt.removed > 0, after.Updated.After(before.Updated))
			assert.Equal(t, tt.removed, events.CountDispatchedEvents((&TaskAssigneeDeletedEvent{}).Name()))
			assert.Equal(t, tt.updates, events.CountDispatchedEvents((&TaskUpdatedEvent{}).Name()))
		})
	}
}
