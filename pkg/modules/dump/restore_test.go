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

package dump

import (
	"archive/zip"
	"bytes"
	"encoding/base64"
	"reflect"
	"testing"

	"code.vikunja.io/api/pkg/config"
	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/files"
	"code.vikunja.io/api/pkg/license"
	"code.vikunja.io/api/pkg/log"
	"code.vikunja.io/api/pkg/models"
	"code.vikunja.io/api/pkg/modules/migration"
	"code.vikunja.io/api/pkg/notifications"
	"code.vikunja.io/api/pkg/user"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestConvertFieldValue(t *testing.T) {
	t.Run("Float field conversions", func(t *testing.T) {
		t.Run("should return float64 as-is", func(t *testing.T) {
			result, err := convertFieldValue("position", 123.45, true)
			require.NoError(t, err)
			assert.InEpsilon(t, 123.45, result, 0.0001)
		})

		t.Run("should convert int to float64", func(t *testing.T) {
			result, err := convertFieldValue("position", 42, true)
			require.NoError(t, err)
			assert.InEpsilon(t, 42.0, result, 0.0001)
		})

		t.Run("should decode base64 string and convert to float", func(t *testing.T) {
			encoded := base64.StdEncoding.EncodeToString([]byte("123.45"))
			result, err := convertFieldValue("position", encoded, true)
			require.NoError(t, err)
			assert.InEpsilon(t, 123.45, result, 0.0001)
		})

		t.Run("should handle non-base64 string and convert to float", func(t *testing.T) {
			result, err := convertFieldValue("position", "67.89", true)
			require.NoError(t, err)
			assert.InEpsilon(t, 67.89, result, 0.0001)
		})

		t.Run("should return error for invalid float string", func(t *testing.T) {
			_, err := convertFieldValue("position", "not-a-number", true)
			require.Error(t, err)
			assert.Contains(t, err.Error(), "could not parse double value")
		})

		t.Run("should return error for unexpected type", func(t *testing.T) {
			_, err := convertFieldValue("position", []int{1, 2, 3}, true)
			require.Error(t, err)
			assert.Contains(t, err.Error(), "unexpected type for float field")
		})
	})

	t.Run("JSON field conversions", func(t *testing.T) {
		t.Run("should decode base64 string", func(t *testing.T) {
			jsonData := `{"key": "value"}`
			encoded := base64.StdEncoding.EncodeToString([]byte(jsonData))
			result, err := convertFieldValue("permissions", encoded, false)
			require.NoError(t, err)
			assert.JSONEq(t, jsonData, result.(string))
		})

		t.Run("should handle non-base64 string", func(t *testing.T) {
			jsonData := `{"key": "value"}`
			result, err := convertFieldValue("permissions", jsonData, false)
			require.NoError(t, err)
			assert.JSONEq(t, jsonData, result.(string))
		})

		t.Run("should return nil for 'null' string", func(t *testing.T) {
			result, err := convertFieldValue("bucket_configuration", "null", false)
			require.NoError(t, err)
			assert.Nil(t, result)
		})

		t.Run("should return nil for 'NULL' string", func(t *testing.T) {
			result, err := convertFieldValue("bucket_configuration", "NULL", false)
			require.NoError(t, err)
			assert.Nil(t, result)
		})

		t.Run("should return nil for 'Null' string", func(t *testing.T) {
			result, err := convertFieldValue("bucket_configuration", "Null", false)
			require.NoError(t, err)
			assert.Nil(t, result)
		})

		t.Run("should return error for non-string type", func(t *testing.T) {
			_, err := convertFieldValue("permissions", 123, false)
			require.Error(t, err)
			assert.Contains(t, err.Error(), "expected string for JSON field")
		})
	})

	t.Run("Base64 error handling", func(t *testing.T) {
		t.Run("should handle base64 decode error for float field", func(t *testing.T) {
			invalidBase64 := "invalid base64 with spaces and special chars!!!"
			result, err := convertFieldValue("position", invalidBase64, true)
			// Should not error on decode, but should error on parse float
			require.Error(t, err)
			assert.Contains(t, err.Error(), "could not parse double value")
			assert.Nil(t, result)
		})

		t.Run("should handle base64 decode error for JSON field", func(t *testing.T) {
			// For JSON fields, CorruptInputError just returns the raw string
			invalidBase64 := "invalid base64 with spaces and special chars!!!"
			result, err := convertFieldValue("permissions", invalidBase64, false)
			require.NoError(t, err)
			assert.Equal(t, invalidBase64, result)
		})
	})

	t.Run("Edge cases", func(t *testing.T) {
		t.Run("should keep null JSON field", func(t *testing.T) {
			result, err := convertFieldValue("filter", nil, false)
			require.NoError(t, err)
			assert.Nil(t, result)
		})

		t.Run("should keep null float field", func(t *testing.T) {
			result, err := convertFieldValue("position", nil, true)
			require.NoError(t, err)
			assert.Nil(t, result)
		})

		t.Run("should return nil for empty string JSON field", func(t *testing.T) {
			result, err := convertFieldValue("filter", "", false)
			require.NoError(t, err)
			assert.Nil(t, result)
		})

		t.Run("should return nil for whitespace-only JSON field", func(t *testing.T) {
			result, err := convertFieldValue("filter", "  ", false)
			require.NoError(t, err)
			assert.Nil(t, result)
		})

		t.Run("should handle empty string for float field", func(t *testing.T) {
			_, err := convertFieldValue("position", "", true)
			require.Error(t, err)
			assert.Contains(t, err.Error(), "could not parse double value")
		})

		t.Run("should handle zero float value", func(t *testing.T) {
			result, err := convertFieldValue("position", 0.0, true)
			require.NoError(t, err)
			assert.InDelta(t, 0.0, result, 0.0001)
		})

		t.Run("should handle negative float value", func(t *testing.T) {
			result, err := convertFieldValue("position", -123.45, true)
			require.NoError(t, err)
			assert.InEpsilon(t, -123.45, result, 0.0001)
		})
	})
}

// TestFloatFieldsCoversAllColumns fails when a registered table gains a float column that
// floatFields does not list, which would make a Postgres restore reject it (SQLSTATE 22P02).
func TestFloatFieldsCoversAllColumns(t *testing.T) {
	config.InitDefaultConfig()
	log.InitLogger()
	engine, err := db.CreateTestEngine()
	require.NoError(t, err)

	beanGroups := [][]any{
		models.GetTables(),
		user.GetTables(),
		files.GetTables(),
		notifications.GetTables(),
		migration.GetTables(),
		license.GetTables(),
	}

	for _, group := range beanGroups {
		for _, bean := range group {
			info, err := engine.TableInfo(bean)
			require.NoError(t, err)

			beanType := reflect.TypeOf(bean).Elem()
			for _, col := range info.Columns() {
				fieldType := beanType.FieldByIndex(col.FieldIndex).Type
				if fieldType.Kind() == reflect.Pointer {
					fieldType = fieldType.Elem()
				}
				if fieldType.Kind() != reflect.Float32 && fieldType.Kind() != reflect.Float64 {
					continue
				}
				assert.Containsf(t, floatFields[info.Name], col.Name,
					"float column %q of table %q is missing from floatFields in restore.go; a Postgres restore would reject it",
					col.Name, info.Name)
			}
		}
	}
}

func TestDotEnvKeys(t *testing.T) {
	keys := dotEnvKeys("VIKUNJA_DATABASE_PASSWORD=hunter2\nVIKUNJA_SERVICE_SECRET=a=b\n\n")
	assert.Equal(t, []string{"VIKUNJA_DATABASE_PASSWORD", "VIKUNJA_SERVICE_SECRET"}, keys)
}

type restoreJSONTest struct {
	ID       int64          `xorm:"autoincr not null unique pk"`
	Settings map[string]any `xorm:"json null"`
}

func zipEntry(t *testing.T, name, content string) *zip.File {
	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	f, err := w.Create(name)
	require.NoError(t, err)
	_, err = f.Write([]byte(content))
	require.NoError(t, err)
	require.NoError(t, w.Close())

	r, err := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	require.NoError(t, err)
	return r.File[0]
}

func TestRestoreTableData(t *testing.T) {
	config.InitDefaultConfig()
	log.InitLogger()
	engine, err := db.CreateTestEngine()
	require.NoError(t, err)
	require.NoError(t, engine.Sync(&restoreJSONTest{}))
	db.RegisterTables([]interface{}{&restoreJSONTest{}})

	t.Run("empty string in json column from an older dump", func(t *testing.T) {
		_, err := engine.Exec(`DELETE FROM restore_json_test`)
		require.NoError(t, err)

		err = restoreTableData(map[string]*zip.File{
			"restore_json_test": zipEntry(t, "database/restore_json_test.json", `[{"id":1,"settings":""}]`),
		})
		require.NoError(t, err)

		var settingsNull bool
		has, err := engine.SQL(`SELECT settings IS NULL FROM restore_json_test WHERE id = 1`).Get(&settingsNull)
		require.NoError(t, err)
		require.True(t, has)
		assert.True(t, settingsNull)
	})

	t.Run("base64 json from a postgres dump", func(t *testing.T) {
		_, err := engine.Exec(`DELETE FROM restore_json_test`)
		require.NoError(t, err)

		encoded := base64.StdEncoding.EncodeToString([]byte(`{"Docs":"https://example.com"}`))
		err = restoreTableData(map[string]*zip.File{
			"restore_json_test": zipEntry(t, "database/restore_json_test.json", `[{"id":1,"settings":"`+encoded+`"}]`),
		})
		require.NoError(t, err)

		row := &restoreJSONTest{ID: 1}
		has, err := engine.Get(row)
		require.NoError(t, err)
		require.True(t, has)
		assert.Equal(t, map[string]any{"Docs": "https://example.com"}, row.Settings)
	})
}
