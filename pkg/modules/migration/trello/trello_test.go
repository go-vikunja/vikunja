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

package trello

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"code.vikunja.io/api/pkg/config"
	"code.vikunja.io/api/pkg/files"
	"code.vikunja.io/api/pkg/models"
	"code.vikunja.io/api/pkg/modules/migration"
	"code.vikunja.io/api/pkg/user"

	"github.com/adlio/trello"
	"github.com/d4l3k/messagediff"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func getTestBoard(t *testing.T) ([]*trello.Board, time.Time) {
	time1, err := time.Parse(time.RFC3339Nano, "2014-09-26T08:25:05Z")
	require.NoError(t, err)

	trelloData := []*trello.Board{
		{
			Name: "TestBoard",
			Organization: trello.Organization{
				ID:          "orgid",
				DisplayName: "TestOrg",
			},
			IDOrganization: "orgid",
			Desc:           "This is a description",
			Closed:         false,
			Lists: []*trello.List{
				{
					Name: "Test Project 1",
					Cards: []*trello.Card{
						{
							Name: "Test Card 1",
							Desc: "Card Description **bold**\n\nSee https://example.org/docs",
							Pos:  123,
							Due:  &time1,
							Labels: []*trello.Label{
								{
									ID:    "ide1",
									Name:  "Label 1",
									Color: "green",
								},
								{
									ID:    "ide2",
									Name:  "Label 2",
									Color: "orange",
								},
							},
							Attachments: []*trello.Attachment{
								{
									ID:       "5cc71b16f0c7a57bed3c94e9",
									Name:     "Testimage.jpg",
									IsUpload: true,
									MimeType: "image/jpg",
									URL:      "https://vikunja.io/testimage.jpg",
								},
								{
									ID:       "7cc71b16f0c7a57bed3c94e9",
									Name:     "Website <docs> & more",
									IsUpload: false,
									MimeType: "",
									URL:      `https://vikunja.io/?a=1&b="x"`,
								},
							},
						},
						{
							Name: "Test Card 2",
							Pos:  124,
							Checklists: []*trello.Checklist{
								{
									Name: "Checkproject 1",
									CheckItems: []trello.CheckItem{
										{
											State: "pending",
											Name:  "Pending Task",
										},
										{
											State: "complete",
											Name:  "Completed Task",
										},
									},
								},
								{
									Name: "Checkproject <2> & more",
									CheckItems: []trello.CheckItem{
										{
											State: "pending",
											Name:  "Pending Task",
										},
										{
											State: "pending",
											Name:  "Another <b>Pending</b> & Task",
										},
									},
								},
							},
						},
						{
							Name: "Test Card 3",
							Pos:  126,
						},
						{
							Name: "Test Card 4",
							Pos:  127,
							Labels: []*trello.Label{
								{
									ID:    "ide2",
									Name:  "Label 2",
									Color: "orange",
								},
							},
						},
					},
				},
				{
					Name: "Test Project 2",
					Cards: []*trello.Card{
						{
							Name: "Test Card 5",
							Pos:  111,
							Labels: []*trello.Label{
								{
									ID:    "ide3",
									Name:  "Label 3",
									Color: "blue",
								},
								{
									ID:    "ide4",
									Name:  "Label 4",
									Color: "green_dark",
								},
								{
									ID:    "ide5",
									Name:  "Label 5",
									Color: "doesnotexist",
								},
							},
						},
						{
							Name: "Test Card 6",
							Due:  &time1,
							Pos:  222,
						},
						{
							Name:              "Test Card 7",
							Pos:               333,
							IDAttachmentCover: "8cc71b16f0c7a57bed3c94e9",
							Attachments: []*trello.Attachment{
								{
									ID:       "8cc71b16f0c7a57bed3c94e9",
									Name:     "empty.jpg",
									IsUpload: true,
									MimeType: "image/jpg",
									URL:      "https://vikunja.io/empty.jpg",
								},
							},
						},
						{
							Name:                  "Test Card 8",
							Pos:                   444,
							ManualCoverAttachment: true,
							Cover: &trello.CardCover{
								Scaled: []*trello.CardCoverScaledVariant{
									{
										ID:  "emptycover",
										URL: "https://vikunja.io/empty.jpg",
									},
								},
							},
						},
						{
							Name:                  "Test Card 9",
							Pos:                   555,
							ManualCoverAttachment: true,
							Cover: &trello.CardCover{
								Scaled: []*trello.CardCoverScaledVariant{
									{
										ID:  "smallcover",
										URL: "https://vikunja.io/smallcover.jpg",
									},
									{
										ID:  "largecover",
										URL: "https://vikunja.io/largecover.jpg",
									},
								},
							},
						},
					},
				},
			},
		},
		{
			Organization: trello.Organization{
				ID:          "orgid2",
				DisplayName: "TestOrg2",
			},
			IDOrganization: "orgid2",
			Name:           "TestBoard 2",
			Closed:         false,
			Lists: []*trello.List{
				{
					Name: "Test Project 4",
					Cards: []*trello.Card{
						{
							Name: "Test Card 634",
							Pos:  123,
						},
					},
				},
			},
		},
		{
			Organization: trello.Organization{
				ID:          "orgid",
				DisplayName: "TestOrg",
			},
			IDOrganization: "orgid",
			Name:           "TestBoard Archived",
			Closed:         true,
			Lists: []*trello.List{
				{
					Name: "Test Project 5",
					Cards: []*trello.Card{
						{
							Name: "Test Card 63423",
							Pos:  123,
						},
					},
				},
			},
		},
		{
			Name: "Personal Board",
			Lists: []*trello.List{
				{
					Name: "Test Project 6",
					Cards: []*trello.Card{
						{
							Name: "Test Card 5659",
							Pos:  123,
						},
					},
				},
			},
		},
	}

	return trelloData, time1
}

func TestConvertTrelloToVikunja(t *testing.T) {
	trelloData, time1 := getTestBoard(t)

	exampleFile, err := os.ReadFile("../testimage.jpg")
	require.NoError(t, err)

	// Serve the attachment from a local test server so the test does not depend
	// on an external host being reachable. The SSRF-safe client used for
	// downloads rejects non-routable IPs by default, so allow them
	// for the duration of this test.
	prevAllowNonRoutable := config.OutgoingRequestsAllowNonRoutableIPs.GetBool()
	config.OutgoingRequestsAllowNonRoutableIPs.Set("true")
	t.Cleanup(func() {
		config.OutgoingRequestsAllowNonRoutableIPs.Set(prevAllowNonRoutable)
	})
	attachmentServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/empty.jpg" {
			return
		}
		_, _ = w.Write(exampleFile)
	}))
	t.Cleanup(attachmentServer.Close)

	trelloData[0].Prefs.BackgroundImage = attachmentServer.URL + "/testimage.jpg"
	trelloData[0].Lists[0].Cards[0].Attachments[0].URL = attachmentServer.URL + "/testimage.jpg"
	trelloData[0].Lists[1].Cards[2].Attachments[0].URL = attachmentServer.URL + "/empty.jpg"
	trelloData[0].Lists[1].Cards[3].Cover.Scaled[0].URL = attachmentServer.URL + "/empty.jpg"
	trelloData[0].Lists[1].Cards[4].Cover.Scaled[1].URL = attachmentServer.URL + "/largecover.jpg"

	expectedHierarchyOrg := map[string][]*models.ProjectWithTasksAndBuckets{
		"orgid": {
			{
				Project: models.Project{
					ID:    1,
					Title: "orgid",
				},
			},
			{
				Project: models.Project{
					ID:              2,
					ParentProjectID: models.Ptr(int64(1)),
					Title:           "TestBoard",
					Description:     "This is a description",
				},
				Buckets: []*models.Bucket{
					{
						ID:    1,
						Title: "Test Project 1",
					},
					{
						ID:    2,
						Title: "Test Project 2",
					},
				},
				Tasks: []*models.TaskWithComments{
					{
						Task: models.Task{
							Title: "Test Card 1",
							Description: "<p>Card Description <strong>bold</strong></p>\n<p>See <a href=\"https://example.org/docs\">https://example.org/docs</a></p>" +
								"<p><a href=\"https://vikunja.io/?a=1&amp;b=&#34;x&#34;\">Website &lt;docs&gt; &amp; more</a></p>\n",
							BucketID: 1,
							DueDate:  time1,
							Labels: []*models.Label{
								{
									Title:    "Label 1",
									HexColor: trelloColorMap["green"],
								},
								{
									Title:    "Label 2",
									HexColor: trelloColorMap["orange"],
								},
							},
							Attachments: []*models.TaskAttachment{
								{
									File: &files.File{
										Name: "Testimage.jpg",
										Mime: "image/jpg",
										Size: uint64(len(exampleFile)),
									},
								},
							},
						},
					},
					{
						Task: models.Task{
							Title: "Test Card 2",
							Description: `

<h2> Checkproject 1</h2>

<ul data-type="taskList">
<li data-checked="false" data-type="taskItem"><label><input type="checkbox"><span></span></label><div><p>Pending Task</p></div></li>
<li data-checked="true" data-type="taskItem"><label><input type="checkbox" checked="checked"><span></span></label><div><p>Completed Task</p></div></li></ul>

<h2> Checkproject &lt;2&gt; &amp; more</h2>

<ul data-type="taskList">
<li data-checked="false" data-type="taskItem"><label><input type="checkbox"><span></span></label><div><p>Pending Task</p></div></li>
<li data-checked="false" data-type="taskItem"><label><input type="checkbox"><span></span></label><div><p>Another &lt;b&gt;Pending&lt;/b&gt; &amp; Task</p></div></li></ul>`,
							BucketID: 1,
						},
					},
					{
						Task: models.Task{
							Title:    "Test Card 3",
							BucketID: 1,
						},
					},
					{
						Task: models.Task{
							Title:    "Test Card 4",
							BucketID: 1,
							Labels: []*models.Label{
								{
									Title:    "Label 2",
									HexColor: trelloColorMap["orange"],
								},
							},
						},
					},
					{
						Task: models.Task{
							Title:    "Test Card 5",
							BucketID: 2,
							Labels: []*models.Label{
								{
									Title:    "Label 3",
									HexColor: trelloColorMap["blue"],
								},
								{
									Title:    "Label 4",
									HexColor: trelloColorMap["green_dark"],
								},
								{
									Title:    "Label 5",
									HexColor: trelloColorMap["transparent"],
								},
							},
						},
					},
					{
						Task: models.Task{
							Title:    "Test Card 6",
							BucketID: 2,
							DueDate:  time1,
						},
					},
					{
						Task: models.Task{
							Title:    "Test Card 7",
							BucketID: 2,
							Attachments: []*models.TaskAttachment{
								{
									File: &files.File{
										Name: "empty.jpg",
										Mime: "image/jpg",
									},
								},
							},
						},
					},
					{
						Task: models.Task{
							Title:    "Test Card 8",
							BucketID: 2,
						},
					},
					{
						Task: models.Task{
							Title:    "Test Card 9",
							BucketID: 2,
							Attachments: []*models.TaskAttachment{
								{
									ID: 43,
									File: &files.File{
										Name: "largecover.jpg",
										Mime: "image/jpg",
										Size: uint64(len(exampleFile)),
									},
								},
							},
							CoverImageAttachmentID: 43,
						},
					},
				},
			},
			{
				Project: models.Project{
					ID:              3,
					ParentProjectID: models.Ptr(int64(1)),
					Title:           "TestBoard Archived",
					IsArchived:      true,
				},
				Buckets: []*models.Bucket{
					{
						ID:    3,
						Title: "Test Project 5",
					},
				},
				Tasks: []*models.TaskWithComments{
					{
						Task: models.Task{
							Title:    "Test Card 63423",
							BucketID: 3,
						},
					},
				},
			},
		},
		"orgid2": {
			{
				Project: models.Project{
					ID:    1,
					Title: "orgid2",
				},
			},
			{
				Project: models.Project{
					ID:              2,
					ParentProjectID: models.Ptr(int64(1)),
					Title:           "TestBoard 2",
				},
				Buckets: []*models.Bucket{
					{
						ID:    1,
						Title: "Test Project 4",
					},
				},
				Tasks: []*models.TaskWithComments{
					{
						Task: models.Task{
							Title:    "Test Card 634",
							BucketID: 1,
						},
					},
				},
			},
		},
		"Personal": {
			{
				Project: models.Project{
					ID:    1,
					Title: "Personal",
				},
			},
			{
				Project: models.Project{
					ID:              2,
					ParentProjectID: models.Ptr(int64(1)),
					Title:           "Personal Board",
				},
				Buckets: []*models.Bucket{
					{
						ID:    1,
						Title: "Test Project 6",
					},
				},
				Tasks: []*models.TaskWithComments{
					{
						Task: models.Task{
							Title:    "Test Card 5659",
							BucketID: 1,
						},
					},
				},
			},
		},
	}

	organizationMap := getTrelloOrganizationsWithBoards(trelloData)
	for organizationID, boards := range organizationMap {
		spool, err := migration.NewSpooledFiles(&user.User{ID: 1})
		require.NoError(t, err)
		t.Cleanup(func() { _ = spool.Close() })

		hierarchy, err := convertTrelloDataToVikunja(organizationID, boards, &trello.Client{}, nil, spool)

		require.NoError(t, err)
		assert.NotNil(t, hierarchy)
		if diff, equal := messagediff.PrettyDiff(hierarchy, expectedHierarchyOrg[organizationID]); !equal {
			t.Errorf("converted trello data = %v,\nwant %v,\ndiff: %v", hierarchy, expectedHierarchyOrg[organizationID], diff)
		}

		if organizationID == "orgid" {
			assert.Equal(t, exampleFile, readSpooledAttachment(t, spool, hierarchy[1].Tasks[0].Attachments[0]))
			assert.Equal(t, exampleFile, readSpooledAttachment(t, spool, hierarchy[1].Tasks[8].Attachments[0]))
			background, _, err := spool.OpenBackground(hierarchy[1])
			require.NoError(t, err)
			require.NotNil(t, background)
			content, err := io.ReadAll(background)
			require.NoError(t, err)
			require.NoError(t, background.Close())
			assert.Equal(t, exampleFile, content)
		}
	}
}

func readSpooledAttachment(t *testing.T, spool *migration.SpooledFiles, attachment *models.TaskAttachment) []byte {
	t.Helper()

	file, _, err := spool.OpenAttachment(attachment)
	require.NoError(t, err)
	require.NotNil(t, file)
	defer file.Close()

	content, err := io.ReadAll(file)
	require.NoError(t, err)
	return content
}

func TestCreateOrganizationMap(t *testing.T) {
	trelloData, _ := getTestBoard(t)

	organizationMap := getTrelloOrganizationsWithBoards(trelloData)
	expectedMap := map[string][]*trello.Board{
		"orgid": {
			trelloData[0],
			trelloData[2],
		},
		"orgid2": {
			trelloData[1],
		},
		"Personal": {
			trelloData[3],
		},
	}
	if diff, equal := messagediff.PrettyDiff(organizationMap, expectedMap); !equal {
		t.Errorf("converted organization map = %v,\nwant %v,\ndiff: %v", organizationMap, expectedMap, diff)
	}
}

func TestDownloadAttachmentDropsTokenOnRedirect(t *testing.T) {
	prevAllowNonRoutable := config.OutgoingRequestsAllowNonRoutableIPs.GetBool()
	config.OutgoingRequestsAllowNonRoutableIPs.Set("true")
	t.Cleanup(func() { config.OutgoingRequestsAllowNonRoutableIPs.Set(prevAllowNonRoutable) })

	var redirectedAuth string
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		redirectedAuth = r.Header.Get("Authorization")
		_, _ = w.Write([]byte("file"))
	}))
	t.Cleanup(target.Close)
	var originAuth string
	origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		originAuth = r.Header.Get("Authorization")
		http.Redirect(w, r, target.URL+"/file", http.StatusFound)
	}))
	t.Cleanup(origin.Close)

	spool, err := migration.NewSpooledFiles(&user.User{ID: 1})
	require.NoError(t, err)
	t.Cleanup(func() { _ = spool.Close() })

	attachment, err := downloadAttachment(spool, origin.URL, "secret-token", "file.txt", "text/plain")
	require.NoError(t, err)
	assert.Equal(t, "file", string(readSpooledAttachment(t, spool, attachment)))
	assert.Contains(t, originAuth, "secret-token")
	assert.Empty(t, redirectedAuth, "the oauth token must not follow a redirect")
}

func TestConvertTrelloBackgroundOverBudget(t *testing.T) {
	prevAllowNonRoutable := config.OutgoingRequestsAllowNonRoutableIPs.GetBool()
	config.OutgoingRequestsAllowNonRoutableIPs.Set("true")
	t.Cleanup(func() { config.OutgoingRequestsAllowNonRoutableIPs.Set(prevAllowNonRoutable) })
	prevMaxUserStorage := config.MigrationMaxUserStorage.GetString()
	config.MigrationMaxUserStorage.Set("1KB")
	t.Cleanup(func() { config.MigrationMaxUserStorage.Set(prevMaxUserStorage) })

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write(bytes.Repeat([]byte("x"), 2048))
	}))
	t.Cleanup(srv.Close)

	spool, err := migration.NewSpooledFiles(&user.User{ID: 1})
	require.NoError(t, err)
	t.Cleanup(func() { _ = spool.Close() })

	board := &trello.Board{Name: "board", Prefs: trello.BoardPrefs{BackgroundImage: srv.URL + "/background.jpg"}}
	_, err = convertTrelloDataToVikunja("org", []*trello.Board{board}, &trello.Client{}, nil, spool)
	var budget *migration.ErrImportBudgetExceeded
	require.ErrorAs(t, err, &budget)
}

func TestTrelloRetriesIncompleteCardPage(t *testing.T) {
	var pages []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "token", r.URL.Query().Get("token"))
		assert.Equal(t, "key", r.URL.Query().Get("key"))
		switch r.URL.Path {
		case "/boards/b/lists":
			_, _ = io.WriteString(w, `[{"id":"l"}]`)
		case "/boards/b/cards":
			pages = append(pages, r.URL.Query().Get("before"))
			switch len(pages) {
			case 1:
				_, _ = io.WriteString(w, `[{"id":"2","idList":"l"}]`)
			case 2:
				_, _ = io.WriteString(w, `[{"id":"1"`)
			case 3:
				_, _ = io.WriteString(w, `[{"id":"1","idList":"l","badges":{"attachments":1}}]`)
			default:
				_, _ = io.WriteString(w, "[]")
			}
		case "/cards/1/attachments":
			_, _ = io.WriteString(w, `[{"id":"a"}]`)
		default:
			t.Errorf("unexpected path %s", r.URL.Path)
		}
	}))
	t.Cleanup(srv.Close)
	client := trello.NewClient("key", "token")
	client.BaseURL = srv.URL
	client.Client = srv.Client()
	board := &trello.Board{ID: "b"}
	require.NoError(t, fillCardData(client, board))
	require.Equal(t, []string{"", "2", "2", "1"}, pages)
	require.Len(t, board.Lists, 1)
	require.Len(t, board.Lists[0].Cards, 2)
	require.Len(t, board.Lists[0].Cards[1].Attachments, 1)
}

func TestTrelloRejectsStalledCardPage(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, `[{"id":"one"}]`)
	}))
	t.Cleanup(srv.Close)
	client := trello.NewClient("key", "token")
	client.BaseURL = srv.URL
	client.Client = srv.Client()
	_, err := getBoardCards(client, "b")
	require.ErrorIs(t, err, errCardPagination)
}
