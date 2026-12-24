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
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/events"
	"code.vikunja.io/api/pkg/user"
	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWebhookDeliveryListener_SkipsDisabledQueuedWebhook(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	var requests atomic.Int32
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		requests.Add(1)
		w.WriteHeader(http.StatusOK)
	}))
	defer ts.Close()
	previousClient := getWebhookHTTPClient
	getWebhookHTTPClient = ts.Client
	t.Cleanup(func() { getWebhookHTTPClient = previousClient })

	s := db.NewSession()
	defer s.Close()
	webhook := &Webhook{
		ProjectID:   1,
		CreatedByID: 1,
		OwnerID:     1,
		IsEnabled:   true,
		TargetURL:   ts.URL,
		Events:      []string{"task.updated"},
	}
	_, err := s.Insert(webhook)
	require.NoError(t, err)
	payload, err := json.Marshal(&WebhookDeliveryEvent{
		WebhookID: webhook.ID,
		Payload:   &WebhookPayload{EventName: "task.updated"},
	})
	require.NoError(t, err)
	_, err = s.ID(webhook.ID).Cols("is_enabled").Update(&Webhook{IsEnabled: false})
	require.NoError(t, err)
	require.NoError(t, s.Commit())

	require.NoError(t, (&WebhookDeliveryListener{}).Handle(message.NewMessage("disabled", payload)))
	assert.Zero(t, requests.Load())
}

func TestWebhookListener_SkipsDisabledDeletedProject(t *testing.T) {
	f := setupAccessLoss(t)
	_, err := f.s.ID(f.child.ID).Delete(&Project{})
	require.NoError(t, err)
	_, err = f.s.ID(f.webhookC).Cols("is_enabled", "events").Update(&Webhook{
		IsEnabled: false,
		Events:    []string{"project.deleted"},
	})
	require.NoError(t, err)
	active := &Webhook{
		ProjectID:   f.child.ID,
		CreatedByID: f.owner.ID,
		OwnerID:     f.owner.ID,
		IsEnabled:   true,
		TargetURL:   "https://example.com/active",
		Events:      []string{"project.deleted"},
	}
	_, err = f.s.Insert(active)
	require.NoError(t, err)
	require.NoError(t, f.s.Commit())

	matches, err := projectWebhooksForEvent(f.s, f.child.ID, "project.deleted", nil)
	require.NoError(t, err)
	require.Len(t, matches, 1)
	assert.Equal(t, active.ID, matches[0].ID)
}

func TestWebhookListener_TeamReinstatementDoesNotEnable(t *testing.T) {
	f := setupAccessLoss(t)
	team := f.shareViaTeam(t)
	require.NoError(t, removeUserFromTeams(f.s, f.member, []int64{team.ID}))
	require.NoError(t, (&TeamMember{
		TeamID:   team.ID,
		Username: f.member.Username,
	}).Create(f.s, f.owner))
	require.NoError(t, f.s.Commit())

	events.ClearDispatchedEvents()
	events.TestListener(t, &TaskUpdatedEvent{
		Task: f.task,
		Doer: f.owner,
	}, &WebhookListener{EventName: "task.updated"})
	assert.Empty(t, events.GetDispatchedEvents((&WebhookDeliveryEvent{}).Name()))
	db.AssertExists(t, "webhooks", map[string]interface{}{
		"id":         f.webhookC,
		"is_enabled": false,
		"owner_id":   f.member.ID,
	}, false)
}

func TestWebhookListener_SkipsDisabledUserWebhook(t *testing.T) {
	f := setupAccessLoss(t)
	RegisterUserDirectedEventForWebhook(&TaskReminderFiredEvent{})
	disabled := &Webhook{
		UserID:      f.owner.ID,
		CreatedByID: f.owner.ID,
		OwnerID:     f.owner.ID,
		TargetURL:   "https://example.com/disabled",
		Events:      []string{"task.reminder.fired"},
	}
	_, err := f.s.Insert(disabled)
	require.NoError(t, err)
	active := &Webhook{
		UserID:      f.owner.ID,
		CreatedByID: f.owner.ID,
		OwnerID:     f.owner.ID,
		IsEnabled:   true,
		TargetURL:   "https://example.com/active",
		Events:      []string{"task.reminder.fired"},
	}
	_, err = f.s.Insert(active)
	require.NoError(t, err)
	require.NoError(t, f.s.Commit())
	events.ClearDispatchedEvents()
	events.TestListener(t, &TaskReminderFiredEvent{
		Task:    f.task,
		User:    f.owner,
		Project: f.child,
	}, &WebhookListener{EventName: "task.reminder.fired"})
	deliveries := webhookDeliveriesByID(t)
	assert.Contains(t, deliveries, active.ID)
	assert.NotContains(t, deliveries, disabled.ID)
}

func TestWebhookListener_ChecksOwnerAccess(t *testing.T) {
	f := setupAccessLoss(t)
	_, err := f.s.ID(f.webhookC).Cols("owner_id").Update(&Webhook{OwnerID: f.owner.ID})
	require.NoError(t, err)
	createdByOwner := &Webhook{
		ProjectID:   f.child.ID,
		CreatedByID: f.owner.ID,
		OwnerID:     f.member.ID,
		IsEnabled:   true,
		TargetURL:   "https://example.com/owned-by-member",
		Events:      []string{"task.updated"},
	}
	_, err = f.s.Insert(createdByOwner)
	require.NoError(t, err)
	require.NoError(t, f.s.Commit())

	events.ClearDispatchedEvents()
	events.TestListener(t, &TaskUpdatedEvent{
		Task: f.task,
		Doer: f.owner,
	}, &WebhookListener{EventName: "task.updated"})
	deliveries := webhookDeliveriesByID(t)
	assert.Contains(t, deliveries, f.webhookC)
	assert.NotContains(t, deliveries, createdByOwner.ID)
}

func TestWebhookListenerBotOwner(t *testing.T) {
	RegisterUserDirectedEventForWebhook(&TaskReminderFiredEvent{})
	for _, status := range []user.Status{user.StatusActive, user.StatusDisabled} {
		t.Run(status.String(), func(t *testing.T) {
			f := setupAccessLoss(t)
			_, err := f.s.ID(f.owner.ID).Cols("bot_owner_id").Update(&user.User{BotOwnerID: 21})
			require.NoError(t, err)
			require.NoError(t, user.SetUserStatus(f.s, &user.User{ID: 21}, status))
			hooks := []*Webhook{{UserID: f.owner.ID}, {ProjectID: f.child.ID}}
			for _, w := range hooks {
				w.OwnerID = f.owner.ID
				w.CreatedByID = f.owner.ID
				w.IsEnabled = true
				w.TargetURL = "https://example.com/hook"
				w.Events = []string{"task.reminder.fired"}
				_, err = f.s.Insert(w)
				require.NoError(t, err)
			}
			require.NoError(t, f.s.Commit())
			events.ClearDispatchedEvents()
			events.TestListener(t, &TaskReminderFiredEvent{Task: f.task, User: f.owner, Project: f.child}, &WebhookListener{EventName: "task.reminder.fired"})
			deliveries := webhookDeliveriesByID(t)
			for _, w := range hooks {
				if status == user.StatusActive {
					assert.Contains(t, deliveries, w.ID)
				} else {
					assert.NotContains(t, deliveries, w.ID)
				}
			}
		})
	}
}

func TestWebhookListenerDisabledUserOwner(t *testing.T) {
	RegisterUserDirectedEventForWebhook(&TaskReminderFiredEvent{})
	f := setupAccessLoss(t)
	require.NoError(t, user.SetUserStatus(f.s, f.member, user.StatusDisabled))
	hook := &Webhook{
		UserID:      f.owner.ID,
		OwnerID:     f.member.ID,
		CreatedByID: f.member.ID,
		IsEnabled:   true,
		TargetURL:   "https://example.com/hook",
		Events:      []string{"task.reminder.fired"},
	}
	_, err := f.s.Insert(hook)
	require.NoError(t, err)
	require.NoError(t, f.s.Commit())
	events.ClearDispatchedEvents()
	events.TestListener(t, &TaskReminderFiredEvent{Task: f.task, User: f.owner, Project: f.child}, &WebhookListener{EventName: "task.reminder.fired"})
	assert.NotContains(t, webhookDeliveriesByID(t), hook.ID)
}

func TestWebhookListener_DeliversEventsAboutInactiveUsers(t *testing.T) {
	for _, status := range []user.Status{user.StatusDisabled, user.StatusAccountLocked} {
		t.Run(status.String(), func(t *testing.T) {
			f := setupAccessLoss(t)
			require.NoError(t, user.SetUserStatus(f.s, f.member, status))
			hook := &Webhook{
				ProjectID:   f.child.ID,
				OwnerID:     f.owner.ID,
				CreatedByID: f.owner.ID,
				IsEnabled:   true,
				TargetURL:   "https://example.com/unassigned",
				Events:      []string{"task.assignee.deleted"},
			}
			_, err := f.s.Insert(hook)
			require.NoError(t, err)
			require.NoError(t, f.s.Commit())

			events.ClearDispatchedEvents()
			events.TestListener(t, &TaskAssigneeDeletedEvent{
				Task:     f.task,
				Assignee: &user.User{ID: f.member.ID},
				Doer:     f.owner,
			}, &WebhookListener{EventName: "task.assignee.deleted"})

			delivery := webhookDeliveriesByID(t)[hook.ID]
			require.NotNil(t, delivery)
			assignee, ok := delivery.Payload.Data.(map[string]interface{})["assignee"].(*user.User)
			require.True(t, ok, "assignee should be reloaded")
			assert.Equal(t, f.member.Username, assignee.Username)
		})
	}
}
