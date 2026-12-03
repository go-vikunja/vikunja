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

package kaneo

import (
	"context"
	"time"

	"code.vikunja.io/api/pkg/log"
	"code.vikunja.io/api/pkg/modules/migration"
	"code.vikunja.io/api/pkg/user"
)

type Migrator struct {
	URL   string `json:"url"`
	Token string `json:"token"`
}

func (*Migrator) Name() string { return "kaneo" }

func (m *Migrator) CheckCredentials(ctx context.Context) error {
	c, err := newClient(m.URL, m.Token)
	if err != nil {
		return err
	}
	// Caps each probe, not the rate-limit waits between them.
	if c.http.Timeout == 0 || c.http.Timeout > 15*time.Second {
		c.http.Timeout = 15 * time.Second
	}
	_, err = c.workspaces(ctx)
	return err
}

func (m *Migrator) Migrate(u *user.User) error {
	c, err := newClient(m.URL, m.Token)
	if err != nil {
		return err
	}
	ws, err := fetchAll(context.Background(), c)
	if err != nil {
		return err
	}
	spool, err := migration.NewSpooledFiles()
	if err != nil {
		return err
	}
	defer func() {
		if cerr := spool.Close(); cerr != nil {
			log.Errorf("[Kaneo Migration] Could not remove downloaded attachments: %s", cerr)
		}
	}()
	storage, err := migration.RemainingUserStorage(u)
	if err != nil {
		return err
	}
	projects, err := convert(ws, c, spool, storage)
	if err != nil {
		return err
	}
	return migration.InsertFromStructureWithFileProvider(projects, u, spool)
}
