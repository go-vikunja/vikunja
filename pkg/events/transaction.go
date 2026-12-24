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

package events

import (
	"context"

	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/log"

	"xorm.io/xorm"
)

// Transaction commits what fn wrote, then dispatches the events queued on s. An error or a panic drops both.
// SQLite blocks all other writers while fn runs, so keep password hashing and network calls out of it.
func Transaction(ctx context.Context, fn func(s *xorm.Session) error) error {
	s, err := db.NewWriteSession()
	if err != nil {
		return err
	}
	defer func() {
		if err := s.Close(); err != nil {
			log.Errorf("Could not close session: %s", err)
		}
	}()
	defer CleanupPending(s)

	if err := fn(s); err != nil {
		return err
	}
	if err := s.Commit(); err != nil {
		return err
	}

	DispatchPending(ctx, s)
	return nil
}
