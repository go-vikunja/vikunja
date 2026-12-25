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
	"net/http"

	"code.vikunja.io/api/pkg/models"
	"code.vikunja.io/api/pkg/web/handler"

	"github.com/danielgtaylor/huma/v2"
)

// RegisterBulkTaskRoutes wires the bulk task update action onto the Huma API.
//
// BulkTask is a CRUDable Update, so the handler reuses handler.DoUpdate; its
// CanUpdate fans the write check out across every project the involved tasks
// belong to, so a single project the user can't write to rejects the request.
func RegisterBulkTaskRoutes(api huma.API) {
	tags := []string{"tasks"}

	Register(api, huma.Operation{
		OperationID: "tasks-bulk-update",
		Summary:     "Bulk update tasks",
		Description: "Applies the fields named in `fields` from `values` to many tasks, picked by either `task_ids` or `selector` (exactly one; both is rejected). Send `label_changes` to add or remove labels with or without field edits. A `selector` names a project and one of its views plus the same `filter`, `s`, `filter_include_nulls`, `include_subprojects` and `filter_timezone` the task list of that view takes, and selects every matching task across all pages, including subtasks, at the moment the request runs. The selector's project needs read access, and the view's own filter applies. A selection matching no task is rejected. The user needs write access to every project the selected tasks belong to and to the target project of a move; if write is missing on even one, the whole request is rejected and nothing is changed. Naming `bucket_id` together with `project_id` makes moved tasks land in that bucket of a kanban view with manual buckets in the target project, at its top; a bucket of another project or missing is rejected as not found, one outside a manual kanban view as a bad request, and a bucket whose limit the move would exceed fails the whole request. Send `bucket_move` alone, without `fields` or `label_changes`, to move the tasks into a bucket of a kanban view with manual buckets, saved filters included, with the same effect as moving each one with task-bucket-update: into the done bucket marks tasks done, out of it reopens them, and repeating tasks are rescheduled and land in another bucket than the requested one. The tasks end up in the order of `task_ids` (or of the selection), directly after `after_task_id` or at the top. It needs write access to the bucket's project too, and is rejected as a whole if the view does not list one of the tasks, if `after_task_id` is not in the bucket, or if the tasks new to the bucket exceed its limit; tasks already in it are only reordered. Returns the updated tasks; after a `bucket_move` with the `bucket_id` and `position` each one has in that view.",
		Method:      http.MethodPut,
		Path:        "/tasks/bulk",
		Tags:        tags,
	}, tasksBulkUpdate)
}

func init() { AddRouteRegistrar(RegisterBulkTaskRoutes) }

func tasksBulkUpdate(ctx context.Context, in *struct {
	Format string `query:"format" enum:"html,markdown" doc:"How rich-text fields are exchanged. See the API description."`
	Body   models.BulkTaskUpdate
}) (*singleBody[models.BulkTask], error) {
	a, err := authFromCtx(ctx)
	if err != nil {
		return nil, err
	}
	bt := &in.Body
	var description *string
	if bt.Values != nil {
		description = &bt.Values.Description
	}
	if err := handler.DoUpdate(ctx, withMarkdown(ctx, bt, bulkMentionScope(a, bt), description), a); err != nil {
		return nil, translateDomainError(err)
	}
	// Echo values + updated tasks back in the requested format (values.description
	// was converted to HTML above for persistence).
	convertTasksToMarkdown(ctx, append([]*models.Task{bt.Values}, bt.Tasks...)...)
	return &singleBody[models.BulkTask]{Body: &bt.BulkTask}, nil
}
