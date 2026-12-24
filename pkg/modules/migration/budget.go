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

package migration

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
)

// ImportBudget caps what one import job decodes from a source API.
type ImportBudget struct {
	MaxResponseBytes int64
	BytesLeft        int64
	EntitiesLeft     int64
}

// NewImportBudget allows 4 entities per item, the recorded Planka and Kaneo fixtures need at most 3.
func NewImportBudget() *ImportBudget {
	return &ImportBudget{
		MaxResponseBytes: 4 << 20,
		BytesLeft:        128 << 20,
		EntitiesLeft:     MaxItems() * 4,
	}
}

// Decode counts every object and array entry, including nulls, and shares the byte budget across calls.
func (b *ImportBudget) Decode(body io.Reader, out any) error {
	raw, err := io.ReadAll(io.LimitReader(body, min(b.MaxResponseBytes, b.BytesLeft)+1))
	b.BytesLeft -= int64(len(raw))
	if b.BytesLeft < 0 {
		return &ErrImportBudgetExceeded{Exceeded: "aggregate response bytes"}
	}
	if int64(len(raw)) > b.MaxResponseBytes {
		return &ErrImportBudgetExceeded{Exceeded: "response bytes"}
	}
	if err != nil {
		return err
	}

	// Each array entry allocates a slice element, including null entries.
	var containers []json.Delim
	dec := json.NewDecoder(bytes.NewReader(raw))
	for {
		tok, err := dec.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return err
		}
		d, _ := tok.(json.Delim)
		if d == '}' || d == ']' {
			containers = containers[:len(containers)-1]
			continue
		}
		if d == '{' || (len(containers) > 0 && containers[len(containers)-1] == '[') {
			b.EntitiesLeft--
			if b.EntitiesLeft < 0 {
				return &ErrImportBudgetExceeded{Exceeded: "decoded entities"}
			}
		}
		if d == '{' || d == '[' {
			containers = append(containers, d)
		}
	}
	return json.Unmarshal(raw, out)
}
