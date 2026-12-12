// Vikunja is a to-do list application to facilitate your life.
// Copyright 2018-present Vikunja and contributors. All rights reserved.
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.

package migration

import (
	"testing"

	"code.vikunja.io/api/pkg/db"
	"github.com/stretchr/testify/require"
)

type projectBeforeWorklogBudget struct {
	ID    int64  `xorm:"pk"`
	Title string `xorm:"varchar(250) not null unique"`
}

func (projectBeforeWorklogBudget) TableName() string { return "projects" }

func TestAddProjectWorklogBudget(t *testing.T) {
	x, err := db.CreateTestEngine()
	require.NoError(t, err)
	old := projectBeforeWorklogBudget{}
	require.NoError(t, x.DropTables(old))
	t.Cleanup(func() { require.NoError(t, x.DropTables(old)) })
	require.NoError(t, x.Sync2(old))
	_, err = x.Insert(&projectBeforeWorklogBudget{ID: 1, Title: "Original project"})
	require.NoError(t, err)
	require.NoError(t, addProjectWorklogBudget(x))
	require.NoError(t, addProjectWorklogBudget(x), "migration can be retried")

	found, err := x.ID(1).Get(&old)
	require.NoError(t, err)
	require.True(t, found)
	require.Equal(t, "Original project", old.Title)
	_, err = x.Insert(&projectBeforeWorklogBudget{ID: 2, Title: old.Title})
	require.Error(t, err, "existing indexes must be preserved")

	var budget projects20261211131111
	found, err = x.Where("id = ?", 1).Get(&budget)
	require.NoError(t, err)
	require.True(t, found)
	require.Zero(t, budget.WorklogBudgetMinutes, "existing project starts without a budget")
}
