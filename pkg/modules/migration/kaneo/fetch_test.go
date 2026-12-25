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
	"embed"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const archiveID = "xz6hsk1elcl96gib5hwiv4xg"

//go:embed testdata/*.json
var fixtures embed.FS

func fixtureServer(t *testing.T) *httptest.Server {
	t.Helper()
	return serve(t, func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "key", r.Header.Get("X-Api-Key"))
		q := r.URL.Query()
		pieces := strings.Split(r.URL.Path, "/")
		id := pieces[len(pieces)-1]
		var file string
		switch pieces[2] {
		case "workspace":
			file = "workspaces"
		case "project":
			assert.Equal(t, "true", q.Get("includeArchived"))
			file = "projects-" + q.Get("workspaceId")
		case "task":
			if len(pieces) == 5 {
				file = "board-" + id + "-" + q.Get("page")
			} else {
				file = "task-" + id
			}
		case "comment":
			file = "comments-" + id
		case "task-relation":
			file = "relations-" + id
		case "custom-field":
			assert.Equal(t, "values", id)
			file = "values-" + pieces[4]
		case "asset":
			w.Header().Set("Content-Disposition", `attachment; filename="fixture.pdf"`)
			fmt.Fprint(w, "%PDF-document")
			return
		default:
			t.Errorf("unexpected route %s", r.URL.Path)
			w.WriteHeader(404)
			return
		}
		path := "testdata/" + file + ".json"
		body, err := fixtures.ReadFile(path)
		if err != nil {
			switch {
			case file == "projects-W4CSL32vvpk8NzAUC1aKopFC8ePKPYcz", file == "relations-"+archiveID, file == "values-"+archiveID, strings.HasPrefix(file, "comments-"):
				body, _ = fixtures.ReadFile("testdata/empty.json")
			default:
				t.Errorf("missing fixture %s", path)
				w.WriteHeader(404)
				return
			}
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(body) //nolint:gosec // Only embedded JSON fixtures are served.
	})
}

func testClient(t *testing.T, srv *httptest.Server) *client {
	t.Helper()
	c, err := newClient(srv.URL, "key")
	require.NoError(t, err)
	now := time.Unix(1000, 0)
	c.now = func() time.Time { return now }
	c.sleep = func(_ context.Context, d time.Duration) error { now = now.Add(d); return nil }
	return c
}

func TestKaneoFetch(t *testing.T) {
	c := testClient(t, fixtureServer(t))
	ws, err := fetchAll(t.Context(), c)
	require.NoError(t, err)
	require.Len(t, ws, 2)
	require.Len(t, ws[0].Projects, 2)
	p := ws[0].Projects[0]
	require.Len(t, p.Tasks, 10)
	require.Len(t, p.Relations, 3)
	require.Len(t, p.Columns, 4)
	for _, task := range p.Tasks {
		switch task.Title {
		case "daily 3":
			require.Greater(t, len(task.Description), 64<<10)
		case "Parent task":
			require.Len(t, task.ExternalLinks, 1)
			require.Len(t, task.Labels, 1)
			require.Len(t, task.Comments, 1)
			require.Len(t, task.Fields, 1)
		case "UI upload task":
			require.Len(t, task.Comments, 2)
		}
	}
}
func TestKaneoBoardPagination(t *testing.T) {
	var calls []string
	srv := serve(t, func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		page := q.Get("page") + "/" + q.Get("relatedPage")
		calls = append(calls, page)
		cols := `[]`
		switch page {
		case "1/1":
			cols = `[{"slug":"todo","tasks":[{"id":"a","labels":[{"id":"one"}]}]}]`
		case "1/2":
			cols = `[{"slug":"todo","tasks":[{"id":"a","labels":[{"id":"two"}],"externalLinks":[{"id":"link"}]}]},{"slug":"empty"}]`
		case "1/3":
			cols = `[{"slug":"todo","tasks":[{"id":"a"}]}]`
		case "2/1":
		default:
			t.Error("extra request " + page)
		}
		fmt.Fprintf(w, `{"data":{"columns":%s},"pagination":{"totalPages":100000,"relatedTotalPages":100000}}`, cols)
	})
	p := project{ID: "test"}
	require.NoError(t, fetchBoard(t.Context(), testClient(t, srv), &p))
	require.Equal(t, []string{"1/1", "1/2", "1/3", "2/1"}, calls)
	require.Len(t, p.Tasks, 1)
	require.Len(t, p.Tasks[0].Labels, 2)
	require.Len(t, p.Tasks[0].ExternalLinks, 1)
	require.Len(t, p.Columns, 2)
}
