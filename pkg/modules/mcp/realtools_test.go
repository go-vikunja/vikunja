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

package mcp

import (
	"encoding/json"
	"testing"

	"code.vikunja.io/api/pkg/config"
	apiv2 "code.vikunja.io/api/pkg/routes/api/v2"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/labstack/echo/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func realTools(t *testing.T) map[string]*tool {
	t.Helper()
	config.InitDefaultConfig()
	e := echo.New()
	api := apiv2.NewAPI(e, e.Group(apiv2.GroupPrefix))
	apiv2.RegisterAll(api)
	index, _, err := buildTools(api.OpenAPI(), apiv2.GroupPrefix)
	require.NoError(t, err)
	return index
}

func walkSchema(s *jsonschema.Schema, path string, visit func(path string, s *jsonschema.Schema)) {
	if s == nil {
		return
	}
	visit(path, s)
	for name, p := range s.Properties {
		walkSchema(p, path+"."+name, visit)
	}
	walkSchema(s.Items, path+"[]", visit)
	if s.AdditionalProperties != nil {
		walkSchema(s.AdditionalProperties, path+"{}", visit)
	}
	for _, list := range [][]*jsonschema.Schema{s.AnyOf, s.OneOf, s.AllOf} {
		for _, v := range list {
			walkSchema(v, path, visit)
		}
	}
}

// Largest real schema is ~4.5 KB; before read-only stripping it was 125 KB.
const maxInputSchemaBytes = 7000

func TestRealTools_InputSchemasHaveNoReadOnlyProperties(t *testing.T) {
	for name, tl := range realTools(t) {
		walkSchema(tl.spec.schema, name, func(path string, s *jsonschema.Schema) {
			if s.ReadOnly {
				t.Errorf("%s is read-only", path)
			}
		})
	}
}

func TestRealTools_InputSchemaSizeBudget(t *testing.T) {
	for name, tl := range realTools(t) {
		raw, err := json.Marshal(tl.spec.schema)
		require.NoError(t, err)
		if len(raw) > maxInputSchemaBytes {
			t.Errorf("%s input schema is %d bytes, budget %d", name, len(raw), maxInputSchemaBytes)
		}
	}
}

func TestRealTools_CreateKeepsBucketID(t *testing.T) {
	assert.Contains(t, realTools(t)["tasks_create"].spec.schema.Properties, "bucket_id")
}

func TestRealTools_WriteToolsTakeFields(t *testing.T) {
	tools := realTools(t)
	for _, name := range []string{
		"tasks_create",
		"tasks_update",
		"tasks_bulk_create",
		"task_comments_create",
	} {
		assert.Equal(t, projectBody, tools[name].spec.projection, name)
		assert.Contains(t, tools[name].spec.schema.Properties, fieldsParam, name)
	}
	// Its fields argument names the task fields to write.
	assert.Equal(t, noProjection, tools["tasks_bulk_update"].spec.projection)
}

func TestRealTools_UnwritableHintOnlyWhenPassed(t *testing.T) {
	spec := realTools(t)["tasks_update"].spec
	_, err := decodeArgs(spec, json.RawMessage(`{"task":4,"bucket_id":1}`))
	require.Error(t, err)
	assert.Contains(t, err.Error(), "task_bucket_update")
	_, err = decodeArgs(spec, json.RawMessage(`{"task":4,"bogus":1}`))
	require.Error(t, err)
	assert.NotContains(t, err.Error(), "task_bucket_update")
}
