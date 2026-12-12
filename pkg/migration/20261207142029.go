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

	"src.techknowlogick.com/xormigrate"
	"xorm.io/xorm"
	"xorm.io/xorm/schemas"
)

func init() {
	migrations = append(migrations, &xormigrate.Migration{
		ID:          "20261207142029",
		Description: "Expand the project identifier to 64 characters",
		Migrate:     expandProjectIdentifier,
		Rollback: func(tx *xorm.Engine) error {
			return nil
		},
	})
}

func expandProjectIdentifier(tx *xorm.Engine) error {
	// SQLite does not enforce VARCHAR lengths; leave its schema and indexes intact.
	var statement string
	switch tx.Dialect().URI().DBType {
	case schemas.SQLITE:
		return nil
	case schemas.POSTGRES:
		statement = "ALTER TABLE projects ALTER COLUMN identifier TYPE VARCHAR(64)"
	case schemas.MYSQL: // MySQL and MariaDB
		statement = "ALTER TABLE projects MODIFY COLUMN identifier VARCHAR(64) NULL"
	default:
		return fmt.Errorf("unsupported database type: %s", tx.Dialect().URI().DBType)
	}
	_, err := tx.Exec(statement)
	return err
}
