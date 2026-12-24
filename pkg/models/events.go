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
	"code.vikunja.io/api/pkg/user"
)

/////////////////
// Task Events //
/////////////////

type TaskCreatedEvent struct {
	Task *Task      `json:"task"`
	Doer *user.User `json:"doer"`
}

func (t *TaskCreatedEvent) Name() string {
	return "task.created"
}

// TasksBatchCreatedEvent is fired once per creation batch (a single create is a batch of one); per-task consumers keep using TaskCreatedEvent.
type TasksBatchCreatedEvent struct {
	Tasks []*Task    `json:"tasks"`
	Doer  *user.User `json:"doer"`
}

func (t *TasksBatchCreatedEvent) Name() string {
	return "tasks.batch.created"
}

type TaskUpdatedEvent struct {
	Task *Task      `json:"task"`
	Doer *user.User `json:"doer"`
}

func (t *TaskUpdatedEvent) Name() string {
	return "task.updated"
}

type TaskDeletedEvent struct {
	Task *Task      `json:"task"`
	Doer *user.User `json:"doer"`
}

func (t *TaskDeletedEvent) Name() string {
	return "task.deleted"
}

// TaskRestoredEvent fires when a task is restored from the trash.
type TaskRestoredEvent struct {
	Task *Task      `json:"task"`
	Doer *user.User `json:"doer"`
}

func (t *TaskRestoredEvent) Name() string {
	return "task.restored"
}

// TaskPurgedEvent fires when a trashed task is permanently deleted. Doer is nil for the retention cron.
type TaskPurgedEvent struct {
	Task *Task      `json:"task"`
	Doer *user.User `json:"doer"`
}

func (t *TaskPurgedEvent) Name() string {
	return "task.purged"
}

type TaskAssigneeCreatedEvent struct {
	Task     *Task      `json:"task"`
	Assignee *user.User `json:"assignee"`
	Doer     *user.User `json:"doer"`
}

func (t *TaskAssigneeCreatedEvent) Name() string {
	return "task.assignee.created"
}

type TaskAssigneeDeletedEvent struct {
	Task     *Task      `json:"task"`
	Assignee *user.User `json:"assignee"`
	Doer     *user.User `json:"doer"`
}

func (t *TaskAssigneeDeletedEvent) Name() string {
	return "task.assignee.deleted"
}

type TaskCommentCreatedEvent struct {
	Task    *Task        `json:"task"`
	Comment *TaskComment `json:"comment"`
	Doer    *user.User   `json:"doer"`
}

func (t *TaskCommentCreatedEvent) Name() string {
	return "task.comment.created"
}

type TaskCommentUpdatedEvent struct {
	Task    *Task        `json:"task"`
	Comment *TaskComment `json:"comment"`
	Doer    *user.User   `json:"doer"`
}

func (t *TaskCommentUpdatedEvent) Name() string {
	return "task.comment.edited"
}

type TaskCommentDeletedEvent struct {
	Task    *Task        `json:"task"`
	Comment *TaskComment `json:"comment"`
	Doer    *user.User   `json:"doer"`
}

func (t *TaskCommentDeletedEvent) Name() string {
	return "task.comment.deleted"
}

type TaskAttachmentCreatedEvent struct {
	Task       *Task           `json:"task"`
	Attachment *TaskAttachment `json:"attachment"`
	Doer       *user.User      `json:"doer"`
}

func (t *TaskAttachmentCreatedEvent) Name() string {
	return "task.attachment.created"
}

type TaskAttachmentDeletedEvent struct {
	Task       *Task           `json:"task"`
	Attachment *TaskAttachment `json:"attachment"`
	Doer       *user.User      `json:"doer"`
}

func (t *TaskAttachmentDeletedEvent) Name() string {
	return "task.attachment.deleted"
}

type TaskReferenceCreatedEvent struct {
	Task      *Task          `json:"task"`
	Reference *TaskReference `json:"reference"`
	Doer      *user.User     `json:"doer"`
}

func (t *TaskReferenceCreatedEvent) Name() string {
	return "task.reference.created"
}

// TaskReferenceUpdatedEvent fires only when an upsert changes content.
type TaskReferenceUpdatedEvent struct {
	Task      *Task          `json:"task"`
	Reference *TaskReference `json:"reference"`
	Doer      *user.User     `json:"doer"`
}

func (t *TaskReferenceUpdatedEvent) Name() string {
	return "task.reference.updated"
}

type TaskReferenceDeletedEvent struct {
	Task      *Task          `json:"task"`
	Reference *TaskReference `json:"reference"`
	Doer      *user.User     `json:"doer"`
}

func (t *TaskReferenceDeletedEvent) Name() string {
	return "task.reference.deleted"
}

type TaskRelationCreatedEvent struct {
	Task     *Task         `json:"task"`
	Relation *TaskRelation `json:"relation"`
	Doer     *user.User    `json:"doer"`
}

func (t *TaskRelationCreatedEvent) Name() string {
	return "task.relation.created"
}

type TaskRelationDeletedEvent struct {
	Task     *Task         `json:"task"`
	Relation *TaskRelation `json:"relation"`
	Doer     *user.User    `json:"doer"`
}

func (t *TaskRelationDeletedEvent) Name() string {
	return "task.relation.deleted"
}

type TaskPositionsRecalculatedEvent struct {
	NewTaskPositions []*TaskPosition
}

func (t *TaskPositionsRecalculatedEvent) Name() string {
	return "task.positions.recalculated"
}

type TaskReminderFiredEvent struct {
	Task     *Task         `json:"task"`
	User     *user.User    `json:"user"`
	Project  *Project      `json:"project"`
	Reminder *TaskReminder `json:"reminder"`
}

func (t *TaskReminderFiredEvent) Name() string {
	return "task.reminder.fired"
}

type TaskOverdueEvent struct {
	Task    *Task      `json:"task"`
	User    *user.User `json:"user"`
	Project *Project   `json:"project"`
}

func (t *TaskOverdueEvent) Name() string {
	return "task.overdue"
}

// TasksOverdueEvent represents an event where multiple tasks are overdue for a user
type TasksOverdueEvent struct {
	Tasks    []*Task            `json:"tasks"`
	User     *user.User         `json:"user"`
	Projects map[int64]*Project `json:"projects"`
}

func (t *TasksOverdueEvent) Name() string {
	return "tasks.overdue"
}

////////////////////
// Project Events //
////////////////////

type ProjectCreatedEvent struct {
	Project *Project   `json:"project"`
	Doer    *user.User `json:"doer"`
}

func (l *ProjectCreatedEvent) Name() string {
	return "project.created"
}

type ProjectUpdatedEvent struct {
	Project *Project   `json:"project"`
	Doer    *user.User `json:"doer"`
}

func (p *ProjectUpdatedEvent) Name() string {
	return "project.updated"
}

// ProjectRestoredEvent fires when a project is restored from the trash.
type ProjectRestoredEvent struct {
	Project *Project   `json:"project"`
	Doer    *user.User `json:"doer"`
}

func (p *ProjectRestoredEvent) Name() string {
	return "project.restored"
}

// ProjectPurgedEvent fires for every project removed permanently, sub-projects included. Doer is nil for the system.
type ProjectPurgedEvent struct {
	Project *Project   `json:"project"`
	Doer    *user.User `json:"doer"`
	// Webhook routing only, stripped from the payload: the closure rows are gone once the purge commits.
	AncestorIDs []int64 `json:"ancestor_ids,omitempty"`
}

func (p *ProjectPurgedEvent) Name() string {
	return "project.purged"
}

type ProjectDeletedEvent struct {
	Project *Project   `json:"project"`
	Doer    *user.User `json:"doer"`
}

func (p *ProjectDeletedEvent) Name() string {
	return "project.deleted"
}

////////////////////
// Sharing Events //
////////////////////

type ProjectSharedWithUserEvent struct {
	Project *Project   `json:"project"`
	User    *user.User `json:"user"`
	Doer    *user.User `json:"doer"`
}

func (p *ProjectSharedWithUserEvent) Name() string {
	return "project.shared.user"
}

type ProjectSharedWithTeamEvent struct {
	Project *Project   `json:"project"`
	Team    *Team      `json:"team"`
	Doer    *user.User `json:"doer"`
}

func (p *ProjectSharedWithTeamEvent) Name() string {
	return "project.shared.team"
}

/////////////////
// Team Events //
/////////////////

type TeamMemberAddedEvent struct {
	Team   *Team      `json:"team"`
	Member *user.User `json:"member"`
	Doer   *user.User `json:"doer"`
}

func (t *TeamMemberAddedEvent) Name() string {
	return "team.member.added"
}

type TeamMemberRemovedEvent struct {
	Team   *Team      `json:"team"`
	Member *user.User `json:"member"`
	Doer   *user.User `json:"doer"`
}

func (t *TeamMemberRemovedEvent) Name() string {
	return "team.member.removed"
}

type TeamCreatedEvent struct {
	Team *Team      `json:"team"`
	Doer *user.User `json:"doer"`
}

func (t *TeamCreatedEvent) Name() string {
	return "team.created"
}

type TeamDeletedEvent struct {
	Team *Team      `json:"team"`
	Doer *user.User `json:"doer"`
}

func (t *TeamDeletedEvent) Name() string {
	return "team.deleted"
}

type UserDataExportRequestedEvent struct {
	User *user.User `json:"user"`
}

func (t *UserDataExportRequestedEvent) Name() string {
	return "user.export.requested"
}

/////////////////////
// Webhook Events  //
/////////////////////

// WebhookDeliveryEvent is an internal event used to fan out a single
// webhook delivery. One of these is dispatched per matching webhook by
// WebhookListener; the WebhookDeliveryListener performs the actual HTTP
// call. This event is intentionally not exposed via RegisterEventForWebhook
// — users cannot subscribe to it.
type WebhookDeliveryEvent struct {
	// WebhookID is the id of the webhook row to deliver to. The delivery
	// listener loads the webhook at delivery time so secrets are never
	// embedded in the message bus.
	WebhookID int64 `json:"webhook_id"`
	// Payload is the fully prepared webhook payload, including the already
	// expanded event.Data map. Build-once semantics: retries replay the
	// same payload rather than rebuilding it.
	Payload *WebhookPayload `json:"payload"`
}

func (w *WebhookDeliveryEvent) Name() string {
	return "webhook.delivery"
}

type TimeEntryCreatedEvent struct {
	TimeEntry *TimeEntry `json:"time_entry"`
	Doer      *user.User `json:"doer"`
}

func (e *TimeEntryCreatedEvent) Name() string {
	return "time-entry.created"
}

// TimeEntryUpdatedEvent represents a time entry being updated (including a timer being stopped)
type TimeEntryUpdatedEvent struct {
	TimeEntry *TimeEntry `json:"time_entry"`
	Doer      *user.User `json:"doer"`
}

func (e *TimeEntryUpdatedEvent) Name() string {
	return "time-entry.updated"
}

type TimeEntryDeletedEvent struct {
	TimeEntry *TimeEntry `json:"time_entry"`
	Doer      *user.User `json:"doer"`
}

func (e *TimeEntryDeletedEvent) Name() string {
	return "time-entry.deleted"
}

////////////////////
// API Token Events

// API token events carry IDs only: the freshly created token struct holds the
// raw token string, which must never end up in a message payload (the poison
// queue logs payloads on handler failure).

type APITokenIssuedEvent struct {
	TokenID int64 `json:"token_id"`
	DoerID  int64 `json:"doer_id"`
	OwnerID int64 `json:"owner_id"`
}

func (e *APITokenIssuedEvent) Name() string {
	return "api-token.issued"
}

type APITokenRevokedEvent struct {
	TokenID int64 `json:"token_id"`
	DoerID  int64 `json:"doer_id"`
}

func (e *APITokenRevokedEvent) Name() string {
	return "api-token.revoked"
}

type APITokenUsedEvent struct {
	TokenID int64 `json:"token_id"`
	OwnerID int64 `json:"owner_id"`
}

func (e *APITokenUsedEvent) Name() string {
	return "api-token.used"
}

//////////////////
// Admin Events

// Admin events cover mutations performed through the instance-admin API. They
// exist for audit logging and are deliberately not registered as webhook
// events — they are instance-level, not project-scoped.

type AdminUserCreatedEvent struct {
	User *user.User `json:"user"`
	Doer *user.User `json:"doer"`
}

func (e *AdminUserCreatedEvent) Name() string {
	return "admin.user.created"
}

type AdminUserAdminGrantedEvent struct {
	User *user.User `json:"user"`
	Doer *user.User `json:"doer"`
}

func (e *AdminUserAdminGrantedEvent) Name() string {
	return "admin.user.admin.granted"
}

type AdminUserAdminRevokedEvent struct {
	User *user.User `json:"user"`
	Doer *user.User `json:"doer"`
}

func (e *AdminUserAdminRevokedEvent) Name() string {
	return "admin.user.admin.revoked"
}

// SessionsRevokedEvent represents sessions of a user being deleted. An empty SessionID means all of them.
type SessionsRevokedEvent struct {
	UserID    int64  `json:"user_id"`
	SessionID string `json:"session_id"`
}

func (e *SessionsRevokedEvent) Name() string {
	return "user.sessions.revoked"
}

type AdminUserStatusChangedEvent struct {
	User      *user.User  `json:"user"`
	Doer      *user.User  `json:"doer"`
	OldStatus user.Status `json:"old_status"`
	NewStatus user.Status `json:"new_status"`
}

func (e *AdminUserStatusChangedEvent) Name() string {
	return "admin.user.status.changed"
}

// BotStatusChangedEvent represents a bot's status being changed by its owner
type BotStatusChangedEvent struct {
	Bot       *user.User  `json:"bot"`
	Doer      *user.User  `json:"doer"`
	OldStatus user.Status `json:"old_status"`
	NewStatus user.Status `json:"new_status"`
}

func (e *BotStatusChangedEvent) Name() string {
	return "bot.status.changed"
}

// AdminUserPasswordSetEvent represents an admin setting a user's password.
// It carries no password material.
type AdminUserPasswordSetEvent struct {
	User *user.User `json:"user"`
	Doer *user.User `json:"doer"`
}

func (e *AdminUserPasswordSetEvent) Name() string {
	return "admin.user.password.set"
}

type AdminUserSettingsUpdatedEvent struct {
	User          *user.User `json:"user"`
	Doer          *user.User `json:"doer"`
	ChangedFields []string   `json:"changed_fields"`
}

func (e *AdminUserSettingsUpdatedEvent) Name() string {
	return "admin.user.settings.updated"
}

// AdminUserPasswordResetSentEvent represents an admin triggering the
// password-reset email for a user. It carries no reset token.
type AdminUserPasswordResetSentEvent struct {
	User *user.User `json:"user"`
	Doer *user.User `json:"doer"`
}

func (e *AdminUserPasswordResetSentEvent) Name() string {
	return "admin.user.password_reset.sent"
}

type AdminUserDeletedEvent struct {
	User *user.User `json:"user"`
	Doer *user.User `json:"doer"`
	// Mode is "now" for immediate deletion or "scheduled" for the
	// email-confirmation self-deletion flow.
	Mode string `json:"mode"`
}

func (e *AdminUserDeletedEvent) Name() string {
	return "admin.user.deleted"
}

type AdminProjectOwnerChangedEvent struct {
	Project    *Project   `json:"project"`
	Doer       *user.User `json:"doer"`
	OldOwnerID int64      `json:"old_owner_id"`
	NewOwnerID int64      `json:"new_owner_id"`
}

func (e *AdminProjectOwnerChangedEvent) Name() string {
	return "admin.project.owner.changed"
}

// AdminUsersListedEvent represents an admin reading the full user list,
// which exposes every user's email address.
type AdminUsersListedEvent struct {
	Doer *user.User `json:"doer"`
}

func (e *AdminUsersListedEvent) Name() string {
	return "admin.users.listed"
}

// AdminAccessDeniedEvent represents an authenticated non-admin user being
// refused on an /admin/* route — the privilege-probing signal.
type AdminAccessDeniedEvent struct {
	Doer   *user.User `json:"doer"`
	Method string     `json:"method"`
	Path   string     `json:"path"`
}

func (e *AdminAccessDeniedEvent) Name() string {
	return "admin.access.denied"
}

type AdminInviteLinkCreatedEvent struct {
	Link *UserInviteLink `json:"link"`
	Doer *user.User      `json:"doer"`
}

func (e *AdminInviteLinkCreatedEvent) Name() string { return "admin.invite_link.created" }

type AdminInviteLinkDeletedEvent struct {
	Link *UserInviteLink `json:"link"`
	Doer *user.User      `json:"doer"`
}

func (e *AdminInviteLinkDeletedEvent) Name() string { return "admin.invite_link.deleted" }
