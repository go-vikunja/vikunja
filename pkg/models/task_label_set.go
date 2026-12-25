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
	"code.vikunja.io/api/pkg/web"

	"xorm.io/builder"
	"xorm.io/xorm"
)

// SetLabelsByTitle creates a label for every title the auth sees none of.
func (t *Task) SetLabelsByTitle(s *xorm.Session, a web.Auth, titles []string) error {
	labels := make([]*Label, 0, len(titles))
	if len(titles) > 0 {
		visible, err := labelVisibleCond(s, a)
		if err != nil {
			return err
		}
		existing := []*Label{}
		err = s.
			Table("labels").
			Where(builder.And(visible, builder.In("labels.title", titles))).
			OrderBy("labels.id ASC").
			Find(&existing)
		if err != nil {
			return err
		}
		byTitle := make(map[string]*Label, len(existing))
		for _, label := range existing {
			if _, has := byTitle[label.Title]; !has {
				byTitle[label.Title] = label
			}
		}

		for _, title := range titles {
			label, has := byTitle[title]
			if !has {
				label = &Label{Title: title}
				if err := label.Create(s, a); err != nil {
					return err
				}
				byTitle[title] = label
			}
			labels = append(labels, label)
		}
	}

	stored, _, _, err := GetLabelsByTaskIDs(s, []int64{t.ID}, nil, 0)
	if err != nil {
		return err
	}
	t.Labels = make([]*Label, 0, len(stored))
	for _, label := range stored {
		t.Labels = append(t.Labels, &label.Label)
	}
	return t.UpdateTaskLabels(s, a, labels)
}
