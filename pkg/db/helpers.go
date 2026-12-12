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
		return builder.Expr(column+" ILIKE ?", "%"+search+"%")
	}

	return &builder.Like{column, "%" + search + "%"}
}

// ContainsFold matches literal text, including SQL LIKE metacharacters.
func ContainsFold(column, search string) builder.Cond {
	pattern := "%" + strings.NewReplacer("!", "!!", "%", "!%", "_", "!_").Replace(strings.ToLower(search)) + "%"
	return builder.Expr("LOWER("+column+") LIKE ? ESCAPE '!'", pattern)
}

// SearchTerms matches every whitespace-separated term in at least one of the
// supplied fields. Pass only fields the caller is allowed to search together.
func SearchTerms(search string, fields ...string) builder.Cond {
	terms := strings.Fields(search)
	// Bound the number of predicates for very long free-text queries.
	if len(terms) > 8 {
		terms = []string{strings.TrimSpace(search)}
	}
	all := make([]builder.Cond, 0, len(terms))
	for _, term := range terms {
		anyField := make([]builder.Cond, 0, len(fields))
		for _, field := range fields {
			anyField = append(anyField, ContainsFold(field, term))
		}
		all = append(all, builder.Or(anyField...))
	}
	return builder.And(all...)
}

// SearchRelevanceOrder returns an ORDER BY expression and its args ranking rows
// whose columns equal search first, then rows where one starts with it.
func SearchRelevanceOrder(search string, columns ...string) (string, []any) {
	exact := make([]string, 0, len(columns))
	prefix := make([]string, 0, len(columns))
	args := make([]any, 0, len(columns)*2)
	for _, column := range columns {
		exact = append(exact, "LOWER("+column+") = LOWER(?)")
		args = append(args, search)
	}
	for _, column := range columns {
		prefix = append(prefix, "LOWER("+column+") LIKE LOWER(?)")
		args = append(args, search+"%")
	}
	order := "CASE WHEN " + strings.Join(exact, " OR ") +
		" THEN 0 WHEN " + strings.Join(prefix, " OR ") +
		" THEN 1 ELSE 2 END"
	return order, args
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

// MultiFieldSearchWithBoosts is MultiFieldSearchWithTableAlias with a relevance boost
// factor per field, matched by position (0 or 1 means no boost). Boosts only affect
// ParadeDB scoring; the substring fallback has no notion of relevance.
func MultiFieldSearchWithBoosts(fields []string, boosts []float64, search, tableAlias string) builder.Cond {
	if Type() == schemas.POSTGRES && paradedbInstalled {
		conditions := make([]builder.Cond, len(fields))
		for i, field := range fields {
			fieldName := field
			if tableAlias != "" {
				fieldName = tableAlias + "." + field
			}
			expr := fieldName + " ||| ?::pdb.fuzzy(1, t)"
			if i < len(boosts) && boosts[i] > 0 && boosts[i] != 1 {
				expr += "::pdb.boost(" + strconv.FormatFloat(boosts[i], 'f', -1, 64) + ")"
			}
			conditions[i] = builder.Expr(expr, search)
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
