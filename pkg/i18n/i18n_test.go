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

package i18n

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestTP(t *testing.T) {
	tests := map[string]map[int64]string{
		"one hour | %[1]d hours": {
			0: "0 hours",
			1: "one hour",
			2: "2 hours",
		},
		"%[1]d час | %[1]d часа | %[1]d часов": {
			1:  "1 час",
			2:  "2 часа",
			5:  "5 часов",
			12: "12 часов",
			21: "21 час",
		},
		"одна година | %[1]d години | %[1]d годин": {
			1:  "одна година",
			2:  "2 години",
			5:  "5 годин",
			21: "21 годин",
		},
	}

	for translation, counts := range tests {
		translator.translations["test"] = TranslationStore{"hours": translation}
		for count, want := range counts {
			assert.Equal(t, want, TP("test", "hours", count, count))
		}
	}
	delete(translator.translations, "test")
}
