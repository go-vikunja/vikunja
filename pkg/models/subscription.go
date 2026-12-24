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
	"cmp"
	"encoding/json"
	"slices"
	"time"

	"code.vikunja.io/api/pkg/user"
	"code.vikunja.io/api/pkg/web"

	"github.com/danielgtaylor/huma/v2"
	"xorm.io/builder"
	"xorm.io/xorm"
)

// SubscriptionEntityType represents all entities which can be subscribed to
type SubscriptionEntityType int

const (
	SubscriptionEntityUnknown   = iota
	SubscriptionEntityNamespace // Kept even though not used anymore since we don't want to manually change all ids
	SubscriptionEntityProject
	SubscriptionEntityTask
)

func (st *SubscriptionEntityType) UnmarshalJSON(bytes []byte) error {
	var value string
	err := json.Unmarshal(bytes, &value)
	if err != nil {
		return err
	}

	switch value {
	case "project":
		*st = SubscriptionEntityProject
	case "task":
		*st = SubscriptionEntityTask
	default:
		return &ErrUnknownSubscriptionEntityType{EntityType: *st}
	}

	return nil
}

func (st SubscriptionEntityType) MarshalJSON() ([]byte, error) {
	switch st {
	case SubscriptionEntityProject:
		return []byte(`"project"`), nil
	case SubscriptionEntityTask:
		return []byte(`"task"`), nil
	}

	return []byte(`null`), nil
}

// Schema lets Huma (/api/v2) reflect this type as a string enum; see the note
// on ProjectViewKind.Schema for why this is needed.
func (*SubscriptionEntityType) Schema(_ huma.Registry) *huma.Schema {
	return &huma.Schema{
		Type: "string",
		Enum: []any{"project", "task"},
	}
}

func getEntityTypeFromString(entityType string) SubscriptionEntityType {
	switch entityType {
	case entityProject:
		return SubscriptionEntityProject
	case entityTask:
		return SubscriptionEntityTask
	}

	return SubscriptionEntityUnknown
}

func (st SubscriptionEntityType) validate() error {
	if st == SubscriptionEntityProject ||
		st == SubscriptionEntityTask {
		return nil
	}

	return &ErrUnknownSubscriptionEntityType{EntityType: st}
}

const (
	entityProject = `project`
	entityTask    = `task`
)

// Subscription represents a subscription for an entity
type Subscription struct {
	// The numeric ID of the subscription
	ID int64 `xorm:"autoincr not null unique pk" json:"id" readOnly:"true" doc:"The numeric id of the subscription."`

	EntityType SubscriptionEntityType `xorm:"index not null unique(entity_user)" json:"entity" readOnly:"true" doc:"The kind of entity this subscription is for. Either project or task; derived server-side from the request path."`
	Entity     string                 `xorm:"-" json:"-" param:"entity"`
	// The id of the entity to subscribe to.
	EntityID int64 `xorm:"bigint index not null unique(entity_user)" json:"entity_id" param:"entityID" readOnly:"true" doc:"The numeric id of the subscribed entity; taken from the request path."`

	// The user who made this subscription
	UserID int64 `xorm:"bigint index not null unique(entity_user)" json:"-"`

	// Muted turns the row into an opt-out: it outranks any inherited subscription and is dropped while resolving.
	Muted bool `xorm:"not null default false" json:"-" xml:"-"`

	// A timestamp when this subscription was created. You cannot change this value.
	Created time.Time `xorm:"created not null" json:"created" readOnly:"true" doc:"A timestamp when this subscription was created. You cannot change this value."`

	web.CRUDable    `xorm:"-" json:"-"`
	web.Permissions `xorm:"-" json:"-"`
}

type SubscriptionWithUser struct {
	Subscription `xorm:"extends"`
	User         *user.User `xorm:"extends" json:"user"`
}

type subscriptionResolved struct {
	OriginalEntityID     int64
	SubscriptionWithUser `xorm:"extends"`
}

// TableName gives us a better table name for the subscriptions table
func (sb *Subscription) TableName() string {
	return "subscriptions"
}

// Create subscribes the current user to an entity
// @Summary Subscribes the current user to an entity.
// @Description Subscribes the current user to an entity.
// @tags subscriptions
// @Accept json
// @Produce json
// @Security JWTKeyAuth
// @Param entity path string true "The entity the user subscribes to. Can be either `project` or `task`."
// @Param entityID path string true "The numeric id of the entity to subscribe to."
// @Success 201 {object} models.Subscription "The subscription"
// @Failure 403 {object} web.HTTPError "The user does not have access to subscribe to this entity."
// @Failure 412 {object} web.HTTPError "The subscription already exists."
// @Failure 412 {object} web.HTTPError "The subscription entity is invalid."
// @Failure 500 {object} models.Message "Internal error"
// @Router /subscriptions/{entity}/{entityID} [put]
func (sb *Subscription) Create(s *xorm.Session, auth web.Auth) (err error) {
	// Permissions method already does the validation of the entity type, so we don't need to do that here

	sb.ID = 0
	sb.UserID = auth.GetID()
	sb.Muted = false

	own, err := getOwnSubscription(s, sb.EntityType, sb.EntityID, sb.UserID)
	if err != nil {
		return err
	}
	if own != nil {
		if !own.Muted {
			return &ErrSubscriptionAlreadyExists{
				EntityID:   sb.EntityID,
				EntityType: sb.EntityType,
				UserID:     sb.UserID,
			}
		}

		// Subscribing again lifts a previous opt-out.
		sb.ID = own.ID
		sb.Created = time.Now().UTC()
		_, err = s.
			Where("entity_id = ? AND entity_type = ? AND user_id = ?", sb.EntityID, sb.EntityType, sb.UserID).
			Cols("muted", "created").
			Update(&Subscription{Muted: false, Created: sb.Created})
		return err
	}

	// Without an own row, only a parent entity can still make the user subscribed.
	sub, err := GetSubscriptionForUser(s, sb.EntityType, sb.EntityID, auth)
	if err != nil {
		return err
	}
	if sub != nil {
		return &ErrSubscriptionAlreadyExists{
			EntityID:   sub.EntityID,
			EntityType: sub.EntityType,
			UserID:     sub.UserID,
		}
	}

	_, err = s.Insert(sb)
	return
}

// Delete unsubscribes the current user to an entity
// @Summary Unsubscribe the current user from an entity.
// @Description Unsubscribes the current user to an entity. If the subscription is inherited from a parent project, an opt-out is stored for this entity instead.
// @tags subscriptions
// @Accept json
// @Produce json
// @Security JWTKeyAuth
// @Param entity path string true "The entity the user subscribed to. Can be either `project` or `task`."
// @Param entityID path string true "The numeric id of the subscribed entity to."
// @Success 200 {object} models.Subscription "The subscription"
// @Failure 403 {object} web.HTTPError "The user does not have access to subscribe to this entity."
// @Failure 404 {object} web.HTTPError "The subscription does not exist."
// @Failure 500 {object} models.Message "Internal error"
// @Router /subscriptions/{entity}/{entityID} [delete]
func (sb *Subscription) Delete(s *xorm.Session, auth web.Auth) (err error) {
	if err := sb.EntityType.validate(); err != nil {
		return err
	}

	sb.UserID = auth.GetID()

	_, err = s.
		Where("entity_id = ? AND entity_type = ? AND user_id = ?", sb.EntityID, sb.EntityType, sb.UserID).
		Delete(&Subscription{})
	if err != nil {
		return err
	}

	// Removing the row can uncover a parent entity's subscription, which only an explicit opt-out overrides.
	inherited, err := GetSubscriptionForUser(s, sb.EntityType, sb.EntityID, auth)
	if err != nil || inherited == nil {
		return err
	}

	// CanDelete lets a user who lost access clean up their own row, so gate only the opt-out insert.
	canRead, err := sb.canReadEntity(s, auth)
	if err != nil || !canRead {
		return err
	}

	sb.ID = 0
	sb.Muted = true
	_, err = s.Insert(sb)
	return err
}

// subscribeUserImplicitly ignores inherited subscriptions so unsubscribing from the parent later keeps this one.
func subscribeUserImplicitly(s *xorm.Session, entityType SubscriptionEntityType, entityID int64, u *user.User) error {
	own, err := getOwnSubscription(s, entityType, entityID, u.ID)
	if err != nil || own != nil {
		return err
	}

	_, err = s.Insert(&Subscription{
		EntityType: entityType,
		EntityID:   entityID,
		UserID:     u.ID,
	})
	return err
}

// getOwnSubscription returns the row for exactly this entity, ignoring inherited subscriptions.
func getOwnSubscription(s *xorm.Session, entityType SubscriptionEntityType, entityID, userID int64) (subscription *Subscription, err error) {
	subscription = &Subscription{}
	exists, err := s.
		Where("entity_id = ? AND entity_type = ? AND user_id = ?", entityID, entityType, userID).
		Get(subscription)
	if err != nil || !exists {
		return nil, err
	}

	return subscription, nil
}

func GetSubscriptionForUser(s *xorm.Session, entityType SubscriptionEntityType, entityID int64, a web.Auth) (subscription *SubscriptionWithUser, err error) {
	u, is := a.(*user.User)
	if !is || u == nil {
		return
	}

	subs, err := GetSubscriptionsForEntitiesAndUser(s, entityType, []int64{entityID}, u)
	if err != nil || len(subs) == 0 || len(subs[entityID]) == 0 {
		return nil, err
	}

	return subs[entityID][0], nil
}

// GetSubscriptionsForEntities returns a list of subscriptions to for an entity ID
func GetSubscriptionsForEntities(s *xorm.Session, entityType SubscriptionEntityType, entityIDs []int64) (subscriptions map[int64][]*SubscriptionWithUser, err error) {
	return getSubscriptionsForEntitiesAndUser(s, entityType, entityIDs, nil, false, false)
}

func GetSubscriptionsForEntitiesAndUser(s *xorm.Session, entityType SubscriptionEntityType, entityIDs []int64, u *user.User) (subscriptions map[int64][]*SubscriptionWithUser, err error) {
	return getSubscriptionsForEntitiesAndUser(s, entityType, entityIDs, u, true, false)
}

func GetSubscriptionsForEntity(s *xorm.Session, entityType SubscriptionEntityType, entityID int64) (subscriptions []*SubscriptionWithUser, err error) {
	subs, err := GetSubscriptionsForEntities(s, entityType, []int64{entityID})
	if err != nil || len(subs[entityID]) == 0 {
		return
	}

	return subs[entityID], nil
}

// GetSubscriptionsForDeletedTask returns the subscribers of an already soft-deleted task.
// The task deleted listener runs after the deleting transaction committed, so every other
// lookup filters the task out and finds nobody. Permissions come from the project instead,
// since the task itself is gone.
func GetSubscriptionsForDeletedTask(s *xorm.Session, task *Task) (subscriptions []*SubscriptionWithUser, err error) {
	subs, err := getSubscriptionsForEntitiesAndUser(s, SubscriptionEntityTask, []int64{task.ID}, nil, false, true)
	if err != nil {
		return nil, err
	}

	filtered, err := filterSubscriptionsByProjectPermission(s, subs, map[int64]int64{task.ID: task.ProjectID})
	if err != nil {
		if IsErrProjectDoesNotExist(err) {
			return nil, nil
		}
		return nil, err
	}

	return filtered[task.ID], nil
}

// This function returns a matching subscription for an entity and user.
// It will return the next parent of a subscription. That means for tasks, it will first look for a subscription for
// that task, if there is none it will look for a subscription on the project the task belongs to.
// It will return a map where the key is the entity id and the value is a slice with all subscriptions for that entity.
func getSubscriptionsForEntitiesAndUser(s *xorm.Session, entityType SubscriptionEntityType, entityIDs []int64, u *user.User, userOnly, includeDeletedTasks bool) (subscriptions map[int64][]*SubscriptionWithUser, err error) {
	if err := entityType.validate(); err != nil {
		return nil, err
	}

	if userOnly && u == nil {
		return nil, &ErrMustProvideUser{}
	}

	query := func(subscribedType SubscriptionEntityType, entityIDColumn string) *xorm.Session {
		q := s.
			Table("subscriptions").
			Select("subscriptions.*, users.*, "+entityIDColumn+" AS original_entity_id").
			Join("LEFT", "users", "users.id = subscriptions.user_id").
			Where("subscriptions.entity_type = ?", subscribedType).
			In(entityIDColumn, entityIDs)
		if userOnly {
			q = q.And("subscriptions.user_id = ?", u.ID)
		}
		return q
	}

	resolved := []*subscriptionResolved{}
	switch entityType {
	case SubscriptionEntityProject:
		err = query(SubscriptionEntityProject, "project_ancestors.project_id").
			Join("INNER", "project_ancestors", "project_ancestors.ancestor_id = subscriptions.entity_id").
			OrderBy("project_ancestors.depth").
			Find(&resolved)
	case SubscriptionEntityTask:
		taskCond := builder.NewCond()
		if !includeDeletedTasks {
			taskCond = builder.IsNull{"tasks.deleted_at"}
		}
		err = query(SubscriptionEntityTask, "tasks.id").
			Join("INNER", "tasks", "tasks.id = subscriptions.entity_id").
			And(taskCond).
			Find(&resolved)
		if err != nil {
			return nil, err
		}
		// Find appends, so these rank behind the subscriptions of the task itself.
		err = query(SubscriptionEntityProject, "tasks.id").
			Join("INNER", "project_ancestors", "project_ancestors.ancestor_id = subscriptions.entity_id").
			Join("INNER", "tasks", "tasks.project_id = project_ancestors.project_id").
			And(taskCond).
			OrderBy("project_ancestors.depth").
			Find(&resolved)
	}
	if err != nil {
		return nil, err
	}

	// Stable, so the nearest subscription of each user stays first.
	slices.SortStableFunc(resolved, func(a, b *subscriptionResolved) int {
		return cmp.Compare(a.UserID, b.UserID)
	})

	seen := make(map[[2]int64]bool, len(resolved))
	subscriptions = make(map[int64][]*SubscriptionWithUser)
	for _, sub := range resolved {
		entityAndUser := [2]int64{sub.OriginalEntityID, sub.UserID}
		if seen[entityAndUser] {
			continue
		}
		seen[entityAndUser] = true

		// Already outranked the parent's subscription, so dropping it unsubscribes the user.
		if sub.Muted {
			continue
		}

		if sub.User != nil {
			sub.User.ID = sub.UserID
		}
		subscriptions[sub.OriginalEntityID] = append(subscriptions[sub.OriginalEntityID], &sub.SubscriptionWithUser)
	}

	// A soft-deleted task cannot be resolved back to its project here, so that
	// caller filters with the project id it already holds.
	if userOnly || includeDeletedTasks {
		return subscriptions, nil
	}

	return filterSubscriptionsByReadPermission(s, entityType, subscriptions)
}

type subscribedEntityProject struct {
	ID        int64
	ProjectID int64
}

// Subscription rows outlive access, so subscribers who lost read access to the entity's project are
// filtered out here rather than deleted: a subscription is user intent and resumes once access returns.
func filterSubscriptionsByReadPermission(s *xorm.Session, entityType SubscriptionEntityType, subscriptions map[int64][]*SubscriptionWithUser) (map[int64][]*SubscriptionWithUser, error) {
	if len(subscriptions) == 0 {
		return subscriptions, nil
	}

	entityIDs := make([]int64, 0, len(subscriptions))
	for entityID := range subscriptions {
		entityIDs = append(entityIDs, entityID)
	}

	projectIDForEntity := make(map[int64]int64, len(subscriptions))
	switch entityType {
	case SubscriptionEntityProject:
		for _, entityID := range entityIDs {
			projectIDForEntity[entityID] = entityID
		}
	case SubscriptionEntityTask:
		tasks := []*subscribedEntityProject{}
		err := s.Table("tasks").
			In("id", entityIDs).
			Cols("id", "project_id").
			Find(&tasks)
		if err != nil {
			return nil, err
		}
		for _, t := range tasks {
			projectIDForEntity[t.ID] = t.ProjectID
		}
	}

	return filterSubscriptionsByProjectPermission(s, subscriptions, projectIDForEntity)
}

// filterSubscriptionsByProjectPermission drops subscribers who can no longer read
// the project each entity belongs to.
func filterSubscriptionsByProjectPermission(s *xorm.Session, subscriptions map[int64][]*SubscriptionWithUser, projectIDForEntity map[int64]int64) (map[int64][]*SubscriptionWithUser, error) {
	subscribers := make(map[int64]*user.User)
	projectIDs := make([]int64, 0, len(projectIDForEntity))
	seenProjectID := make(map[int64]bool, len(projectIDForEntity))
	for entityID, subs := range subscriptions {
		projectID, has := projectIDForEntity[entityID]
		if !has {
			continue
		}

		for _, sub := range subs {
			if sub.User == nil {
				continue
			}

			if _, has := subscribers[sub.User.ID]; !has {
				subscribers[sub.User.ID] = sub.User
			}
			if !seenProjectID[projectID] {
				seenProjectID[projectID] = true
				projectIDs = append(projectIDs, projectID)
			}
		}
	}

	readable := make(map[int64]map[int64]*projectReadPermission, len(subscribers))
	for userID, u := range subscribers {
		permissions, err := checkReadPermissionsForProjects(s, u, projectIDs)
		if err != nil {
			return nil, err
		}
		readable[userID] = permissions
	}

	filtered := make(map[int64][]*SubscriptionWithUser, len(subscriptions))
	for entityID, subs := range subscriptions {
		projectID, has := projectIDForEntity[entityID]
		if !has {
			continue
		}

		for _, sub := range subs {
			if sub.User == nil {
				continue
			}

			permission, has := readable[sub.User.ID][projectID]
			if !has || !permission.canRead {
				continue
			}

			filtered[entityID] = append(filtered[entityID], sub)
		}
	}

	return filtered, nil
}
