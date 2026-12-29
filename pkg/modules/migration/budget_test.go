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

package migration

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func requireBudgetExceeded(t *testing.T, err error, exceeded string) {
	t.Helper()
	var budgetErr *ErrImportBudgetExceeded
	require.ErrorAs(t, err, &budgetErr)
	require.Equal(t, exceeded, budgetErr.Exceeded)
}

func TestImportBudget(t *testing.T) {
	t.Run("response bytes", func(t *testing.T) {
		b := &ImportBudget{MaxResponseBytes: 10, BytesLeft: 100, EntitiesLeft: 100}
		var out string
		requireBudgetExceeded(t, b.Decode(strings.NewReader(`"0123456789"`), &out), "response bytes")
	})
	t.Run("aggregate response bytes", func(t *testing.T) {
		b := &ImportBudget{MaxResponseBytes: 10, BytesLeft: 15, EntitiesLeft: 100}
		var out []int
		require.NoError(t, b.Decode(strings.NewReader("[1,2,3,4]"), &out))
		requireBudgetExceeded(t, b.Decode(strings.NewReader("[1,2,3,4]"), &out), "aggregate response bytes")
	})
	t.Run("entities count every array entry", func(t *testing.T) {
		b := &ImportBudget{MaxResponseBytes: 100, BytesLeft: 100, EntitiesLeft: 2}
		var out []any
		require.NoError(t, b.Decode(strings.NewReader("[null]"), &out))
		require.Equal(t, []any{nil}, out)
		requireBudgetExceeded(t, b.Decode(strings.NewReader("[null,null]"), &out), "decoded entities")
	})
}
