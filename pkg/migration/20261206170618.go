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

// url is capped at 750 so (task_id, url) fits MySQL's 3072-byte index limit in utf8mb4.
// Binary collation: URL paths are case-sensitive, MySQL's default collation is not. Ignored elsewhere.
type taskReferences20261206170618 struct {
	ID          int64     `xorm:"bigint autoincr not null unique pk"`
	TaskID      int64     `xorm:"bigint not null index unique(task_url)"`
	URL         string    `xorm:"varchar(750) not null collate utf8mb4_bin unique(task_url)"`
	Title       string    `xorm:"text not null"`
	Provider    string    `xorm:"varchar(100) null"`
	Kind        string    `xorm:"varchar(100) null"`
	StatusLabel string    `xorm:"varchar(250) null"`
	StatusTone  string    `xorm:"varchar(20) null"`
	MimeType    string    `xorm:"varchar(250) null"`
	CreatedByID int64     `xorm:"bigint not null"`
	Created     time.Time `xorm:"created not null"`
	Updated     time.Time `xorm:"updated not null"`
}

func (taskReferences20261206170618) TableName() string {
	return "task_references"
}

func createTaskReferences20261206170618(tx *xorm.Engine) error {
	return tx.Sync(taskReferences20261206170618{}) //nolint:forbidigo // brand-new table, nothing to drop
}

func init() {
	migrations = append(migrations, &xormigrate.Migration{
		ID:          "20261206170618",
		Description: "Add task_references table for links to external systems",
		Migrate:     createTaskReferences20261206170618,
		Rollback: func(tx *xorm.Engine) error {
			return tx.DropTables(taskReferences20261206170618{})
		},
	})
}
