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

package db

import (
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"xorm.io/builder"
	"xorm.io/xorm/schemas"
)

// ILIKE returns an ILIKE query on postgres and a LIKE query on all other platforms.
// Postgres' is case-sensitive by default.
// To work around this, we're using ILIKE as opposed to normal LIKE statements.
// ILIKE is preferred over LOWER(text) LIKE for performance reasons.
// See https://stackoverflow.com/q/7005302/10924593
func ILIKE(column, search string) builder.Cond {
	if Type() == schemas.POSTGRES {
		return builder.Expr(foldAccents(column)+" ILIKE "+foldAccents("?"), "%"+search+"%")
	}

	return &builder.Like{column, "%" + search + "%"}
}

// SearchRelevanceOrder returns an ORDER BY expression and its args ranking rows
// whose columns equal search first, then rows where one starts with it.
func SearchRelevanceOrder(search string, columns ...string) (string, []any) {
	exact := make([]string, 0, len(columns))
	prefix := make([]string, 0, len(columns))
	args := make([]any, 0, len(columns)*2)
	for _, column := range columns {
		exact = append(exact, "LOWER("+foldAccents(column)+") = LOWER("+foldAccents("?")+")")
		args = append(args, search)
	}
	for _, column := range columns {
		prefix = append(prefix, "LOWER("+foldAccents(column)+") LIKE LOWER("+foldAccents("?")+")")
		args = append(args, search+"%")
	}
	order := "CASE WHEN " + strings.Join(exact, " OR ") +
		" THEN 0 WHEN " + strings.Join(prefix, " OR ") +
		" THEN 1 ELSE 2 END"
	return order, args
}

func UnaccentAvailable() bool {
	return Type() == schemas.POSTGRES && unaccentAvailable
}

func foldAccents(expr string) string {
	if UnaccentAvailable() {
		return "unaccent(" + expr + ")"
	}
	return expr
}

func ParadeDBAvailable() bool {
	return Type() == schemas.POSTGRES && paradedbInstalled
}

// MultiFieldSearch performs an optimized search across multiple fields for ParadeDB
// using a single query rather than multiple OR conditions.
// Falls back to individual ILIKE queries for PGroonga and standard PostgreSQL.
func MultiFieldSearch(fields []string, search string) builder.Cond {
	return MultiFieldSearchWithTableAlias(fields, search, "")
}

// MultiFieldSearchWithTableAlias performs an optimized search across multiple fields for ParadeDB
// with support for table aliases. When tableAlias is provided, it will be used to prefix field names
// for non-ParadeDB queries and the id field for ParadeDB queries.
func MultiFieldSearchWithTableAlias(fields []string, search, tableAlias string) builder.Cond {
	return MultiFieldSearchWithBoosts(fields, nil, search, tableAlias)
}

// minFuzzyWordLength is the shortest word that may be matched fuzzily. With edit
// distance 1 plus prefix matching, deleting a character from a 1-2 character word
// leaves a 0-1 character prefix that matches nearly every token.
const minFuzzyWordLength = 3

// splitSearchWords separates words too short for fuzzy matching from the rest. Without
// short words the search is returned untouched so ParadeDB tokenizes it as before.
// Short words are lowercased: regex patterns are not run through the analyzer.
func splitSearchWords(search string) (fuzzy string, prefixes []string) {
	words := strings.FieldsFunc(search, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})

	var long, short []string
	for _, w := range words {
		if utf8.RuneCountInString(w) < minFuzzyWordLength {
			short = append(short, strings.ToLower(w))
		} else {
			long = append(long, w)
		}
	}
	if len(short) == 0 {
		return search, nil
	}
	return strings.Join(long, " "), short
}

// MultiFieldSearchWithBoosts is MultiFieldSearchWithTableAlias with a relevance boost
// factor per field, matched by position (0 or 1 means no boost). Boosts only affect
// ParadeDB scoring; the substring fallback has no notion of relevance.
func MultiFieldSearchWithBoosts(fields []string, boosts []float64, search, tableAlias string) builder.Cond {
	if Type() == schemas.POSTGRES && paradedbInstalled {
		fuzzyWords, prefixWords := splitSearchWords(search)
		conditions := make([]builder.Cond, len(fields))
		for i, field := range fields {
			fieldName := field
			if tableAlias != "" {
				fieldName = tableAlias + "." + field
			}
			boost := ""
			if i < len(boosts) && boosts[i] > 0 && boosts[i] != 1 {
				boost = "::pdb.boost(" + strconv.FormatFloat(boosts[i], 'f', -1, 64) + ")"
			}

			var exprs []string
			var args []interface{}
			if fuzzyWords != "" {
				exprs = append(exprs, fieldName+" ||| ?::pdb.fuzzy(1, t)"+boost)
				args = append(args, fuzzyWords)
			}
			// fuzzy(0, t) does not prefix-match, and phrase_prefix needs term positions
			// the bm25 index does not record. Words are letters and digits only, so the
			// pattern needs no escaping.
			for _, w := range prefixWords {
				exprs = append(exprs, fieldName+" @@@ pdb.regex(?::text)"+boost)
				args = append(args, w+".*")
			}
			expr := strings.Join(exprs, " OR ")
			if len(exprs) > 1 {
				expr = "(" + expr + ")"
			}
			conditions[i] = builder.Expr(expr, args...)
		}
		if len(conditions) == 1 {
			return conditions[0]
		}
		return builder.Or(conditions...)
	}

	// For non-PostgreSQL databases, use ILIKE on all fields
	conditions := make([]builder.Cond, len(fields))
	for i, field := range fields {
		// Add table alias to field name if provided
		fieldName := field
		if tableAlias != "" {
			fieldName = tableAlias + "." + field
		}
		conditions[i] = ILIKE(fieldName, search)
	}
	return builder.Or(conditions...)
}

// IsMySQLDuplicateEntryError checks if the given error is a MySQL duplicate entry error
// for the specified unique key constraint.
func IsMySQLDuplicateEntryError(err error, constraintName string) bool {
	if err == nil {
		return false
	}

	errStr := strings.ToLower(err.Error())

	// Check for MySQL Error 1062 (duplicate entry) and the specific constraint
	return strings.Contains(errStr, "error 1062") &&
		strings.Contains(errStr, "duplicate entry") &&
		strings.Contains(errStr, strings.ToLower(constraintName))
}

// IsUniqueConstraintError checks if the given error is a unique constraint violation
// for the specified constraint across all supported database types.
func IsUniqueConstraintError(err error, constraintName string) bool {
	if err == nil {
		return false
	}

	errStr := strings.ToLower(err.Error())
	constraintNameLower := strings.ToLower(constraintName)

	// MySQL: Error 1062 (23000): Duplicate entry ... for key ...
	if strings.Contains(errStr, "error 1062") &&
		strings.Contains(errStr, "duplicate entry") &&
		strings.Contains(errStr, constraintNameLower) {
		return true
	}

	// PostgreSQL: duplicate key value violates unique constraint "constraint_name"
	if strings.Contains(errStr, "duplicate key value violates unique constraint") &&
		strings.Contains(errStr, constraintNameLower) {
		return true
	}

	// SQLite: UNIQUE constraint failed: table.column
	if strings.Contains(errStr, "unique constraint failed") ||
		(strings.Contains(errStr, "constraint failed") && strings.Contains(errStr, "unique")) {
		// For SQLite, we check if it mentions the constraint or table.column pattern
		return strings.Contains(errStr, constraintNameLower) ||
			strings.Contains(errStr, "task_buckets")
	}

	return false
}
