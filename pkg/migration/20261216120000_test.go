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
	"slices"
	"testing"
	"time"

	"code.vikunja.io/api/pkg/db"

	"github.com/stretchr/testify/require"
	"src.techknowlogick.com/xormigrate"
	"xorm.io/builder"
)

type oauthCodesBefore20261216120000 struct {
	ID                  int64     `xorm:"autoincr not null unique pk"`
	UserID              int64     `xorm:"bigint not null"`
	Code                string    `xorm:"varchar(128) not null unique index"`
	ExpiresAt           time.Time `xorm:"not null"`
	ClientID            string    `xorm:"varchar(255) not null"`
	RedirectURI         string    `xorm:"text not null"`
	CodeChallenge       string    `xorm:"varchar(128) not null"`
	CodeChallengeMethod string    `xorm:"varchar(10) not null"`
	Scope               string    `xorm:"varchar(255) null"`
	Resource            string    `xorm:"text null"`
	Created             time.Time `xorm:"created not null"`
}

func (oauthCodesBefore20261216120000) TableName() string { return "oauth_codes" }

func TestAddOAuthCodeTokenTitle20261216120000(t *testing.T) {
	x, err := db.CreateTestEngine()
	require.NoError(t, err)

	t.Cleanup(func() {
		require.NoError(t, x.DropTables(oauthCodesBefore20261216120000{}))
	})
	require.NoError(t, x.DropTables(oauthCodesBefore20261216120000{}))
	require.NoError(t, x.Sync2(oauthCodesBefore20261216120000{}))

	_, err = x.Insert(&oauthCodesBefore20261216120000{
		UserID:              1,
		Code:                "existing",
		ExpiresAt:           time.Now().Add(time.Minute),
		ClientID:            "client",
		RedirectURI:         "http://127.0.0.1/callback",
		CodeChallenge:       "challenge",
		CodeChallengeMethod: "S256",
	})
	require.NoError(t, err)

	before := tableMeta20261126080432(t, x, "oauth_codes")

	idx := slices.IndexFunc(migrations, func(m *xormigrate.Migration) bool { return m.ID == "20261216120000" })
	require.NotEqual(t, -1, idx)
	require.NoError(t, migrations[idx].Migrate(x))

	after := tableMeta20261126080432(t, x, "oauth_codes")
	col := after.GetColumn("token_title")
	require.NotNil(t, col, "oauth_codes.token_title missing")
	require.True(t, col.Nullable, "oauth_codes.token_title must be nullable")
	for _, column := range before.ColumnsSeq() {
		require.NotNilf(t, after.GetColumn(column), "migration dropped column oauth_codes.%s", column)
	}
	for indexName, index := range before.Indexes {
		preserved, found := after.Indexes[indexName]
		require.Truef(t, found, "migration dropped index %s on oauth_codes", indexName)
		require.Equal(t, index.Type, preserved.Type)
		require.Equal(t, index.Cols, preserved.Cols)
	}

	untouched, err := x.Table("oauth_codes").Where(builder.IsNull{"token_title"}).Count()
	require.NoError(t, err)
	require.Equal(t, int64(1), untouched)
}
