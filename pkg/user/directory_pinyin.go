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

package user

import (
	"strings"
	"unicode"

	"github.com/mozillazg/go-pinyin"
	"xorm.io/builder"
	"xorm.io/xorm"
)

// Only romanized terms trigger the supplemental scan. Native names, employee
// numbers, emails and wildcard-like input still use the normal SQL search.
func directoryPinyinTerm(term string) string {
	term = strings.ReplaceAll(strings.ToLower(term), "ü", "v")
	term = strings.Join(strings.Fields(term), "")
	if len(term) < 2 || len(term) > 64 {
		return ""
	}
	for _, c := range term {
		if c < 'a' || c > 'z' {
			return ""
		}
	}
	return term
}

func directoryPinyinName(name string) (full, initials string) {
	args := pinyin.NewArgs()
	args.Style = pinyin.NORMAL
	var romanized, acronym strings.Builder
	hasHan, inLatinWord := false, false
	for _, c := range strings.ToLower(name) {
		if unicode.Is(unicode.Han, c) {
			hasHan = true
			inLatinWord = false
			if reading := pinyin.SinglePinyin(c, args); len(reading) > 0 && reading[0] != "" {
				syllable := strings.ReplaceAll(reading[0], "ü", "v")
				romanized.WriteString(syllable)
				acronym.WriteByte(syllable[0])
			}
			continue
		}
		if c == 'ü' {
			c = 'v'
		}
		if c >= 'a' && c <= 'z' {
			romanized.WriteRune(c)
			if !inLatinWord {
				acronym.WriteRune(c)
			}
			inLatinWord = true
		} else {
			inLatinWord = false
		}
	}
	if !hasHan {
		return "", ""
	}
	return romanized.String(), acronym.String()
}

func directoryPinyinMatch(s *xorm.Session, queryParts []string, scope builder.Cond) (builder.Cond, error) {
	terms := make([]string, 0, len(queryParts))
	for _, part := range queryParts {
		if term := directoryPinyinTerm(part); term != "" {
			terms = append(terms, term)
		}
	}
	if len(terms) == 0 || scope == nil {
		return nil, nil
	}

	// Only fetch the fields needed for transliteration, not complete user rows.
	scope = builder.And(scope, builder.Neq{"name": ""}, builder.Or(
		builder.IsNull{"bot_owner_id"}, builder.Eq{"bot_owner_id": 0},
	))
	type candidate struct {
		ID   int64
		Name string
	}
	rows, err := s.Table("users").Cols("id", "name").Where(scope).Rows(&candidate{})
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var ids []int64
	for rows.Next() {
		var entry candidate
		if err := rows.Scan(&entry); err != nil {
			return nil, err
		}
		full, initials := directoryPinyinName(entry.Name)
		for _, term := range terms {
			if strings.Contains(full, term) || strings.HasPrefix(initials, term) {
				ids = append(ids, entry.ID)
				break
			}
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(ids) == 0 {
		return nil, nil
	}
	return builder.And(scope, builder.In("id", ids)), nil
}
