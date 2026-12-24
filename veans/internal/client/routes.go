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
	"slices"
)

func (c *Client) CanSetTaskReferences(ctx context.Context) bool {
	var out APIToken
	return c.Do(ctx, "GET", "/token/test", nil, nil, &out) == nil &&
		slices.Contains(out.Permissions["tasks_references"], "update")
}

type RouteGroup map[string]struct {
	Path   string `json:"path"`
	Method string `json:"method"`
}

func (c *Client) Routes(ctx context.Context) (map[string]RouteGroup, error) {
	out := map[string]RouteGroup{}
	if err := c.Do(ctx, "GET", "/routes", nil, nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// Groups and actions the server does not list are dropped.
//
// Bucket keys are requested under both current and pre-GHSA-j5v7 names.
func PermissionsForBot(routes map[string]RouteGroup) map[string][]string {
	wanted := map[string][]string{
		// No delete: humans or the merge hook close tasks.
		"tasks": {
			"read_one", "read_all", "create", "update", "position",
			"read", "update_bulk",
		},
		"projects": {
			"read_one", "read_all",
			"views_buckets", "views_buckets_create", "views_buckets_update",
			"views_buckets_delete", "views_buckets_tasks", "views_buckets_tasks_update",
			"views_buckets_put", "views_buckets_post", "views_buckets_tasks_put",
		},
		"projects_views":    {"read_one", "read_all"},
		"labels":            {"read_one", "read_all", "create", "update", "delete"},
		"tasks_comments":    {"read_one", "read_all", "create", "update", "delete"},
		"tasks_references":  {"update"},
		"tasks_relations":   {"create", "delete"},
		"tasks_assignees":   {"read_all", "create", "delete", "update_bulk"},
		"tasks_labels":      {"create", "delete", "read_all", "update_bulk"},
		"tasks_attachments": {"read_one", "read_all", "create"},
	}
	out := map[string][]string{}
	for group, actions := range wanted {
		avail, ok := routes[group]
		if !ok {
			continue
		}
		var picked []string
		for _, a := range actions {
			if _, has := avail[a]; has {
				picked = append(picked, a)
			}
		}
		if len(picked) > 0 {
			out[group] = picked
		}
	}
	return out
}
