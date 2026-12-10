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
	"context"
	"fmt"
	"mime"
	"net/url"
	"regexp"
	"slices"
	"strings"

	"code.vikunja.io/api/pkg/models"
	"code.vikunja.io/api/pkg/modules/migration"
	"code.vikunja.io/api/pkg/notifications"
	"code.vikunja.io/api/pkg/richtext"
	"code.vikunja.io/api/pkg/utils"
	"golang.org/x/net/html"
)

func (c *client) download(spool *migration.SpooledFiles, id string) (*models.TaskAttachment, error) {
	resp, err := c.request(context.Background(), "/asset/"+id)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	_, params, _ := mime.ParseMediaType(resp.Header.Get("Content-Disposition"))
	return spool.Spool(resp.Body, params["filename"], "")
}

type taskAssets struct {
	c        *converter
	task     *models.TaskWithComments
	attached map[string]*models.TaskAttachment
}

type assetEmbed struct{ url, name, mime string }

var imageMarkup = regexp.MustCompile(`!\[((?:\\.|[^\]\\])*)\]\((<[^>\n]+>|[^)\s]+)\)`)
var fileMarkup = regexp.MustCompile(`<kaneo-attachment\s+(?:[^>"']|"[^"]*"|'[^']*')*/>`)

func fileEmbed(tag string) assetEmbed {
	tokenizer := html.NewTokenizer(strings.NewReader(tag))
	tokenizer.Next()
	var e assetEmbed
	for _, a := range tokenizer.Token().Attr {
		switch a.Key {
		case "url":
			e.url = a.Val
		case "filename":
			e.name = a.Val
		case "mime-type":
			e.mime = a.Val
		}
	}
	return e
}

func (a *taskAssets) render(md string) (string, error) {
	type match struct {
		start, end int
		embed      assetEmbed
	}
	var matches []match
	for _, m := range imageMarkup.FindAllStringSubmatchIndex(md, -1) {
		dest := md[m[4]:m[5]]
		if strings.HasPrefix(dest, "<") && strings.HasSuffix(dest, ">") {
			dest = dest[1 : len(dest)-1]
		}
		matches = append(matches, match{m[0], m[1], assetEmbed{url: dest, name: md[m[2]:m[3]]}})
	}
	for _, m := range fileMarkup.FindAllStringIndex(md, -1) {
		matches = append(matches, match{m[0], m[1], fileEmbed(md[m[0]:m[1]])})
	}
	slices.SortFunc(matches, func(x, y match) int { return cmp.Compare(x.start, y.start) })

	var out strings.Builder
	last := 0
	for _, m := range matches {
		if m.start < last {
			continue
		}
		replacement, err := a.reference(m.embed)
		if err != nil {
			return "", err
		}
		if replacement != "" {
			out.WriteString(md[last:m.start])
			out.WriteString(replacement)
			last = m.end
		}
	}
	out.WriteString(md[last:])
	return richtext.MarkdownToHTML(out.String())
}

func (a *taskAssets) reference(e assetEmbed) (string, error) {
	u, err := url.Parse(e.url)
	if err != nil || (u.Scheme != "" && u.Scheme != "http" && u.Scheme != "https") {
		return "", nil //nolint:nilerr // Leave other URLs in the source Markdown.
	}
	id, ok := strings.CutPrefix(u.Path, a.c.client.assetPath)
	if !ok || !validID.MatchString(id) {
		if e.mime != "" && u.Host != "" {
			return fmt.Sprintf("[%s](<%s>)", notifications.EscapeMarkdown(e.name), notifications.EscapeMarkdown(u.String())), nil
		}
		return "", nil
	}
	if err = a.c.count(1); err != nil {
		return "", err
	}
	attachment, seen := a.attached[id]
	if !seen {
		attachment, err = a.c.client.download(a.c.spool, id)
		// Skipping would drop every attachment on a full or unwritable disk.
		if migration.IsErrSpoolFailed(err) {
			return "", err
		}
		// Spool leaves empty files unregistered, so the insert would drop them.
		if err == nil && attachment.File.Size > 0 {
			attachment.File.Name = utils.TruncateUTF8(cmp.Or(attachment.File.Name, e.name, id), 255)
			size := int64(attachment.File.Size) //nolint:gosec // bounded by files.maxsize
			if size > a.c.storage {
				return "", &migration.ErrImportBudgetExceeded{Exceeded: "storage quota (migration.maxuserstorage)"}
			}
			a.c.storage -= size
			a.task.Attachments = append(a.task.Attachments, attachment)
		} else {
			attachment = nil
		}
		a.attached[id] = attachment
	}
	if attachment == nil {
		return "Could not import attachment: " + notifications.EscapeMarkdown(cmp.Or(e.name, id)), nil
	}
	return "[" + notifications.EscapeMarkdown(attachment.File.Name) + "](#attachments-body)", nil
}
