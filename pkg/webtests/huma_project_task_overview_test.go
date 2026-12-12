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
	"net/http"
	"net/url"
	"testing"
	"time"

	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHumaProjectTaskOverview(t *testing.T) {
	e, err := setupTestEnv()
	require.NoError(t, err)
	s := db.NewSession()
	defer s.Close()
	project := &models.Project{Title: "Progress test"}
	require.NoError(t, models.CreateProject(s, project, &testuser1, false, false))
	now := time.Now().UTC().Truncate(time.Second)
	for i, task := range []models.Task{
		{Title: "Unscheduled"},
		{Title: "Overdue", DueDate: now.AddDate(0, 0, -1)},
		{Title: "Soon", DueDate: now.AddDate(0, 0, 1)},
		{Title: "Later", DueDate: now.AddDate(0, 0, 8)},
		{Title: "Finished expired", Done: true, DueDate: now.AddDate(0, 0, -1)},
		{Title: "Finished upcoming", Done: true, DueDate: now.AddDate(0, 0, 1)},
	} {
		task.ProjectID, task.Index = project.ID, int64(i+1)
		_, err := s.Insert(&task)
		require.NoError(t, err)
	}
	// The task views already exclude trashed tasks. The raw SQL counters
	// must match them, including the status and due-date breakdown.
	for _, index := range []int{2, 3, 5} {
		task := &models.Task{ProjectID: project.ID, Index: int64(index + 10), Title: "Trashed"}
		task.Done = index == 5
		task.DueDate = now.AddDate(0, 0, index-3)
		if index == 3 {
			task.DueDate = now.AddDate(0, 0, 1)
		}
		_, err := s.Insert(task)
		require.NoError(t, err)
		affected, err := s.ID(task.ID).Delete(&models.Task{})
		require.NoError(t, err)
		require.EqualValues(t, 1, affected)
	}
	require.NoError(t, s.Commit())
	path := fmt.Sprintf("/api/v2/projects/%d/tasks", project.ID)
	token := humaTokenFor(t, &testuser1)
	rec := humaRequest(t, e, http.MethodGet, path+"/overview", "", token, "")
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var overview models.ProjectTaskOverview
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &overview))
	assert.Equal(t, int64(6), overview.Total)
	assert.Equal(t, int64(2), overview.Done)
	assert.Equal(t, int64(1), overview.Overdue)
	assert.Equal(t, int64(1), overview.DueSoon)
	asOf, before := overview.AsOf.Format(time.RFC3339), overview.DueBefore.Format(time.RFC3339)
	for _, tc := range []struct {
		filter string
		want   int64
	}{
		{"", overview.Total},
		{"done = true", overview.Done},
		{"done = false && due_date > 0001-01-01 && due_date < '" + asOf + "'", overview.Overdue},
		{"done = false && due_date >= '" + asOf + "' && due_date < '" + before + "'", overview.DueSoon},
	} {
		t.Run(tc.filter, func(t *testing.T) {
			rec := humaRequest(t, e, http.MethodGet, path+"?per_page=1&sort_by=due_date&sort_by=id&filter_timezone=UTC&filter="+url.QueryEscape(tc.filter), "", token, "")
			require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
			var tasks struct {
				Total int64 `json:"total"`
			}
			require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &tasks))
			assert.Equal(t, tc.want, tasks.Total)
		})
	}
	const bulkPath = "/api/v2/projects/task-overviews"
	bulk := func(auth string) models.ProjectTaskDirectoryOverview {
		response := humaRequest(t, e, http.MethodGet, bulkPath, "", auth, "")
		require.Equal(t, http.StatusOK, response.Code, response.Body.String())
		var result models.ProjectTaskDirectoryOverview
		require.NoError(t, json.Unmarshal(response.Body.Bytes(), &result))
		return result
	}
	mine := bulk(token)
	assert.Contains(t, mine.Items, models.ProjectTaskOverviewRow{ProjectID: project.ID, ProjectTaskCounts: models.ProjectTaskCounts{
		Total: overview.Total, Done: overview.Done, Overdue: overview.Overdue, DueSoon: overview.DueSoon,
	}})
	for _, row := range bulk(humaTokenFor(t, &testuser2)).Items {
		assert.NotEqual(t, project.ID, row.ProjectID, "inaccessible project counts must not be disclosed")
	}
	assert.Equal(t, http.StatusUnauthorized, humaRequest(t, e, http.MethodGet, bulkPath, "", "", "").Code)

	rec = humaRequest(t, e, http.MethodGet, path+"/overview", "", humaTokenFor(t, &testuser2), "")
	assert.Equal(t, http.StatusForbidden, rec.Code, rec.Body.String())
}
