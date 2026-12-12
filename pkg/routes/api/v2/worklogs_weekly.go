// Vikunja is a to-do list application to facilitate your life.
// Copyright 2018-present Vikunja and contributors. All rights reserved.
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.

package apiv2

import (
	"bytes"
	"cmp"
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/models"
	"github.com/danielgtaylor/huma/v2"
	"github.com/xuri/excelize/v2"
)

func dailyWorklogsExportWeekly(ctx context.Context, in *dailyWorklogFilterInput) (*huma.StreamResponse, error) {
	a, filter, err := in.scope(ctx)
	if err != nil {
		return nil, err
	}
	filter.IncludeEmployeeNumbers = true
	s := db.NewSession()
	defer s.Close()
	rows, _, err := models.ListReadableWorklogs(s, a, filter)
	if err != nil {
		return nil, dailyWorklogError(err)
	}
	// Resolve titles only for tasks already admitted by the worklog permissions.
	titles := make(map[int64]string)
	for _, row := range rows {
		titles[row.TaskID] = ""
	}
	for ids := range slices.Chunk(slices.Collect(maps.Keys(titles)), 500) {
		tasks, err := models.GetTasksSimpleByIDs(s, ids)
		if err != nil {
			return nil, dailyWorklogError(err)
		}
		for _, task := range tasks {
			titles[task.ID] = task.Title
		}
	}
	// Release the database connection before serializing the report.
	if err := s.Commit(); err != nil {
		return nil, dailyWorklogError(err)
	}

	data, err := buildWeeklyWorklogWorkbook(rows, titles, filter.From, filter.To.AddDate(0, 0, -1))
	if err != nil {
		return nil, fmt.Errorf("build weekly work report: %w", err)
	}
	return worklogWorkbookResponse(data, "worklogs-weekly-"+in.FromDate+"-"+in.ToDate+".xlsx"), nil
}

type weeklyWorklogKey struct {
	monday time.Time
	user   int64
}

type weeklyWorklogTotal struct {
	minutes int64
	records int
}

func worklogWeekMonday(t time.Time) time.Time {
	t = t.UTC()
	day := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
	return day.AddDate(0, 0, -(int(day.Weekday())+6)%7)
}

func buildWeeklyWorklogWorkbook(rows []*models.Worklog, titles map[int64]string, from, to time.Time) (*bytes.Buffer, error) {
	const summarySheet = "周工时汇总"
	people := worklogWorkbookPeople(rows)
	byPerson := make(map[int64][]*models.Worklog, len(people))
	totals := make(map[weeklyWorklogKey]weeklyWorklogTotal)
	for _, row := range rows {
		byPerson[row.UserID] = append(byPerson[row.UserID], row)
		key := weeklyWorklogKey{worklogWeekMonday(row.WorkDate), row.UserID}
		total := totals[key]
		total.minutes += int64(row.Minutes)
		total.records++
		totals[key] = total
	}
	if len(totals)+2 > excelize.TotalRows {
		return nil, huma.Error400BadRequest("Too many worklogs; narrow the date range")
	}

	f := excelize.NewFile()
	defer func() { _ = f.Close() }()
	if err := f.SetSheetName("Sheet1", summarySheet); err != nil {
		return nil, err
	}
	style, err := newWorklogStyles(f)
	if err != nil {
		return nil, err
	}
	period := from.Format(time.DateOnly) + " 至 " + to.Format(time.DateOnly)
	if err := writeWeeklyWorklogSummary(f, summarySheet, period, style, people, totals, from, to); err != nil {
		return nil, err
	}
	usedTitles := map[string]bool{summarySheet: true, "history": true}
	nextSuffix := make(map[string]int)
	for _, id := range slices.Sorted(maps.Keys(byPerson)) {
		sheet := worklogWorksheetName(people[id], usedTitles, nextSuffix)
		if _, err := f.NewSheet(sheet); err != nil {
			return nil, err
		}
		if err := writeWeeklyWorklogPerson(f, sheet, "名字："+people[id]+" · "+period, style, byPerson[id], titles); err != nil {
			return nil, err
		}
	}
	return f.WriteToBuffer()
}

func writeWeeklyWorklogPerson(f *excelize.File, sheet, heading string, style worklogStyles, rows []*models.Worklog, titles map[int64]string) error {
	if len(rows)+2 > excelize.TotalRows {
		return huma.Error400BadRequest("Too many worklogs; narrow the date range")
	}
	detail, err := startWeeklyWorklogSheet(f, sheet, heading, style,
		[]string{"项目编号", "项目名称", "日期", "任务", "工时（小时）", "工作汇报"},
		[]float64{22, 30, 14, 38, 16, 68})
	if err != nil {
		return err
	}
	// Group by project even if two projects have the same name. Keep a stable
	// order for multiple entries made on the same work day.
	slices.SortFunc(rows, func(a, b *models.Worklog) int {
		return cmp.Or(cmp.Compare(a.ProjectTitle, b.ProjectTitle), cmp.Compare(a.ProjectID, b.ProjectID),
			a.WorkDate.Compare(b.WorkDate), a.Created.Compare(b.Created), cmp.Compare(a.ID, b.ID))
	})
	for i, row := range rows {
		// Text is written as literal cell data, never as a user-supplied formula.
		values := []any{
			worklogProjectIdentifierCell(style.text, row.ProjectIdentifier),
			worklogCell(style.text, cmp.Or(row.ProjectTitle, fmt.Sprintf("项目 #%d", row.ProjectID))),
			worklogCell(style.center, row.WorkDate.UTC().Format(time.DateOnly)),
			worklogCell(style.text, cmp.Or(titles[row.TaskID], fmt.Sprintf("任务 #%d", row.TaskID))),
			worklogCell(style.hours, float64(row.Minutes)/60), worklogCell(style.text, row.Comment),
		}
		lines := 0
		for line := range strings.SplitSeq(row.Comment, "\n") {
			lines += max(1, (utf8.RuneCountInString(line)+29)/30)
		}
		if err := detail.SetRow(fmt.Sprintf("A%d", i+3), values, excelize.RowOpts{Height: float64(min(240, max(24, lines*16)))}); err != nil {
			return err
		}
	}
	return detail.Flush()
}

func writeWeeklyWorklogSummary(f *excelize.File, sheet, period string, style worklogStyles, people map[int64]string, totals map[weeklyWorklogKey]weeklyWorklogTotal, from, to time.Time) error {
	summary, err := startWeeklyWorklogSheet(f, sheet, "周工时汇总 · "+period, style,
		[]string{"起始日期", "结束日期", "人员", "工时（小时）", "记录数"},
		[]float64{16, 16, 26, 17, 12})
	if err != nil {
		return err
	}
	keys := slices.SortedFunc(maps.Keys(totals), func(a, b weeklyWorklogKey) int {
		return cmp.Or(a.monday.Compare(b.monday), cmp.Compare(a.user, b.user))
	})
	for i, key := range keys {
		start, end := key.monday, key.monday.AddDate(0, 0, 6)
		if start.Before(from) {
			start = from
		}
		if end.After(to) {
			end = to
		}
		total := totals[key]
		values := []any{
			worklogCell(style.center, start.Format(time.DateOnly)), worklogCell(style.center, end.Format(time.DateOnly)),
			worklogCell(style.text, people[key.user]), worklogCell(style.hours, float64(total.minutes)/60),
			worklogCell(style.center, total.records),
		}
		if err := summary.SetRow(fmt.Sprintf("A%d", i+3), values, excelize.RowOpts{Height: 24}); err != nil {
			return err
		}
	}
	return summary.Flush()
}

func startWeeklyWorklogSheet(f *excelize.File, sheet, title string, style worklogStyles, labels []string, widths []float64) (*excelize.StreamWriter, error) {
	sw, err := f.NewStreamWriter(sheet)
	if err != nil {
		return nil, err
	}
	for i, width := range widths {
		if err := sw.SetColWidth(i+1, i+1, width); err != nil {
			return nil, err
		}
	}
	end, err := excelize.CoordinatesToCellName(len(labels), 1)
	if err != nil {
		return nil, err
	}
	headers := make([]any, len(labels))
	for i, label := range labels {
		headers[i] = worklogCell(style.header, label)
	}
	if err := errors.Join(sw.MergeCell("A1", end),
		sw.SetRow("A1", []any{worklogCell(style.title, title)}, excelize.RowOpts{Height: 34}),
		sw.SetRow("A2", headers, excelize.RowOpts{Height: 25})); err != nil {
		return nil, err
	}
	return sw, nil
}
