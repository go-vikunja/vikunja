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

package files

import (
	"bytes"
	"sync"
	"testing"

	"code.vikunja.io/api/pkg/config"
	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/log"
	"code.vikunja.io/api/pkg/modules/keyvalue"
)

// InitTestFileHandler initializes a new memory file system for testing
func InitTestFileHandler() {
	setDefaultLocalConfig()
	storage = newMemStorage()
}

func initFixtures(t *testing.T) {
	t.Helper()
	// DB fixtures
	db.LoadAndAssertFixtures(t)
	// File fixtures
	InitTestFileFixtures(t)
	if err := config.SetMaxFileSizeMBytesFromString("20MB"); err != nil {
		t.Fatal(err)
	}
}

// InitTestFileFixtures initializes file fixtures
func InitTestFileFixtures(t *testing.T) {
	t.Helper()
	testfile := &File{ID: 1}
	if err := storage.Write(testfile.fileID(), bytes.NewReader([]byte("testfile1")), 9); err != nil {
		t.Fatal(err)
	}
}

var syncTestTables sync.Once

// InitTests handles the actual bootstrapping of the test env
func InitTests() {
	var err error
	x, err = db.CreateTestEngine()
	if err != nil {
		log.Fatal(err)
	}

	syncTestTables.Do(func() {
		if err := x.Sync2(GetTables()...); err != nil {
			log.Fatal(err)
		}
	})

	err = db.InitTestFixtures("files")
	if err != nil {
		log.Fatal(err)
	}

	InitTestFileHandler()

	keyvalue.InitStorage()
}
