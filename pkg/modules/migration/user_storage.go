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
	"fmt"

	"code.vikunja.io/api/pkg/config"
	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/user"

	"github.com/c2h5oh/datasize"
	"xorm.io/builder"
)

// RemainingUserStorage returns how many more bytes an import may store for u under
// migration.vikunjafile.maxuserstorage. It is negative when u is already over the quota.
func RemainingUserStorage(u *user.User) (int64, error) {
	var maxUserStorage datasize.ByteSize
	if err := maxUserStorage.UnmarshalText([]byte(config.MigrationVikunjaFileMaxUserStorage.GetString())); err != nil {
		return 0, fmt.Errorf("could not parse migration.vikunjafile.maxuserstorage: %w", err)
	}
	s := db.NewSession()
	defer s.Close()
	var existingStorage int64
	_, err := s.
		Table("files").
		Select("COALESCE(SUM(size), 0)").
		Where("created_by_id = ?", u.ID).
		// Uploads waiting for their import job are not the user's data, including this import's own.
		And(builder.NotIn("id", builder.Select("upload_file_id").From((&Status{}).TableName()).Where(builder.NotNull{"upload_file_id"}))).
		Get(&existingStorage)
	if err != nil {
		return 0, fmt.Errorf("could not check the storage quota: %w", err)
	}
	return int64(maxUserStorage.Bytes()) - existingStorage, nil //nolint:gosec // config value is bounded in practice
}
