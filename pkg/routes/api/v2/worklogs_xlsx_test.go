package apiv2

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"code.vikunja.io/api/pkg/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/xuri/excelize/v2"
)

func TestWorklogWorkbookTemplate(t *testing.T) {
	day := time.Date(2026, time.December, 31, 0, 0, 0, 0, time.UTC)
	first := models.Worklog{UserID: 1, PersonName: "王伟", ProjectID: 7, ProjectIdentifier: "RD-2026-007", ProjectTitle: "=同名项目", WorkDate: day, Minutes: 30}
	second, third := first, first
	second.Minutes = 45
	third.ProjectID, third.ProjectIdentifier, third.Minutes = 10, "RD-2026-010", 120
	third.PersonEmployeeNumber = "00012" // The number is visible only through the second project.
	data, err := buildWorklogWorkbook([]*models.Worklog{&first, &second, &third}, day)
	require.NoError(t, err)
	f, err := excelize.OpenReader(data)
	require.NoError(t, err)
	defer func() { require.NoError(t, f.Close()) }()
	const person = "王伟（00012）"
	assert.Equal(t, []string{"目录", person}, f.GetSheetList())

	cell := func(sheet, address, want string) {
		t.Helper()
		got, err := f.GetCellValue(sheet, address)
		require.NoError(t, err)
		assert.Equal(t, want, got, "%s!%s", sheet, address)
	}
	cell("目录", "A1", "项目工时统计")
	cell("目录", "B3", "RD-2026-007")
	cell("目录", "B4", "RD-2026-010")
	cell("目录", "C3", "=同名项目")
	cell("目录", "D2", person)
	cell("目录", "D3", "1.25")
	cell("目录", "D4", "2.00")
	cell(person, "AE1", "名字："+person)
	cell(person, "AG3", "31")
	cell(person, "AG4", "1.25")
	cell(person, "AH4", "1.25")
	cell(person, "AH33", "0.00")
	formula, err := f.GetCellFormula(person, "AH4")
	require.NoError(t, err)
	assert.Equal(t, "SUM(C4:AG4)", formula)
	formula, err = f.GetCellFormula("目录", "D4")
	require.NoError(t, err)
	assert.Equal(t, "'"+person+"'!AH5", formula)
	formula, err = f.GetCellFormula("目录", "C3")
	require.NoError(t, err)
	assert.Empty(t, formula, "project title must stay literal")
	merges, err := f.GetMergeCells(person)
	require.NoError(t, err)
	assert.Len(t, merges, 6)
}

func TestWorklogWorkbooksLeaveMissingProjectIdentifiersBlank(t *testing.T) {
	day := time.Date(2026, time.December, 11, 0, 0, 0, 0, time.UTC)
	rows := []*models.Worklog{
		{UserID: 1, ProjectID: 42, ProjectTitle: "A 无编号项目", WorkDate: day, Minutes: 60},
		{UserID: 1, ProjectID: 49, ProjectTitle: "B 已填写项目", ProjectIdentifier: "暂无合同编号", WorkDate: day, Minutes: 90},
	}
	for _, tc := range []struct {
		sheet, column string
		build         func() (*bytes.Buffer, error)
	}{
		{"目录", "B", func() (*bytes.Buffer, error) { return buildWorklogWorkbook(rows, day) }},
		{"未知人员", "A", func() (*bytes.Buffer, error) { return buildWeeklyWorklogWorkbook(rows, nil, day, day) }},
	} {
		t.Run(tc.sheet, func(t *testing.T) {
			data, err := tc.build()
			require.NoError(t, err)
			f, err := excelize.OpenReader(data)
			require.NoError(t, err)
			t.Cleanup(func() { require.NoError(t, f.Close()) })
			blank, err := f.GetCellValue(tc.sheet, tc.column+"3")
			require.NoError(t, err)
			assert.Empty(t, blank)
			cellType, err := f.GetCellType(tc.sheet, tc.column+"3")
			require.NoError(t, err)
			assert.Equal(t, excelize.CellTypeUnset, cellType, "missing identifiers must be empty cells, not empty strings")
			explicit, err := f.GetCellValue(tc.sheet, tc.column+"4")
			require.NoError(t, err)
			assert.Equal(t, "暂无合同编号", explicit)
		})
	}
}

func TestWorklogWorkbookUsesExcelSafeSheetNames(t *testing.T) {
	day := time.Date(2026, time.December, 11, 0, 0, 0, 0, time.UTC)
	longName := strings.Repeat("🐦", 22)
	rows := []*models.Worklog{
		{UserID: 1, ProjectID: 1, PersonName: "O'Neil/A", PersonEmployeeNumber: "001", WorkDate: day, Minutes: 60},
		{UserID: 2, ProjectID: 1, PersonName: "目录", WorkDate: day, Minutes: 60},
		{UserID: 3, ProjectID: 1, PersonName: longName, WorkDate: day, Minutes: 60},
	}
	data, err := buildWorklogWorkbook(rows, day)
	require.NoError(t, err)
	f, err := excelize.OpenReader(data)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, f.Close()) })
	assert.Equal(t, []string{"目录", "O'Neil／A（001）", "目录（2）", strings.Repeat("🐦", 15)}, f.GetSheetList())
	label, err := f.GetCellValue("目录", "D2")
	require.NoError(t, err)
	assert.Equal(t, "O'Neil/A（001）", label, "keep the original label in worksheet cells")
	formula, err := f.GetCellFormula("目录", "D3")
	require.NoError(t, err)
	assert.Equal(t, "'O''Neil／A（001）'!AH4", formula)
}

func TestWorklogWorkbookSeparatesMonthsAndPeople(t *testing.T) {
	day := time.Date(2028, time.February, 29, 0, 0, 0, 0, time.UTC)
	a := models.Worklog{UserID: 10, PersonName: "同名用户", ProjectID: 7, WorkDate: day, Minutes: 90}
	b, c := a, a
	b.UserID, b.Minutes = 11, 30
	c.WorkDate, c.Minutes = day.AddDate(0, 0, 1), 60
	data, err := buildWorklogWorkbook([]*models.Worklog{&c, &b, &a}, day)
	require.NoError(t, err)
	f, err := excelize.OpenReader(data)
	require.NoError(t, err)
	defer func() { require.NoError(t, f.Close()) }()
	assert.Equal(t, []string{"目录", "同名用户", "同名用户（2）", "同名用户（3）"}, f.GetSheetList())
	for _, tc := range []struct{ sheet, cell, want string }{
		{"同名用户", "AE3", "29"}, {"同名用户", "AF3", ""},
		{"同名用户", "AE4", "1.50"}, {"同名用户（3）", "C4", "1.00"},
		{"目录", "D2", "同名用户"}, {"目录", "E2", "同名用户"}, {"目录", "F2", "同名用户"},
		{"目录", "D3", "1.50"}, {"目录", "E3", "0.50"}, {"目录", "F3", "1.00"},
	} {
		got, err := f.GetCellValue(tc.sheet, tc.cell)
		require.NoError(t, err)
		assert.Equal(t, tc.want, got, "%s!%s", tc.sheet, tc.cell)
	}
}

func TestWeeklyWorklogWorkbookPeopleAndOrder(t *testing.T) {
	start := time.Date(2026, time.December, 26, 0, 0, 0, 0, time.UTC)
	end := start.AddDate(0, 0, 6)
	rows := []*models.Worklog{
		{ID: 4, UserID: 3, PersonName: "王伟", ProjectID: 4, ProjectTitle: "A", TaskID: 1, WorkDate: end, Minutes: 30, Comment: "同日第二条"},
		{ID: 1, UserID: 3, PersonName: "王伟", ProjectID: 2, ProjectTitle: "B", TaskID: 2, WorkDate: start, Minutes: 60, Comment: "另一项目"},
		{ID: 3, UserID: 3, PersonName: "王伟", PersonEmployeeNumber: "00012", ProjectID: 4, ProjectTitle: "A", TaskID: 1, WorkDate: end, Minutes: 45, Comment: "=保持为纯文本"},
		{ID: 2, UserID: 3, PersonName: "王伟", ProjectID: 4, ProjectTitle: "A", TaskID: 1, WorkDate: start, Minutes: 90, Comment: "最早的一条"},
		{ID: 5, UserID: 4, PersonName: "王伟", PersonEmployeeNumber: "00012", ProjectID: 4, ProjectTitle: "A", WorkDate: start, Minutes: 90, Comment: "另一个同名人员"},
		{ID: 6, UserID: 5, PersonName: "周工时汇总", ProjectID: 4, ProjectTitle: "A", WorkDate: end, Minutes: 15},
	}
	buf, err := buildWeeklyWorklogWorkbook(rows, map[int64]string{1: "任务甲", 2: "任务乙"}, start, end)
	require.NoError(t, err)
	file, err := excelize.OpenReader(buf)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, file.Close()) })
	const person = "王伟（00012）"
	assert.Equal(t, []string{"周工时汇总", person, person + "（2）", "周工时汇总（2）"}, file.GetSheetList())
	details, err := file.GetRows(person)
	require.NoError(t, err)
	require.Len(t, details, 6)
	assert.Equal(t, "名字："+person+" · 2026-12-26 至 2027-01-01", details[0][0])
	assert.Equal(t, []string{"", "A", "2026-12-26", "任务甲", "1.50", "最早的一条"}, details[2])
	assert.Equal(t, []string{"", "A", "2027-01-01", "任务甲", "0.75", "=保持为纯文本"}, details[3])
	assert.Equal(t, "同日第二条", details[4][5])
	assert.Equal(t, []string{"", "B", "2026-12-26", "任务乙", "1.00", "另一项目"}, details[5])
	other, err := file.GetCellValue(person+"（2）", "F3")
	require.NoError(t, err)
	assert.Equal(t, "另一个同名人员", other)
	formula, err := file.GetCellFormula(person, "F4")
	require.NoError(t, err)
	assert.Empty(t, formula)
	summary, err := file.GetRows("周工时汇总")
	require.NoError(t, err)
	require.Len(t, summary, 6)
	assert.Equal(t, []string{"2026-12-26", "2026-12-27", person, "2.50", "2"}, summary[2])
	assert.Equal(t, []string{"2026-12-28", "2027-01-01", person, "1.25", "2"}, summary[4])
}
