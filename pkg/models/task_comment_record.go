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

package models

import (
	"time"

	"code.vikunja.io/api/pkg/user"

	"xorm.io/xorm"
)

// CommentRecord is a comment as pushed to other clients. Reactions change without a comment event and are left out.
type CommentRecord struct {
	ID      int64      `json:"id"`
	Comment string     `json:"comment"`
	Author  *user.User `json:"author"`
	Created time.Time  `json:"created"`
	Updated time.Time  `json:"updated"`
}

// LoadCommentRecord returns nil if the task has no such comment. It does not check permissions.
func LoadCommentRecord(s *xorm.Session, taskID, commentID int64) (*CommentRecord, error) {
	comment := &TaskComment{
		ID:     commentID,
		TaskID: taskID,
	}
	err := comment.ReadOne(s, nil)
	if IsErrTaskCommentDoesNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &CommentRecord{
		ID:      comment.ID,
		Comment: comment.Comment,
		Author:  comment.Author,
		Created: comment.Created,
		Updated: comment.Updated,
	}, nil
}
