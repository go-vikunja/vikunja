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
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"code.vikunja.io/api/pkg/user"
	"code.vikunja.io/api/pkg/web"

	"xorm.io/builder"
	"xorm.io/xorm"
)

// TaskCollection is a struct used to hold filter details and not clutter the Task struct with information not related to actual tasks.
type TaskCollection struct {
	ProjectID          int64 `param:"project" json:"-"`
	ProjectViewID      int64 `param:"view" json:"-"`
	IncludeSubprojects bool  `json:"include_subprojects,omitempty" query:"include_subprojects"`

	Search string `query:"s" json:"s" doc:"A search term to match tasks by their title or description. A plain number also matches a task's number: either the index shown in the UI or the id from the task URL. \"#12\" only matches the index."`

	// The query parameter to sort by. This is for ex. done, priority, etc.
	SortBy []string `query:"sort_by" json:"sort_by" doc:"The fields to sort by, for example done or priority. The special value relevance sorts by search relevance (most relevant first, requires s; ignored when the database cannot score the query)."`
	// The query parameter to order the items by. This can be either asc or desc, with asc being the default.
	OrderBy []string `query:"order_by" json:"order_by" doc:"The order for each sort_by field, either asc or desc. Defaults to asc."`
	// No query tag: /api/v1 is frozen, only v2 binds this.
	PreferProjectID int64 `json:"-"`

	// The filter query to match tasks by. Check out https://vikunja.io/docs/filters for a full explanation.
	Filter string `query:"filter" json:"filter" doc:"The filter query to match tasks by, e.g. \"done = false && due_date < now+7d\". Combine conditions with && or || (not and/or) and group them with parentheses. Operators: =, !=, >, >=, <, <=, like, in, not in. See https://vikunja.io/docs/filters."`
	// The time zone which should be used for date match (statements like "now" resolve to different actual times)
	FilterTimezone string `query:"filter_timezone" json:"-"`

	// If set to true, the result will also include null values
	FilterIncludeNulls bool `query:"filter_include_nulls" json:"filter_include_nulls" doc:"If true, the result also includes tasks whose filtered field is null."`

	// If set to `subtasks`, Vikunja will fetch only tasks which do not have subtasks and then in a
	// second step, will fetch all of these subtasks. This may result in more tasks than the
	// pagination limit being returned, but all subtasks will be present in the response.
	// If set to `buckets`, the buckets of each task will be present in the response.
	// If set to `reactions`, the reactions of each task will be present in the response.
	// If set to `comments`, the first 50 comments of each task will be present in the response.
	// You can set this multiple times with different values.
	Expand []TaskCollectionExpandable `query:"expand" json:"-"`

	isSavedFilter bool
	// Request filter on a saved filter which includes nulls. Kept apart so
	// include-nulls doesn't leak into the saved filter's own conditions.
	nullableFilter string

	// forceFlatTasks makes ReadAll always return []*Task, never []*Bucket, even
	// for a kanban view. v1's single tasks endpoint is polymorphic; v2 splits it
	// into a flat-tasks endpoint and a separate buckets-with-tasks one, and the
	// former sets this so a kanban view path still yields tasks.
	forceFlatTasks bool

	// See TasksByUIDs.
	uids []string
	// See TasksLastUpdated.
	lastUpdated *time.Time

	web.CRUDable    `xorm:"-" json:"-"`
	web.Permissions `xorm:"-" json:"-"`
}

type TaskCollectionExpandable string

const TaskCollectionExpandSubtasks TaskCollectionExpandable = `subtasks`
const TaskCollectionExpandBuckets TaskCollectionExpandable = `buckets`
const TaskCollectionExpandReactions TaskCollectionExpandable = `reactions`
const TaskCollectionExpandComments TaskCollectionExpandable = `comments`
const TaskCollectionExpandCommentCount TaskCollectionExpandable = `comment_count`
const TaskCollectionExpandTimeEntriesCount TaskCollectionExpandable = `time_entries_count`
const TaskCollectionExpandIsUnread TaskCollectionExpandable = `is_unread`

// Validate validates if the TaskCollectionExpandable value is valid.
func (t TaskCollectionExpandable) Validate() error {
	switch t {
	case TaskCollectionExpandSubtasks:
		return nil
	case TaskCollectionExpandBuckets:
		return nil
	case TaskCollectionExpandReactions:
		return nil
	case TaskCollectionExpandComments:
		return nil
	case TaskCollectionExpandCommentCount:
		return nil
	case TaskCollectionExpandTimeEntriesCount:
		return nil
	case TaskCollectionExpandIsUnread:
		return nil
	}

	return InvalidFieldErrorWithMessage([]string{"expand"}, "Expand must be one of the following values: subtasks, buckets, reactions, comments, comment_count, time_entries_count, is_unread")
}

func validateTaskField(fieldName string) error {
	switch fieldName {
	case
		taskPropertyAssignees,
		taskPropertyLabels,
		taskPropertyReminders,
		taskPropertyCreatedBy:
		return nil
	}

	return validateTaskFieldForSorting(fieldName)
}

func getTaskFilterOptsFromCollection(tf *TaskCollection, projectView *ProjectView) (opts *taskSearchOptions, err error) {
	var sort = make([]*sortParam, 0, len(tf.SortBy))
	for i, s := range tf.SortBy {
		param := &sortParam{
			sortBy:  s,
			orderBy: orderAscending,
		}
		// This checks if tf.OrderBy has an entry with the same index as the current entry from tf.SortBy
		// Taken from https://stackoverflow.com/a/27252199/10924593
		if len(tf.OrderBy) > i {
			param.orderBy = getSortOrderFromString(tf.OrderBy[i])
		}

		if s == taskPropertyPosition && projectView != nil && projectView.ID < 0 {
			continue
		}

		if s == taskPropertyPosition && projectView != nil {
			param.projectViewID = projectView.ID
		}

		// Param validation
		if err := param.validate(); err != nil {
			return nil, err
		}
		sort = append(sort, param)
	}
	if tf.PreferProjectID > 0 {
		sort = append(sort, &sortParam{
			sortBy:    taskPropertyPreferredProject,
			orderBy:   orderAscending,
			projectID: tf.PreferProjectID,
		})
	}

	opts = &taskSearchOptions{
		sortby:             sort,
		userProvidedSort:   len(tf.SortBy) > 0,
		filterIncludeNulls: tf.FilterIncludeNulls,
		filter:             tf.Filter,
		filterTimezone:     tf.FilterTimezone,
	}

	if projectView != nil {
		opts.projectViewID = projectView.ID
	}

	opts.parsedFilters, err = getTaskFiltersFromFilterString(tf.Filter, tf.FilterTimezone)
	if err != nil || tf.nullableFilter == "" {
		return opts, err
	}

	nullable, err := getTaskFiltersFromFilterString(tf.nullableFilter, tf.FilterTimezone)
	if err != nil {
		return nil, err
	}
	groups := []*taskFilter{{value: nullable, join: filterConcatAnd, includeNulls: new(true)}}
	if len(opts.parsedFilters) > 0 {
		groups = append(groups, &taskFilter{value: opts.parsedFilters, join: filterConcatAnd})
		opts.filter = "(" + tf.nullableFilter + ") && (" + tf.Filter + ")"
	} else {
		opts.filter = tf.nullableFilter
	}
	opts.parsedFilters = groups
	return opts, nil
}

func (tf *TaskCollection) mergeRequestFilter(request *TaskCollection) {
	switch {
	case request.Filter == "":
	case tf.Filter == "":
		tf.Filter = request.Filter
		tf.FilterIncludeNulls = tf.FilterIncludeNulls || request.FilterIncludeNulls
	case request.FilterIncludeNulls && !tf.FilterIncludeNulls:
		tf.nullableFilter = request.Filter
	default:
		tf.Filter = "(" + request.Filter + ") && (" + tf.Filter + ")"
	}
}

// SetForceFlatTasks makes ReadAll return a flat []*Task even for a kanban view.
// The v2 tasks endpoint uses it; v1 leaves it unset for the polymorphic shape.
func (tf *TaskCollection) SetForceFlatTasks() {
	tf.forceFlatTasks = true
}

// A subproject's task has no bucket in the parent's kanban view, so it would be mis-bucketed.
func (tf *TaskCollection) normalizeIncludeSubprojects(a web.Auth, view *ProjectView) {
	tf.IncludeSubprojects = tf.IncludeSubprojects &&
		tf.ProjectID > 0 &&
		!tf.isSavedFilter

	if view != nil && view.ViewKind == ProjectViewKindKanban {
		tf.IncludeSubprojects = false
	}

	if _, is := a.(*LinkSharing); is {
		tf.IncludeSubprojects = false
	}
}

func ensureDefaultPositionSort(opts *taskSearchOptions, view *ProjectView) {
	for _, param := range opts.sortby {
		if param.sortBy == taskPropertyPosition {
			return
		}
	}

	opts.sortby = append(opts.sortby, &sortParam{
		projectViewID: view.ID,
		sortBy:        taskPropertyPosition,
		orderBy:       orderAscending,
	})
}

func getTaskOrTasksInBuckets(s *xorm.Session, a web.Auth, projects []*Project, view *ProjectView, opts *taskSearchOptions, filteringForBucket, forceFlatTasks bool) (tasks interface{}, resultCount int, totalItems int64, err error) {
	if view != nil {
		err = ensureTaskPositionsForView(s, a, projectsToHealInView(projects, view), view, opts)
		if err != nil {
			return nil, 0, 0, err
		}
	}

	if filteringForBucket || forceFlatTasks {
		return getTasksForProjects(s, projects, a, opts, view)
	}

	if view != nil && !strings.Contains(opts.filter, taskPropertyBucketID) {
		if view.BucketConfigurationMode != BucketConfigurationModeNone {
			tasksInBuckets, err := GetTasksInBucketsForView(s, view, projects, opts, a)
			return tasksInBuckets, len(tasksInBuckets), int64(len(tasksInBuckets)), err
		}
	}

	return getTasksForProjects(s, projects, a, opts, view)
}

// projectsToHealInView returns the projects whose tasks get no row in view on creation.
func projectsToHealInView(projects []*Project, view *ProjectView) []*Project {
	if GetSavedFilterIDFromProjectID(view.ProjectID) > 0 {
		return projects
	}
	return slices.DeleteFunc(slices.Clone(projects), func(p *Project) bool {
		return p.ID == view.ProjectID
	})
}

func getRelevantProjectsFromCollection(s *xorm.Session, a web.Auth, tf *TaskCollection) (projects []*Project, err error) {
	if tf.ProjectID == 0 || tf.isSavedFilter {
		projects, _, _, err = getRawProjectsForUser(
			s,
			&projectOptions{
				user: &user.User{ID: a.GetID()},
				page: -1,
			},
		)
		return projects, err
	}

	// Check the project exists and the user has access on it
	project := &Project{ID: tf.ProjectID}
	canRead, _, err := project.CanRead(s, a)
	if err != nil {
		return nil, err
	}
	if !canRead {
		return nil, ErrUserDoesNotHaveAccessToProject{
			ProjectID: tf.ProjectID,
			UserID:    a.GetID(),
		}
	}

	if !tf.IncludeSubprojects || tf.ProjectID <= 0 {
		return []*Project{{ID: tf.ProjectID}}, nil
	}

	subprojectIDs, err := getAccessibleSubprojectIDs(s, a, tf.ProjectID)
	if err != nil {
		return nil, err
	}

	relevantProjects := make([]*Project, 0, len(subprojectIDs)+1)
	relevantProjects = append(relevantProjects, &Project{ID: tf.ProjectID})
	for _, id := range subprojectIDs {
		relevantProjects = append(relevantProjects, &Project{ID: id})
	}

	return relevantProjects, nil
}

// Descendants the auth cannot access are skipped rather than failing the request.
func getAccessibleSubprojectIDs(s *xorm.Session, a web.Auth, parentProjectID int64) (ids []int64, err error) {
	accessible, err := accessibleProjectIDsCond(s, a, "projects.id")
	if err != nil {
		return nil, err
	}

	ids = []int64{}
	err = s.
		Table(&ProjectAncestor{}).
		Join("INNER", "projects", "projects.id = project_ancestors.project_id").
		Where(builder.Eq{"project_ancestors.ancestor_id": parentProjectID}.
			And(builder.Gt{"project_ancestors.depth": 0}).
			And(builder.Eq{"projects.is_archived": false}).
			And(accessible)).
		Cols("project_ancestors.project_id").
		Find(&ids)

	return ids, err
}

func bucketFilterGroup(bucket *ProjectViewBucketConfiguration, join taskFilterConcatinator, timezone string) (*taskFilter, error) {
	filters, err := getTaskFiltersFromFilterString(bucket.Filter.Filter, timezone)
	if err != nil {
		return nil, err
	}
	return &taskFilter{value: filters, join: join, includeNulls: new(bucket.Filter.FilterIncludeNulls)}, nil
}

type bucketFilterReplacer struct {
	view        *ProjectView
	timezone    string
	filterBytes int
	parsed      map[int64][]*taskFilter
	search      string
}

func replaceBucketIDFilter(filters []*taskFilter, view *ProjectView, timezone string, filterBytes int) (string, error) {
	r := &bucketFilterReplacer{
		view:        view,
		timezone:    timezone,
		filterBytes: filterBytes,
		parsed:      map[int64][]*taskFilter{},
	}
	_, err := r.replaceLevel(filters)
	return r.search, err
}

func (r *bucketFilterReplacer) replaceLevel(filters []*taskFilter) (allEmpty bool, err error) {
	empty := make([]bool, len(filters))
	for i, f := range filters {
		if nested, is := f.value.([]*taskFilter); is {
			empty[i], err = r.replaceLevel(nested)
		} else {
			empty[i], err = r.replaceNode(filters, i)
		}
		if err != nil {
			return false, err
		}
	}
	return checkEmptyUnderOr(filters, empty)
}

// Repeated refs must not multiply parse work or bypass the filter size cap.
func (r *bucketFilterReplacer) replaceNode(filters []*taskFilter, i int) (empty bool, err error) {
	f := filters[i]
	if f.field != taskPropertyBucketID || f.comparator != taskFilterComparatorEquals {
		return false, nil
	}
	id := f.value.(int64)
	if id < 0 || id >= int64(len(r.view.BucketConfiguration)) {
		return false, nil
	}
	bucket := r.view.BucketConfiguration[id]

	if bucket.Filter.Search != "" {
		if r.search != "" && r.search != bucket.Filter.Search {
			return false, &ErrInvalidFilterExpression{ExpressionError: errors.New("buckets with different searches cannot be combined")}
		}
		r.search = bucket.Filter.Search
	}

	r.filterBytes += len(bucket.Filter.Filter)
	if err := validateFilterComplexity(r.filterBytes); err != nil {
		return false, err
	}

	bucketFilters, has := r.parsed[id]
	if !has {
		bucketFilters, err = getTaskFiltersFromFilterString(bucket.Filter.Filter, r.timezone)
		if err != nil {
			return false, err
		}
		r.parsed[id] = bucketFilters
	}
	filters[i] = &taskFilter{value: cloneTaskFilters(bucketFilters), join: f.join, includeNulls: new(bucket.Filter.FilterIncludeNulls)}
	return len(bucketFilters) == 0, nil
}

func checkEmptyUnderOr(filters []*taskFilter, empty []bool) (allEmpty bool, err error) {
	allEmpty = true
	for i, f := range filters {
		if !empty[i] {
			allEmpty = false
			continue
		}
		// The SQL builder drops empty groups, so an OR would lose its match-all side.
		if f.join == filterConcatOr || i+1 < len(filters) && filters[i+1].join == filterConcatOr {
			return false, &ErrInvalidFilterExpression{ExpressionError: errors.New("a bucket with an empty filter cannot be combined with ||")}
		}
	}
	return allEmpty, nil
}

// ReadAll gets all tasks for a collection
// @Summary Get tasks in a project
// @Description Returns all tasks for the selected project. When the requested view is a kanban view, a list of buckets containing the tasks will be returned. Otherwise, a list of tasks will be returned.
// @tags task
// @Accept json
// @Produce json
// @Param id path int true "The project ID."
// @Param view path int true "The project view ID."
// @Param include_subprojects query bool false "If true, also returns tasks from all descendant subprojects the user can access. Their position in this view is stored separately from the one in their own project's views."
// @Param page query int false "The page number. Used for pagination. If not provided, the first page of results is returned."
// @Param per_page query int false "The maximum number of items per page. Note this parameter is limited by the configured maximum of items per page."
// @Param s query string false "Search tasks by task text."
// @Param sort_by query string false "The sorting parameter. You can pass this multiple times to get the tasks ordered by multiple different parametes, along with `order_by`. Possible values to sort by are `id`, `title`, `description`, `done`, `done_at`, `due_date`, `created_by_id`, `project_id`, `repeat_after`, `priority`, `start_date`, `end_date`, `hex_color`, `percent_done`, `uid`, `created`, `updated`, `relevance`. `relevance` sorts by search relevance (most relevant first, requires `s`; ignored when the database cannot score the query). Default is `id`."
// @Param order_by query string false "The ordering parameter. Possible values to order by are `asc` or `desc`. Default is `asc`."
// @Param filter query string false "The filter query to match tasks by. Check out https://vikunja.io/docs/filters for a full explanation of the feature."
// @Param filter_timezone query string false "The time zone which should be used for date match (statements like "now" resolve to different actual times)"
// @Param filter_include_nulls query string false "If set to true the result will include filtered fields whose value is set to `null`. Available values are `true` or `false`. Defaults to `false`."
// @Param expand query string false "If set to `subtasks`, Vikunja will fetch only tasks which do not have subtasks and then in a second step, will fetch all of these subtasks. This may result in more tasks than the pagination limit being returned, but all subtasks will be present in the response. If set to `buckets`, the buckets of each task will be present in the response. If set to `reactions`, the reactions of each task will be present in the response. If set to `comments`, the first 50 comments of each task will be present in the response. You can set this multiple times with different values."
// @Security JWTKeyAuth
// @Success 200 {array} models.Task "The tasks"
// @Failure 500 {object} models.Message "Internal error"
// @Router /projects/{id}/views/{view}/tasks [get]
func (tf *TaskCollection) ReadAll(s *xorm.Session, a web.Auth, search string, page int, perPage int) (result interface{}, resultCount int, totalItems int64, err error) {

	err = tf.restrictToLinkShareProject(s, a)
	if err != nil {
		return nil, 0, 0, err
	}

	// If the project id is < -1 this means we're dealing with a saved filter - in that case we get and populate the filter
	// -1 is the favorites project which works as intended
	if !tf.isSavedFilter && tf.ProjectID < -1 {
		sf, err := GetSavedFilterSimpleByID(s, GetSavedFilterIDFromProjectID(tf.ProjectID))
		if err != nil {
			return nil, 0, 0, err
		}

		canRead, _, err := sf.CanRead(s, a)
		if err != nil {
			return nil, 0, 0, err
		}
		if !canRead {
			return nil, 0, 0, ErrGenericForbidden{}
		}

		if tf.lastUpdated != nil {
			// The newest update does not depend on order, and a stored sort may need a view to evaluate.
			sf.Filters.SortBy, sf.Filters.OrderBy = nil, nil
		}

		// By prepending sort options before the saved ones from the filter, we make sure the supplied sort
		// options via query take precedence over the rest.

		sortby := append(tf.SortBy, sf.Filters.SortBy...)

		orderby := append(tf.OrderBy, sf.Filters.OrderBy...)

		sf.Filters.SortBy = sortby
		sf.Filters.OrderBy = orderby

		if sf.Filters.FilterTimezone == "" {
			u, err := user.GetUserByID(s, a.GetID())
			if err != nil {
				return nil, 0, 0, err
			}
			sf.Filters.FilterTimezone = u.Timezone
		}

		tc := sf.getTaskCollection()
		tc.ProjectViewID = tf.ProjectViewID
		tc.ProjectID = tf.ProjectID
		tc.isSavedFilter = true
		tc.Expand = tf.Expand
		tc.forceFlatTasks = tf.forceFlatTasks
		tc.uids = tf.uids
		tc.lastUpdated = tf.lastUpdated

		tc.mergeRequestFilter(tf)

		if sf.Filters.Search != "" {
			search = sf.Filters.Search
		}

		return tc.ReadAll(s, a, search, page, perPage)
	}

	var view *ProjectView
	var filteringForBucket bool
	if tf.ProjectViewID != 0 {
		view, err = GetProjectViewByIDAndProject(s, tf.ProjectViewID, tf.ProjectID)
		if err != nil {
			return nil, 0, 0, err
		}

		if view.Filter != nil {
			if view.Filter.Filter != "" {
				if tf.Filter != "" {
					tf.Filter = "(" + tf.Filter + ") && (" + view.Filter.Filter + ")"
				} else {
					tf.Filter = view.Filter.Filter
				}
			}

			if view.Filter.FilterTimezone != "" {
				tf.FilterTimezone = view.Filter.FilterTimezone
			}

			if view.Filter.Search != "" {
				search = view.Filter.Search
			}

			if view.Filter.FilterIncludeNulls {
				tf.FilterIncludeNulls = true
			}

			if view.Filter.IncludeSubprojects {
				tf.IncludeSubprojects = true
			}
		}

		filteringForBucket = strings.Contains(tf.Filter+tf.nullableFilter, taskPropertyBucketID)
	}

	tf.normalizeIncludeSubprojects(a, view)

	opts, err := getTaskFilterOptsFromCollection(tf, view)
	if err != nil {
		return nil, 0, 0, err
	}

	if filteringForBucket && view.BucketConfigurationMode == BucketConfigurationModeFilter {
		var bucketSearch string
		bucketSearch, err = replaceBucketIDFilter(opts.parsedFilters, view, opts.filterTimezone, len(opts.filter))
		if err != nil {
			return nil, 0, 0, err
		}
		if bucketSearch != "" {
			search = bucketSearch
		}
	}

	for _, expandValue := range tf.Expand {
		err = expandValue.Validate()
		if err != nil {
			return nil, 0, 0, err
		}
	}

	opts.search = search
	opts.page = page
	opts.perPage = perPage
	opts.expand = tf.Expand
	opts.isSavedFilter = tf.isSavedFilter
	opts.uids = tf.uids
	opts.lastUpdated = tf.lastUpdated

	if view != nil {
		ensureDefaultPositionSort(opts, view)
	}

	projects, err := getRelevantProjectsFromCollection(s, a, tf)
	if err != nil {
		return nil, 0, 0, err
	}

	return getTaskOrTasksInBuckets(s, a, projects, view, opts, filteringForBucket, tf.forceFlatTasks)
}

// TasksByUIDs returns the tasks with one of uids that ReadAll lists.
func (tf *TaskCollection) TasksByUIDs(s *xorm.Session, a web.Auth, uids []string) ([]*Task, error) {
	tf.uids = uids
	if tf.uids == nil {
		tf.uids = []string{}
	}
	tf.forceFlatTasks = true

	result, _, _, err := tf.ReadAll(s, a, "", 0, -1)
	if err != nil {
		return nil, err
	}
	tasks, ok := result.([]*Task)
	if !ok {
		return nil, fmt.Errorf("unexpected task collection result type %T", result)
	}
	return tasks, nil
}

// TasksLastUpdated is the latest update of the tasks ReadAll lists, from one aggregate query.
func (tf *TaskCollection) TasksLastUpdated(s *xorm.Session, a web.Auth) (time.Time, error) {
	var latest time.Time
	tf.lastUpdated = &latest
	tf.forceFlatTasks = true

	_, _, _, err := tf.ReadAll(s, a, "", 0, -1)
	return latest, err
}

// TasksLastUpdatedByProject checks no permissions; projects without tasks are absent.
func TasksLastUpdatedByProject(s *xorm.Session, projectIDs []int64) (map[int64]time.Time, error) {
	latest := make(map[int64]time.Time, len(projectIDs))
	if len(projectIDs) == 0 {
		return latest, nil
	}
	newest := builder.
		Select("project_id", "MAX(updated) AS newest").
		From("tasks").
		Where(builder.And(
			builder.In("project_id", projectIDs),
			taskNotDeletedCond("tasks"),
		)).
		GroupBy("project_id")
	// Joined rather than selected: xorm cannot read an aggregated datetime on every database.
	query := builder.
		Select("DISTINCT tasks.project_id", "tasks.updated").
		From("tasks").
		InnerJoin(builder.As(newest, "latest"), "latest.project_id = tasks.project_id AND latest.newest = tasks.updated")
	tasks := []*Task{}
	if err := s.SQL(query).Find(&tasks); err != nil {
		return nil, err
	}
	for _, task := range tasks {
		latest[task.ProjectID] = task.Updated
	}
	return latest, nil
}

// restrictToLinkShareProject runs before the view is loaded so a foreign view
// (and its buckets) can never resolve for a link share (GHSA-rj9j).
func (tf *TaskCollection) restrictToLinkShareProject(s *xorm.Session, a web.Auth) error {
	shareAuth, is := a.(*LinkSharing)
	if !is {
		return nil
	}

	if tf.ProjectID == 0 {
		tf.ProjectID = shareAuth.ProjectID
		return nil
	}

	project := &Project{ID: tf.ProjectID}
	canRead, _, err := project.CanRead(s, a)
	if err != nil {
		return err
	}
	if !canRead {
		return ErrUserDoesNotHaveAccessToProject{
			ProjectID: tf.ProjectID,
			UserID:    a.GetID(),
		}
	}
	return nil
}
