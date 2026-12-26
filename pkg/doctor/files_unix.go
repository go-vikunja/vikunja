//go:build !windows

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
	"errors"
	"fmt"
	"os"
	"os/user"
	"strconv"
	"syscall"

	"code.vikunja.io/api/pkg/utils"
	"golang.org/x/sys/unix"
)

func checkDiskSpace(path string) CheckResult {
	var stat unix.Statfs_t
	if err := unix.Statfs(path, &stat); err != nil {
		return fail("Disk space", err)
	}

	// Available space in bytes
	availableBytes := stat.Bavail * uint64(stat.Bsize)
	availableGB := float64(availableBytes) / (1024 * 1024 * 1024)

	return pass("Disk space", fmt.Sprintf("%.1f GB available", availableGB))
}

func checkDirectoryOwnership(info os.FileInfo) []CheckResult {
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return []CheckResult{pass("Directory owner", "unable to determine ownership")}
	}

	uid := stat.Uid
	gid := stat.Gid

	ownerName := strconv.FormatUint(uint64(uid), 10)
	groupName := strconv.FormatUint(uint64(gid), 10)

	if u, err := user.LookupId(ownerName); err == nil {
		ownerName = u.Username
	}
	if g, err := user.LookupGroupId(groupName); err == nil {
		groupName = g.Name
	}

	currentUID := os.Getuid()

	results := []CheckResult{
		pass("Directory owner", fmt.Sprintf("%s:%s (uid=%d, gid=%d)", ownerName, groupName, uid, gid)),
	}

	nsActive := utils.IsUserNamespaceActive()

	switch {
	case currentUID != 0 && currentUID != int(uid):
		errMsg := fmt.Sprintf(
			"directory owned by uid %d but Vikunja runs as uid %d",
			uid, currentUID,
		)
		if nsActive {
			if hostUID, ok := utils.MapToHostUID(int64(currentUID)); ok {
				errMsg += fmt.Sprintf(" (user namespace active, host uid=%d)", hostUID)
			}
		}
		results = append(results, fail("Ownership match", errors.New(errMsg)))
	case currentUID != 0 && nsActive:
		matchResult := pass("Ownership match", fmt.Sprintf("uid %d matches", currentUID))
		if hostUID, ok := utils.MapToHostUID(int64(currentUID)); ok {
			matchResult.Lines = []string{
				fmt.Sprintf("WARNING: user namespace active — uid %d maps to host uid %d,", currentUID, hostUID),
				"which may differ from the actual host directory owner.",
				"If writes fail, ensure the host directory is owned by the mapped host uid,",
				"or run the container with --user 0:0.",
			}
		}
		results = append(results, matchResult)
	}

	return results
}
