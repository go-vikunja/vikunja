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

// TaskCreatedEvent represents an event where a task has been created
type TaskCreatedEvent struct {
	Task *Task      `json:"task"`
	Doer *user.User `json:"doer"`
}

// Name defines the name for TaskCreatedEvent
func (t *TaskCreatedEvent) Name() string {
	return "task.created"
}

// TasksBatchCreatedEvent is fired once per creation batch (a single create is a batch of one); per-task consumers keep using TaskCreatedEvent.
type TasksBatchCreatedEvent struct {
	Tasks []*Task    `json:"tasks"`
	Doer  *user.User `json:"doer"`
}

// Name defines the name for TasksBatchCreatedEvent
func (t *TasksBatchCreatedEvent) Name() string {
	return "tasks.batch.created"
}

// TaskUpdatedEvent represents an event where a task has been updated
type TaskUpdatedEvent struct {
	Task *Task      `json:"task"`
	Doer *user.User `json:"doer"`
	// Internal routing metadata, stripped from webhook payloads.
	ChangedFields     []string `json:"changed_fields,omitempty"`
	PreviousProjectID int64    `json:"previous_project_id,omitempty"`
}

// NewTaskUpdatedEvent takes the API names of the fields whose stored value changed, and the project the task was moved out of or 0.
func NewTaskUpdatedEvent(task *Task, doer *user.User, changedFields []string, previousProjectID int64) *TaskUpdatedEvent {
	return &TaskUpdatedEvent{
		Task:              task,
		Doer:              doer,
		ChangedFields:     changedFields,
		PreviousProjectID: previousProjectID,
	}
}

// Name defines the name for TaskUpdatedEvent
func (t *TaskUpdatedEvent) Name() string {
	return "task.updated"
}

// TaskDeletedEvent represents a TaskDeletedEvent event
type TaskDeletedEvent struct {
	Task *Task      `json:"task"`
	Doer *user.User `json:"doer"`
}

// Name defines the name for TaskDeletedEvent
func (t *TaskDeletedEvent) Name() string {
	return "task.deleted"
}

// TaskRestoredEvent fires when a task is restored from the trash.
type TaskRestoredEvent struct {
	Task *Task      `json:"task"`
	Doer *user.User `json:"doer"`
}

// Name defines the name for TaskRestoredEvent
func (t *TaskRestoredEvent) Name() string {
	return "task.restored"
}

// TaskPurgedEvent fires when a trashed task is permanently deleted. Doer is nil for the retention cron.
type TaskPurgedEvent struct {
	Task *Task      `json:"task"`
	Doer *user.User `json:"doer"`
}

// Name defines the name for TaskPurgedEvent
func (t *TaskPurgedEvent) Name() string {
	return "task.purged"
}

// TaskAssigneeCreatedEvent represents an event where a task has been assigned to a user
type TaskAssigneeCreatedEvent struct {
	Task     *Task      `json:"task"`
	Assignee *user.User `json:"assignee"`
	Doer     *user.User `json:"doer"`
}

// Name defines the name for TaskAssigneeCreatedEvent
func (t *TaskAssigneeCreatedEvent) Name() string {
	return "task.assignee.created"
}

// TaskAssigneeDeletedEvent represents a TaskAssigneeDeletedEvent event
type TaskAssigneeDeletedEvent struct {
	Task     *Task      `json:"task"`
	Assignee *user.User `json:"assignee"`
	Doer     *user.User `json:"doer"`
}

// Name defines the name for TaskAssigneeDeletedEvent
func (t *TaskAssigneeDeletedEvent) Name() string {
	return "task.assignee.deleted"
}

// TaskCommentCreatedEvent represents an event where a task comment has been created
type TaskCommentCreatedEvent struct {
	Task    *Task        `json:"task"`
	Comment *TaskComment `json:"comment"`
	Doer    *user.User   `json:"doer"`
}

// Name defines the name for TaskCommentCreatedEvent
func (t *TaskCommentCreatedEvent) Name() string {
	return "task.comment.created"
}

// TaskCommentUpdatedEvent represents a TaskCommentUpdatedEvent event
type TaskCommentUpdatedEvent struct {
	Task    *Task        `json:"task"`
	Comment *TaskComment `json:"comment"`
	Doer    *user.User   `json:"doer"`
}

// Name defines the name for TaskCommentUpdatedEvent
func (t *TaskCommentUpdatedEvent) Name() string {
	return "task.comment.edited"
}

// TaskCommentDeletedEvent represents a TaskCommentDeletedEvent event
type TaskCommentDeletedEvent struct {
	Task    *Task        `json:"task"`
	Comment *TaskComment `json:"comment"`
	Doer    *user.User   `json:"doer"`
}

// Name defines the name for TaskCommentDeletedEvent
func (t *TaskCommentDeletedEvent) Name() string {
	return "task.comment.deleted"
}

// TaskAttachmentCreatedEvent represents a TaskAttachmentCreatedEvent event
type TaskAttachmentCreatedEvent struct {
	Task       *Task           `json:"task"`
	Attachment *TaskAttachment `json:"attachment"`
	Doer       *user.User      `json:"doer"`
}

// Name defines the name for TaskAttachmentCreatedEvent
func (t *TaskAttachmentCreatedEvent) Name() string {
	return "task.attachment.created"
}

// TaskAttachmentDeletedEvent represents a TaskAttachmentDeletedEvent event
type TaskAttachmentDeletedEvent struct {
	Task       *Task           `json:"task"`
	Attachment *TaskAttachment `json:"attachment"`
	Doer       *user.User      `json:"doer"`
}

// Name defines the name for TaskAttachmentDeletedEvent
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

// TaskRelationCreatedEvent represents a TaskRelationCreatedEvent event
type TaskRelationCreatedEvent struct {
	Task     *Task         `json:"task"`
	Relation *TaskRelation `json:"relation"`
	Doer     *user.User    `json:"doer"`
}

// Name defines the name for TaskRelationCreatedEvent
func (t *TaskRelationCreatedEvent) Name() string {
	return "task.relation.created"
}

// TaskRelationDeletedEvent represents a TaskRelationDeletedEvent event
type TaskRelationDeletedEvent struct {
	Task     *Task         `json:"task"`
	Relation *TaskRelation `json:"relation"`
	Doer     *user.User    `json:"doer"`
}

// Name defines the name for TaskRelationDeletedEvent
func (t *TaskRelationDeletedEvent) Name() string {
	return "task.relation.deleted"
}

// TaskPositionsRecalculatedEvent represents a TaskPositionsRecalculatedEvent event
type TaskPositionsRecalculatedEvent struct {
	NewTaskPositions []*TaskPosition
}

// Name defines the name for TaskPositionsRecalculatedEvent
func (t *TaskPositionsRecalculatedEvent) Name() string {
	return "task.positions.recalculated"
}

// TaskReminderFiredEvent represents an event where a task reminder has fired
type TaskReminderFiredEvent struct {
	Task     *Task         `json:"task"`
	User     *user.User    `json:"user"`
	Project  *Project      `json:"project"`
	Reminder *TaskReminder `json:"reminder"`
}

// Name defines the name for TaskReminderFiredEvent
func (t *TaskReminderFiredEvent) Name() string {
	return "task.reminder.fired"
}

// TaskOverdueEvent represents an event where a task is overdue
type TaskOverdueEvent struct {
	Task    *Task      `json:"task"`
	User    *user.User `json:"user"`
	Project *Project   `json:"project"`
}

// Name defines the name for TaskOverdueEvent
func (t *TaskOverdueEvent) Name() string {
	return "task.overdue"
}

// TasksOverdueEvent represents an event where multiple tasks are overdue for a user
type TasksOverdueEvent struct {
	Tasks    []*Task            `json:"tasks"`
	User     *user.User         `json:"user"`
	Projects map[int64]*Project `json:"projects"`
}

// Name defines the name for TasksOverdueEvent
func (t *TasksOverdueEvent) Name() string {
	return "tasks.overdue"
}

////////////////////
// Project Events //
////////////////////

// ProjectCreatedEvent represents an event where a project has been created
type ProjectCreatedEvent struct {
	Project *Project   `json:"project"`
	Doer    *user.User `json:"doer"`
}

// Name defines the name for ProjectCreatedEvent
func (l *ProjectCreatedEvent) Name() string {
	return "project.created"
}

// ProjectUpdatedEvent represents an event where a project has been updated
type ProjectUpdatedEvent struct {
	Project *Project   `json:"project"`
	Doer    *user.User `json:"doer"`
}

// Name defines the name for ProjectUpdatedEvent
func (p *ProjectUpdatedEvent) Name() string {
	return "project.updated"
}

// ProjectRestoredEvent fires when a project is restored from the trash.
type ProjectRestoredEvent struct {
	Project *Project   `json:"project"`
	Doer    *user.User `json:"doer"`
}

// Name defines the name for ProjectRestoredEvent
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

// Name defines the name for ProjectPurgedEvent
func (p *ProjectPurgedEvent) Name() string {
	return "project.purged"
}

// ProjectDeletedEvent represents an event where a project has been deleted
type ProjectDeletedEvent struct {
	Project *Project   `json:"project"`
	Doer    *user.User `json:"doer"`
}

// Name defines the name for ProjectDeletedEvent
func (p *ProjectDeletedEvent) Name() string {
	return "project.deleted"
}

////////////////////
// Sharing Events //
////////////////////

// ProjectSharedWithUserEvent represents an event where a project has been shared with a user
type ProjectSharedWithUserEvent struct {
	Project *Project   `json:"project"`
	User    *user.User `json:"user"`
	Doer    *user.User `json:"doer"`
}

// Name defines the name for ProjectSharedWithUserEvent
func (p *ProjectSharedWithUserEvent) Name() string {
	return "project.shared.user"
}

// ProjectSharedWithTeamEvent represents an event where a project has been shared with a team
type ProjectSharedWithTeamEvent struct {
	Project *Project   `json:"project"`
	Team    *Team      `json:"team"`
	Doer    *user.User `json:"doer"`
}

// Name defines the name for ProjectSharedWithTeamEvent
func (p *ProjectSharedWithTeamEvent) Name() string {
	return "project.shared.team"
}

// ProjectAccessChange never names a project its users could read neither before nor after the change.
type ProjectAccessChange struct {
	UserIDs    []int64 `json:"user_ids"`
	ProjectIDs []int64 `json:"project_ids"`
}

// ProjectAccessChangedEvent tells users to recheck their access to projects. Each user is in one change only.
// Internal: must not be registered for webhooks or the audit log.
type ProjectAccessChangedEvent struct {
	Changes []*ProjectAccessChange `json:"changes"`
}

// Name defines the name for ProjectAccessChangedEvent
func (p *ProjectAccessChangedEvent) Name() string {
	return "project.access.changed"
}

/////////////////
// Team Events //
/////////////////

// TeamMemberAddedEvent defines an event where a user is added to a team
type TeamMemberAddedEvent struct {
	Team   *Team      `json:"team"`
	Member *user.User `json:"member"`
	Doer   *user.User `json:"doer"`
}

// Name defines the name for TeamMemberAddedEvent
func (t *TeamMemberAddedEvent) Name() string {
	return "team.member.added"
}

// TeamMemberRemovedEvent defines an event where a user is removed from a team
type TeamMemberRemovedEvent struct {
	Team   *Team      `json:"team"`
	Member *user.User `json:"member"`
	Doer   *user.User `json:"doer"`
}

// Name defines the name for TeamMemberRemovedEvent
func (t *TeamMemberRemovedEvent) Name() string {
	return "team.member.removed"
}

// TeamCreatedEvent represents a TeamCreatedEvent event
type TeamCreatedEvent struct {
	Team *Team      `json:"team"`
	Doer *user.User `json:"doer"`
}

// Name defines the name for TeamCreatedEvent
func (t *TeamCreatedEvent) Name() string {
	return "team.created"
}

// TeamDeletedEvent represents a TeamDeletedEvent event
type TeamDeletedEvent struct {
	Team *Team      `json:"team"`
	Doer *user.User `json:"doer"`
}

// Name defines the name for TeamDeletedEvent
func (t *TeamDeletedEvent) Name() string {
	return "team.deleted"
}

// UserDataExportRequestedEvent represents a UserDataExportRequestedEvent event
type UserDataExportRequestedEvent struct {
	User *user.User `json:"user"`
}

// Name defines the name for UserDataExportRequestedEvent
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

// Name defines the name for WebhookDeliveryEvent
func (w *WebhookDeliveryEvent) Name() string {
	return "webhook.delivery"
}

// TimeEntryCreatedEvent represents a time entry being created
type TimeEntryCreatedEvent struct {
	TimeEntry *TimeEntry `json:"time_entry"`
	Doer      *user.User `json:"doer"`
}

// Name defines the name for TimeEntryCreatedEvent
func (e *TimeEntryCreatedEvent) Name() string {
	return "time-entry.created"
}

// TimeEntryUpdatedEvent represents a time entry being updated (including a timer being stopped)
type TimeEntryUpdatedEvent struct {
	TimeEntry *TimeEntry `json:"time_entry"`
	Doer      *user.User `json:"doer"`
}

// Name defines the name for TimeEntryUpdatedEvent
func (e *TimeEntryUpdatedEvent) Name() string {
	return "time-entry.updated"
}

// TimeEntryDeletedEvent represents a time entry being deleted
type TimeEntryDeletedEvent struct {
	TimeEntry *TimeEntry `json:"time_entry"`
	Doer      *user.User `json:"doer"`
}

// Name defines the name for TimeEntryDeletedEvent
func (e *TimeEntryDeletedEvent) Name() string {
	return "time-entry.deleted"
}

////////////////////
// API Token Events

// API token events carry IDs only: the freshly created token struct holds the
// raw token string, which must never end up in a message payload (the poison
// queue logs payloads on handler failure).

// APITokenIssuedEvent represents an API token being created
type APITokenIssuedEvent struct {
	TokenID int64 `json:"token_id"`
	DoerID  int64 `json:"doer_id"`
	OwnerID int64 `json:"owner_id"`
}

// Name defines the name for APITokenIssuedEvent
func (e *APITokenIssuedEvent) Name() string {
	return "api-token.issued"
}

// APITokenRevokedEvent represents an API token being deleted
type APITokenRevokedEvent struct {
	TokenID int64 `json:"token_id"`
	DoerID  int64 `json:"doer_id"`
}

// Name defines the name for APITokenRevokedEvent
func (e *APITokenRevokedEvent) Name() string {
	return "api-token.revoked"
}

// APITokenUsedEvent represents an API token authenticating a request
type APITokenUsedEvent struct {
	TokenID int64 `json:"token_id"`
	OwnerID int64 `json:"owner_id"`
}

// Name defines the name for APITokenUsedEvent
func (e *APITokenUsedEvent) Name() string {
	return "api-token.used"
}

//////////////////
// Admin Events

// Admin events cover mutations performed through the instance-admin API. They
// exist for audit logging and are deliberately not registered as webhook
// events — they are instance-level, not project-scoped.

// AdminUserCreatedEvent represents a user being provisioned through the admin API
type AdminUserCreatedEvent struct {
	User *user.User `json:"user"`
	Doer *user.User `json:"doer"`
}

// Name defines the name for AdminUserCreatedEvent
func (e *AdminUserCreatedEvent) Name() string {
	return "admin.user.created"
}

// AdminUserAdminGrantedEvent represents a user being promoted to instance admin
type AdminUserAdminGrantedEvent struct {
	User *user.User `json:"user"`
	Doer *user.User `json:"doer"`
}

// Name defines the name for AdminUserAdminGrantedEvent
func (e *AdminUserAdminGrantedEvent) Name() string {
	return "admin.user.admin.granted"
}

// AdminUserAdminRevokedEvent represents a user's instance-admin flag being revoked
type AdminUserAdminRevokedEvent struct {
	User *user.User `json:"user"`
	Doer *user.User `json:"doer"`
}

// Name defines the name for AdminUserAdminRevokedEvent
func (e *AdminUserAdminRevokedEvent) Name() string {
	return "admin.user.admin.revoked"
}

// SessionsRevokedEvent represents sessions of a user being deleted. An empty SessionID means all of them.
type SessionsRevokedEvent struct {
	UserID    int64  `json:"user_id"`
	SessionID string `json:"session_id"`
}

// Name defines the name for SessionsRevokedEvent
func (e *SessionsRevokedEvent) Name() string {
	return "user.sessions.revoked"
}

// AdminUserStatusChangedEvent represents a user's account status being changed by an admin
type AdminUserStatusChangedEvent struct {
	User      *user.User  `json:"user"`
	Doer      *user.User  `json:"doer"`
	OldStatus user.Status `json:"old_status"`
	NewStatus user.Status `json:"new_status"`
}

// Name defines the name for AdminUserStatusChangedEvent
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

// Name defines the name for BotStatusChangedEvent
func (e *BotStatusChangedEvent) Name() string {
	return "bot.status.changed"
}

// AdminUserPasswordSetEvent represents an admin setting a user's password.
// It carries no password material.
type AdminUserPasswordSetEvent struct {
	User *user.User `json:"user"`
	Doer *user.User `json:"doer"`
}

// Name defines the name for AdminUserPasswordSetEvent
func (e *AdminUserPasswordSetEvent) Name() string {
	return "admin.user.password.set"
}

// AdminUserSettingsUpdatedEvent represents an admin changing a user's general settings
type AdminUserSettingsUpdatedEvent struct {
	User          *user.User `json:"user"`
	Doer          *user.User `json:"doer"`
	ChangedFields []string   `json:"changed_fields"`
}

// Name defines the name for AdminUserSettingsUpdatedEvent
func (e *AdminUserSettingsUpdatedEvent) Name() string {
	return "admin.user.settings.updated"
}

// AdminUserPasswordResetSentEvent represents an admin triggering the
// password-reset email for a user. It carries no reset token.
type AdminUserPasswordResetSentEvent struct {
	User *user.User `json:"user"`
	Doer *user.User `json:"doer"`
}

// Name defines the name for AdminUserPasswordResetSentEvent
func (e *AdminUserPasswordResetSentEvent) Name() string {
	return "admin.user.password_reset.sent"
}

// AdminUserDeletedEvent represents a user being deleted through the admin API
type AdminUserDeletedEvent struct {
	User *user.User `json:"user"`
	Doer *user.User `json:"doer"`
	// Mode is "now" for immediate deletion or "scheduled" for the
	// email-confirmation self-deletion flow.
	Mode string `json:"mode"`
}

// Name defines the name for AdminUserDeletedEvent
func (e *AdminUserDeletedEvent) Name() string {
	return "admin.user.deleted"
}

// AdminProjectOwnerChangedEvent represents an admin reassigning a project's owner
type AdminProjectOwnerChangedEvent struct {
	Project    *Project   `json:"project"`
	Doer       *user.User `json:"doer"`
	OldOwnerID int64      `json:"old_owner_id"`
	NewOwnerID int64      `json:"new_owner_id"`
}

// Name defines the name for AdminProjectOwnerChangedEvent
func (e *AdminProjectOwnerChangedEvent) Name() string {
	return "admin.project.owner.changed"
}

// AdminUsersListedEvent represents an admin reading the full user list,
// which exposes every user's email address.
type AdminUsersListedEvent struct {
	Doer *user.User `json:"doer"`
}

// Name defines the name for AdminUsersListedEvent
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

// Name defines the name for AdminAccessDeniedEvent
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
