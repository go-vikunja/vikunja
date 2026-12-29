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

package planka

import (
	"os"
	"testing"
	"time"

	"code.vikunja.io/api/pkg/config"
	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/events"
	"code.vikunja.io/api/pkg/files"
	"code.vikunja.io/api/pkg/log"
	"code.vikunja.io/api/pkg/models"
	"code.vikunja.io/api/pkg/modules/migration"
	"code.vikunja.io/api/pkg/user"
	"code.vikunja.io/api/pkg/utils"
)

func TestMain(m *testing.M) {
	log.InitLogger()
	config.InitDefaultConfig()
	// httptest servers listen on 127.0.0.1
	config.OutgoingRequestsAllowNonRoutableIPs.Set(true)

	utils.RetryBaseDelay = time.Millisecond

	files.InitTests()
	user.InitTests()
	models.SetupTests()
	// The storage quota query reads migration_status, which models.SetupTests does not sync.
	x, err := db.CreateTestEngine()
	if err != nil {
		log.Fatal(err)
	}
	if err := x.Sync2(&migration.Status{}); err != nil {
		log.Fatal(err)
	}
	events.Fake()

	os.Exit(m.Run())
}
