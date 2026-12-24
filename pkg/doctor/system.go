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

package doctor

import (
	"fmt"
	"os"
	osuser "os/user"
	"runtime"

	"code.vikunja.io/api/pkg/utils"
	"code.vikunja.io/api/pkg/version"
)

// CheckSystem returns system information checks.
func CheckSystem() CheckGroup {
	results := []CheckResult{
		checkVersion(),
		checkGoVersion(),
		checkOS(),
		checkUser(),
		checkWorkingDirectory(),
		checkUserNamespace(),
	}

	return CheckGroup{
		Name:    "System",
		Results: results,
	}
}

func checkVersion() CheckResult {
	return pass("Version", version.Version)
}

func checkGoVersion() CheckResult {
	return pass("Go", runtime.Version())
}

func checkOS() CheckResult {
	return pass("OS", fmt.Sprintf("%s/%s", runtime.GOOS, runtime.GOARCH))
}

func checkUser() CheckResult {
	value := "unknown"
	if u, err := osuser.Current(); err == nil {
		value = u.Username
	}

	// Windows has no numeric user id, Getuid returns -1 there.
	if uid := os.Getuid(); uid != -1 {
		value = fmt.Sprintf("%s (uid=%d)", value, uid)
	}

	return pass("User", value)
}

func checkWorkingDirectory() CheckResult {
	wd, err := os.Getwd()
	if err != nil {
		return fail("Working directory", err)
	}

	return pass("Working directory", wd)
}

func checkUserNamespace() CheckResult {
	if !utils.IsUserNamespaceActive() {
		return pass("User namespace", "not active")
	}

	result := pass("User namespace", "active ("+utils.UIDMappingSummary()+")")
	result.Lines = []string{"UIDs inside this container are remapped. See directory ownership check for details."}
	return result
}
