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

package apiv2

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"code.vikunja.io/api/pkg/models"
	"code.vikunja.io/api/pkg/web/handler"

	"github.com/danielgtaylor/huma/v2"
)

// projectListBody is the list-response envelope. models.Project.ReadAll
// returns []*models.Project, so that's the element type.
type projectListBody struct {
	Body Paginated[*models.Project]
}

// RegisterProjectRoutes wires Project CRUD onto the Huma API.
func RegisterProjectRoutes(api huma.API) {
	tags := []string{"projects"}

	Register(api, huma.Operation{
		OperationID: "projects-list",
		Summary:     "List projects",
		Description: "Returns the projects the authenticated user has access to (owned plus shared, with child projects of accessible parents), paginated. Archived projects are excluded unless is_archived=true. Pass expand=permissions to include each project's max_permission for the caller.",
		Method:      http.MethodGet,
		Path:        "/projects",
		Tags:        tags,
	}, projectsList)

	Register(api, huma.Operation{
		OperationID: "projects-read",
		Summary:     "Get a project",
		Description: "Returns a single project the caller can read, including its views, the caller's favorite/subscription state and the caller's max_permission. Resolves the Favorites pseudo-project and saved-filter-backed projects. Served fresh on every call (no conditional/ETag) because the response carries user-scoped state that changes without bumping the project's updated timestamp.",
		Method:      http.MethodGet,
		Path:        "/projects/{id}",
		Tags:        tags,
	}, projectsRead)

	Register(api, huma.Operation{
		OperationID: "projects-create",
		Summary:     "Create a project",
		Description: "Creates a project; the authenticated user becomes its owner. When parent_project_id is set, the caller needs write access to that parent. Default views and a backlog bucket are created automatically.",
		Method:      http.MethodPost,
		Path:        "/projects",
		Tags:        tags,
	}, projectsCreate)

	Register(api, huma.Operation{
		OperationID: "projects-update",
		Summary:     "Update a project",
		Description: "Replaces a project's fields. Requires write access (admin to reparent or delete). Use PATCH for a partial update. Moving the project removes the task assignments and subscriptions of users who lose access through the move; delete_webhooks and revoke_link_shares decide what happens to their webhooks and link shares. Set ask_before_access_loss to return affected counts for confirmation before applying the move.",
		Method:      http.MethodPut,
		Path:        "/projects/{id}",
		Tags:        tags,
	}, projectsUpdate)

	Register(api, huma.Operation{
		OperationID: "projects-delete",
		Summary:     "Delete a project",
		Description: "Moves a project and all its sub-projects to the trash. Only project admins may delete it. It can be restored for 30 days before it is deleted permanently with its tasks, views and buckets.",
		Method:      http.MethodDelete,
		Path:        "/projects/{id}",
		Tags:        tags,
	}, projectsDelete)
}

func init() { AddRouteRegistrar(RegisterProjectRoutes) }

func projectsList(ctx context.Context, in *struct {
	ListParams
	Expand     string `query:"expand" enum:"permissions" doc:"If set to \"permissions\", each returned project includes the max permission the requesting user has on it (max_permission). Currently only \"permissions\" is supported."`
	IsArchived bool   `query:"is_archived" doc:"If true, also returns archived projects."`
	Format     string `query:"format" enum:"html,markdown" doc:"How rich-text fields are exchanged. See the API description."`
}) (*projectListBody, error) {
	a, err := authFromCtx(ctx)
	if err != nil {
		return nil, err
	}
	p := &models.Project{
		Expand:     models.ProjectExpandable(in.Expand),
		IsArchived: in.IsArchived,
	}
	result, _, total, err := handler.DoReadAll(ctx, p, a, in.Q, in.Page, in.PerPage)
	if err != nil {
		return nil, translateDomainError(err)
	}
	items, ok := result.([]*models.Project)
	if !ok {
		return nil, fmt.Errorf("projects.ReadAll returned unexpected type %T (expected []*models.Project)", result)
	}
	for _, p := range items {
		convertToMarkdown(ctx, &p.Description)
	}
	return &projectListBody{Body: NewPaginated(items, total, in.Page, in.PerPage)}, nil
}

// projectReadBody is the read shape. Unlike labels/views, models.Project
// already carries a max_permission field (v1 surfaces it via expand on the
// list route), so the embed just reuses it rather than declaring a sibling.
type projectReadBody struct {
	models.Project
	// Body fields, not query params: AutoPatch drops the query string on its GET→PUT round trip.
	AskBeforeAccessLoss bool `json:"ask_before_access_loss,omitempty" writeOnly:"true" doc:"Only read when the update moves the project. If any user would lose access to a project holding webhooks they own or link shares they created, fail with 409 and code 3022 without changing anything. i18n_params carries the webhooks and link_shares counts."`
	// Pointer: Huma overwrites a zero-valued body field with its default, so a plain bool could never be false.
	DeleteWebhooks   *bool `json:"delete_webhooks,omitempty" default:"true" writeOnly:"true" doc:"Only read when the update moves the project. Delete the webhooks owned by users who lose access. Set to false to keep them: they transfer to you with the same destination if you can write to the project; otherwise they are disabled. Your own webhooks are deleted if you lose access."`
	RevokeLinkShares bool  `json:"revoke_link_shares,omitempty" writeOnly:"true" doc:"Only read when the update moves the project. Delete the link shares created by users who lose access. By default they keep working."`
}

// Not on models.Project: embedding would promote it and drop the fields declared next to the embed.
func (b *projectReadBody) UnmarshalJSON(data []byte) error {
	type plain projectReadBody
	if err := json.Unmarshal(data, (*plain)(b)); err != nil {
		return err
	}
	var sent struct {
		Description *string `json:"description"`
	}
	if err := json.Unmarshal(data, &sent); err != nil {
		return err
	}
	b.DescriptionSent = sent.Description != nil
	return nil
}

func projectsRead(ctx context.Context, in *struct {
	ID     int64  `path:"id"`
	Format string `query:"format" enum:"html,markdown" doc:"How rich-text fields are exchanged. See the API description."`
}) (*singleBody[projectReadBody], error) {
	a, err := authFromCtx(ctx)
	if err != nil {
		return nil, err
	}
	project := &models.Project{ID: in.ID}
	maxPermission, err := handler.DoReadOne(ctx, project, a)
	if err != nil {
		return nil, translateDomainError(err)
	}
	// CanRead returns a real permission for every readable project (including
	// the Favorites pseudo-project and saved-filter-backed ones), so the field
	// is always meaningful here — surfaced unconditionally like labels/views.
	project.MaxPermission = models.Ptr(models.Permission(maxPermission))
	body := &projectReadBody{Project: *project}
	convertToMarkdown(ctx, &body.Description)
	// No ETag/conditional read: a project response carries user-scoped, derived
	// state (subscription, favorite, views) that changes without bumping
	// project.Updated, so it's always served fresh.
	return &singleBody[projectReadBody]{Body: body}, nil
}

func projectsCreate(ctx context.Context, in *struct {
	Format string `query:"format" enum:"html,markdown" doc:"How rich-text fields are exchanged. See the API description."`
	Body   models.Project
}) (*singleBody[models.Project], error) {
	a, err := authFromCtx(ctx)
	if err != nil {
		return nil, err
	}
	if err := handler.DoCreate(ctx, withMarkdown(ctx, &in.Body, nil, &in.Body.Description), a); err != nil {
		return nil, translateDomainError(err)
	}
	convertToMarkdown(ctx, &in.Body.Description)
	return &singleBody[models.Project]{Body: &in.Body}, nil
}

// Body matches the read shape so AutoPatch's GET→PUT echo of max_permission validates.
func projectsUpdate(ctx context.Context, in *struct {
	ID     int64  `path:"id"`
	Format string `query:"format" enum:"html,markdown" doc:"How rich-text fields are exchanged. See the API description."`
	Body   projectReadBody
}) (*singleBody[models.Project], error) {
	a, err := authFromCtx(ctx)
	if err != nil {
		return nil, err
	}
	project := &in.Body.Project
	project.ID = in.ID // URL wins over body
	project.AskBeforeAccessLoss = in.Body.AskBeforeAccessLoss
	project.AccessLossCleanup = models.AccessLossCleanup{
		KeepWebhooks:     in.Body.DeleteWebhooks != nil && !*in.Body.DeleteWebhooks,
		RevokeLinkShares: in.Body.RevokeLinkShares,
	}
	if err := handler.DoUpdate(ctx, withMarkdown(ctx, project, projectMentionScope(a, in.ID), &project.Description), a); err != nil {
		return nil, translateDomainError(err)
	}
	convertToMarkdown(ctx, &project.Description)
	return &singleBody[models.Project]{Body: project}, nil
}

func projectsDelete(ctx context.Context, in *struct {
	ID int64 `path:"id"`
}) (*emptyBody, error) {
	a, err := authFromCtx(ctx)
	if err != nil {
		return nil, err
	}
	if err := handler.DoDelete(ctx, &models.Project{ID: in.ID}, a); err != nil {
		return nil, translateDomainError(err)
	}
	return &emptyBody{}, nil
}
