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
	"io"
	"net/http"
	"strings"
	"testing"

	"code.vikunja.io/api/pkg/modules/background"
	"code.vikunja.io/api/pkg/modules/keyvalue"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSearchEmptyQueryPageBeyondMax(t *testing.T) {
	emptySearchResult = nil
	t.Cleanup(func() { emptySearchResult = nil })

	result, err := (&Provider{}).Search(nil, "", maxEmptySearchPage+1)

	require.NoError(t, err)
	assert.Empty(t, result)
	assert.Nil(t, emptySearchResult)
}

func TestUnsplashSetMissingPhoto(t *testing.T) {
	keyvalue.InitStorage()
	require.NoError(t, keyvalue.Put(cachePrefix+"missing", Photo{}))

	err := (&Provider{}).Set(nil, &background.Image{ID: "missing"}, nil, nil)

	require.ErrorAs(t, err, new(*ErrUnsplashImageDoesNotExist))
	_, exists, err := keyvalue.Get(cachePrefix + "missing")
	require.NoError(t, err)
	assert.False(t, exists)
}

func TestUnsplashPhotoResponse(t *testing.T) {
	var photo Photo
	decode := func(status int, body string) error {
		resp := &http.Response{
			StatusCode: status,
			Body:       io.NopCloser(strings.NewReader(body)),
		}
		defer resp.Body.Close()
		return decodeResponse(resp, &photo)
	}

	err := decode(http.StatusNotFound, `{"errors":["Photo not found"]}`)
	require.ErrorAs(t, err, new(*ErrUnsplashImageDoesNotExist))

	err = decode(http.StatusServiceUnavailable, `{"errors":["Unavailable"]}`)
	require.ErrorContains(t, err, "503")

	err = decode(http.StatusOK, `{"urls":{"raw":"https://images.unsplash.com/photo-1"}}`)
	require.NoError(t, err)
	assert.Equal(t, "https://images.unsplash.com/photo-1", photo.Urls.Raw)
}

func TestUnsplashPhotoLookup(t *testing.T) {
	keyvalue.InitStorage()
	_, err := getUnsplashPhotoInfoByID("")
	require.ErrorAs(t, err, new(*ErrUnsplashImageDoesNotExist))

	photo := Photo{ID: "cached"}
	photo.Urls.Raw = "https://images.unsplash.com/photo-1"
	require.NoError(t, keyvalue.Put(cachePrefix+photo.ID, &photo))
	got, err := getUnsplashPhotoInfoByID(photo.ID)
	require.NoError(t, err)
	assert.Equal(t, &photo, got)
}
