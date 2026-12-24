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
	"archive/zip"
	"fmt"
	"io"
	"slices"

	"code.vikunja.io/api/pkg/utils"
)

// WriteToZip copies stored files into the zip, one open file at a time. It skips files without a blob.
func WriteToZip(wr *zip.Writer, ids []int64) error {
	for _, id := range slices.Compact(slices.Sorted(slices.Values(ids))) {
		if err := (&File{ID: id}).writeToZip(wr); err != nil {
			return fmt.Errorf("error writing file %d: %w", id, err)
		}
	}
	return nil
}

func (f *File) writeToZip(wr *zip.Writer) error {
	err := f.LoadFileByID()
	if IsErrFileDoesNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	defer f.File.Close()

	w, err := wr.CreateHeader(&zip.FileHeader{
		Name:   "files/" + f.fileID(),
		Method: utils.CompressionUsed,
	})
	if err != nil {
		return err
	}
	_, err = io.Copy(w, f.File)
	return err
}
