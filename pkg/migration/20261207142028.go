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
	"src.techknowlogick.com/xormigrate"
	"xorm.io/xorm"
	"xorm.io/xorm/schemas"
)

type users20261207142028 struct {
	EmployeeNumber *string `xorm:"varchar(64) null unique"`
}

func (users20261207142028) TableName() string {
	return "users"
}

func init() {
	migrations = append(migrations, &xormigrate.Migration{
		ID:          "20261207142028",
		Description: "Add optional unique employee numbers to users",
		Migrate:     addUserEmployeeNumber,
		Rollback: func(tx *xorm.Engine) error {
			return nil
		},
	})
}

func addUserEmployeeNumber(tx *xorm.Engine) error {
	if err := partialSync(tx, users20261207142028{}); err != nil {
		return err
	}
	// A partial sync deliberately skips unique constraints. Use the dialect's
	// index name and check first so an interrupted migration can be retried.
	index := &schemas.Index{Name: "employee_number", Type: schemas.UniqueType, Cols: []string{"employee_number"}}
	checkSQL, args := tx.Dialect().IndexCheckSQL("users", index.XName("users"))
	existing, err := tx.Query(append([]any{checkSQL}, args...)...)
	if err != nil || len(existing) != 0 {
		return err
	}
	_, err = tx.Exec(tx.Dialect().CreateIndexSQL("users", index))
	return err
}
