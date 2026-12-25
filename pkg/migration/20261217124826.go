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

func disableInaccessibleWebhooks(tx *xorm.Engine) error {
	_, err := tx.Exec(`UPDATE webhooks SET is_enabled = false
WHERE is_enabled = true AND project_id > 0
AND NOT EXISTS (SELECT 1 FROM users u WHERE u.id = webhooks.owner_id AND u.is_admin = true)
AND NOT EXISTS (SELECT 1 FROM project_ancestors a JOIN projects p ON p.id = a.ancestor_id
 WHERE a.project_id = webhooks.project_id AND p.owner_id = webhooks.owner_id)
AND NOT EXISTS (SELECT 1 FROM project_ancestors a JOIN users_projects up ON up.project_id = a.ancestor_id
 WHERE a.project_id = webhooks.project_id AND up.user_id = webhooks.owner_id)
AND NOT EXISTS (SELECT 1 FROM project_ancestors a JOIN team_projects tp ON tp.project_id = a.ancestor_id
 JOIN team_members tm ON tm.team_id = tp.team_id
 WHERE a.project_id = webhooks.project_id AND tm.user_id = webhooks.owner_id)`)
	return err
}

func init() {
	migrations = append(migrations, &xormigrate.Migration{
		ID:          "20261217124826",
		Description: "Disable project webhooks whose owners lost access",
		Migrate:     disableInaccessibleWebhooks,
		Rollback: func(tx *xorm.Engine) error {
			return nil
		},
	})
}
