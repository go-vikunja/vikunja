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

package avatar

import (
	"encoding/base64"
	"strings"
	"testing"

	"code.vikunja.io/api/pkg/modules/avatar/botmarble"
	"code.vikunja.io/api/pkg/user"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDataURI(t *testing.T) {
	for _, provider := range []string{"initials", "marble", "empty"} {
		t.Run(provider, func(t *testing.T) {
			result, err := DataURI(t.Context(), &user.User{
				ID:             1,
				Username:       "testuser",
				Name:           "Test User",
				AvatarProvider: provider,
			}, 64)
			if err != nil {
				t.Fatalf("Expected no error, got: %v", err)
			}
			if !strings.HasPrefix(result, "data:image/svg+xml;base64,") {
				t.Errorf("Expected data URI with SVG base64, got: %s", result)
			}
			// Basic sanity check for reasonable length
			if len(result) < 50 {
				t.Errorf("Expected longer data URI, got: %s", result)
			}
		})
	}
}

func TestDataURIForBot(t *testing.T) {
	bot := &user.User{
		ID:             1,
		Username:       "bot-test",
		BotOwnerID:     2,
		AvatarProvider: "initials",
	}
	want, _, err := (&botmarble.Provider{}).GetAvatar(t.Context(), bot, 20)
	require.NoError(t, err)

	result, err := DataURI(t.Context(), bot, 20)
	require.NoError(t, err)
	assert.Equal(t, "data:image/svg+xml;base64,"+base64.StdEncoding.EncodeToString(want), result)
}
