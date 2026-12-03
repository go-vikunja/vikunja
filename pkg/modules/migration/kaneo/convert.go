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
	"cmp"
	"fmt"
	"net/url"
	"slices"
	"strings"

	"code.vikunja.io/api/pkg/models"
	"code.vikunja.io/api/pkg/modules/migration"
	"code.vikunja.io/api/pkg/notifications"
	"code.vikunja.io/api/pkg/richtext"
	"code.vikunja.io/api/pkg/utils"
)

var priorities = map[string]int64{"low": 1, "medium": 2, "high": 3, "urgent": 4}
var relationKinds = map[string]models.RelationKind{"subtask": models.RelationKindSubtask, "blocks": models.RelationKindBlocking, "related": models.RelationKindRelated}

type converter struct {
	client   *client
	spool    *migration.SpooledFiles
	storage  int64
	projects []*models.ProjectWithTasksAndBuckets
	tasks    map[string]*models.TaskWithComments
	items    int64
}

func (c *converter) count(n int) error {
	c.items += int64(n)
	return migration.CheckItemCount(c.items)
}

func convert(workspaces []workspace, kc *client, spool *migration.SpooledFiles, storage int64) ([]*models.ProjectWithTasksAndBuckets, error) {
	c := converter{client: kc, spool: spool, storage: storage, tasks: map[string]*models.TaskWithComments{}}
	for _, ws := range workspaces {
		parent, err := c.newProject(ws.Name, ws.Description)
		if err != nil {
			return nil, err
		}
		for _, p := range ws.Projects {
			child, err := c.newProject(p.Name, p.Description)
			if err != nil {
				return nil, err
			}
			child.ParentProjectID = models.Ptr(parent.ID)
			child.IsArchived = !p.ArchivedAt.IsZero()
			if err = c.board(p, child); err != nil {
				return nil, err
			}
		}
	}
	for _, ws := range workspaces {
		for _, p := range ws.Projects {
			for _, r := range p.Relations {
				src, dst := c.tasks[r.SourceTaskID], c.tasks[r.TargetTaskID]
				kind, ok := relationKinds[r.RelationType]
				if ok && src != nil && dst != nil && src != dst {
					src.RelatedTasks[kind] = append(src.RelatedTasks[kind], &models.Task{ID: dst.ID})
				}
			}
		}
	}
	return c.projects, nil
}

func markdown(md string) (string, error) {
	rendered, err := richtext.CommonMarkToHTML([]byte(md))
	return strings.TrimSpace(rendered), err
}

func (c *converter) newProject(title, description string) (*models.ProjectWithTasksAndBuckets, error) {
	desc, err := markdown(description)
	if err != nil {
		return nil, err
	}
	p := &models.ProjectWithTasksAndBuckets{Project: models.Project{ID: int64(len(c.projects) + 1), Title: title, Description: desc}}
	c.projects = append(c.projects, p)
	return p, nil
}

func (c *converter) board(p project, out *models.ProjectWithTasksAndBuckets) error {
	out.Views = models.DefaultProjectViews(true)
	var view *models.ProjectView
	for i, v := range out.Views {
		v.ID = int64(i + 1)
		if v.ViewKind == models.ProjectViewKindKanban {
			view = v
		}
	}
	slices.SortStableFunc(p.Columns, func(a, b column) int { return cmp.Compare(a.Position, b.Position) })
	byStatus := map[string]int64{}
	done := map[string]bool{"archived": true}
	for i, col := range p.Columns {
		id := int64(i + 1)
		out.Buckets = append(out.Buckets, &models.Bucket{ID: id, ProjectViewID: view.ID, Title: col.Name, Position: float64(id) * 65536})
		byStatus[col.Slug] = id
		done[col.Slug] = col.IsFinal
		if col.IsFinal && view.DoneBucketID == 0 {
			view.DoneBucketID = id
		}
		if !col.IsFinal && view.DefaultBucketID == 0 {
			view.DefaultBucketID = id
		}
	}
	if n := len(out.Buckets); n > 0 {
		byStatus["archived"] = cmp.Or(view.DoneBucketID, out.Buckets[n-1].ID)
		byStatus["planned"] = cmp.Or(view.DefaultBucketID, out.Buckets[0].ID)
	}
	for _, in := range p.Tasks {
		if _, exists := c.tasks[in.ID]; exists {
			return fmt.Errorf("duplicate Kaneo task ID %q", in.ID)
		}
		t, err := c.convertTask(in)
		if err != nil {
			return err
		}
		t.ID = int64(len(c.tasks) + 1)
		t.Done = done[in.Status]
		t.BucketID = byStatus[in.Status]
		c.tasks[in.ID] = t
		out.Tasks = append(out.Tasks, t)
	}
	return nil
}

func (c *converter) convertTask(in *task) (*models.TaskWithComments, error) {
	t := &models.TaskWithComments{Task: models.Task{
		Title: in.Title, Priority: priorities[in.Priority], StartDate: in.StartDate, DueDate: in.DueDate,
		Created: in.CreatedAt, Position: float64(in.Position) * 65536, RelatedTasks: models.RelatedTaskMap{},
	}}
	t.RepeatMode, t.RepeatAfter = repeat(in.Recurrence)
	seen := map[[2]string]bool{}
	for _, l := range in.Labels {
		key := [2]string{l.Name, strings.ToLower(utils.NormalizeHex(l.Color))}
		if !seen[key] {
			t.Labels = append(t.Labels, &models.Label{Title: key[0], HexColor: key[1]})
			seen[key] = true
		}
	}
	var err error
	assets := taskAssets{c: c, task: t, attached: map[string]*models.TaskAttachment{}}
	t.Description, err = assets.render(in.Description + metadata(in))
	if err != nil {
		return nil, err
	}
	for _, comment := range in.Comments {
		md := comment.Content
		if comment.User.Name != "" {
			md = "*Original author: " + notifications.EscapeMarkdown(comment.User.Name) + "*\n\n" + md
		}
		body, err := assets.render(md)
		if err != nil {
			return nil, err
		}
		t.Comments = append(t.Comments, &models.TaskComment{Comment: body, Created: comment.CreatedAt, Updated: comment.UpdatedAt})
	}
	return t, nil
}

func metadata(t *task) string {
	var md strings.Builder
	for _, l := range t.ExternalLinks {
		u, err := url.Parse(l.URL)
		if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
			continue
		}
		title := cmp.Or(l.Title, l.URL)
		fmt.Fprintf(&md, "\n\n[%s](<%s>)", notifications.EscapeMarkdown(title), notifications.EscapeMarkdown(u.String()))
	}
	for _, v := range t.Fields {
		fmt.Fprintf(&md, "\n\n**%s:** %s", notifications.EscapeMarkdown(v.FieldName), notifications.EscapeMarkdown(v.Value))
	}
	return md.String()
}

func repeat(r recurrence) (models.TaskRepeatMode, int64) {
	if r.Interval >= 1 && r.Interval <= 99 {
		const day = 86400
		switch r.Frequency {
		case "daily":
			return models.TaskRepeatModeDefault, int64(r.Interval) * day
		case "weekly":
			if len(r.Weekdays) == 0 {
				return models.TaskRepeatModeDefault, int64(r.Interval) * 7 * day
			}
		case "monthly":
			if r.Interval == 1 {
				return models.TaskRepeatModeMonth, 0
			}
		}
	}
	return models.TaskRepeatModeDefault, 0
}
