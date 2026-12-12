// Vikunja is a to-do list application to facilitate your life.
// Copyright 2018-present Vikunja and contributors. All rights reserved.
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.

package webtests

import (
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"testing"

	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/models"
	"code.vikunja.io/api/pkg/user"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/xuri/excelize/v2"
)

// Cross-project reports must apply each project's permissions independently:
// membership grants access to other authors' work on readable tasks only.
func TestHumaWorklogsAllProjects(t *testing.T) {
	e, err := setupTestEnv()
	require.NoError(t, err)

	// webtests provides testuser1 and testuser2 only. Load the existing
	// fixture owner of project 3 instead of referencing a nonexistent global.
	s := db.NewSession()
	ownerOfProject3, err := user.GetUserByID(s, 3)
	require.NoError(t, err)
	_, err = s.Exec("UPDATE users SET employee_number = ? WHERE id = ?", "00003", ownerOfProject3.ID)
	require.NoError(t, err)
	require.NoError(t, s.Commit())
	require.NoError(t, s.Close())

	create := func(token, body string) {
		t.Helper()
		rec := humaRequest(t, e, http.MethodPost, "/api/v2/worklogs", body, token, "")
		require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())
	}
	create(humaTokenFor(t, &testuser1), `{"project_id":1,"task_id":1,"work_date":"2026-10-19T00:00:00Z","minutes":60,"comment":"alpha"}`)
	create(humaTokenFor(t, ownerOfProject3), `{"project_id":3,"task_id":32,"work_date":"2026-10-19T00:00:00Z","minutes":45,"comment":"private-beta"}`)

	// Verify each author can read the record back before checking cross-project access.
	singleProject := humaRequest(t, e, http.MethodGet,
		"/api/v2/worklogs?project_id=1&user_id=0&task_id=0&from_date=2026-10-19&to_date=2026-10-19",
		"", humaTokenFor(t, &testuser1), "")
	require.Equal(t, http.StatusOK, singleProject.Code, singleProject.Body.String())
	require.Contains(t, singleProject.Body.String(), `"comment":"alpha"`,
		"new worklog was created but an explicit project query could not read it")
	projectThree := humaRequest(t, e, http.MethodGet,
		"/api/v2/worklogs?project_id=3&user_id=0&task_id=0&from_date=2026-10-19&to_date=2026-10-19",
		"", humaTokenFor(t, ownerOfProject3), "")
	require.Equal(t, http.StatusOK, projectThree.Code, projectThree.Body.String())
	require.Contains(t, projectThree.Body.String(), `"comment":"private-beta"`)

	query := "/api/v2/worklogs?project_id=0&user_id=0&task_id=0&from_date=2026-10-19&to_date=2026-10-19"
	owner := humaRequest(t, e, http.MethodGet, query, "", humaTokenFor(t, &testuser1), "")
	require.Equal(t, http.StatusOK, owner.Code, owner.Body.String())
	require.Contains(t, owner.Body.String(), `"project_id":1`, "all-project lookup lost an accessible project")
	assert.Contains(t, owner.Body.String(), `"project_title":`)

	// user2 has project 3 read permission but is not its administrator.
	reader := humaRequest(t, e, http.MethodGet, query, "", humaTokenFor(t, &testuser2), "")
	require.Equal(t, http.StatusOK, reader.Code, reader.Body.String())
	assert.Contains(t, reader.Body.String(), "private-beta")
	assert.NotContains(t, reader.Body.String(), `"project_id":1`)

	people := humaRequest(t, e, http.MethodGet,
		"/api/v2/worklogs/people?project_id=0&from_date=2026-10-19&to_date=2026-10-19",
		"", humaTokenFor(t, &testuser2), "")
	require.Equal(t, http.StatusOK, people.Code, people.Body.String())
	var authors struct {
		Items []models.WorklogPerson `json:"items"`
	}
	require.NoError(t, json.Unmarshal(people.Body.Bytes(), &authors))
	require.Len(t, authors.Items, 1)
	assert.Equal(t, "user3", authors.Items[0].Username)
	assert.NotContains(t, people.Body.String(), "minutes")

	csv := humaRequest(t, e, http.MethodGet,
		"/api/v2/worklogs/export?project_id=0&user_id=0&task_id=0&from_date=2026-10-19&to_date=2026-10-19",
		"", humaTokenFor(t, &testuser1), "")
	require.Equal(t, http.StatusOK, csv.Code, csv.Body.String())
	assert.Contains(t, csv.Body.String(), "date,project,project_id,username,user_id,task_id,minutes,hours,comment")

	xlsx := humaRequest(t, e, http.MethodGet,
		"/api/v2/worklogs/export-xlsx?project_id=0&from_date=2026-10-19&to_date=2026-10-19",
		"", humaTokenFor(t, &testuser2), "")
	require.Equal(t, http.StatusOK, xlsx.Code)
	assert.Equal(t, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", xlsx.Header().Get("Content-Type"))
	workbook, err := excelize.OpenReader(xlsx.Body)
	require.NoError(t, err)
	defer func() { require.NoError(t, workbook.Close()) }()
	person := ownerOfProject3.GetName() + "（00003）"
	assert.Equal(t, []string{"目录", person}, workbook.GetSheetList())
	heading, err := workbook.GetCellValue(person, "AE1")
	require.NoError(t, err)
	assert.Equal(t, "名字："+person, heading)
	projects, err := workbook.GetRows("目录")
	require.NoError(t, err)
	require.Len(t, projects, 3, "only one project is visible to the reader")
	assert.Equal(t, person, projects[1][3])
	assert.Equal(t, []string{"1", "TEST3", "Test3", "0.75"}, projects[2])

	// Filtering by person still returns only that person's readable work.
	forced := humaRequest(t, e, http.MethodGet,
		"/api/v2/worklogs/summary?project_id=0&user_id=3&task_id=0&from_date=2026-10-19&to_date=2026-10-19",
		"", humaTokenFor(t, &testuser2), "")
	require.Equal(t, http.StatusOK, forced.Code, forced.Body.String())
	var filtered struct {
		TotalMinutes int `json:"total_minutes"`
		RecordCount  int `json:"record_count"`
		Days         []struct {
			ProjectID int `json:"project_id"`
			UserID    int `json:"user_id"`
			Minutes   int `json:"minutes"`
		} `json:"days"`
	}
	require.NoError(t, json.Unmarshal(forced.Body.Bytes(), &filtered))
	assert.Equal(t, 45, filtered.TotalMinutes)
	assert.Equal(t, 1, filtered.RecordCount)
	require.Len(t, filtered.Days, 1)
	assert.Equal(t, 3, filtered.Days[0].ProjectID)
	assert.Equal(t, 3, filtered.Days[0].UserID)
	assert.Equal(t, 45, filtered.Days[0].Minutes)
}

func TestHumaWorklogsPagination(t *testing.T) {
	e, err := setupTestEnv()
	require.NoError(t, err)
	s := db.NewSession()
	author, err := user.GetUserByID(s, 3)
	require.NoError(t, err)
	require.NoError(t, s.Close())

	create := func(token string, projectID, taskID, day, minutes int) int64 {
		t.Helper()
		body := fmt.Sprintf(`{"project_id":%d,"task_id":%d,"work_date":"2026-10-%02dT00:00:00Z","minutes":%d}`, projectID, taskID, day, minutes)
		res := humaRequest(t, e, http.MethodPost, "/api/v2/worklogs", body, token, "")
		require.Equal(t, http.StatusCreated, res.Code, res.Body.String())
		var worklog models.Worklog
		require.NoError(t, json.Unmarshal(res.Body.Bytes(), &worklog))
		return worklog.ID
	}

	authorToken, readerToken := humaTokenFor(t, author), humaTokenFor(t, &testuser2)
	later := create(authorToken, 3, 32, 20, 30)
	first := create(authorToken, 3, 32, 19, 45)
	second := create(readerToken, 3, 32, 19, 60)
	create(humaTokenFor(t, &testuser1), 1, 1, 19, 90) // Same date, inaccessible project.
	create(authorToken, 3, 32, 18, 120)               // Same author, outside the range.

	checkPage := func(query string, page, total, totalPages int, ids ...int64) {
		t.Helper()
		path := fmt.Sprintf("/api/v2/worklogs?project_id=0&from_date=2026-10-19&to_date=2026-10-20&per_page=2&page=%d%s", page, query)
		res := humaRequest(t, e, http.MethodGet, path, "", readerToken, "")
		require.Equal(t, http.StatusOK, res.Code, res.Body.String())
		var response struct {
			Items      []models.Worklog `json:"items"`
			Total      int              `json:"total"`
			TotalPages int              `json:"total_pages"`
		}
		require.NoError(t, json.Unmarshal(res.Body.Bytes(), &response))
		assert.Equal(t, total, response.Total)
		assert.Equal(t, totalPages, response.TotalPages)
		require.NotNil(t, response.Items)
		require.Len(t, response.Items, len(ids))
		for i, id := range ids {
			assert.Equal(t, id, response.Items[i].ID)
			assert.Equal(t, "Test3", response.Items[i].ProjectTitle)
			assert.NotEmpty(t, response.Items[i].Username)
		}
	}

	checkPage("", 1, 3, 2, first, second)
	checkPage("", 2, 3, 2, later)
	checkPage("", 3, 3, 2)
	checkPage("&user_id=3&task_id=32", 1, 2, 1, first, later)

	// Consecutive worklogs by one person on the same project/day group once
	// without losing the number of source records.
	create(authorToken, 3, 32, 19, 15)
	sum := humaRequest(t, e, http.MethodGet, "/api/v2/worklogs/summary?project_id=0&from_date=2026-10-19&to_date=2026-10-19", "", readerToken, "")
	require.Equal(t, http.StatusOK, sum.Code, sum.Body.String())
	var report struct {
		Days         []models.WorklogDay `json:"days"`
		TotalMinutes int                 `json:"total_minutes"`
		RecordCount  int                 `json:"record_count"`
	}
	require.NoError(t, json.Unmarshal(sum.Body.Bytes(), &report))
	assert.Equal(t, 3, report.RecordCount)
	assert.Equal(t, 120, report.TotalMinutes)
	require.Len(t, report.Days, 2)
	assert.Equal(t, "2026-10-19", report.Days[1].WorkDate)
	assert.Equal(t, int64(3), report.Days[1].UserID)
	assert.Equal(t, 60, report.Days[1].Minutes)

}

func TestHumaWorklogsSharedTaskAndHistory(t *testing.T) {
	e, err := setupTestEnv()
	require.NoError(t, err)
	s := db.NewSession()
	author, err := user.GetUserByID(s, 3)
	require.NoError(t, err)
	admin, err := user.GetUserByID(s, 4)
	require.NoError(t, err)
	require.NoError(t, s.Commit())
	require.NoError(t, s.Close())

	// User 2 will have access to project 3 only through the read-only team grant.
	s = db.NewSession()
	_, err = s.Exec("DELETE FROM users_projects WHERE user_id = ? AND project_id = ?", 2, 3)
	require.NoError(t, err)
	_, err = s.ID(admin.ID).Cols("is_admin").Update(&user.User{IsAdmin: true})
	require.NoError(t, err)
	require.NoError(t, s.Commit())
	require.NoError(t, s.Close())

	authorToken, readerToken := humaTokenFor(t, author), humaTokenFor(t, &testuser2)
	// Reuse this token after granting and revoking admin; the edit decision must come from the DB.
	adminToken := humaTokenFor(t, admin)
	request := func(token, method, path, body string, status int) string {
		t.Helper()
		rec := humaRequest(t, e, method, "/api/v2/worklogs"+path, body, token, "")
		require.Equal(t, status, rec.Code, rec.Body.String())
		return rec.Body.String()
	}
	initial := `{"project_id":3,"task_id":32,"work_date":"2026-10-19T00:00:00Z","minutes":45,"comment":"original-note"}`
	var w models.Worklog
	require.NoError(t, json.Unmarshal([]byte(request(authorToken, http.MethodPost, "", initial, http.StatusCreated)), &w))
	require.Positive(t, w.ID)
	entry := fmt.Sprintf("/%d", w.ID)
	query := "?project_id=3&task_id=32&from_date=2026-10-19&to_date=2026-10-20"
	list := request(readerToken, http.MethodGet, query, "", http.StatusOK)
	assert.Contains(t, list, "original-note")
	assert.Contains(t, list, `"can_edit":false`)
	assert.Contains(t, request(readerToken, http.MethodGet, "/summary"+query, "", http.StatusOK), `"total_minutes":45`)
	assert.Contains(t, request(readerToken, http.MethodGet, "/export"+query, "", http.StatusOK), "original-note")
	assert.Contains(t, request(readerToken, http.MethodGet, "/export-summary"+query, "", http.StatusOK), "user3,3,45")
	assert.Contains(t, request(readerToken, http.MethodGet, entry+"/history", "", http.StatusOK), `"total":0`)

	authorEdit := `{"project_id":3,"task_id":32,"work_date":"2026-10-19T00:00:00Z","minutes":60,"comment":"original-note"}`
	request(readerToken, http.MethodPut, entry, authorEdit, http.StatusForbidden)
	request(authorToken, http.MethodPut, entry, authorEdit, http.StatusOK)
	request(authorToken, http.MethodPut, entry, authorEdit, http.StatusOK) // no-op, no new revision
	adminEdit := `{"id":99999,"user_id":4,"can_edit":false,"project_id":99999,"task_id":32,"work_date":"2026-10-20T00:00:00Z","minutes":90,"comment":"corrected-note"}`
	updated := request(adminToken, http.MethodPut, entry, adminEdit, http.StatusOK)
	require.NoError(t, json.Unmarshal([]byte(updated), &w))
	assert.EqualValues(t, 3, w.UserID)
	assert.EqualValues(t, 3, w.ProjectID)
	assert.Contains(t, request(adminToken, http.MethodGet, query, "", http.StatusOK), `"can_edit":true`)
	request(adminToken, http.MethodDelete, entry, "", http.StatusForbidden)
	request(authorToken, http.MethodPut, entry, `{"project_id":3,"task_id":1,"work_date":"2026-10-20T00:00:00Z","minutes":90}`, http.StatusBadRequest)

	var history struct {
		Total int                      `json:"total"`
		Items []models.WorklogRevision `json:"items"`
	}
	require.NoError(t, json.Unmarshal([]byte(request(readerToken, http.MethodGet, entry+"/history?per_page=1", "", http.StatusOK)), &history))
	assert.Equal(t, 2, history.Total)
	require.Len(t, history.Items, 1)
	edit := history.Items[0]
	assert.EqualValues(t, admin.ID, edit.EditorID)
	assert.Equal(t, admin.Username, edit.EditorUsername)
	assert.False(t, edit.Created.IsZero())
	assert.Equal(t, 60, edit.PreviousMinutes)
	assert.Equal(t, 90, edit.Minutes)
	assert.Equal(t, "2026-10-19", edit.PreviousWorkDate.Format("2006-01-02"))
	assert.Equal(t, "2026-10-20", edit.WorkDate.Format("2006-01-02"))
	assert.Equal(t, "original-note", edit.PreviousComment)
	assert.Equal(t, "corrected-note", edit.Comment)
	require.NoError(t, json.Unmarshal([]byte(request(readerToken, http.MethodGet, entry+"/history?per_page=1&page=2", "", http.StatusOK)), &history))
	require.Len(t, history.Items, 1)
	assert.EqualValues(t, author.ID, history.Items[0].EditorID)
	assert.Equal(t, 45, history.Items[0].PreviousMinutes)

	// On 64-bit hosts this valid page number would wrap the old offset
	// calculation to zero with four items per page (or go negative with two).
	largePage := math.MaxInt/2 + 2
	for _, endpoint := range []string{query + "&", entry + "/history?"} {
		for _, perPage := range []int{2, 4} {
			path := fmt.Sprintf("%spage=%d&per_page=%d", endpoint, largePage, perPage)
			var result struct {
				Total int               `json:"total"`
				Items []json.RawMessage `json:"items"`
			}
			require.NoError(t, json.Unmarshal([]byte(request(readerToken, http.MethodGet, path, "", http.StatusOK)), &result))
			assert.Positive(t, result.Total)
			assert.NotNil(t, result.Items)
			assert.Empty(t, result.Items)
		}
	}

	// Move the task into a private project: former teammates must not get its
	// notes, totals, CSV or edit history from historical project attribution.
	s = db.NewSession()
	_, err = s.ID(admin.ID).Cols("is_admin").Update(&user.User{IsAdmin: false})
	require.NoError(t, err)
	_, err = s.ID(32).Cols("project_id", "index").Update(&models.Task{ProjectID: 1, Index: 10000})
	require.NoError(t, err)
	require.NoError(t, s.Commit())
	require.NoError(t, s.Close())

	request(readerToken, http.MethodGet, query, "", http.StatusForbidden)
	request(readerToken, http.MethodGet, entry+"/history", "", http.StatusForbidden)
	request(adminToken, http.MethodPut, entry, authorEdit, http.StatusForbidden)
	oldProject := "?project_id=3&from_date=2026-10-19&to_date=2026-10-20"
	projectPage := request(readerToken, http.MethodGet, oldProject, "", http.StatusOK)
	assert.Contains(t, projectPage, `"total":0`)
	assert.Contains(t, projectPage, `"items":[]`)
	assert.Contains(t, request(readerToken, http.MethodGet, "/summary"+oldProject, "", http.StatusOK), `"total_minutes":0`)
	assert.Contains(t, request(readerToken, http.MethodGet, "/people"+oldProject, "", http.StatusOK), `"items":[]`)
	assert.NotContains(t, request(readerToken, http.MethodGet, "/export"+oldProject, "", http.StatusOK), "corrected-note")
	assert.Contains(t, request(humaTokenFor(t, &testuser1), http.MethodGet,
		"?project_id=1&task_id=32&from_date=2026-10-19&to_date=2026-10-20", "", http.StatusOK), "corrected-note")
}

func TestHumaWorklogsWeeklyReport(t *testing.T) {
	e, err := setupTestEnv()
	require.NoError(t, err)
	s := db.NewSession()
	author, err := user.GetUserByID(s, 3)
	require.NoError(t, err)
	task, err := models.GetTaskByIDSimple(s, 32)
	require.NoError(t, err)
	_, err = s.Exec("UPDATE users SET employee_number = ? WHERE id = ?", "00003", author.ID)
	require.NoError(t, err)
	require.NoError(t, s.Commit())
	require.NoError(t, s.Close())

	create := func(token string, project, taskID int, day string, minutes int, note string) {
		t.Helper()
		body := fmt.Sprintf(`{"project_id":%d,"task_id":%d,"work_date":"%sT00:00:00Z","minutes":%d,"comment":%q}`, project, taskID, day, minutes, note)
		res := humaRequest(t, e, http.MethodPost, "/api/v2/worklogs", body, token, "")
		require.Equal(t, http.StatusCreated, res.Code, res.Body.String())
	}
	authorToken, readerToken := humaTokenFor(t, author), humaTokenFor(t, &testuser2)
	create(authorToken, 3, 32, "2026-10-17", 90, "before range")
	create(authorToken, 3, 32, "2026-10-18", 30, "周日汇报")
	create(authorToken, 3, 32, "2026-10-19", 45, "=周一汇报")
	create(authorToken, 3, 32, "2026-10-19", 15, "第二条周一汇报")
	create(authorToken, 3, 32, "2026-10-20", 90, "after range")
	create(humaTokenFor(t, &testuser1), 1, 1, "2026-10-19", 60, "unreadable project")

	query := "&from_date=2026-10-18&to_date=2026-10-19"
	url := "/api/v2/worklogs/export-weekly?project_id="
	forbidden := humaRequest(t, e, http.MethodGet, url+"1"+query, "", readerToken, "")
	require.Equal(t, http.StatusForbidden, forbidden.Code)
	response := humaRequest(t, e, http.MethodGet, url+"0"+query, "", readerToken, "")
	require.Equal(t, http.StatusOK, response.Code)
	assert.Equal(t, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", response.Header().Get("Content-Type"))

	f, err := excelize.OpenReader(response.Body)
	require.NoError(t, err)
	defer func() { require.NoError(t, f.Close()) }()
	person := author.GetName() + "（00003）"
	assert.Equal(t, []string{"周工时汇总", person}, f.GetSheetList())
	summary, err := f.GetRows("周工时汇总")
	require.NoError(t, err)
	require.Len(t, summary, 4)
	assert.Equal(t, []string{"2026-10-18", "2026-10-18", person, "0.50", "1"}, summary[2])
	assert.Equal(t, []string{"2026-10-19", "2026-10-19", person, "1.00", "2"}, summary[3])
	details, err := f.GetRows(person)
	require.NoError(t, err)
	require.Len(t, details, 5)
	assert.Equal(t, []string{"TEST3", "Test3", "2026-10-19", task.Title, "0.75", "=周一汇报"}, details[3])
	formula, err := f.GetCellFormula(person, "F4")
	require.NoError(t, err)
	assert.Empty(t, formula, "notes must be literal text")
}
