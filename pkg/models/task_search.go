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
	"fmt"
	"slices"
	"strings"
	"time"

	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/web"

	"xorm.io/builder"
	"xorm.io/xorm"
	"xorm.io/xorm/schemas"
)

type SubTableFilter struct {
	Table           string
	BaseFilter      string
	FilterableField string
	AllowNullCheck  bool
}

type SubTableFilters map[string]SubTableFilter

var subTableFilters = SubTableFilters{
	"labels": {
		Table:           "label_tasks",
		BaseFilter:      "tasks.id = task_id",
		FilterableField: "label_id",
		AllowNullCheck:  true,
	},
	"label_id": {
		Table:           "label_tasks",
		BaseFilter:      "tasks.id = task_id",
		FilterableField: "label_id",
		AllowNullCheck:  true,
	},
	"reminders": {
		Table:           "task_reminders",
		BaseFilter:      "tasks.id = task_id",
		FilterableField: "reminder",
		AllowNullCheck:  true,
	},
	"assignees": {
		Table:           "task_assignees",
		BaseFilter:      "tasks.id = task_id",
		FilterableField: "username",
		AllowNullCheck:  true,
	},
	"created_by": {
		Table:           "users",
		BaseFilter:      "tasks.created_by_id = users.id",
		FilterableField: "username",
		AllowNullCheck:  false,
	},
	"parent_project": {
		Table:           "projects",
		BaseFilter:      "tasks.project_id = id",
		FilterableField: "parent_project_id",
		AllowNullCheck:  false,
	},
	"parent_project_id": {
		Table:           "projects",
		BaseFilter:      "tasks.project_id = id",
		FilterableField: "parent_project_id",
		AllowNullCheck:  false,
	},
}

var strictComparators = map[taskFilterComparator]bool{
	taskFilterComparatorIn:        true,
	taskFilterComparatorNotIn:     true,
	taskFilterComparatorEquals:    true,
	taskFilterComparatorNotEquals: true,
}

// isRangeComparator returns true for comparators where combining multiple
// conditions into a single EXISTS subquery is semantically correct (i.e. a
// single row can satisfy both conditions simultaneously).
func isRangeComparator(c taskFilterComparator) bool {
	return c == taskFilterComparatorGreater ||
		c == taskFilterComparatorGreateEquals ||
		c == taskFilterComparatorLess ||
		c == taskFilterComparatorLessEquals
}

type taskSearcher interface {
	Search(opts *taskSearchOptions) (tasks []*Task, totalCount int64, err error)
}

type dbTaskSearcher struct {
	s                   *xorm.Session
	a                   web.Auth
	hasFavoritesProject bool
}

func (sf *SubTableFilter) ToBaseSubQuery(taskAlias string) *builder.Builder {
	baseFilter := sf.BaseFilter
	if taskAlias != "tasks" {
		baseFilter = strings.ReplaceAll(baseFilter, "tasks.", taskAlias+".")
	}

	var cond = builder.
		Select("1").
		From(sf.Table).
		Where(builder.Expr(baseFilter))

	// little hack to add users table for assignees filter
	if sf.Table == "task_assignees" {
		cond.Join("INNER", "users", "users.id = user_id")
	}

	return cond
}

func getOrderByDBStatement(opts *taskSearchOptions) (orderby string, err error) {
	// Since xorm does not use placeholders for order by, it is possible to expose this with sql injection if we're directly
	// passing user input to the db.
	// As a workaround to prevent this, we check for valid column names here prior to passing it to the db.
	parts := make([]string, 0, len(opts.sortby))
	for _, param := range opts.sortby {
		// Validate the params
		if err := param.validate(); err != nil {
			return "", err
		}

		if param.sortBy == taskPropertyRelevance {
			// pdb.score is only valid SQL when the ParadeDB extension is installed.
			// Search strips the param when the query cannot be scored, this guards
			// any other caller. Most-relevant-first is the only useful direction,
			// the requested order is ignored.
			if db.ParadeDBAvailable() {
				parts = append(parts, "pdb.score(tasks.id) DESC")
			}
			continue
		}

		var prefix string
		switch param.sortBy {
		case taskPropertyPosition:
			prefix = "task_positions."
		case taskPropertyBucketID:
			prefix = "task_buckets."
		default:
			prefix = "tasks."
		}

		part := prefix + "`" + param.sortBy + "` " + param.orderBy.String()

		// Mysql sorts columns with null values before ones without null value.
		// Because it does not have support for NULLS FIRST or NULLS LAST we work around this by
		// first sorting for null (or not null) values and then the order we actually want to.
		if db.Type() == schemas.MYSQL {
			part = prefix + "`" + param.sortBy + "` IS NULL, " + part
		}

		// Postgres and sqlite allow us to control how columns with null values are sorted.
		// To make that consistent with the sort order we have and other dbms, we're adding a separate clause here.
		if db.Type() == schemas.POSTGRES || db.Type() == schemas.SQLITE {
			part += " NULLS LAST"
		}

		parts = append(parts, part)
	}

	return strings.Join(parts, ", "), nil
}

func convertFiltersToDBFilterCond(rawFilters []*taskFilter, includeNulls bool) (filterCond builder.Cond, err error) {
	return convertFiltersToDBFilterCondWithAlias(rawFilters, includeNulls, "tasks")
}

// convertFiltersToDBFilterCondWithAlias builds the filter condition against the
// given task table alias. Passing "parent_tasks" lets the subtask-expansion root
// condition ask "does the parent satisfy the filter" (see #2646).
//
//nolint:gocyclo // over the gocyclo threshold; not split yet
func convertFiltersToDBFilterCondWithAlias(rawFilters []*taskFilter, includeNulls bool, taskAlias string) (filterCond builder.Cond, err error) {

	var dbFilters = make([]builder.Cond, 0, len(rawFilters))
	// Track join types separately because after merging consecutive sub-table
	// filters, the indexes of dbFilters no longer correspond 1:1 with rawFilters.
	var dbFilterJoins = make([]taskFilterConcatinator, 0, len(rawFilters))

	for i := 0; i < len(rawFilters); i++ {
		f := rawFilters[i]

		if nested, is := f.value.([]*taskFilter); is {
			nestedDBFilters, err := convertFiltersToDBFilterCondWithAlias(nested, includeNulls || f.includeNulls, taskAlias)
			if err != nil {
				return nil, err
			}
			dbFilters = append(dbFilters, nestedDBFilters)
			dbFilterJoins = append(dbFilterJoins, f.join)
			continue
		}

		subTableFilterParams, ok := subTableFilters[f.field]
		if ok {
			if (f.field == "assignees" || f.field == "created_by") && (f.comparator == taskFilterComparatorLike) {
				continue
			}

			// Collect all consecutive AND-joined range filters targeting the same sub-table.
			// Only range comparators (>, >=, <, <=) are merged because they express
			// conditions a single row can satisfy simultaneously (e.g. reminder > X AND
			// reminder < Y). Equality/IN/NOT comparators must remain as separate EXISTS
			// subqueries because each matching value lives in its own row (e.g.
			// labels = 4 && labels = 5 means two different rows must each exist).
			group := []*taskFilter{f}
			if isRangeComparator(f.comparator) {
				for i+1 < len(rawFilters) {
					next := rawFilters[i+1]
					nextSubTable, nextOk := subTableFilters[next.field]
					if !nextOk || nextSubTable.Table != subTableFilterParams.Table || next.join != filterConcatAnd {
						break
					}
					if !isRangeComparator(next.comparator) {
						break
					}
					group = append(group, next)
					i++
				}
			}

			// Build the combined condition for all filters in the group
			var combinedInnerCond builder.Cond
			for _, gf := range group {
				comparator := gf.comparator
				_, isStrict := strictComparators[gf.comparator]
				if isStrict {
					comparator = taskFilterComparatorIn
				}

				innerFilter, err := getFilterCond(&taskFilter{
					field:      subTableFilterParams.FilterableField,
					value:      gf.value,
					comparator: comparator,
					isNumeric:  gf.isNumeric,
				}, false)
				if err != nil {
					return nil, err
				}

				if combinedInnerCond == nil {
					combinedInnerCond = innerFilter
				} else {
					combinedInnerCond = builder.And(combinedInnerCond, innerFilter)
				}
			}

			filterSubQuery := subTableFilterParams.ToBaseSubQuery(taskAlias).And(combinedInnerCond)

			var filter builder.Cond
			if f.comparator == taskFilterComparatorNotEquals || f.comparator == taskFilterComparatorNotIn {
				filter = builder.NotExists(filterSubQuery)
			} else {
				filter = builder.Exists(filterSubQuery)
			}

			if includeNulls && subTableFilterParams.AllowNullCheck {
				filter = builder.Or(filter, builder.NotExists(subTableFilterParams.ToBaseSubQuery(taskAlias)))
			}

			dbFilters = append(dbFilters, filter)
			// Use the join from the first filter in the group: f.join describes how
			// this group connects to the previous element (matches the convention
			// where dbFilterJoins[i+1] combines dbFilters[i] with dbFilters[i+1]).
			dbFilterJoins = append(dbFilterJoins, f.join)
			continue
		}

		if f.field == taskPropertyBucketID {
			f.field = "task_buckets.`bucket_id`"
		} else {
			f.field = taskAlias + ".`" + f.field + "`"
		}
		filter, err := getFilterCond(f, includeNulls)
		if err != nil {
			return nil, err
		}
		dbFilters = append(dbFilters, filter)
		dbFilterJoins = append(dbFilterJoins, f.join)
	}

	if len(dbFilters) > 0 {
		filterCond = dbFilters[0]
		if len(dbFilters) >= 1 {
			for i := range dbFilters {
				if len(dbFilters) > i+1 {
					switch dbFilterJoins[i+1] {
					case filterConcatOr:
						filterCond = builder.Or(filterCond, dbFilters[i+1])
					case filterConcatAnd:
						filterCond = builder.And(filterCond, dbFilters[i+1])
					}
				}
			}
		}
	}

	return filterCond, nil
}

func hasBucketIDInParsedFilter(filters []*taskFilter) bool {
	for _, filter := range filters {
		if subfilters, is := filter.value.([]*taskFilter); is {
			has := hasBucketIDInParsedFilter(subfilters)
			if has {
				return true
			}
		}
		if filter.field == taskPropertyBucketID {
			return true
		}
	}

	return false
}

// cloneTaskFilters deep-copies the parsed filters so the parent-scoped filter
// build does not mutate the shared field names (convertFiltersToDBFilterCond
// rewrites f.field in place, which must not leak back into the main query).
func cloneTaskFilters(filters []*taskFilter) []*taskFilter {
	cloned := make([]*taskFilter, len(filters))
	for i, f := range filters {
		c := *f
		if nested, is := f.value.([]*taskFilter); is {
			c.value = cloneTaskFilters(nested)
		}
		cloned[i] = &c
	}
	return cloned
}

// stripBucketIDFilters returns a copy of filters with every bucket_id condition
// removed (recursing into nested groups and dropping groups left empty). The
// parent-scoped root condition cannot evaluate a bucket_id filter against the
// parent: convertFiltersToDBFilterCondWithAlias hard-codes the task_buckets.bucket_id
// column, and the only task_buckets join is keyed on the child (task_buckets.task_id
// = tasks.id). Keeping it would bind the parent filter to the child's bucket and
// misclassify roots, so a bucket_id filter simply does not constrain the parent.
func stripBucketIDFilters(filters []*taskFilter) []*taskFilter {
	stripped := make([]*taskFilter, 0, len(filters))
	for _, f := range filters {
		if nested, is := f.value.([]*taskFilter); is {
			child := stripBucketIDFilters(nested)
			if len(child) == 0 {
				continue
			}
			c := *f
			c.value = child
			stripped = append(stripped, &c)
			continue
		}
		if f.field == taskPropertyBucketID {
			continue
		}
		stripped = append(stripped, f)
	}
	return stripped
}

// buildSubtaskRootCondition decides which tasks count as "roots" when expanding
// subtasks: a task is a root unless its parent is itself part of this result set.
//
// A task is excluded from roots only when its parenttask relation points at a
// parent that is not soft-deleted, is within the queried result scope, and
// satisfies both the active filter and the active search.
//
// A correlated NOT EXISTS (rather than NOT over LEFT JOINs) keeps SQL three-valued
// logic from dropping the child: a NULL predicate inside EXISTS yields no row, so
// the whole thing collapses to a clean FALSE and the child stays a root.
func (d *dbTaskSearcher) buildSubtaskRootCondition(opts *taskSearchOptions) (builder.Cond, error) {
	// The base result set is (projectIDCond OR favoritesCond); mirror both so the
	// parent is considered "in scope" exactly when it could appear as a result row.
	scopes := make([]builder.Cond, 0, 2)
	if len(opts.projectIDs) > 0 {
		scopes = append(scopes, builder.In("parent_tasks.project_id", opts.projectIDs))
	}
	if d.hasFavoritesProject {
		favCond := builder.
			Select("entity_id").
			From("favorites").
			Where(builder.And(
				builder.Eq{"user_id": d.a.GetID()},
				builder.Eq{"kind": FavoriteKindTask},
			))
		// Inaccessible favorites must not hide readable children from the roots.
		accessible, err := accessibleProjectIDsCond(d.s, d.a, "parent_tasks.project_id")
		if err != nil {
			return nil, err
		}
		scopes = append(scopes, builder.And(
			builder.In("parent_tasks.id", favCond),
			accessible,
		))
	}

	predicates := []builder.Cond{
		builder.Expr("task_relations.task_id = tasks.id"),
		builder.Eq{"task_relations.relation_kind": RelationKindParenttask},
		taskNotDeletedCond("parent_tasks"),
	}
	if len(scopes) > 0 {
		predicates = append(predicates, builder.Or(scopes...))
	}

	if len(opts.parsedFilters) > 0 {
		parentFilters := stripBucketIDFilters(cloneTaskFilters(opts.parsedFilters))
		filterCond, err := convertFiltersToDBFilterCondWithAlias(parentFilters, opts.filterIncludeNulls, "parent_tasks")
		if err != nil {
			return nil, err
		}
		if filterCond != nil {
			predicates = append(predicates, filterCond)
		}
	}

	target, err := d.searchTarget(opts.search)
	if err != nil {
		return nil, err
	}
	if searchCond := buildParentSearchCondition(opts.search, target); searchCond != nil {
		predicates = append(predicates, searchCond)
	}

	sub := builder.
		Select("1").
		From("task_relations").
		InnerJoin("tasks parent_tasks", "task_relations.other_task_id = parent_tasks.id").
		Where(builder.And(predicates...))

	return builder.NotExists(sub), nil
}

// Inaccessible tasks cannot bridge the traversal; seen terminates cycles.
func (d *dbTaskSearcher) fetchAccessibleSubtasks(rootIDs []int64) ([]*Task, error) {
	accessible, err := accessibleProjectIDsCond(d.s, d.a, "`tasks`.`project_id`")
	if err != nil {
		return nil, err
	}

	seen := make(map[int64]bool, len(rootIDs))
	for _, id := range rootIDs {
		seen[id] = true
	}

	frontier := rootIDs
	subtasks := []*Task{}
	for len(frontier) > 0 {
		var nextFrontier []int64
		for chunk := range slices.Chunk(frontier, 1000) {
			childIDs := builder.
				Select("other_task_id").
				From("task_relations").
				Where(builder.And(
					builder.In("task_id", chunk),
					builder.Eq{"relation_kind": RelationKindSubtask},
				))
			found := []*Task{}
			if err := d.s.Where(builder.In("tasks.id", childIDs)).
				And(accessible).
				And(taskNotDeletedCond("tasks")).
				Find(&found); err != nil {
				return nil, err
			}
			for _, t := range found {
				if seen[t.ID] {
					continue
				}
				seen[t.ID] = true
				subtasks = append(subtasks, t)
				nextFrontier = append(nextFrontier, t.ID)
			}
		}
		frontier = nextFrontier
	}
	return subtasks, nil
}

// buildParentSearchCondition mirrors the main query's search onto the parent_tasks
// alias so an active search decides root membership the same way it decides the
// result set. No boosts: they only affect scoring, membership is identical without them.
func buildParentSearchCondition(search string, target taskSearchTarget) builder.Cond {
	if search == "" {
		return nil
	}
	cond := db.MultiFieldSearchWithTableAlias([]string{"title", "description"}, search, "parent_tasks")
	if exact := target.cond("parent_tasks"); exact != nil {
		cond = builder.Or(cond, exact)
	}
	return cond
}

// searchTarget resolves the project identifier through the caller's accessible
// projects, so an exact rank never has to bind user input outside the where clause.
func (d *dbTaskSearcher) searchTarget(search string) (taskSearchTarget, error) {
	target := parseTaskSearchTarget(search)
	if target.identifier == "" {
		return target, nil
	}

	accessible, err := accessibleProjectIDsCond(d.s, d.a, "projects.id")
	if err != nil {
		return target, err
	}
	err = d.s.
		Table("projects").
		Cols("id").
		Where(builder.And(builder.Eq{"projects.identifier": target.identifier}, accessible)).
		Find(&target.identifierProjectIDs)
	return target, err
}

// lastUpdated is a top-1, not max(): xorm cannot read an aggregated datetime on every database.
func (d *dbTaskSearcher) lastUpdated(opts *taskSearchOptions) (time.Time, error) {
	q, err := d.query(opts)
	if err != nil || q == nil {
		return time.Time{}, err
	}
	query := d.s.Where(q.cond)
	if q.joinTaskBuckets {
		joinCond := "task_buckets.task_id = tasks.id"
		if opts.projectViewID > 0 {
			joinCond += " AND task_buckets.project_view_id = ?"
			query = query.Join("LEFT", "task_buckets", joinCond, opts.projectViewID)
		} else {
			query = query.Join("LEFT", "task_buckets", joinCond)
		}
	}
	latest := &Task{}
	has, err := query.Cols("tasks.updated").OrderBy("tasks.updated DESC").Get(latest)
	if err != nil || !has {
		return time.Time{}, err
	}
	return latest.Updated, nil
}

func sortsByRelevance(opts *taskSearchOptions) bool {
	for _, param := range opts.sortby {
		if param.sortBy == taskPropertyRelevance {
			return true
		}
	}
	return false
}

// taskQuery is what Search and lastUpdated select from.
type taskQuery struct {
	cond                   builder.Cond
	joinTaskBuckets        bool
	expandSubtasks         bool
	rankByRelevance        bool
	relevanceSortRequested bool
	// exactRank is a select expression, 0 for the exact target and 1 otherwise; empty without a target.
	exactRank string
}

// query is nil when no task can match.
func (d *dbTaskSearcher) query(opts *taskSearchOptions) (*taskQuery, error) {
	joinTaskBuckets := hasBucketIDInParsedFilter(opts.parsedFilters)

	var expandSubtasks = false
	for _, expandable := range opts.expand {
		if expandable == TaskCollectionExpandSubtasks {
			expandSubtasks = true
			break
		}
	}

	// The root condition asks whether a task's parent is part of this result set,
	// which means re-building the filter against the parent_tasks alias. Compute it
	// before convertFiltersToDBFilterCond mutates the shared filter field names.
	var subtaskRootCond builder.Cond
	if expandSubtasks {
		var err error
		subtaskRootCond, err = d.buildSubtaskRootCondition(opts)
		if err != nil {
			return nil, err
		}
	}

	filterCond, err := convertFiltersToDBFilterCond(opts.parsedFilters, opts.filterIncludeNulls)
	if err != nil {
		return nil, err
	}

	// Then return all tasks for that projects
	var where builder.Cond

	target, err := d.searchTarget(opts.search)
	if err != nil {
		return nil, err
	}
	exactCond := target.cond("tasks")
	if opts.search != "" {
		// With the fuzzy cast the relevance score is a constant sum, not BM25: each
		// query word matching a field adds 1.0 (exact/prefix) or 0.5 (one edit away),
		// times the field's boost. Boosting titles 1.5x keeps "more matched words
		// wins": two description words (2.0) still beat a single title word (1.5),
		// the boost only decides between tasks matching the same number of words.
		where = db.MultiFieldSearchWithBoosts([]string{"title", "description"}, []float64{1.5, 1}, opts.search, "tasks")

		if exactCond != nil {
			where = builder.Or(where, exactCond)
		}
	}

	relevanceSortRequested := sortsByRelevance(opts)

	// ParadeDB exposes a relevance score via pdb.score(tasks.id) for a query
	// containing a ParadeDB operator (the ||| from MultiFieldSearchWithBoosts
	// above qualifies; the comment there describes how the score adds up). When
	// searching without an explicit user sort — or when the client explicitly
	// sorts by relevance — order by that score so tasks matching all query words
	// rank above tasks matching only some.
	//
	// Limited to pure-text searches: exact-target searches (number, identifier,
	// task URL) add an `OR index = N` or `OR id = N` branch, which pdb.score rejects as an unsupported query shape.
	// pdb.score is also invalid SQL on sqlite/mysql/plain postgres, hence the
	// ParadeDBAvailable() gate.
	wantsRelevanceRanking := db.ParadeDBAvailable() &&
		opts.search != "" &&
		exactCond == nil &&
		(!opts.userProvidedSort || relevanceSortRequested)

	var projectIDCond builder.Cond
	var favoritesCond builder.Cond
	if len(opts.projectIDs) > 0 {
		projectIDCond = builder.In("tasks.project_id", opts.projectIDs)
	}

	if d.hasFavoritesProject {
		// Favorites outlive project access, so this arm needs its own access check.
		favoritesAccessible, err := accessibleProjectIDsCond(d.s, d.a, "tasks.project_id")
		if err != nil {
			return nil, err
		}

		addFavoritesCond := true
		if wantsRelevanceRanking && len(opts.projectIDs) > 0 {
			// pdb.score also rejects the favorites arm (`OR tasks.id IN (<subquery>)`).
			// On an all-projects scope that arm is usually redundant — every favorited
			// task already lives in one of the user's projects — so drop it and keep
			// relevance ranking. Only favorites outside the scope (e.g. in projects the
			// user lost access to) need the arm and keep the default, unranked ordering.
			var hasOutOfScopeFavorites bool
			hasOutOfScopeFavorites, err = d.s.
				Table("favorites").
				Join("INNER", "tasks", "tasks.id = favorites.entity_id").
				Where(builder.And(
					builder.Eq{"favorites.user_id": d.a.GetID()},
					builder.Eq{"favorites.kind": FavoriteKindTask},
					builder.NotIn("tasks.project_id", opts.projectIDs),
					taskNotDeletedCond("tasks"),
					favoritesAccessible,
				)).
				Exist()
			if err != nil {
				return nil, err
			}
			addFavoritesCond = hasOutOfScopeFavorites
		}

		if addFavoritesCond {
			// All favorite tasks for that user
			favCond := builder.
				Select("entity_id").
				From("favorites").
				Where(
					builder.And(
						builder.Eq{"user_id": d.a.GetID()},
						builder.Eq{"kind": FavoriteKindTask},
					))

			favoritesCond = builder.And(
				builder.In("tasks.id", favCond),
				favoritesAccessible,
			)
		}
	}

	// xorm drops nil conds, so without either arm the query would span every task.
	if projectIDCond == nil && favoritesCond == nil {
		return nil, nil
	}

	cond := builder.And(builder.Or(projectIDCond, favoritesCond), where, filterCond)
	if opts.uids != nil {
		cond = builder.And(cond, builder.In("tasks.uid", opts.uids))
	}

	// When the favorites arm is still part of the query (Favorites view, or
	// out-of-scope favorites exist), its shape is unsupported — stay unranked.
	rankByRelevance := wantsRelevanceRanking && favoritesCond == nil
	if expandSubtasks {
		cond = builder.And(cond, subtaskRootCond)
	}

	var exactRank string
	if exactCond != nil {
		// Only ints in here, the identifier was resolved to project ids. Select()
		// takes no bind args and Postgres wants the ORDER BY term in the DISTINCT select list.
		boundExact, err := builder.ToBoundSQL(exactCond)
		if err != nil {
			return nil, err
		}
		exactRank = "CASE WHEN " + boundExact + " THEN 0 ELSE 1 END"
	}

	return &taskQuery{
		exactRank:              exactRank,
		cond:                   cond,
		joinTaskBuckets:        joinTaskBuckets,
		expandSubtasks:         expandSubtasks,
		rankByRelevance:        rankByRelevance,
		relevanceSortRequested: relevanceSortRequested,
	}, nil
}

//nolint:gocyclo // over the gocyclo threshold; not split yet
func (d *dbTaskSearcher) Search(opts *taskSearchOptions) (tasks []*Task, totalCount int64, err error) {
	q, err := d.query(opts)
	if err != nil {
		return nil, 0, err
	}
	if q == nil {
		return []*Task{}, 0, nil
	}
	cond := q.cond
	joinTaskBuckets := q.joinTaskBuckets
	expandSubtasks := q.expandSubtasks
	rankByRelevance := q.rankByRelevance
	relevanceSortRequested := q.relevanceSortRequested
	exactRank := q.exactRank
	limit, start := getLimitFromPageIndex(opts.page, opts.perPage)

	if rankByRelevance && !relevanceSortRequested {
		opts.sortby = append([]*sortParam{{sortBy: taskPropertyRelevance, orderBy: orderDescending}}, opts.sortby...)
	}
	if !rankByRelevance && relevanceSortRequested {
		kept := make([]*sortParam, 0, len(opts.sortby))
		for _, param := range opts.sortby {
			if param.sortBy != taskPropertyRelevance {
				kept = append(kept, param)
			}
		}
		opts.sortby = kept
	}

	orderby, err := getOrderByDBStatement(opts)
	if err != nil {
		return nil, 0, err
	}

	// The only join that can multiply rows is task_buckets without a view to pin
	// it — task_positions and task_buckets are both unique on (task_id,
	// project_view_id), everything else filters through subqueries. DISTINCT
	// otherwise costs a full sort+unique of every matching row before the LIMIT,
	// which is what stops `ORDER BY due_date … LIMIT n` from walking an index.
	needsDistinct := joinTaskBuckets && opts.projectViewID == 0

	var selectCols = "tasks.*"
	if needsDistinct && strings.Contains(orderby, "task_positions.") {
		// Postgres requires ORDER BY expressions to be in the DISTINCT select list.
		selectCols += ", task_positions.position"
	}

	if exactRank != "" {
		selectCols += ", " + exactRank + " AS exact_rank"
		if orderby != "" {
			orderby = "exact_rank, " + orderby
		} else {
			orderby = "exact_rank"
		}
	}

	query := d.s.Where(cond)
	switch {
	case rankByRelevance:
		// Select() passes the raw column list through untouched while Distinct()
		// (no args) still emits DISTINCT. Distinct("tasks.*, pdb.score(tasks.id)")
		// would quote-corrupt the function call into "pdb"."score(tasks"."id)".
		query = query.Select(selectCols + ", pdb.score(tasks.id)")
		if needsDistinct {
			query = query.Distinct()
		}
	case needsDistinct && exactRank != "":
		query = query.Select(selectCols).Distinct()
	case needsDistinct:
		query = query.Distinct(selectCols)
	default:
		query = query.Select(selectCols)
	}
	if limit > 0 {
		query = query.Limit(limit, start)
	}

	for _, param := range opts.sortby {
		if param.sortBy == taskPropertyPosition {
			query = query.Join("LEFT", "task_positions", "task_positions.task_id = tasks.id AND task_positions.project_view_id = ?", param.projectViewID)
			break
		}
	}

	if joinTaskBuckets {
		joinCond := "task_buckets.task_id = tasks.id"
		if opts.projectViewID > 0 {
			joinCond += " AND task_buckets.project_view_id = ?"
			query = query.Join("LEFT", "task_buckets", joinCond, opts.projectViewID)
		} else {
			query = query.Join("LEFT", "task_buckets", joinCond)
		}
	}

	tasks = []*Task{}
	err = query.
		OrderBy(orderby).
		Find(&tasks)
	if err != nil {
		sql, vals := query.LastSQL()
		return nil, 0, fmt.Errorf("could not fetch tasks, error was '%w', sql: '%v', values: %v", err, sql, vals)
	}

	// fetch subtasks when expanding
	if expandSubtasks && len(tasks) > 0 {
		taskIDs := make([]int64, 0, len(tasks))
		for _, task := range tasks {
			taskIDs = append(taskIDs, task.ID)
		}

		subtasks, err := d.fetchAccessibleSubtasks(taskIDs)
		if err != nil {
			return nil, totalCount, err
		}

		tasks = append(tasks, subtasks...)
	}

	queryCount := d.s.Where(cond)
	if joinTaskBuckets {
		joinCond := "task_buckets.task_id = tasks.id"
		if opts.projectViewID > 0 {
			joinCond += " AND task_buckets.project_view_id = ?"
			queryCount = queryCount.Join("LEFT", "task_buckets", joinCond, opts.projectViewID)
		} else {
			queryCount = queryCount.Join("LEFT", "task_buckets", joinCond)
		}
	}
	countCol := "count(tasks.id)"
	if needsDistinct {
		countCol = "count(DISTINCT tasks.id)"
	}
	totalCount, err = queryCount.
		Select(countCol).
		Count(&Task{})
	if err != nil {
		sql, vals := queryCount.LastSQL()
		return nil, 0, fmt.Errorf("could not fetch task count, error was '%w', sql: '%v', values: %v", err, sql, vals)
	}
	return
}
