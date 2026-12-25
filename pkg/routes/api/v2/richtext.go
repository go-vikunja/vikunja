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
	"errors"
	"fmt"
	"maps"
	"net/http"
	"slices"
	"sync"

	"code.vikunja.io/api/pkg/models"
	"code.vikunja.io/api/pkg/modules/humabridge"
	"code.vikunja.io/api/pkg/richtext"
	"code.vikunja.io/api/pkg/web"
	"code.vikunja.io/api/pkg/web/handler"

	"github.com/labstack/echo/v5"
	"xorm.io/xorm"
)

const (
	// "markdown" converts rich-text fields on read and write; anything else keeps HTML.
	richTextFormatQuery  = "format"
	RichTextFormatHeader = "X-Vikunja-Format"
	markdownFormat       = "markdown"
)

// RichTextParams documents the `format` query param; requestWantsMarkdown reads the value.
// It is exported because Huma ignores embeds with an unexported type name.
type RichTextParams struct {
	Format string `query:"format" enum:"html,markdown" doc:"How rich-text fields are exchanged. See the API description."`
}

// requestWantsMarkdown reports whether the request asked for markdown. The value is
// read here so this also catches the X-Vikunja-Format header — the only channel
// that survives AutoPatch's PATCH re-dispatch (it strips the query).
func requestWantsMarkdown(ctx context.Context) bool {
	ec := humabridge.EchoContextFrom(ctx)
	if ec == nil {
		return false
	}
	return ec.QueryParam(richTextFormatQuery) == markdownFormat ||
		ec.Request().Header.Get(RichTextFormatHeader) == markdownFormat
}

// richTextFormatAPIDescription documents the cross-cutting markdown behavior at
// the top of the OpenAPI spec (Scalar renders it on the docs landing page).
const richTextFormatAPIDescription = "## Rich-text fields\n\n" +
	"Descriptions (task, project, label, team, saved filter) and task comments are stored as HTML. " +
	"Add `?format=markdown` to read and write them as GFM Markdown instead; on write it is converted " +
	"to HTML and `@mentions` resolved to existing users. The `X-Vikunja-Format: markdown` header works the " +
	"same way. CalDAV always exchanges task descriptions as " +
	"Markdown.\n\n" +
	"Writing is lossy: Markdown can't express every HTML construct (e.g. underline), so a field you send " +
	"as Markdown is stored as its converted HTML — formatting Markdown can't represent is dropped. Omit a " +
	"field, or use `format=html`, to leave it untouched (note a full `PUT` and `PATCH` round-trip the " +
	"whole resource, so send `format=html` unless you actually edited the rich-text fields). Unknown " +
	"`@mentions` stay as plain text."

// PatchFormatQueryAsHeader copies `?format` onto the X-Vikunja-Format header for
// PATCH: AutoPatch drops the query on its internal GET/PUT but forwards headers.
func PatchFormatQueryAsHeader() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			req := c.Request()
			if req.Method == http.MethodPatch && req.Header.Get(RichTextFormatHeader) == "" {
				if format := c.QueryParam(richTextFormatQuery); format != "" {
					req.Header.Set(RichTextFormatHeader, format)
				}
			}
			return next(c)
		}
	}
}

// convertToMarkdown converts the given HTML fields to Markdown in place when the
// request asked for markdown. Read handlers call it on returned fields; write
// handlers after persisting, to echo back in the requested format. Best effort: a
// conversion error leaves the HTML untouched.
func convertToMarkdown(ctx context.Context, fields ...*string) {
	if !requestWantsMarkdown(ctx) {
		return
	}
	for _, field := range fields {
		if field == nil {
			continue
		}
		if md, err := richtext.HTMLToMarkdown(*field); err == nil {
			*field = md
		}
	}
}

// convertTasksToMarkdown converts each task's description plus any expanded
// rich-text children (comments, related tasks) to markdown when requested. Dedups
// by field pointer so a task reachable twice (e.g. as another's relation) isn't
// converted twice — a second HTML→markdown pass would escape the markdown.
func convertTasksToMarkdown(ctx context.Context, tasks ...*models.Task) {
	if !requestWantsMarkdown(ctx) {
		return
	}
	seen := map[*string]struct{}{}
	toMarkdown := func(field *string) {
		if field == nil {
			return
		}
		if _, done := seen[field]; done {
			return
		}
		seen[field] = struct{}{}
		if md, err := richtext.HTMLToMarkdown(*field); err == nil {
			*field = md
		}
	}
	for _, task := range tasks {
		if task == nil {
			continue
		}
		toMarkdown(&task.Description)
		for _, comment := range task.Comments {
			if comment != nil {
				toMarkdown(&comment.Comment)
			}
		}
		for _, related := range task.RelatedTasks {
			for _, rel := range related {
				if rel != nil {
					toMarkdown(&rel.Description)
				}
			}
		}
	}
}

// The handler checks permissions on the embedded model before calling Create or Update.
type markdownWrite struct {
	handler.CObject
	scope  richtext.MentionScope
	fields []*string
}

func withMarkdown(ctx context.Context, obj handler.CObject, scope richtext.MentionScope, fields ...*string) handler.CObject {
	if !requestWantsMarkdown(ctx) {
		return obj
	}
	return &markdownWrite{CObject: obj, scope: scope, fields: fields}
}

func (w *markdownWrite) Create(s *xorm.Session, a web.Auth) error {
	if err := w.convertToHTML(s, a); err != nil {
		return err
	}
	return w.CObject.Create(s, a)
}

func (w *markdownWrite) Update(s *xorm.Session, a web.Auth) error {
	if err := w.convertToHTML(s, a); err != nil {
		return err
	}
	return w.CObject.Update(s, a)
}

func (w *markdownWrite) convertToHTML(s *xorm.Session, a web.Auth) error {
	scope := w.scope
	if inner := scope; inner != nil {
		once := sync.OnceValues(func() ([]int64, error) { return inner(s) })
		scope = func(*xorm.Session) ([]int64, error) { return once() }
	}

	for _, field := range w.fields {
		if field == nil {
			continue
		}
		htmlDesc, err := richtext.MarkdownToHTMLWithMentions(s, a, scope, *field)
		if errors.Is(err, richtext.ErrMarkdownTooLarge) {
			return models.ErrInvalidData{Message: richtext.ErrMarkdownTooLarge.Error()}
		}
		if errors.Is(err, richtext.ErrInvalidMarkdown) {
			return models.ErrInvalidData{Message: richtext.ErrInvalidMarkdown.Error()}
		}
		if errors.Is(err, richtext.ErrTooManyTableCells) {
			return models.ErrInvalidData{Message: fmt.Sprintf("Tables may have at most %d cells in total.", richtext.MaxTableCells)}
		}
		if err != nil {
			return err
		}
		*field = htmlDesc
	}
	return nil
}

func projectMentionScope(a web.Auth, projectID int64) richtext.MentionScope {
	return func(s *xorm.Session) ([]int64, error) {
		return models.VisibleProjectUserIDs(s, projectID, a)
	}
}

func taskMentionScope(a web.Auth, taskID int64) richtext.MentionScope {
	return func(s *xorm.Session) ([]int64, error) {
		task, err := models.GetTaskByIDSimple(s, taskID)
		if err != nil {
			return nil, err
		}
		return models.VisibleProjectUserIDs(s, task.ProjectID, a)
	}
}

// Intersects the projects' scopes so nobody is resolved in a task they can't see.
func bulkMentionScope(a web.Auth, bt *models.BulkTaskUpdate) richtext.MentionScope {
	// A selector's tasks resolve later; its project (not subprojects or pseudo projects) scopes them.
	if sel := bt.Selector; sel != nil && sel.ProjectID > 0 {
		return projectMentionScope(a, sel.ProjectID)
	}
	return func(s *xorm.Session) ([]int64, error) {
		tasks, err := models.GetTasksSimpleByIDs(s, bt.TaskIDs)
		if err != nil {
			return nil, err
		}
		var allowed map[int64]bool
		done := make(map[int64]bool)
		for _, task := range tasks {
			if done[task.ProjectID] {
				continue
			}
			done[task.ProjectID] = true
			ids, err := models.VisibleProjectUserIDs(s, task.ProjectID, a)
			if err != nil {
				return nil, err
			}
			next := make(map[int64]bool, len(ids))
			for _, id := range ids {
				if allowed == nil || allowed[id] {
					next[id] = true
				}
			}
			allowed = next
		}
		return slices.Collect(maps.Keys(allowed)), nil
	}
}
