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

package e2e

import (
	"flag"
	"os"
	"testing"
)

// veansBinary is set by TestMain.
var veansBinary string

// -short skips the package, so `go test ./...` needs no running Vikunja.
func TestMain(m *testing.M) {
	flag.Parse()
	if testing.Short() {
		println("-short requested, skipping veans e2e tests")
		return
	}
	os.Exit(run(m))
}

func run(m *testing.M) int {
	dir, err := os.MkdirTemp("", "veans-bin-*")
	if err != nil {
		println(err.Error())
		return 1
	}
	defer os.RemoveAll(dir)
	if veansBinary, err = buildOrLocate(dir); err != nil {
		println(err.Error())
		return 1
	}
	return m.Run()
}
