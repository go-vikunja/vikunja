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
	"fmt"
	"io"
	"net/http"
	"testing"

	"code.vikunja.io/api/pkg/config"
	"code.vikunja.io/api/pkg/models"
	"code.vikunja.io/api/pkg/modules/migration"
	"code.vikunja.io/api/pkg/user"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func testSpool(t *testing.T) *migration.SpooledFiles {
	t.Helper()
	spool, err := migration.NewSpooledFiles(&user.User{ID: 2})
	require.NoError(t, err)
	t.Cleanup(func() { _ = spool.Close() })
	return spool
}

func spooledContent(t *testing.T, spool *migration.SpooledFiles, attachment *models.TaskAttachment) string {
	t.Helper()
	file, _, err := spool.OpenAttachment(attachment)
	require.NoError(t, err)
	defer file.Close()
	content, err := io.ReadAll(file)
	require.NoError(t, err)
	return string(content)
}

func TestKaneoAssets(t *testing.T) {
	calls := map[string]int{}
	c := testClient(t, serve(t, func(w http.ResponseWriter, r *http.Request) {
		calls[r.URL.Path]++
		assert.Equal(t, "key", r.Header.Get("X-Api-Key"))
		switch r.URL.Path {
		case "/api/asset/pic":
			w.Header().Set("Content-Type", "image/png")
			w.Header().Set("Content-Disposition", `inline; filename="diagram.png"`)
			fmt.Fprint(w, "image")
		case "/api/asset/doc":
			fmt.Fprint(w, "%PDF-document")
		case "/api/asset/in-code":
			fmt.Fprint(w, "code")
		case "/api/asset/empty":
		case "/api/asset/missing":
			w.WriteHeader(404)
		case "/api/asset/denied":
			w.WriteHeader(403)
		default:
			t.Error(r.URL.Path)
			w.WriteHeader(404)
		}
	}))
	image := "![picture](https://other.invalid/api/asset/pic)"
	doc := `<kaneo-attachment filename="notes.pdf" url="https://other.invalid/api/asset/doc" mime-type="application/pdf" size="200000" />`
	md := image + "\n\n" + doc + "\n\n![outside](https://example.com/image.jpg)\n\n![blank](/api/asset/empty)\n\n![lost](/api/asset/missing)\n\n![private](/api/asset/denied)\n\n`![sample](/api/asset/in-code)`"
	in := &task{ID: "a", Title: "Post", Description: md, Comments: []comment{{Content: image + "\n\n" + doc}}}
	spool := testSpool(t)
	ps, err := convert([]workspace{{Name: "w", Projects: []project{{Tasks: []*task{in}}}}}, c, spool)
	require.NoError(t, err)
	result := ps[1].Tasks[0]
	require.Len(t, result.Attachments, 3)
	require.Equal(t, map[string]int{"/api/asset/pic": 1, "/api/asset/doc": 1, "/api/asset/empty": 1, "/api/asset/missing": 1, "/api/asset/denied": 1, "/api/asset/in-code": 1}, calls)
	for _, html := range []string{result.Description, result.Comments[0].Comment} {
		require.Contains(t, html, `<a href="#attachments-body">diagram.png</a>`)
		require.Contains(t, html, `<a href="#attachments-body">notes.pdf</a>`)
	}
	require.Contains(t, result.Description, "<code>[sample](#attachments-body)</code>")
	require.Contains(t, result.Description, "https://example.com/image.jpg")
	require.Contains(t, result.Description, "Could not import attachment: blank")
	require.Contains(t, result.Description, "Could not import attachment: lost")
	require.Contains(t, result.Description, "Could not import attachment: private")
	require.Equal(t, "%PDF-document", spooledContent(t, spool, result.Attachments[1]))
}

func TestKaneoAssetsSubpath(t *testing.T) {
	srv := serve(t, func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/kaneo/api/asset/pic", r.URL.Path)
		fmt.Fprint(w, "image")
	})
	c, err := newClient(srv.URL+"/kaneo", "key")
	require.NoError(t, err)
	in := &task{ID: "a", Title: "Post", Description: "![shot](https://kaneo.example/kaneo/api/asset/pic)"}
	spool := testSpool(t)
	ps, err := convert([]workspace{{Name: "w", Projects: []project{{Tasks: []*task{in}}}}}, c, spool)
	require.NoError(t, err)
	require.Len(t, ps[1].Tasks[0].Attachments, 1)
	require.Equal(t, "image", spooledContent(t, spool, ps[1].Tasks[0].Attachments[0]))
}

func TestKaneoAssetAcrossTasks(t *testing.T) {
	calls := 0
	c := testClient(t, serve(t, func(w http.ResponseWriter, _ *http.Request) {
		calls++
		fmt.Fprint(w, "image")
	}))
	var tasks []*task
	for _, id := range []string{"a", "b"} {
		tasks = append(tasks, &task{ID: id, Title: id, Description: "![file](/api/asset/pic)"})
	}
	spool := testSpool(t)
	ps, err := convert([]workspace{{Name: "w", Projects: []project{{Tasks: tasks}}}}, c, spool)
	require.NoError(t, err)
	require.Equal(t, 2, calls)
	first, second := ps[1].Tasks[0], ps[1].Tasks[1]
	require.Len(t, first.Attachments, 1)
	require.Len(t, second.Attachments, 1)
	require.NotSame(t, first.Attachments[0], second.Attachments[0])
	require.Equal(t, "image", spooledContent(t, spool, first.Attachments[0]))
	require.Equal(t, "image", spooledContent(t, spool, second.Attachments[0]))

	old := config.MigrationMaxUserStorage.GetString()
	t.Cleanup(func() { config.MigrationMaxUserStorage.Set(old) })
	config.MigrationMaxUserStorage.Set("9B")
	_, err = convert([]workspace{{Name: "w", Projects: []project{{Tasks: tasks}}}}, c, testSpool(t))
	require.ErrorAs(t, err, new(*migration.ErrImportBudgetExceeded))
}

func TestKaneoAssetsCountAgainstItemLimit(t *testing.T) {
	c := testClient(t, serve(t, func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, "image")
	}))
	old := config.MigrationMaxItems.GetInt64()
	t.Cleanup(func() { config.MigrationMaxItems.Set(old) })
	config.MigrationMaxItems.Set(1)
	in := &task{ID: "a", Title: "Post", Description: "![one](/api/asset/one)\n\n![two](/api/asset/two)"}
	_, err := convert([]workspace{{Name: "w", Projects: []project{{Tasks: []*task{in}}}}}, c, testSpool(t))
	require.ErrorAs(t, err, new(*migration.ErrImportItemLimitExceeded))
}

func TestKaneoLinkifiesBareURLs(t *testing.T) {
	c := testClient(t, serve(t, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	in := &task{ID: "a", Title: "Post", Description: "See https://example.org/docs", Comments: []comment{{Content: "See https://example.org/help"}}}
	ps, err := convert([]workspace{{Name: "w", Description: "See https://example.org/ws", Projects: []project{{Tasks: []*task{in}}}}}, c, testSpool(t))
	require.NoError(t, err)
	require.Contains(t, ps[0].Description, `<a href="https://example.org/ws">https://example.org/ws</a>`)
	result := ps[1].Tasks[0]
	require.Contains(t, result.Description, `<a href="https://example.org/docs">https://example.org/docs</a>`)
	require.Contains(t, result.Comments[0].Comment, `<a href="https://example.org/help">https://example.org/help</a>`)
}
