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
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"code.vikunja.io/api/pkg/config"
	"code.vikunja.io/api/pkg/files"
)

// s3ProbeTimeout bounds every S3 round trip the check makes. An unreachable but
// well-formed endpoint would otherwise block until the OS TCP timeout.
const s3ProbeTimeout = 12 * time.Second

// CheckFiles returns file storage checks.
func CheckFiles() CheckGroup {
	fileType := config.FilesType.GetString()

	ctx := context.Background()
	if fileType == "s3" {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, s3ProbeTimeout)
		defer cancel()
	}

	group := CheckGroup{Name: fmt.Sprintf("Files (%s)", fileType)}

	// Not InitFileHandler: a diagnostic must not create the storage it reports on.
	if err := files.InitStorageBackend(ctx); err != nil {
		group.Results = []CheckResult{fail("Initialization", storageError(ctx, err))}
		return group
	}

	switch fileType {
	case "local":
		group.Results = checkLocalStorage(ctx)
	case "s3":
		group.Results = checkS3Storage(ctx)
	default:
		group.Results = []CheckResult{fail("Type", fmt.Errorf("unknown storage type: %s", fileType))}
	}

	return group
}

func checkLocalStorage(ctx context.Context) []CheckResult {
	basePath := config.FilesBasePath.GetString()

	results := []CheckResult{pass("Path", basePath)}

	info, err := os.Stat(basePath)
	if err != nil {
		return append(results, fail("Directory exists", err))
	}

	if !info.IsDir() {
		return append(results, fail("Directory exists", fmt.Errorf("%s exists but is not a directory", basePath)))
	}

	results = append(results,
		pass("Directory exists", "yes"),
		pass("Directory permissions", fmt.Sprintf("%04o", info.Mode().Perm())),
	)
	results = append(results, checkDirectoryOwnership(info)...)

	return append(results,
		checkWritable(ctx),
		checkDiskSpace(basePath),
		checkFileStats(basePath),
	)
}

func checkWritable(ctx context.Context) CheckResult {
	if err := files.ValidateFileStorage(ctx); err != nil {
		return fail("Writable", storageError(ctx, err))
	}

	return pass("Writable", "yes")
}

func checkFileStats(basePath string) CheckResult {
	var totalFiles int
	var totalSize int64

	tempDir := filepath.Join(basePath, files.LocalTempDir)
	err := filepath.WalkDir(basePath, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if p == tempDir {
			return fs.SkipDir
		}
		if !d.IsDir() {
			totalFiles++
			info, err := d.Info()
			if err != nil {
				return err
			}
			totalSize += info.Size()
		}
		return nil
	})

	if err != nil {
		return fail("Stored files", fmt.Errorf("error scanning directory: %w", err))
	}

	return pass("Stored files", fmt.Sprintf("%d files, %s total", totalFiles, formatBytes(totalSize)))
}

func formatBytes(b int64) string {
	const (
		kb = 1024
		mb = kb * 1024
		gb = mb * 1024
	)

	switch {
	case b >= gb:
		return fmt.Sprintf("%.1f GB", float64(b)/float64(gb))
	case b >= mb:
		return fmt.Sprintf("%.1f MB", float64(b)/float64(mb))
	case b >= kb:
		return fmt.Sprintf("%.1f KB", float64(b)/float64(kb))
	default:
		return fmt.Sprintf("%d B", b)
	}
}

func checkS3Storage(ctx context.Context) []CheckResult {
	return []CheckResult{
		pass("Endpoint", config.FilesS3Endpoint.GetString()),
		pass("Bucket", config.FilesS3Bucket.GetString()),
		checkWritable(ctx),
	}
}

// storageError replaces the raw backend error with an actionable one when our own
// probe deadline fired.
func storageError(ctx context.Context, err error) error {
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return fmt.Errorf("S3 endpoint %s did not respond within %s", config.FilesS3Endpoint.GetString(), s3ProbeTimeout)
	}
	return err
}
