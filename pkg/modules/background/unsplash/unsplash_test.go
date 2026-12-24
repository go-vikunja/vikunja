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

package unsplash

import (
	"testing"
	"time"

	"code.vikunja.io/api/pkg/modules/keyvalue"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSearchEmptyQueryPageBeyondMax(t *testing.T) {
	keyvalue.InitStorage()

	result, err := (&Provider{}).Search(nil, "", maxEmptySearchPage+1)

	require.NoError(t, err)
	assert.Empty(t, result)
	keys, err := keyvalue.ListKeys(featuredCachePrefix)
	require.NoError(t, err)
	assert.Empty(t, keys)
}

func TestSearchEmptyQueryServesCachedPage(t *testing.T) {
	keyvalue.InitStorage()
	_, err := keyvalue.RememberFor(featuredCachePrefix+"1", time.Hour, func() ([]*Photo, error) {
		return []*Photo{{ID: "cached"}}, nil
	})
	require.NoError(t, err)

	result, err := (&Provider{}).Search(nil, "", 0)

	require.NoError(t, err)
	require.Len(t, result, 1)
	assert.Equal(t, "cached", result[0].ID)
}
