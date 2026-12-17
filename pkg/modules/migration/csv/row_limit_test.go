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

package csv

import (
	"bytes"
	"strings"
	"testing"

	"code.vikunja.io/api/pkg/config"
	"code.vikunja.io/api/pkg/modules/migration"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func buildCSV(count int) string {
	var sb strings.Builder
	sb.WriteString("Title,Description\n")
	for i := 0; i < count; i++ {
		sb.WriteString("Task,Description\n")
	}
	return sb.String()
}

// TestCSVRowLimit covers the typed row limit across CSV operations (GHSA-pqf9-h8g4-8gmh).
func TestCSVRowLimit(t *testing.T) {
	config.MigrationMaxCSVRows.Set("100")
	defer config.MigrationMaxCSVRows.Set("100000")

	importConfig := &ImportConfig{
		Delimiter: ",",
		Mapping: []ColumnMapping{
			{ColumnIndex: 0, ColumnName: "Title", Attribute: AttrTitle},
			{ColumnIndex: 1, ColumnName: "Description", Attribute: AttrDescription},
		},
	}

	assertLimitErr := func(t *testing.T, err error) {
		t.Helper()
		require.Error(t, err)
		var limitErr *migration.ErrImportRowLimitExceeded
		require.ErrorAs(t, err, &limitErr, "expected ErrImportRowLimitExceeded, got %v", err)
	}

	t.Run("exactly the limit passes detection and preview", func(t *testing.T) {
		content := buildCSV(100)
		reader := bytes.NewReader([]byte(content))

		_, err := DetectCSVStructure(reader, int64(len(content)))
		require.NoError(t, err)

		reader = bytes.NewReader([]byte(content))
		_, err = PreviewImport(reader, int64(len(content)), importConfig)
		require.NoError(t, err)
	})

	t.Run("limit+1 rows fail detect", func(t *testing.T) {
		content := buildCSV(101)
		_, err := DetectCSVStructure(bytes.NewReader([]byte(content)), int64(len(content)))
		assertLimitErr(t, err)
	})

	t.Run("limit+1 rows fail preview", func(t *testing.T) {
		content := buildCSV(101)
		_, err := PreviewImport(bytes.NewReader([]byte(content)), int64(len(content)), importConfig)
		assertLimitErr(t, err)
	})

	t.Run("limit+1 rows fail migrate", func(t *testing.T) {
		content := buildCSV(101)
		_, err := projectsFromCSV(bytes.NewReader([]byte(content)), int64(len(content)), importConfig)
		assertLimitErr(t, err)
	})

	t.Run("quoted multiline rows still parse", func(t *testing.T) {
		content := "Title,Description\nTask,\"multi\nline, content\"\n"
		headers, rows, err := parseCSV([]byte(content), ",")
		require.NoError(t, err)
		assert.Equal(t, []string{"Title", "Description"}, headers)
		require.Len(t, rows, 1)
		assert.Equal(t, "multi\nline, content", rows[0][1])
	})

	t.Run("BOM handling still works", func(t *testing.T) {
		content := append([]byte{0xEF, 0xBB, 0xBF}, []byte("Title,Description\nTask,Description\n")...)
		headers, _, err := parseCSV(toUTF8(content), ",")
		require.NoError(t, err)
		assert.Equal(t, []string{"Title", "Description"}, headers)
	})
}

func TestCSVFieldLimits(t *testing.T) {
	plain := strings.Repeat(",", 8192)
	for _, data := range []string{
		plain,
		strings.Repeat(strings.Repeat(",", 900)+"\"a\nb\",", 6),
	} {
		_, err := DetectCSVStructure(strings.NewReader(data), int64(len(data)))
		var budget *migration.ErrImportBudgetExceeded
		require.ErrorAs(t, err, &budget)
	}

	t.Run("preview", func(t *testing.T) {
		_, err := PreviewImport(strings.NewReader(plain), int64(len(plain)), &ImportConfig{Delimiter: ","})
		var budget *migration.ErrImportBudgetExceeded
		require.ErrorAs(t, err, &budget)
	})

	t.Run("migrate", func(t *testing.T) {
		_, err := projectsFromCSV(strings.NewReader(plain), int64(len(plain)), &ImportConfig{Delimiter: ","})
		var budget *migration.ErrImportBudgetExceeded
		require.ErrorAs(t, err, &budget)
	})
}

func TestCSVTotalFieldLimit(t *testing.T) {
	config.MigrationMaxCSVRows.Set("10")
	t.Cleanup(func() { config.MigrationMaxCSVRows.Set("100000") })

	// 6 records of 128 fields = 768 = (10 rows + header + lookahead) * 64.
	atCap := strings.Repeat(strings.Repeat(",", 127)+"\n", 6)
	overCap := strings.Repeat(strings.Repeat(",", 128)+"\n", 6)

	t.Run("at the derived cap", func(t *testing.T) {
		_, _, err := parseCSV([]byte(atCap), ",")
		require.NoError(t, err)
	})

	t.Run("over the derived cap", func(t *testing.T) {
		_, _, err := parseCSV([]byte(overCap), ",")
		var budget *migration.ErrImportBudgetExceeded
		require.ErrorAs(t, err, &budget)
		assert.Equal(t, "CSV fields", budget.Exceeded)
	})

	t.Run("header plus the row limit of full rows", func(t *testing.T) {
		data := strings.Repeat(strings.Repeat(",", 63)+"\n", 11)
		_, err := DetectCSVStructure(strings.NewReader(data), int64(len(data)))
		require.NoError(t, err)
	})

	t.Run("cap follows the row limit", func(t *testing.T) {
		config.MigrationMaxCSVRows.Set("20")
		_, _, err := parseCSV([]byte(overCap), ",")
		require.NoError(t, err)
	})
}
