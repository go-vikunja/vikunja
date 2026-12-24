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

package client

import (
	"context"
	"fmt"
	"net/url"
)

type TaskListOptions struct {
	Filter string
	Expand []string
}

func (c *Client) ListProjectTasks(ctx context.Context, projectID int64, opts TaskListOptions) ([]*Task, error) {
	q := url.Values{"expand": opts.Expand}
	if opts.Filter != "" {
		q.Set("filter", opts.Filter)
	}
	return doListAll[*Task](ctx, c, fmt.Sprintf("/projects/%d/tasks", projectID), q)
}

// Without expand=buckets the response carries no bucket.
func (c *Client) GetTask(ctx context.Context, id int64) (*Task, error) {
	var out Task
	q := url.Values{}
	q.Add("expand", "buckets")
	if err := c.Do(ctx, "GET", fmt.Sprintf("/tasks/%d", id), q, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (t *Task) CurrentBucketID(viewID int64) int64 {
	for _, b := range t.Buckets {
		if b.ProjectViewID == viewID {
			return b.ID
		}
	}
	return 0
}

func (c *Client) CreateTask(ctx context.Context, projectID int64, t *Task) (*Task, error) {
	var out Task
	if err := c.Do(ctx, "POST", fmt.Sprintf("/projects/%d/tasks", projectID), nil, t, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// UpdateTask ignores bucket_id (use MoveTaskToBucket), but toggling done still
// moves the task to or from the view's done bucket.
func (c *Client) UpdateTask(ctx context.Context, id int64, patch *TaskPatch) (*Task, error) {
	var out Task
	if err := c.DoMerge(ctx, fmt.Sprintf("/tasks/%d", id), patch, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) UpsertTaskReference(ctx context.Context, taskID int64, ref *TaskReference) (*TaskReference, error) {
	var out TaskReference
	if err := c.Do(ctx, "PUT", fmt.Sprintf("/tasks/%d/references", taskID), nil, ref, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
