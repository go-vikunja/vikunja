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
	"time"

	"src.techknowlogick.com/xormigrate"
	"xorm.io/xorm"
)

type savedFilterUsers20261212224659 struct {
	ID       int64     `xorm:"bigint autoincr not null unique pk"`
	FilterID int64     `xorm:"bigint not null unique(filter_user)"`
	UserID   int64     `xorm:"bigint not null index unique(filter_user)"`
	Created  time.Time `xorm:"created not null"`
}

func (savedFilterUsers20261212224659) TableName() string {
	return "saved_filter_users"
}

func init() {
	migrations = append(migrations, &xormigrate.Migration{
		ID:          "20261212224659",
		Description: "Add saved_filter_users to share saved filters read only with users",
		Migrate: func(tx *xorm.Engine) error {
			return tx.Sync(savedFilterUsers20261212224659{}) //nolint:forbidigo // brand-new table, nothing to drop
		},
		Rollback: func(tx *xorm.Engine) error {
			return tx.DropTables(savedFilterUsers20261212224659{})
		},
	})
}
