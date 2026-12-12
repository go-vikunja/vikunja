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
	"fmt"
	"net/http"
	"time"

	"code.vikunja.io/api/pkg/db"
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
		OperationID: "projects-task-overviews",
		Summary:     "List project task progress",
		Description: "Returns grouped task counts for projects in the caller's project directory, without traversing each card separately. Projects without tasks are omitted.",
		Method:      http.MethodGet,
		Path:        "/projects/task-overviews",
		Tags:        tags,
	}, projectsTaskOverviews)

	Register(api, huma.Operation{
		OperationID: "projects-read-worklog-budget",
		Summary:     "Read the project worklog budget",
		Description: "Reports the budget and the total minutes the caller can read on worklogs attributed to this project. Child project totals are not included.",
		Method:      http.MethodGet,
		Path:        "/projects/{id}/worklog-budget",
		Tags:        tags,
	}, projectsReadWorklogBudget)

	Register(api, huma.Operation{
		OperationID:   "projects-update-worklog-budget",
		Summary:       "Set or clear the project worklog budget",
		Description:   "Requires project write access and an unarchived project. Send zero to clear the budget. Other project fields are unchanged.",
		Method:        http.MethodPut,
		Path:          "/projects/{id}/worklog-budget",
		DefaultStatus: http.StatusNoContent,
		Tags:          tags,
	}, projectsUpdateWorklogBudget)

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
		Description: "Replaces a project's fields. Requires write access (admin to reparent or delete). Use PATCH for a partial update.",
		Method:      http.MethodPut,
		Path:        "/projects/{id}",
		Tags:        tags,
	}, projectsUpdate)

	Register(api, huma.Operation{
		OperationID: "projects-delete",
		Summary:     "Delete a project",
		Description: "Deletes a project together with its tasks, views, buckets and child projects. Only project admins may delete it.",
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
}

type projectsTaskOverviewsBody struct {
	Body models.ProjectTaskDirectoryOverview
}

func projectsTaskOverviews(ctx context.Context, _ *struct{}) (*projectsTaskOverviewsBody, error) {
	a, err := authFromCtx(ctx)
	if err != nil {
		return nil, err
	}
	s := db.NewSession()
	defer s.Close()
	out, err := models.ReadProjectTaskDirectoryOverview(s, a, time.Now())
	if err != nil {
		return nil, translateDomainError(err)
	}
	return &projectsTaskOverviewsBody{Body: out}, nil
}

func projectsReadWorklogBudget(ctx context.Context, in *struct {
	ID int64 `path:"id" minimum:"1"`
}) (*singleBody[models.ProjectWorklogBudget], error) {
	a, err := authFromCtx(ctx)
	if err != nil {
		return nil, err
	}
	s := db.NewSession()
	defer s.Close()
	budget, err := models.ReadProjectWorklogBudget(s, a, in.ID)
	if err != nil {
		return nil, translateDomainError(err)
	}
	return &singleBody[models.ProjectWorklogBudget]{Body: &budget}, nil
}

func projectsUpdateWorklogBudget(ctx context.Context, in *struct {
	ID   int64 `path:"id" minimum:"1"`
	Body struct {
		BudgetMinutes int64 `json:"budget_minutes" required:"true" minimum:"0" maximum:"60000000" doc:"Planned minutes; zero clears the budget."`
	}
}) (*emptyBody, error) {
	a, err := authFromCtx(ctx)
	if err != nil {
		return nil, err
	}
	s := db.NewSession()
	defer s.Close()
	if err := models.UpdateProjectWorklogBudget(s, a, in.ID, in.Body.BudgetMinutes); err != nil {
		return nil, translateDomainError(err)
	}
	if err := s.Commit(); err != nil {
		return nil, err
	}
	return &emptyBody{}, nil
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
	if err := convertToHTML(ctx, &in.Body.Description); err != nil {
		return nil, translateDomainError(err)
	}
	if err := handler.DoCreate(ctx, &in.Body, a); err != nil {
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
	if err := convertToHTML(ctx, &project.Description); err != nil {
		return nil, translateDomainError(err)
	}
	if err := handler.DoUpdate(ctx, project, a); err != nil {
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
