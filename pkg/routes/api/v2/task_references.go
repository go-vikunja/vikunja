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

	"code.vikunja.io/api/pkg/models"
	"code.vikunja.io/api/pkg/web/handler"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/conditional"
)

type taskReferenceListBody struct {
	Body Paginated[*models.TaskReference]
}

type taskReferenceReadBody struct {
	models.TaskReference
	MaxPermission models.Permission `json:"max_permission" readOnly:"true" doc:"The maximum permission the requesting user has on the reference's task (0=read, 1=read/write, 2=admin)."`
}

func RegisterTaskReferenceRoutes(api huma.API) {
	tags := []string{"task_references"}

	Register(api, huma.Operation{
		OperationID: "task-references-list",
		Summary:     "List the references of a task",
		Description: "Returns the references of a task to items in other systems, oldest first, paginated. Requires read access to the task.",
		Method:      http.MethodGet,
		Path:        "/tasks/{task}/references",
		Tags:        tags,
	}, taskReferencesList)

	Register(api, huma.Operation{
		OperationID: "task-references-upsert",
		Summary:     "Create or update a reference of a task",
		Description: "The only write path for references, meant for integrations that push state from another system. " +
			"The normalized url identifies the reference within the task: if the task already has a reference with that url it is replaced, otherwise one is created. " +
			"Fields left out of the body are cleared; created_by and created are kept. " +
			"Repeating a request is safe: an upsert that changes nothing writes nothing and fires no event. " +
			"Vikunja never fetches the url. Requires write access to the task; link shares with write access may push too. " +
			"An API token needs the tasks_references update permission.",
		Method:   http.MethodPut,
		Path:     "/tasks/{task}/references",
		Tags:     tags,
		Metadata: map[string]any{"autopatch": false},
	}, taskReferencesUpsert)

	Register(api, huma.Operation{
		OperationID: "task-references-read",
		Summary:     "Get a reference of a task",
		Description: "Returns one reference. It must belong to the task in the path. Sends an ETag; pass it as If-None-Match on a later read to get a 304 Not Modified.",
		Method:      http.MethodGet,
		Path:        "/tasks/{task}/references/{reference}",
		Tags:        tags,
	}, taskReferencesRead)

	Register(api, huma.Operation{
		OperationID: "task-references-delete",
		Summary:     "Delete a reference of a task",
		Description: "Removes a reference from its task. It must belong to the task in the path. Requires write access to the task. Nothing in the other system is touched.",
		Method:      http.MethodDelete,
		Path:        "/tasks/{task}/references/{reference}",
		Tags:        tags,
	}, taskReferencesDelete)
}

func init() { AddRouteRegistrar(RegisterTaskReferenceRoutes) }

func taskReferencesList(ctx context.Context, in *struct {
	TaskID int64 `path:"task" doc:"The id of the task whose references to list."`
	PageParams
}) (*taskReferenceListBody, error) {
	a, err := authFromCtx(ctx)
	if err != nil {
		return nil, err
	}
	result, _, total, err := handler.DoReadAll(ctx, &models.TaskReference{TaskID: in.TaskID}, a, "", in.Page, in.PerPage)
	if err != nil {
		return nil, translateDomainError(err)
	}
	items, ok := result.([]*models.TaskReference)
	if !ok {
		return nil, fmt.Errorf("taskReferences.ReadAll returned unexpected type %T (expected []*models.TaskReference)", result)
	}
	return &taskReferenceListBody{Body: NewPaginated(items, total, in.Page, in.PerPage)}, nil
}

func taskReferencesUpsert(ctx context.Context, in *struct {
	TaskID int64 `path:"task" doc:"The id of the task to attach the reference to."`
	Body   models.TaskReference
}) (*singleBody[models.TaskReference], error) {
	a, err := authFromCtx(ctx)
	if err != nil {
		return nil, err
	}
	in.Body.ID = 0
	in.Body.TaskID = in.TaskID // URL wins over body
	if err := handler.DoUpdate(ctx, &in.Body, a); err != nil {
		return nil, translateDomainError(err)
	}
	return &singleBody[models.TaskReference]{Body: &in.Body}, nil
}

func taskReferencesRead(ctx context.Context, in *struct {
	TaskID      int64 `path:"task" doc:"The id of the task the reference belongs to."`
	ReferenceID int64 `path:"reference" doc:"The id of the reference."`
	conditional.Params
}) (*singleReadBody[taskReferenceReadBody], error) {
	a, err := authFromCtx(ctx)
	if err != nil {
		return nil, err
	}
	ref := &models.TaskReference{ID: in.ReferenceID, TaskID: in.TaskID}
	maxPermission, err := handler.DoReadOne(ctx, ref, a)
	if err != nil {
		return nil, translateDomainError(err)
	}
	body := &taskReferenceReadBody{TaskReference: *ref, MaxPermission: models.Permission(maxPermission)}
	return conditionalReadResponse(&in.Params, body, ref.Updated, maxPermission)
}

func taskReferencesDelete(ctx context.Context, in *struct {
	TaskID      int64 `path:"task" doc:"The id of the task the reference belongs to."`
	ReferenceID int64 `path:"reference" doc:"The id of the reference to delete."`
}) (*emptyBody, error) {
	a, err := authFromCtx(ctx)
	if err != nil {
		return nil, err
	}
	if err := handler.DoDelete(ctx, &models.TaskReference{ID: in.ReferenceID, TaskID: in.TaskID}, a); err != nil {
		return nil, translateDomainError(err)
	}
	return &emptyBody{}, nil
}
