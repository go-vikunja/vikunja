// Vikunja is a to-do list application to facilitate your life.
// Copyright 2018-present Vikunja and contributors. All rights reserved.
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.

package apiv2

import (
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode"

	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/models"
	"code.vikunja.io/api/pkg/web"
	"code.vikunja.io/api/pkg/web/handler"
	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humaecho"
	"xorm.io/xorm"
)

// Worklogs are original, date-based manual records. No licensed feature flag,
// time_entries table, or paid time-tracking endpoint is changed or reused.
type dailyWorklogListBody struct {
	Body Paginated[*models.Worklog]
}

type dailyWorklogRevisionListBody struct {
	Body Paginated[*models.WorklogRevision]
}

type dailyWorklogSummary struct {
	Days         []models.WorklogDay `json:"days" doc:"Daily totals, grouped by person and calendar date."`
	TotalMinutes int                 `json:"total_minutes" doc:"Total time in minutes across the filtered records."`
	RecordCount  int                 `json:"record_count" doc:"Number of source worklog records."`
}

type dailyWorklogSummaryBody struct {
	Body dailyWorklogSummary
}

type dailyWorklogPeopleBody struct {
	Body struct {
		Items []models.WorklogPerson `json:"items" doc:"Distinct authors of matching readable worklogs."`
	}
}

// Huma only binds query parameters declared directly on an operation input.
type dailyWorklogFilterInput struct {
	ProjectID int64  `query:"project_id" required:"true" minimum:"0" doc:"Project id or zero for all accessible projects."`
	UserID    int64  `query:"user_id" doc:"Filter by person; zero includes everyone on readable tasks."`
	TaskID    int64  `query:"task_id" minimum:"0" doc:"Optional task id. A task-scoped report follows a task across project moves."`
	FromDate  string `query:"from_date" required:"true" doc:"First included calendar day, YYYY-MM-DD."`
	ToDate    string `query:"to_date" required:"true" doc:"Last included calendar day, YYYY-MM-DD."`
}

func RegisterDailyWorklogRoutes(api huma.API) {
	tags := []string{"worklogs"}
	Register(api, huma.Operation{
		OperationID: "worklogs-list",
		Summary:     "List manual daily worklogs",
		Description: "Lists all authors’ records on tasks the caller can read, in the inclusive date range. Project reports retain historical project attribution.",
		Method:      http.MethodGet, Path: "/worklogs", Tags: tags,
	}, dailyWorklogsList)
	Register(api, huma.Operation{
		OperationID: "worklogs-create",
		Summary:     "Log minutes of work on a calendar date",
		Description: "Creates a dated manual work record under a required task in the project. Authenticated user is always the author; one record can cover up to 24 hours.",
		Method:      http.MethodPost, Path: "/worklogs", Tags: tags,
	}, dailyWorklogsCreate)
	Register(api, huma.Operation{
		OperationID: "worklogs-update",
		Summary:     "Edit a worklog",
		Description: "Only the author or an instance admin may edit the date, minutes and note. The task, historical project and author cannot change. Changes are recorded in the worklog history.",
		Method:      http.MethodPut, Path: "/worklogs/{id}", Tags: tags,
	}, dailyWorklogsUpdate)
	Register(api, huma.Operation{
		OperationID: "worklogs-history",
		Summary:     "List worklog edits",
		Description: "Returns the editor, time, and previous and new values, newest first. Requires read access to the linked task.",
		Method:      http.MethodGet, Path: "/worklogs/{id}/history", Tags: tags,
	}, dailyWorklogsHistory)
	Register(api, huma.Operation{
		OperationID: "worklogs-delete",
		Summary:     "Delete your worklog",
		Description: "Only the original author can remove a dated work record.",
		Method:      http.MethodDelete, Path: "/worklogs/{id}", Tags: tags,
	}, dailyWorklogsDelete)
	Register(api, huma.Operation{
		OperationID: "worklogs-summary",
		Summary:     "Summarize daily effort by person",
		Description: "Groups readable task worklogs by person, historical project and calendar day.",
		Method:      http.MethodGet, Path: "/worklogs/summary", Tags: tags,
	}, dailyWorklogsSummary)
	Register(api, huma.Operation{
		OperationID: "worklogs-people",
		Summary:     "List people who logged work in the report scope",
		Description: "Returns distinct authors of worklogs on readable tasks, using the same project, task and date filters as the report.",
		Method:      http.MethodGet, Path: "/worklogs/people", Tags: tags,
	}, dailyWorklogsPeople)

	Register(api, huma.Operation{
		OperationID: "worklogs-export-summary",
		Summary:     "Export daily effort totals by person",
		Description: "Downloads a CSV of each person's daily minutes and hours for the filtered project and date range. Uses the same task read permissions as the list.",
		Method:      http.MethodGet, Path: "/worklogs/export-summary", Tags: tags,
		Responses: map[string]*huma.Response{
			"200": {Description: "Daily summary in UTF-8 CSV.",
				Content: map[string]*huma.MediaType{
					"text/csv": {Schema: &huma.Schema{Type: huma.TypeString, Format: "binary"}},
				},
			},
		},
	}, dailyWorklogsExportSummary)
	Register(api, huma.Operation{
		OperationID: "worklogs-export",
		Summary:     "Export daily worklogs to UTF-8 CSV",
		Description: "Downloads full matching detail rows, not just the current page. Uses the same project and user permission rules as the list and summary.",
		Method:      http.MethodGet, Path: "/worklogs/export", Tags: tags,
		Responses: map[string]*huma.Response{
			"200": {Description: "UTF-8 CSV attachment.",
				Content: map[string]*huma.MediaType{
					"text/csv": {Schema: &huma.Schema{Type: huma.TypeString, Format: "binary"}},
				},
			},
		},
	}, dailyWorklogsExport)
	Register(api, huma.Operation{
		OperationID: "worklogs-export-xlsx",
		Summary:     "Export an Excel timesheet",
		Description: "Exports readable worklogs with a project directory and one daily timesheet per person and calendar month. Date and project filters are preserved.",
		Method:      http.MethodGet, Path: "/worklogs/export-xlsx", Tags: tags,
		Responses: map[string]*huma.Response{
			"200": {Description: "Excel timesheet workbook.", Content: map[string]*huma.MediaType{
				worklogXLSXContentType: {Schema: &huma.Schema{Type: huma.TypeString, Format: "binary"}},
			}},
		},
	}, dailyWorklogsExportXLSX)
	Register(api, huma.Operation{
		OperationID: "worklogs-export-weekly",
		Summary:     "Export weekly work reports",
		Description: "Includes a weekly per-person totals sheet and readable worklog details with their notes. Weeks start on Monday and are clipped to the selected dates.",
		Method:      http.MethodGet, Path: "/worklogs/export-weekly", Tags: tags,
		Responses: map[string]*huma.Response{
			"200": {Description: "Excel weekly work report.", Content: map[string]*huma.MediaType{
				worklogXLSXContentType: {Schema: &huma.Schema{Type: huma.TypeString, Format: "binary"}},
			}},
		},
	}, dailyWorklogsExportWeekly)
}

func init() { AddRouteRegistrar(RegisterDailyWorklogRoutes) }

func dailyWorklogError(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, models.ErrWorklogInvalid) {
		return huma.Error400BadRequest("Invalid worklog fields, task assignment or date range")
	}
	if errors.Is(err, models.ErrWorklogNotFound) {
		return huma.Error404NotFound("Worklog not found")
	}
	var forbidden models.ErrGenericForbidden
	if errors.As(err, &forbidden) {
		return huma.Error403Forbidden("Not permitted to access these worklogs")
	}
	return translateDomainError(err)
}

func dailyWorklogDates(from, to string) (time.Time, time.Time, error) {
	start, err := time.Parse("2006-01-02", from)
	if err != nil {
		return time.Time{}, time.Time{}, models.ErrWorklogInvalid
	}
	end, err := time.Parse("2006-01-02", to)
	if err != nil || end.Before(start) || end.After(start.AddDate(10, 0, 0)) {
		return time.Time{}, time.Time{}, models.ErrWorklogInvalid
	}
	return start, end.AddDate(0, 0, 1), nil
}

func dailyWorklogData(ctx context.Context, in dailyWorklogFilterInput) ([]*models.Worklog, error) {
	s := db.NewSession()
	defer s.Close()
	rows, _, err := readDailyWorklogData(ctx, s, in, 0, 0)
	return rows, err
}

func (in dailyWorklogFilterInput) scope(ctx context.Context) (web.Auth, models.WorklogFilter, error) {
	a, err := authFromCtx(ctx)
	if err != nil {
		return nil, models.WorklogFilter{}, err
	}
	if in.ProjectID < 0 || in.UserID < 0 || in.TaskID < 0 {
		return nil, models.WorklogFilter{}, dailyWorklogError(models.ErrWorklogInvalid)
	}
	start, end, err := dailyWorklogDates(in.FromDate, in.ToDate)
	if err != nil {
		return nil, models.WorklogFilter{}, dailyWorklogError(err)
	}
	return a, models.WorklogFilter{
		ProjectID: in.ProjectID, UserID: in.UserID, TaskID: in.TaskID, From: start, To: end,
	}, nil
}

func readDailyWorklogData(ctx context.Context, s *xorm.Session, in dailyWorklogFilterInput, page, perPage int) ([]*models.Worklog, int64, error) {
	a, filter, err := in.scope(ctx)
	if err != nil {
		return nil, 0, err
	}
	filter.Page, filter.PerPage = page, perPage
	rows, total, err := models.ListReadableWorklogs(s, a, filter)
	return rows, total, dailyWorklogError(err)
}

func dailyWorklogsList(ctx context.Context, in *struct {
	ProjectID int64  `query:"project_id" required:"true" minimum:"0"`
	UserID    int64  `query:"user_id"`
	TaskID    int64  `query:"task_id" minimum:"0"`
	FromDate  string `query:"from_date" required:"true"`
	ToDate    string `query:"to_date" required:"true"`
	ListParams
}) (*dailyWorklogListBody, error) {
	s := db.NewSession()
	defer s.Close()
	rows, total, err := readDailyWorklogData(ctx, s, dailyWorklogFilterInput{
		ProjectID: in.ProjectID,
		UserID:    in.UserID,
		TaskID:    in.TaskID,
		FromDate:  in.FromDate,
		ToDate:    in.ToDate,
	}, in.Page, in.PerPage)
	if err != nil {
		return nil, err
	}
	return &dailyWorklogListBody{Body: NewPaginated(rows, total, in.Page, in.PerPage)}, nil
}

func dailyWorklogsCreate(ctx context.Context, in *struct {
	Body models.Worklog
}) (*singleBody[models.Worklog], error) {
	a, err := authFromCtx(ctx)
	if err != nil {
		return nil, err
	}
	if err := handler.DoCreate(ctx, &in.Body, a); err != nil {
		return nil, dailyWorklogError(err)
	}
	return &singleBody[models.Worklog]{Body: &in.Body}, nil
}

func dailyWorklogsUpdate(ctx context.Context, in *struct {
	ID   int64 `path:"id"`
	Body models.Worklog
}) (*singleBody[models.Worklog], error) {
	a, err := authFromCtx(ctx)
	if err != nil {
		return nil, err
	}
	in.Body.ID = in.ID
	if err := handler.DoUpdate(ctx, &in.Body, a); err != nil {
		return nil, dailyWorklogError(err)
	}
	return &singleBody[models.Worklog]{Body: &in.Body}, nil
}

func dailyWorklogsDelete(ctx context.Context, in *struct {
	ID int64 `path:"id"`
}) (*emptyBody, error) {
	a, err := authFromCtx(ctx)
	if err != nil {
		return nil, err
	}
	if err := handler.DoDelete(ctx, &models.Worklog{ID: in.ID}, a); err != nil {
		return nil, dailyWorklogError(err)
	}
	return &emptyBody{}, nil
}

func dailyWorklogsHistory(ctx context.Context, in *struct {
	ID int64 `path:"id"`
	ListParams
}) (*dailyWorklogRevisionListBody, error) {
	a, err := authFromCtx(ctx)
	if err != nil {
		return nil, err
	}
	s := db.NewSession()
	defer s.Close()
	rows, total, err := models.ListWorklogRevisions(s, a, in.ID, in.Page, in.PerPage)
	if err != nil {
		return nil, dailyWorklogError(err)
	}
	return &dailyWorklogRevisionListBody{Body: NewPaginated(rows, total, in.Page, in.PerPage)}, nil
}

func dailyWorklogsPeople(ctx context.Context, in *dailyWorklogFilterInput) (*dailyWorklogPeopleBody, error) {
	a, filter, err := in.scope(ctx)
	if err != nil {
		return nil, err
	}
	s := db.NewSession()
	defer s.Close()
	out := &dailyWorklogPeopleBody{}
	out.Body.Items, err = models.ListReadableWorklogPeople(s, a, filter)
	if err != nil {
		return nil, dailyWorklogError(err)
	}
	return out, nil
}

func dailyWorklogDays(ctx context.Context, in dailyWorklogFilterInput) ([]models.WorklogDay, error) {
	a, filter, err := in.scope(ctx)
	if err != nil {
		return nil, err
	}
	s := db.NewSession()
	defer s.Close()
	days, err := models.SummarizeReadableWorklogs(s, a, filter)
	return days, dailyWorklogError(err)
}

func dailyWorklogsSummary(ctx context.Context, in *dailyWorklogFilterInput) (*dailyWorklogSummaryBody, error) {
	days, err := dailyWorklogDays(ctx, *in)
	if err != nil {
		return nil, err
	}
	return &dailyWorklogSummaryBody{Body: summarizeDailyWorklogs(days)}, nil
}

func summarizeDailyWorklogs(days []models.WorklogDay) dailyWorklogSummary {
	out := dailyWorklogSummary{Days: days}
	for _, day := range days {
		out.RecordCount += day.RecordCount
		out.TotalMinutes += day.Minutes
	}
	return out
}

// csvCell prefixes spreadsheet formula starters so exported user text cannot
// become an executable spreadsheet formula upon opening the CSV in Excel.
func dailyWorklogCSVCell(value string) string {
	trimmed := strings.TrimLeftFunc(value, unicode.IsSpace)
	if trimmed != "" && strings.ContainsRune("=+-@", []rune(trimmed)[0]) {
		return "'" + value
	}
	return value
}

func dailyWorklogsExport(ctx context.Context, in *dailyWorklogFilterInput) (*huma.StreamResponse, error) {
	rows, err := dailyWorklogData(ctx, *in)
	if err != nil {
		return nil, err
	}
	return &huma.StreamResponse{Body: func(hctx huma.Context) {
		c := humaecho.Unwrap(hctx)
		w := (*c).Response()
		w.Header().Set("Content-Type", "text/csv; charset=utf-8")
		w.Header().Set("Content-Disposition", "attachment; filename=worklogs.csv")
		_, _ = w.Write([]byte{0xef, 0xbb, 0xbf}) // Excel-friendly UTF-8 BOM.
		writer := csv.NewWriter(w)
		_ = writer.Write([]string{"date", "project", "project_id", "username", "user_id", "task_id", "minutes", "hours", "comment"})
		for _, r := range rows {
			_ = writer.Write([]string{
				r.WorkDate.UTC().Format("2006-01-02"),
				dailyWorklogCSVCell(r.ProjectTitle),
				strconv.FormatInt(r.ProjectID, 10),
				dailyWorklogCSVCell(r.Username),
				strconv.FormatInt(r.UserID, 10),
				strconv.FormatInt(r.TaskID, 10),
				strconv.Itoa(r.Minutes),
				fmt.Sprintf("%.2f", float64(r.Minutes)/60),
				dailyWorklogCSVCell(r.Comment),
			})
		}
		writer.Flush()
	}}, nil
}

func dailyWorklogsExportSummary(ctx context.Context, in *dailyWorklogFilterInput) (*huma.StreamResponse, error) {
	days, err := dailyWorklogDays(ctx, *in)
	if err != nil {
		return nil, err
	}
	return &huma.StreamResponse{Body: func(hctx huma.Context) {
		c := humaecho.Unwrap(hctx)
		w := (*c).Response()
		w.Header().Set("Content-Type", "text/csv; charset=utf-8")
		w.Header().Set("Content-Disposition", "attachment; filename=worklogs-daily-summary.csv")
		_, _ = w.Write([]byte{0xef, 0xbb, 0xbf})
		writer := csv.NewWriter(w)
		_ = writer.Write([]string{"date", "project", "project_id", "username", "user_id", "minutes", "hours"})
		for _, day := range days {
			_ = writer.Write([]string{
				day.WorkDate, dailyWorklogCSVCell(day.ProjectTitle),
				strconv.FormatInt(day.ProjectID, 10), dailyWorklogCSVCell(day.Username),
				strconv.FormatInt(day.UserID, 10),
				strconv.Itoa(day.Minutes),
				fmt.Sprintf("%.2f", float64(day.Minutes)/60),
			})
		}
		writer.Flush()
	}}, nil
}
