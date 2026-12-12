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
	"testing"
	"time"

	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHumaProjectWorklogBudget(t *testing.T) {
	e, err := setupTestEnv()
	require.NoError(t, err)
	s := db.NewSession()
	defer s.Close()

	parent := &models.Project{Title: "Shared project"}
	require.NoError(t, models.CreateProject(s, parent, &testuser1, false, false))
	child := &models.Project{Title: "Child project", ParentProjectID: &parent.ID}
	require.NoError(t, models.CreateProject(s, child, &testuser1, false, false))
	private := &models.Project{Title: "Private project"}
	require.NoError(t, models.CreateProject(s, private, &testuser1, false, false))
	_, err = s.Insert(&models.ProjectUser{ProjectID: parent.ID, UserID: testuser2.ID, Permission: models.PermissionRead})
	require.NoError(t, err)

	// A moved task keeps its old worklog attribution but not its old audience.
	seed := func(taskProject, historicalProject, index int64, minutes int) {
		t.Helper()
		task := &models.Task{Title: "Budget task", ProjectID: taskProject, Index: index}
		_, err := s.Insert(task)
		require.NoError(t, err)
		_, err = s.Insert(&models.Worklog{
			UserID: testuser1.ID, ProjectID: historicalProject, TaskID: task.ID,
			WorkDate: time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC), Minutes: minutes,
		})
		require.NoError(t, err)
	}
	seed(parent.ID, parent.ID, 1, 30)
	seed(private.ID, parent.ID, 1, 80)
	seed(child.ID, child.ID, 1, 45)
	require.NoError(t, s.Commit())

	owner, reader := humaTokenFor(t, &testuser1), humaTokenFor(t, &testuser2)
	path := func(id int64) string { return fmt.Sprintf("/api/v2/projects/%d/worklog-budget", id) }
	read := func(id int64, token string, budget, logged int64) {
		t.Helper()
		rec := humaRequest(t, e, http.MethodGet, path(id), "", token, "")
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		var body models.ProjectWorklogBudget
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
		assert.Equal(t, models.ProjectWorklogBudget{BudgetMinutes: budget, LoggedMinutes: logged}, body)
	}
	write := func(id int64, payload, token string, status int) {
		t.Helper()
		rec := humaRequest(t, e, http.MethodPut, path(id), payload, token, "")
		require.Equal(t, status, rec.Code, rec.Body.String())
	}

	read(parent.ID, owner, 0, 110)
	read(parent.ID, reader, 0, 30)
	read(child.ID, reader, 0, 45) // inherited project read permission
	read(private.ID, owner, 0, 0)
	assert.Equal(t, http.StatusForbidden, humaRequest(t, e, http.MethodGet, path(private.ID), "", reader, "").Code)
	assert.Equal(t, http.StatusUnauthorized, humaRequest(t, e, http.MethodGet, path(parent.ID), "", "", "").Code)
	write(parent.ID, `{"budget_minutes":60}`, reader, http.StatusForbidden)
	write(parent.ID, `{"budget_minutes":-1}`, owner, http.StatusUnprocessableEntity)
	write(parent.ID, `{"budget_minutes":60000001}`, owner, http.StatusUnprocessableEntity)
	write(parent.ID, `{"budget_minutes":60}`, owner, http.StatusNoContent)
	write(parent.ID, `{}`, owner, http.StatusUnprocessableEntity)
	read(parent.ID, owner, 60, 110)
	read(parent.ID, reader, 60, 30)

	// A regular project edit leaves the independent time budget untouched.
	projectPath := fmt.Sprintf("/api/v2/projects/%d", parent.ID)
	response := humaRequest(t, e, http.MethodPatch, projectPath, `{"title":"Renamed project"}`, owner, "")
	require.Equal(t, http.StatusOK, response.Code, response.Body.String())
	read(parent.ID, owner, 60, 110)
	write(parent.ID, `{"budget_minutes":0}`, owner, http.StatusNoContent)
	read(parent.ID, owner, 0, 110)
	response = humaRequest(t, e, http.MethodPatch, projectPath, `{"is_archived":true}`, owner, "")
	require.Equal(t, http.StatusOK, response.Code, response.Body.String())
	write(parent.ID, `{"budget_minutes":60}`, owner, http.StatusPreconditionFailed)
	read(parent.ID, owner, 0, 110)
}
