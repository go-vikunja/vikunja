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
	"unicode"
	"unicode/utf16"

	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/models"
	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humaecho"
	"github.com/xuri/excelize/v2"
)

const worklogXLSXContentType = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"

func dailyWorklogsExportXLSX(ctx context.Context, in *dailyWorklogFilterInput) (*huma.StreamResponse, error) {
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
	if err := s.Commit(); err != nil {
		return nil, dailyWorklogError(err)
	}
	data, err := buildWorklogWorkbook(rows, filter.From)
	if err != nil {
		return nil, fmt.Errorf("build worklog workbook: %w", err)
	}
	return worklogWorkbookResponse(data, "worklogs-"+in.FromDate+"-"+in.ToDate+".xlsx"), nil
}

func worklogWorkbookResponse(data *bytes.Buffer, filename string) *huma.StreamResponse {
	return &huma.StreamResponse{Body: func(hctx huma.Context) {
		c := humaecho.Unwrap(hctx)
		w := (*c).Response()
		w.Header().Set("Content-Type", worklogXLSXContentType)
		w.Header().Set("Content-Disposition", "attachment; filename="+filename)
		w.Header().Set("Cache-Control", "private, no-store")
		_, _ = w.Write(data.Bytes())
	}}
}

type worklogSheetKey struct {
	year   int
	month  time.Month
	person int64
}

type worklogSheet struct {
	title, name string
	projects    map[int64]*worklogProjectDays
}

type worklogProjectDays struct {
	days  [31]int64
	total int64
	row   int
}

type worklogProjectLabel struct {
	title, identifier string
}

func worklogWorkbookPerson(row *models.Worklog) string {
	name := cmp.Or(strings.TrimSpace(row.PersonName), strings.TrimSpace(row.Username), "未知人员")
	if number := strings.TrimSpace(row.PersonEmployeeNumber); number != "" {
		return name + "（" + number + "）"
	}
	return name
}

// Use any authorized occurrence of a person's employee number consistently
// throughout the workbook, even when another project's row came first.
func worklogWorkbookPeople(rows []*models.Worklog) map[int64]string {
	people := make(map[int64]string)
	for _, row := range rows {
		if people[row.UserID] == "" || strings.TrimSpace(row.PersonEmployeeNumber) != "" {
			people[row.UserID] = worklogWorkbookPerson(row)
		}
	}
	return people
}

var worklogSheetNameReplacer = strings.NewReplacer(
	":", "：", "\\", "＼", "/", "／", "?", "？", "*", "＊", "[", "［", "]", "］",
)

func truncateWorksheetName(name string, maxUnits int) string {
	for i, r := range name {
		maxUnits -= utf16.RuneLen(r)
		if maxUnits < 0 {
			return name[:i]
		}
	}
	return name
}

func worklogWorksheetName(label string, used map[string]bool, nextSuffix map[string]int) string {
	label = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, worklogSheetNameReplacer.Replace(label))
	label = strings.TrimFunc(label, func(r rune) bool { return r == '\'' || unicode.IsSpace(r) })
	label = cmp.Or(label, "无工时")
	base := strings.TrimRight(truncateWorksheetName(label, 31), " '")
	key := strings.ToLower(base)
	if !used[key] {
		used[key] = true
		return base
	}
	for n := max(2, nextSuffix[key]); ; n++ {
		suffix := fmt.Sprintf("（%d）", n)
		title := strings.TrimRight(truncateWorksheetName(label, 31-utf16StringLength(suffix)), " '") + suffix
		titleKey := strings.ToLower(title)
		if !used[titleKey] {
			used[titleKey] = true
			nextSuffix[key] = n + 1
			return title
		}
	}
}

func utf16StringLength(value string) int {
	units := 0
	for _, r := range value {
		units += utf16.RuneLen(r)
	}
	return units
}

func buildWorklogWorkbook(rows []*models.Worklog, start time.Time) (*bytes.Buffer, error) {
	groups := make(map[worklogSheetKey]*worklogSheet)
	projects := make(map[int64]worklogProjectLabel)
	people := worklogWorkbookPeople(rows)
	for _, record := range rows {
		date := record.WorkDate.UTC()
		key := worklogSheetKey{date.Year(), date.Month(), record.UserID}
		group := groups[key]
		if group == nil {
			group = &worklogSheet{projects: make(map[int64]*worklogProjectDays)}
			groups[key] = group
		}
		days := group.projects[record.ProjectID]
		if days == nil {
			days = &worklogProjectDays{}
			group.projects[record.ProjectID] = days
		}
		days.days[date.Day()-1] += int64(record.Minutes)
		days.total += int64(record.Minutes)
		projects[record.ProjectID] = worklogProjectLabel{
			title:      cmp.Or(record.ProjectTitle, fmt.Sprintf("项目 #%d", record.ProjectID)),
			identifier: record.ProjectIdentifier,
		}
	}
	if len(groups) == 0 {
		groups[worklogSheetKey{start.Year(), start.Month(), 0}] = &worklogSheet{}
	}
	if len(groups)+3 > excelize.MaxColumns || len(projects)+2 > excelize.TotalRows {
		return nil, fmt.Errorf("too many people, months or projects; narrow the export filters")
	}

	keys := slices.SortedFunc(maps.Keys(groups), func(a, b worklogSheetKey) int {
		return cmp.Or(cmp.Compare(a.year, b.year), cmp.Compare(a.month, b.month), cmp.Compare(a.person, b.person))
	})
	ids := slices.Sorted(maps.Keys(projects))

	f := excelize.NewFile()
	defer func() { _ = f.Close() }()
	const directory = "目录"
	if err := f.SetSheetName("Sheet1", directory); err != nil {
		return nil, err
	}
	styles, err := newWorklogStyles(f)
	if err != nil {
		return nil, err
	}

	usedTitles := map[string]bool{directory: true, "history": true}
	nextSuffix := make(map[string]int)
	for _, key := range keys {
		group := groups[key]
		group.name = cmp.Or(people[key.person], "无工时")
		group.title = worklogWorksheetName(group.name, usedTitles, nextSuffix)
		if _, err := f.NewSheet(group.title); err != nil {
			return nil, err
		}
		if err := writeWorklogMonth(f, key, group, projects, styles); err != nil {
			return nil, err
		}
	}
	if err := writeWorklogDirectory(f, directory, ids, keys, projects, groups, styles); err != nil {
		return nil, err
	}
	return f.WriteToBuffer()
}

type worklogStyles struct{ title, directoryTitle, name, header, day, text, center, hours, total int }

func newWorklogStyles(f *excelize.File) (worklogStyles, error) {
	border := make([]excelize.Border, 0, 4)
	for _, side := range []string{"left", "right", "top", "bottom"} {
		border = append(border, excelize.Border{Type: side, Style: 1, Color: "000000"})
	}
	center := &excelize.Alignment{Horizontal: "center", Vertical: "center", WrapText: true}
	hourFormat := "0.00"
	fill := func(color string) excelize.Fill {
		return excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{color}}
	}
	normal := &excelize.Font{Family: "微软雅黑", Size: 10}
	title := &excelize.Font{Family: "微软雅黑", Bold: true, Size: 16}
	definitions := []excelize.Style{
		{Alignment: center, Font: title},
		{Alignment: center, Font: title, Fill: fill("F4B183")},
		{Alignment: center, Font: &excelize.Font{Family: "微软雅黑", Bold: true, Size: 11}},
		{Alignment: center, Font: &excelize.Font{Family: "微软雅黑", Bold: true, Color: "FFFFFF", Size: 10}, Fill: fill("4472C4"), Border: border},
		{Alignment: center, Font: &excelize.Font{Family: "微软雅黑", Bold: true, Size: 10}, Fill: fill("D6E4F0"), Border: border},
		{Alignment: &excelize.Alignment{Horizontal: "left", Vertical: "center", WrapText: true}, Font: normal, Border: border},
		{Alignment: center, Font: normal, Border: border},
		{Alignment: center, Font: normal, Border: border, CustomNumFmt: &hourFormat},
		{Alignment: center, Font: &excelize.Font{Family: "微软雅黑", Bold: true, Color: "C00000", Size: 10}, Fill: fill("E2EFDA"), Border: border, CustomNumFmt: &hourFormat},
	}
	ids := make([]int, len(definitions))
	for i, style := range definitions {
		id, err := f.NewStyle(&style)
		if err != nil {
			return worklogStyles{}, err
		}
		ids[i] = id
	}
	return worklogStyles{ids[0], ids[1], ids[2], ids[3], ids[4], ids[5], ids[6], ids[7], ids[8]}, nil
}

func worklogCell(style int, value any) excelize.Cell {
	return excelize.Cell{StyleID: style, Value: value}
}

func worklogProjectIdentifierCell(style int, identifier string) excelize.Cell {
	if identifier == "" {
		// Keep the table border without writing an empty text value.
		return worklogCell(style, nil)
	}
	return worklogCell(style, identifier)
}

func writeWorklogMonth(f *excelize.File, key worklogSheetKey, group *worklogSheet, projects map[int64]worklogProjectLabel, style worklogStyles) error {
	orientation, a4, onePageWide := "landscape", 9, 1
	if err := f.SetPageLayout(group.title, &excelize.PageLayoutOptions{
		Orientation: &orientation, Size: &a4, FitToWidth: &onePageWide,
	}); err != nil {
		return err
	}
	sw, err := f.NewStreamWriter(group.title)
	if err != nil {
		return err
	}
	if err := errors.Join(sw.SetColWidth(1, 1, 6), sw.SetColWidth(2, 2, 35.625), sw.SetColWidth(3, 33, 5.5), sw.SetColWidth(34, 34, 9),
		sw.MergeCell("A1", "AD1"), sw.MergeCell("AE1", "AH1"), sw.MergeCell("C2", "AG2"),
		sw.MergeCell("A2", "A3"), sw.MergeCell("B2", "B3"), sw.MergeCell("AH2", "AH3")); err != nil {
		return err
	}
	top := make([]any, 34)
	top[0] = worklogCell(style.title, fmt.Sprintf("%d月 人员工时记录表", key.month))
	top[30] = worklogCell(style.name, "名字："+group.name)
	if err := sw.SetRow("A1", top, excelize.RowOpts{Height: 36}); err != nil {
		return err
	}
	h := make([]any, 34)
	for i := range h {
		h[i] = worklogCell(style.header, nil)
	}
	h[0], h[1], h[2], h[33] = worklogCell(style.header, "序号"), worklogCell(style.header, "项目名称"), worklogCell(style.header, "工  时"), worklogCell(style.header, "月合计")
	if err := sw.SetRow("A2", h, excelize.RowOpts{Height: 22}); err != nil {
		return err
	}
	daysInMonth := time.Date(key.year, key.month+1, 0, 0, 0, 0, 0, time.UTC).Day()
	for day := 1; day <= 31; day++ {
		h[day+1] = worklogCell(style.day, nil)
		if day <= daysInMonth {
			h[day+1] = worklogCell(style.day, day)
		}
	}
	for _, i := range []int{0, 1, 33} {
		h[i] = worklogCell(style.header, nil)
	}
	if err := sw.SetRow("A3", h, excelize.RowOpts{Height: 20}); err != nil {
		return err
	}
	ids := slices.Sorted(maps.Keys(group.projects))
	for i := range max(30, len(ids)) {
		row := i + 4
		vals := make([]any, 34)
		vals[0] = worklogCell(style.center, i+1)
		vals[1] = worklogCell(style.text, nil)
		for c := 2; c < 33; c++ {
			vals[c] = worklogCell(style.hours, nil)
		}
		var total int64
		if i < len(ids) {
			days := group.projects[ids[i]]
			days.row = row
			total = days.total
			vals[1] = worklogCell(style.text, projects[ids[i]].title)
			for day, minutes := range days.days {
				if minutes != 0 {
					vals[day+2] = worklogCell(style.hours, float64(minutes)/60)
				}
			}
		}
		vals[33] = excelize.Cell{StyleID: style.total, Formula: fmt.Sprintf("SUM(C%d:AG%d)", row, row), Value: float64(total) / 60}
		if err := sw.SetRow(fmt.Sprintf("A%d", row), vals, excelize.RowOpts{Height: 28}); err != nil {
			return err
		}
	}
	return sw.Flush()
}

func worklogDirectoryTitle(width, style int) []any {
	cells := make([]any, width)
	for i := range cells {
		cells[i] = worklogCell(style, nil)
	}
	cells[0] = worklogCell(style, "项目工时统计")
	return cells
}

func writeWorklogDirectory(f *excelize.File, sheet string, ids []int64, keys []worklogSheetKey, projects map[int64]worklogProjectLabel, groups map[worklogSheetKey]*worklogSheet, style worklogStyles) error {
	sw, err := f.NewStreamWriter(sheet)
	if err != nil {
		return err
	}
	lastCol, err := excelize.ColumnNumberToName(len(keys) + 3)
	if err != nil {
		return err
	}
	if err := errors.Join(sw.SetColWidth(1, 1, 6), sw.SetColWidth(2, 2, 20.25), sw.SetColWidth(3, 3, 26),
		sw.SetColWidth(4, len(keys)+3, 14), sw.MergeCell("A1", lastCol+"1"),
		sw.SetRow("A1", worklogDirectoryTitle(len(keys)+3, style.directoryTitle), excelize.RowOpts{Height: 36})); err != nil {
		return err
	}
	headers := []any{worklogCell(style.header, "序号"), worklogCell(style.header, "项目编号"), worklogCell(style.header, "项目名称")}
	for _, key := range keys {
		headers = append(headers, worklogCell(style.header, groups[key].name))
	}
	if err := sw.SetRow("A2", headers, excelize.RowOpts{Height: 28}); err != nil {
		return err
	}
	for i, id := range ids {
		p := projects[id]
		vals := make([]any, len(keys)+3)
		vals[0], vals[1], vals[2] = worklogCell(style.center, i+1), worklogProjectIdentifierCell(style.center, p.identifier), worklogCell(style.text, p.title)
		for j, key := range keys {
			group := groups[key]
			if days := group.projects[id]; days != nil {
				// The row is assigned by project ID, not by its possibly duplicated title.
				vals[j+3] = excelize.Cell{StyleID: style.hours, Formula: fmt.Sprintf("'%s'!AH%d", strings.ReplaceAll(group.title, "'", "''"), days.row), Value: float64(days.total) / 60}
			} else {
				vals[j+3] = worklogCell(style.hours, 0)
			}
		}
		if err := sw.SetRow(fmt.Sprintf("A%d", i+3), vals, excelize.RowOpts{Height: 24}); err != nil {
			return err
		}
	}
	return sw.Flush()
}
