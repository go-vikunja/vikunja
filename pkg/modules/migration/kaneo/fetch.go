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

package kaneo

import (
	"context"
	"fmt"
	"net/url"
	"regexp"
)

var validID = regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)

func fetchAll(ctx context.Context, c *client) ([]workspace, error) {
	workspaces, err := c.workspaces(ctx)
	if err != nil {
		return nil, err
	}
	for i := range workspaces {
		w := &workspaces[i]
		if err = c.get(ctx, "/project?includeArchived=true&workspaceId="+url.QueryEscape(w.ID), &w.Projects); err != nil {
			return nil, err
		}
		for j := range w.Projects {
			if err = fetchProject(ctx, c, &w.Projects[j]); err != nil {
				return nil, err
			}
		}
	}
	return workspaces, nil
}

func fetchProject(ctx context.Context, c *client, p *project) error {
	if !validID.MatchString(p.ID) {
		return fmt.Errorf("invalid Kaneo project ID")
	}
	if err := fetchBoard(ctx, c, p); err != nil {
		return err
	}
	if err := c.get(ctx, "/task-relation/project/"+p.ID, &p.Relations); err != nil {
		return err
	}
	var values []fieldValue
	if err := c.get(ctx, "/custom-field/project/"+p.ID+"/values", &values); err != nil {
		return err
	}
	byTask := map[string][]fieldValue{}
	for _, v := range values {
		byTask[v.TaskID] = append(byTask[v.TaskID], v)
	}
	for _, t := range p.Tasks {
		if !validID.MatchString(t.ID) {
			return fmt.Errorf("invalid Kaneo task ID")
		}
		if t.DescriptionDeferred {
			var detail struct{ Description string }
			if err := c.get(ctx, "/task/"+t.ID, &detail); err != nil {
				return err
			}
			t.Description = detail.Description
		}
		t.Fields = byTask[t.ID]
		if err := c.get(ctx, "/comment/"+t.ID, &t.Comments); err != nil {
			return err
		}
	}
	return nil
}

type boardIndex struct {
	columns       map[string]bool
	tasks         map[string]*task
	labels, links map[string]bool
}

func fetchBoard(ctx context.Context, c *client, p *project) error {
	idx := boardIndex{columns: map[string]bool{}, tasks: map[string]*task{}, labels: map[string]bool{}, links: map[string]bool{}}
	for page := 1; ; page++ {
		previous := len(p.Tasks)
		totalPages := 0
		for related := 1; ; related++ {
			var data boardPage
			path := fmt.Sprintf("/task/tasks/%s?limit=100&page=%d&relatedPage=%d", p.ID, page, related)
			if err := c.get(ctx, path, &data); err != nil {
				return err
			}
			totalPages = data.Pagination.TotalPages
			progress := idx.mergePage(p, &data)
			if !progress || related >= data.Pagination.RelatedTotalPages {
				break
			}
		}
		if page >= totalPages || len(p.Tasks) == previous {
			return nil
		}
	}
}

func (idx *boardIndex) mergePage(p *project, page *boardPage) bool {
	before := len(idx.columns) + len(idx.tasks) + len(idx.labels) + len(idx.links)
	for _, col := range page.Data.Columns {
		for _, t := range col.Tasks {
			idx.mergeTask(p, t, col.Slug)
		}
		if !idx.columns[col.Slug] {
			idx.columns[col.Slug] = true
			col.Tasks = nil
			p.Columns = append(p.Columns, col)
		}
	}
	for _, t := range page.Data.ArchivedTasks {
		idx.mergeTask(p, t, "archived")
	}
	for _, t := range page.Data.PlannedTasks {
		idx.mergeTask(p, t, "planned")
	}
	return before != len(idx.columns)+len(idx.tasks)+len(idx.labels)+len(idx.links)
}

func (idx *boardIndex) mergeTask(p *project, in *task, status string) {
	if in == nil {
		return
	}
	labels, links := in.Labels, in.ExternalLinks
	dest := idx.tasks[in.ID]
	if dest == nil {
		dest = in
		dest.Status = status
		dest.Labels = nil
		dest.ExternalLinks = nil
		p.Tasks = append(p.Tasks, dest)
		idx.tasks[in.ID] = dest
	}
	for _, l := range labels {
		if !idx.labels[l.ID] {
			dest.Labels = append(dest.Labels, l)
			idx.labels[l.ID] = true
		}
	}
	for _, link := range links {
		if !idx.links[link.ID] {
			dest.ExternalLinks = append(dest.ExternalLinks, link)
			idx.links[link.ID] = true
		}
	}
}
