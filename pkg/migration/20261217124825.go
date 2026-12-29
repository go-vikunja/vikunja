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
)

func uniqueTOTPUsers(tx *xorm.Engine) error {
	_, err := tx.Exec(`DELETE FROM totp WHERE id IN (
		SELECT id FROM (
			SELECT id, ROW_NUMBER() OVER (
				PARTITION BY user_id ORDER BY CASE WHEN enabled THEN 0 ELSE 1 END, id
			) AS position_in_user FROM totp
		) ranked WHERE position_in_user > 1
	)`)
	if err != nil {
		return err
	}
	_, err = tx.Exec("CREATE UNIQUE INDEX UQE_totp_user_id ON totp (user_id)")
	return err
}

func init() {
	migrations = append(migrations, &xormigrate.Migration{
		ID:          "20261217124825",
		Description: "Keep one authenticator per user",
		Migrate:     uniqueTOTPUsers,
		Rollback: func(tx *xorm.Engine) error {
			return nil
		},
	})
}
