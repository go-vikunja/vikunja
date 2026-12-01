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
	"math"
	"slices"
	"strconv"
	"strings"
	"time"

	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/events"
	"code.vikunja.io/api/pkg/files"
	"code.vikunja.io/api/pkg/log"
	"code.vikunja.io/api/pkg/user"
	"code.vikunja.io/api/pkg/utils"
	"code.vikunja.io/api/pkg/web"

	"xorm.io/builder"
	"xorm.io/xorm"
)

// Project represents a project of tasks
type Project struct {
	// The unique, numeric id of this project.
	ID int64 `xorm:"bigint autoincr not null unique pk" json:"id" param:"project" readOnly:"true" doc:"The unique, numeric id of this project."`
	// The title of the project. You'll see this in the overview.
	Title string `xorm:"varchar(250) not null" json:"title" valid:"required,runelength(1|250)" minLength:"1" maxLength:"250" doc:"The title of the project. You'll see this in the overview."`
	// The description of the project.
	Description string `xorm:"longtext null" json:"description" doc:"The description of the project."`
	// The project short identifier, unique among the projects its creator can access. Used to build task identifiers.
	Identifier string `xorm:"varchar(10) null" json:"identifier" valid:"runelength(0|10)" minLength:"0" maxLength:"10" doc:"The project short identifier, unique among the projects its creator can access. Used to build task identifiers (e.g. PROJ-123)."`
	// The hex color of this project
	HexColor string `xorm:"varchar(6) null" json:"hex_color" valid:"hexcolor" maxLength:"7" doc:"The hex color of this project, without the leading #."`

	OwnerID         int64    `xorm:"bigint INDEX not null" json:"-"`
	ParentProjectID *int64   `xorm:"bigint INDEX null" json:"parent_project_id" doc:"The id of the parent project, or 0 for a top-level project. Always present in responses. Omit it on a write to leave the parent unchanged; sending an explicit 0 detaches the project to the top level and requires admin permission."`
	ParentProject   *Project `xorm:"-" json:"-"`

	// The user who created this project.
	Owner *user.User `xorm:"-" json:"owner" valid:"-" readOnly:"true" doc:"The user who owns this project. Set by the server; ignored on write."`

	// Whether a project is archived.
	IsArchived bool `xorm:"not null default false" json:"is_archived" query:"is_archived" doc:"Whether the project is archived. Archived projects are read-only."`

	// The id of the file this project has set as background
	BackgroundFileID int64 `xorm:"null index" json:"-"`
	// Holds extra information about the background set since some background providers require attribution or similar. If not null, the background can be accessed at /projects/{projectID}/background
	BackgroundInformation interface{} `xorm:"-" json:"background_information" readOnly:"true" doc:"Extra information about the background (e.g. attribution). When not null, the background is available at /projects/{projectID}/background."`
	// Contains a very small version of the project background to use as a blurry preview until the actual background is loaded. Check out https://blurha.sh/ to learn how it works.
	BackgroundBlurHash string `xorm:"varchar(50) null" json:"background_blur_hash" readOnly:"true" doc:"A small BlurHash preview of the project background, shown until the real background loads. See https://blurha.sh/."`

	// True if a project is a favorite. Favorite projects show up in a separate parent project. This value depends on the user making the call to the api.
	IsFavorite bool `xorm:"-" json:"is_favorite" doc:"Whether the project is a favorite of the requesting user. This value is per-user and depends on who makes the call."`

	// The subscription status for the user reading this project. You can only read this property, use the subscription endpoints to modify it.
	// Will only returned when retreiving one project.
	Subscription *Subscription `xorm:"-" json:"subscription,omitempty" readOnly:"true" doc:"The requesting user's subscription status for this project. Read-only here; use the subscription endpoints to change it. Only returned when retrieving a single project."`

	// The position this project has when querying all projects. See the tasks.position property on how to use this.
	Position float64 `xorm:"double null" json:"position" doc:"The position of this project when listing all projects. See the tasks.position property for how positions work."`

	Views []*ProjectView `xorm:"-" json:"views" readOnly:"true" doc:"The views configured for this project. Managed through the project view endpoints."`

	Expand        ProjectExpandable `xorm:"-" json:"-" query:"expand"`
	MaxPermission *Permission       `xorm:"-" json:"max_permission" readOnly:"true" doc:"The maximum permission the requesting user has on this project (0 = read, 1 = read/write, 2 = admin), or null when the permission was not computed for this response."`
	IsShared      bool              `xorm:"-" json:"is_shared" readOnly:"true" doc:"Whether this project or one of its parent projects is shared with other users or teams. Link shares do not count."`

	// A timestamp when this project was created. You cannot change this value.
	Created time.Time `xorm:"created not null" json:"created" readOnly:"true" doc:"A timestamp when this project was created. You cannot change this value."`
	// A timestamp when this project was last updated. You cannot change this value.
	Updated time.Time `xorm:"updated not null" json:"updated" readOnly:"true" doc:"A timestamp when this project was last updated. You cannot change this value."`
	// When this project was moved to the trash. Trashed projects are removed permanently 30 days later.
	DeletedAt time.Time `xorm:"deleted datetime null INDEX 'deleted_at'" json:"deleted_at,omitzero" readOnly:"true" doc:"When this project was moved to the trash. Trashed projects are removed permanently 30 days later."`
	// The user who moved this project to the trash. Only present on trashed projects.
	DeletedBy   *user.User `xorm:"-" json:"deleted_by,omitempty" readOnly:"true" doc:"The user who moved this project to the trash. Only present on trashed projects."`
	DeletedByID int64      `xorm:"bigint null 'deleted_by_id'" json:"-"`

	LastPurgedAt time.Time `xorm:"null" json:"-"`

	AccessLossCleanup   AccessLossCleanup `xorm:"-" json:"-"`
	AskBeforeAccessLoss bool              `xorm:"-" json:"-"`

	web.CRUDable    `xorm:"-" json:"-"`
	web.Permissions `xorm:"-" json:"-"`
}

type ProjectExpandable string

const ProjectExpandableRights = `permissions`

type ProjectWithTasksAndBuckets struct {
	Project
	ChildProjects []*ProjectWithTasksAndBuckets `xorm:"-" json:"child_projects"`

	// An array of tasks which belong to the project.
	Tasks []*TaskWithComments `xorm:"-" json:"tasks"`
	// Only used for migration.
	Buckets          []*Bucket       `xorm:"-" json:"buckets"`
	TaskBuckets      []*TaskBucket   `xorm:"-" json:"task_buckets"`
	Positions        []*TaskPosition `xorm:"-" json:"positions"`
	BackgroundFileID int64           `xorm:"null" json:"background_file_id"`
}

// TableName returns a better name for the projects table
func (p *Project) TableName() string {
	return "projects"
}

// Ptr returns a pointer to v. Useful for optional numeric fields like
// ParentProjectID where nil (omitted) must stay distinct from an explicit 0.
func Ptr[T any](v T) *T {
	return &v
}

// parentID dereferences ParentProjectID, treating nil (field omitted on a
// partial update) as 0 — no parent.
func (p *Project) parentID() int64 {
	if p.ParentProjectID == nil {
		return 0
	}
	return *p.ParentProjectID
}

// noParentProjectID is the parent of a top-level project. nil is a request-only
// state (field omitted, as opposed to an explicit 0 which detaches and needs
// Admin — GHSA-44v6-7fxq-vgf4); clients parse the field as a plain int, so a
// response must always carry a number (go-vikunja/app#295).
func noParentProjectID() *int64 {
	return Ptr(int64(0))
}

// AfterLoad normalizes a NULL parent_project_id — top-level projects are stored as
// NULL so the index on the column only covers real children.
func (p *Project) AfterLoad() {
	if p.ParentProjectID == nil {
		p.ParentProjectID = noParentProjectID()
	}
}

// ProjectBackgroundType holds a project background type
type ProjectBackgroundType struct {
	Type string
}

// ProjectBackgroundUpload represents the project upload background type
const ProjectBackgroundUpload string = "upload"

const FavoritesPseudoProjectID = -1

// Pseudo project ids are negative: -1 is favorites, <= -2 encode saved filters.
func IsPseudoProjectID(projectID int64) bool {
	return projectID == FavoritesPseudoProjectID || GetSavedFilterIDFromProjectID(projectID) > 0
}

// FavoritesPseudoProject holds all tasks marked as favorites
var FavoritesPseudoProject = Project{
	ID:              FavoritesPseudoProjectID,
	Title:           "Favorites",
	Description:     "This project has all tasks marked as favorites.",
	IsFavorite:      true,
	Position:        -1,
	ParentProjectID: noParentProjectID(),

	Views: []*ProjectView{
		{
			ID:        -1,
			ProjectID: FavoritesPseudoProjectID,
			Title:     "List",
			ViewKind:  ProjectViewKindList,
			Position:  100,
			Filter:    &TaskCollection{Filter: "done = false"},
		},
		{
			ID:        -2,
			ProjectID: FavoritesPseudoProjectID,
			Title:     "Gantt",
			ViewKind:  ProjectViewKindGantt,
			Position:  200,
		},
		{
			ID:        -3,
			ProjectID: FavoritesPseudoProjectID,
			Title:     "Table",
			ViewKind:  ProjectViewKindTable,
			Position:  300,
		},
	},

	Created: time.Now(),
	Updated: time.Now(),
}

// ReadAll gets all projects a user has access to
// @Summary Get all projects a user has access to
// @Description Returns all projects a user has access to.
// @tags project
// @Accept json
// @Produce json
// @Param page query int false "The page number. Used for pagination. If not provided, the first page of results is returned."
// @Param per_page query int false "The maximum number of items per page. Note this parameter is limited by the configured maximum of items per page."
// @Param s query string false "Search projects by title."
// @Param is_archived query bool false "If true, also returns all archived projects."
// @Param expand query string false "If set to `permissions`, Vikunja will return the max permission the current user has on this project. You can currently only set this to `permissions`."
// @Security JWTKeyAuth
// @Success 200 {array} models.Project "The projects"
// @Failure 403 {object} web.HTTPError "The user does not have access to the project"
// @Failure 500 {object} models.Message "Internal error"
// @Router /projects [get]
func (p *Project) ReadAll(s *xorm.Session, a web.Auth, search string, page int, perPage int) (result interface{}, resultCount int, totalItems int64, err error) {
	prs, resultCount, totalItems, err := getAllRawProjects(s, a, search, page, perPage, p.IsArchived)
	if err != nil {
		return nil, 0, 0, err
	}

	_, is := a.(*LinkSharing)
	if is {
		// If we're dealing with a link share, we should just return the list of projects
		// (which will contain only one) here because it would not do anything meaningful afterward.
		return prs, resultCount, totalItems, nil
	}

	/////////////////
	// Add project details (favorite state, among other things)
	err = addProjectDetails(s, prs, a)
	if err != nil {
		return
	}

	if p.Expand == ProjectExpandableRights {
		var doer *user.User
		doer, err = user.GetFromAuth(a)
		if err != nil {
			return
		}
		err = addMaxPermissionToProjects(s, prs, doer)
		if err != nil {
			return
		}
	}

	//////////////////////////
	// Putting it all together

	return prs, resultCount, totalItems, err
}

func getAllRawProjects(s *xorm.Session, a web.Auth, search string, page int, perPage int, isArchived bool) (projects []*Project, resultCount int, totalItems int64, err error) {
	// Check if we're dealing with a share auth
	shareAuth, is := a.(*LinkSharing)
	if is {
		project, err := GetProjectSimpleByID(s, shareAuth.ProjectID)
		if err != nil {
			return nil, 0, 0, err
		}
		projects := []*Project{project}
		err = addProjectDetails(s, projects, a)
		if err == nil && len(projects) > 0 {
			projects[0].ParentProjectID = noParentProjectID()
		}
		return projects, 0, 0, err
	}

	doer, err := user.GetFromAuth(a)
	if err != nil {
		return nil, 0, 0, err
	}

	prs, resultCount, totalItems, err := getRawProjectsForUser(
		s,
		&projectOptions{
			search:      search,
			user:        doer,
			page:        page,
			perPage:     perPage,
			getArchived: isArchived,
		})
	if err != nil {
		return nil, 0, 0, err
	}

	/////////////////
	// Saved Filters

	savedFiltersProject, err := getSavedFilterProjects(s, doer, search)
	if err != nil {
		return nil, 0, 0, err
	}

	if len(savedFiltersProject) > 0 {
		prs = append(prs, savedFiltersProject...)
	}

	return prs, resultCount, totalItems, err
}

// ListAllProjectsOptions always includes archived projects.
type ListAllProjectsOptions struct {
	Search                 string
	Page                   int
	PerPage                int
	OwnerID                int64
	ExcludeDefaultProjects bool
	SortBy                 []string
	OrderBy                []string
}

var adminProjectSortColumns = map[string]string{
	"id":      "id",
	"title":   "title",
	"owner":   "(SELECT username FROM users WHERE users.id = projects.owner_id)",
	"created": "created",
	"updated": "updated",
}

func adminProjectOrderBy(sortBy, orderBy []string) (string, error) {
	parts := make([]string, 0, len(sortBy)+1)
	for i, field := range sortBy {
		col, ok := adminProjectSortColumns[field]
		if !ok {
			return "", ErrInvalidData{Message: fmt.Sprintf("invalid sort_by field %q", field)}
		}
		dir := "ASC"
		if i < len(orderBy) {
			switch orderBy[i] {
			case "asc":
			case "desc":
				dir = "DESC"
			default:
				return "", ErrInvalidData{Message: fmt.Sprintf("invalid order_by value %q", orderBy[i])}
			}
		}
		parts = append(parts, col+" "+dir)
	}
	// Tiebreaker keeps pagination stable when the sort column has duplicates.
	parts = append(parts, "id DESC")
	return strings.Join(parts, ", "), nil
}

// ListAllProjects returns every project with owners hydrated; callers must authorize since this bypasses the per-user permission filter.
func ListAllProjects(s *xorm.Session, opts *ListAllProjectsOptions) (projects []*Project, resultCount int, totalItems int64, err error) {
	orderBy, err := adminProjectOrderBy(opts.SortBy, opts.OrderBy)
	if err != nil {
		return nil, 0, 0, err
	}

	conds := []builder.Cond{}
	if opts.Search != "" {
		conds = append(conds, projectSearchCond(opts.Search))
	}
	if opts.OwnerID > 0 {
		conds = append(conds, builder.Eq{"owner_id": opts.OwnerID})
	}
	if opts.ExcludeDefaultProjects {
		// Only count a project as default for its own owner; anyone can point their default at a foreign project.
		conds = append(conds, builder.NotExists(
			builder.Select("1").From("users").Where(builder.And(
				builder.Expr("users.id = projects.owner_id"),
				builder.Expr("users.default_project_id = projects.id"),
			)),
		))
	}
	var where = builder.Expr("1 = 1")
	if len(conds) > 0 {
		where = builder.And(conds...)
	}

	limit, start := getLimitFromPageIndex(opts.Page, opts.PerPage)
	query := s.Where(where).OrderBy(orderBy)
	if limit > 0 {
		query = query.Limit(limit, start)
	}

	projects = []*Project{}
	if err = query.Find(&projects); err != nil {
		return nil, 0, 0, err
	}

	totalItems, err = s.Where(where).Count(&Project{})
	if err != nil {
		return nil, 0, 0, err
	}

	ownerIDs := make([]int64, 0, len(projects))
	for _, p := range projects {
		ownerIDs = append(ownerIDs, p.OwnerID)
	}
	owners, err := user.GetUsersByIDs(s, ownerIDs)
	if err != nil {
		return nil, 0, 0, err
	}
	for _, p := range projects {
		if o, ok := owners[p.OwnerID]; ok {
			p.Owner = o
		}
	}

	return projects, len(projects), totalItems, nil
}

// ReadOne gets one project by its ID
// @Summary Gets one project
// @Description Returns a project by its ID.
// @tags project
// @Accept json
// @Produce json
// @Security JWTKeyAuth
// @Param id path int true "Project ID"
// @Success 200 {object} models.Project "The project"
// @Failure 403 {object} web.HTTPError "The user does not have access to the project"
// @Failure 500 {object} models.Message "Internal error"
// @Router /projects/{id} [get]
func (p *Project) ReadOne(s *xorm.Session, a web.Auth) (err error) {

	if p.ID == FavoritesPseudoProject.ID {
		p.Views = FavoritesPseudoProject.Views
		// Already "built" the project in CanRead
		return nil
	}

	// Check for saved filters
	filterID := GetSavedFilterIDFromProjectID(p.ID)
	isFilter := filterID > 0
	if isFilter {
		sf, err := GetSavedFilterSimpleByID(s, filterID)
		if err != nil {
			return err
		}
		// CanRead delegates to the saved filter and never loads a project row, so
		// p is still the bare {ID} stub the handler built.
		p.Title = sf.Title
		p.Description = sf.Description
		p.IsFavorite = sf.IsFavorite
		p.Created = sf.Created
		p.Updated = sf.Updated
		p.OwnerID = sf.OwnerID
		p.ParentProjectID = noParentProjectID()
	}

	_, isShareAuth := a.(*LinkSharing)
	if isShareAuth {
		p.ParentProjectID = noParentProjectID()
	}

	// Get project owner
	p.Owner, err = user.GetUserByID(s, p.OwnerID)
	if user.IsErrUserDoesNotExist(err) {
		p.Owner = nil
	} else if err != nil {
		return err
	}

	// Get any background information if there is one set
	if p.BackgroundFileID != 0 {
		// Unsplash image
		p.BackgroundInformation, err = GetUnsplashPhotoByFileID(s, p.BackgroundFileID)
		if err != nil && !files.IsErrFileIsNotUnsplashFile(err) {
			return
		}

		if err != nil && files.IsErrFileIsNotUnsplashFile(err) {
			p.BackgroundInformation = &ProjectBackgroundType{Type: ProjectBackgroundUpload}
		}
	}

	// For saved filters, IsFavorite was already set from the SavedFilter struct.
	// Don't overwrite it with the project favorites lookup.
	if !isFilter {
		p.IsFavorite, err = isFavorite(s, p.ID, a, FavoriteKindProject)
		if err != nil {
			return
		}
	}

	subs, err := GetSubscriptionForUser(s, SubscriptionEntityProject, p.ID, a)
	if err != nil && IsErrProjectDoesNotExist(err) && isFilter {
		return nil
	}
	if subs != nil {
		p.Subscription = &subs.Subscription
	}

	p.Views, err = getViewsForProject(s, p.ID)
	return
}

func projectMemoKey(id int64) string { return "project-" + strconv.FormatInt(id, 10) }

// Detaches a copy from the memo: ParentProjectID is the only DB-backed pointer field.
func (p *Project) memoCopy() *Project {
	copied := *p
	if p.ParentProjectID != nil {
		parentID := *p.ParentProjectID
		copied.ParentProjectID = &parentID
	}
	return &copied
}

// GetProjectSimpleByID gets a project with only the basic items, aka no tasks or user objects. Returns an error if the project does not exist.
func GetProjectSimpleByID(s *xorm.Session, projectID int64) (project *Project, err error) {
	if projectID < 1 {
		return nil, ErrProjectDoesNotExist{ID: projectID}
	}

	p, err := db.Remember(s, projectMemoKey(projectID), func() (*Project, error) {
		loaded, exists, err := getProjectSimple(s, builder.Eq{"id": projectID})
		if err != nil {
			return nil, err
		}
		if !exists {
			return nil, ErrProjectDoesNotExist{ID: projectID}
		}
		return loaded, nil
	})
	if err != nil {
		return nil, err
	}

	return p.memoCopy(), nil
}

// GetProjectSimpleByIdentifier resolves a textual identifier (e.g. "PROJ") among the projects a can read.
// A share can make an identifier ambiguous for a user: their own project wins, then the oldest.
func GetProjectSimpleByIdentifier(s *xorm.Session, a web.Auth, identifier string) (*Project, error) {
	accessible, err := accessibleProjectIDsCond(s, a, "id")
	if err != nil {
		return nil, err
	}

	matches := []*Project{}
	err = s.
		Where(builder.And(builder.Eq{"identifier": strings.ToUpper(identifier)}, accessible)).
		OrderBy("id").
		Find(&matches)
	if err != nil {
		return nil, err
	}
	if len(matches) == 0 {
		return nil, ErrProjectDoesNotExist{}
	}

	for _, project := range matches {
		if project.OwnerID == a.GetID() {
			return project, nil
		}
	}

	return matches[0], nil
}

func getProjectSimple(s *xorm.Session, cond builder.Cond) (project *Project, exists bool, err error) {
	project = &Project{}
	exists, err = s.
		Where(cond).
		OrderBy("position").
		Get(project)
	return
}

// GetProjectSimpleByTaskID gets a project by a task id
// Deliberately resolves soft-deleted tasks too: event listeners and hard-delete
// paths still need the project after a soft delete, and access is already
// enforced earlier via GetTaskSimple. Same for the ByTaskIDs variants below.
func GetProjectSimpleByTaskID(s *xorm.Session, taskID int64) (l *Project, err error) {
	// We need to re-init our project object, because otherwise xorm creates a "where for every item in that project object,
	// leading to not finding anything if the id is good, but for example the title is different.
	var project Project
	exists, err := s.
		Select("projects.*").
		Table(Project{}).
		Join("INNER", "tasks", "projects.id = tasks.project_id").
		Where("tasks.id = ?", taskID).
		Get(&project)
	if err != nil {
		return
	}

	if !exists {
		return nil, ErrProjectDoesNotExist{}
	}

	return &project, nil
}

// GetProjectsMapSimpleByTaskIDs gets a list of projects by a task ids
func GetProjectsMapSimpleByTaskIDs(s *xorm.Session, taskIDs []int64) (ps map[int64]*Project, err error) {
	ps = make(map[int64]*Project)
	err = s.
		Select("projects.*").
		Table(Project{}).
		Join("INNER", "tasks", "projects.id = tasks.project_id").
		In("tasks.id", taskIDs).
		Find(&ps)
	return
}

func GetProjectsSimpleByTaskIDs(s *xorm.Session, taskIDs []int64) (ps []*Project, err error) {
	err = s.
		Select("projects.*").
		Table(Project{}).
		Join("INNER", "tasks", "projects.id = tasks.project_id").
		In("tasks.id", taskIDs).
		Find(&ps)
	return
}

// GetProjectsMapByIDs returns a map of projects from a slice with project ids
func GetProjectsMapByIDs(s *xorm.Session, projectIDs []int64) (projects map[int64]*Project, err error) {
	loaded, err := db.RememberEach(s, projectIDs, projectMemoKey, func(missing []int64) (map[int64]*Project, error) {
		found := map[int64]*Project{}
		err := s.In("id", missing).Find(&found)
		return found, err
	})
	if err != nil {
		return nil, err
	}

	projects = make(map[int64]*Project, len(loaded))
	for id, p := range loaded {
		projects[id] = p.memoCopy()
	}
	return projects, nil
}

type projectOptions struct {
	search      string
	user        *user.User
	page        int
	perPage     int
	getArchived bool
}

// Matches a comma-separated id list, or title/description/identifier when not numeric.
func projectSearchCond(search string) builder.Cond {
	ids := []int64{}
	for _, val := range strings.Split(search, ",") {
		v, err := strconv.ParseInt(val, 10, 64)
		if err != nil {
			log.Debugf("Project search string part '%s' is not a number: %s", val, err)
			continue
		}
		ids = append(ids, v)
	}
	if len(ids) > 0 {
		return builder.In("id", ids)
	}
	return db.MultiFieldSearch([]string{"title", "description", "identifier"}, search)
}

func getAllProjectsForUser(s *xorm.Session, userID int64, opts *projectOptions) (projects []*Project, totalCount int64, err error) {
	access, err := getProjectAccessForUser(s, userID)
	if err != nil {
		return nil, 0, err
	}
	if len(access.permissions) == 0 {
		return nil, 0, nil
	}

	conds := []builder.Cond{access.cond("id", PermissionRead)}
	if !opts.getArchived {
		conds = append(conds, builder.Eq{"is_archived": false})
	}
	if opts.search != "" {
		conds = append(conds, projectSearchCond(opts.search))
	}
	where := builder.And(conds...)

	limit, start := getLimitFromPageIndex(opts.page, opts.perPage)
	// Positions tie across sibling groups; id keeps LIMIT/OFFSET pages disjoint.
	query := s.Where(where).OrderBy("position, id")
	if limit > 0 {
		query = query.Limit(limit, start)
	}

	projects = []*Project{}
	if err = query.Find(&projects); err != nil {
		return nil, 0, err
	}
	totalCount, err = s.Where(where).Count(&Project{})
	if err != nil {
		return nil, 0, err
	}
	// Still return the real total for a page past the end, so the client can page back.
	if len(projects) == 0 {
		return nil, totalCount, nil
	}
	return projects, totalCount, nil
}

// Gets the projects with their children without any tasks
func getRawProjectsForUser(s *xorm.Session, opts *projectOptions) (projects []*Project, resultCount int, totalItems int64, err error) {
	fullUser, err := user.GetUserByID(s, opts.user.ID)
	if err != nil {
		return nil, 0, 0, err
	}

	allProjects, totalItems, err := getAllProjectsForUser(s, fullUser.ID, opts)
	if err != nil {
		return
	}

	favoriteCount, err := s.
		Where(builder.And(
			builder.Eq{"user_id": opts.user.ID},
			builder.Eq{"kind": FavoriteKindTask},
		)).
		Count(&Favorite{})
	if err != nil {
		return
	}

	if favoriteCount > 0 {
		favoritesProject := &Project{}
		*favoritesProject = FavoritesPseudoProject
		allProjects = append(allProjects, favoritesProject)
	}

	if len(allProjects) == 0 {
		return nil, 0, totalItems, nil
	}

	return allProjects, len(allProjects), totalItems, err
}

func CreateDefaultSavedFiltersForUser(s *xorm.Session, u *user.User) error {
	sf := &SavedFilter{
		Title:   "My Open Tasks",
		Filters: &TaskCollection{Filter: fmt.Sprintf("done = false && assignees = %s", u.Username)},
	}

	return sf.Create(s, u)
}

func getSavedFilterProjects(s *xorm.Session, doer *user.User, search string) (savedFiltersProjects []*Project, err error) {
	savedFilters, err := getSavedFiltersForUser(s, doer, search)
	if err != nil {
		return
	}

	if len(savedFilters) == 0 {
		return nil, nil
	}

	for _, filter := range savedFilters {
		filterProject := filter.ToProject()
		filterProject.Owner = doer
		savedFiltersProjects = append(savedFiltersProjects, filterProject)
	}

	return
}

// addProjectDetails adds owner user objects and project tasks to all projects in the slice
func addProjectDetails(s *xorm.Session, projects []*Project, a web.Auth) (err error) {
	if len(projects) == 0 {
		return
	}

	var ownerIDs []int64
	var projectIDs []int64
	var fileIDs []int64
	for _, p := range projects {
		ownerIDs = append(ownerIDs, p.OwnerID)
		projectIDs = append(projectIDs, p.ID)
		fileIDs = append(fileIDs, p.BackgroundFileID)
	}

	owners, err := user.GetUsersByIDs(s, ownerIDs)
	if err != nil {
		return err
	}

	favs, err := getFavorites(s, projectIDs, a, FavoriteKindProject)
	if err != nil {
		return err
	}

	var subscriptions = make(map[int64][]*Subscription)
	u, is := a.(*user.User)
	if is {
		subscriptionsWithUser, err := GetSubscriptionsForEntitiesAndUser(s, SubscriptionEntityProject, projectIDs, u)
		if err != nil {
			log.Errorf("An error occurred while getting project subscriptions for a project: %s", err.Error())
		}
		if err == nil {
			for pID, subs := range subscriptionsWithUser {
				for _, sub := range subs {
					if _, has := subscriptions[pID]; !has {
						subscriptions[pID] = []*Subscription{}
					}
					subscriptions[pID] = append(subscriptions[pID], &sub.Subscription)
				}
			}
		}
	}

	views := []*ProjectView{}
	err = s.
		In("project_id", projectIDs).
		OrderBy("position asc").
		Find(&views)
	if err != nil {
		return
	}

	err = addIsSharedToProjects(s, projects, u)
	if err != nil {
		return
	}

	viewMap := make(map[int64][]*ProjectView)
	for _, v := range views {
		if _, has := viewMap[v.ProjectID]; !has {
			viewMap[v.ProjectID] = []*ProjectView{}
		}

		viewMap[v.ProjectID] = append(viewMap[v.ProjectID], v)
	}

	for _, p := range projects {
		if o, exists := owners[p.OwnerID]; exists {
			p.Owner = o
		}
		if p.BackgroundFileID != 0 {
			p.BackgroundInformation = &ProjectBackgroundType{Type: ProjectBackgroundUpload}
		}

		// Don't override the favorite state if it was already set from before (favorite saved filters do this)
		if p.IsFavorite {
			continue
		}
		p.IsFavorite = favs[p.ID]

		if subscription, exists := subscriptions[p.ID]; exists && len(subscription) > 0 {
			p.Subscription = subscription[0]
		}

		vs, has := viewMap[p.ID]
		if has {
			p.Views = vs
		}
	}

	if len(fileIDs) == 0 {
		return
	}

	// Unsplash background file info
	us := []*UnsplashPhoto{}
	err = s.In("file_id", fileIDs).Find(&us)
	if err != nil {
		return
	}
	unsplashPhotos := make(map[int64]*UnsplashPhoto, len(us))
	for _, u := range us {
		unsplashPhotos[u.FileID] = u
	}

	// Build it all into the projects slice
	for _, l := range projects {
		// Only override the file info if we have info for unsplash backgrounds
		if _, exists := unsplashPhotos[l.BackgroundFileID]; exists {
			l.BackgroundInformation = unsplashPhotos[l.BackgroundFileID]
		}
	}

	return
}

// u is nil for link shares.
func addIsSharedToProjects(s *xorm.Session, projects []*Project, u *user.User) error {
	projectIDs := make([]int64, 0, len(projects))
	for _, p := range projects {
		// Pseudo projects have no share rows.
		if p.ID <= 0 {
			continue
		}
		// Someone else's project is only visible to the doer through a share.
		if u != nil && p.OwnerID != u.ID {
			p.IsShared = true
			continue
		}
		projectIDs = append(projectIDs, p.ID)
	}
	if len(projectIDs) == 0 {
		return nil
	}

	// The closure table has a depth-0 self row, so direct shares match too.
	sharedIDs := []int64{}
	err := s.Table(&ProjectAncestor{}).
		Where(builder.And(
			builder.In("project_id", projectIDs),
			builder.Or(
				builder.In("ancestor_id", builder.Select("project_id").From("users_projects")),
				builder.In("ancestor_id", builder.Select("project_id").From("team_projects")),
			),
		)).
		Cols("project_id").
		Find(&sharedIDs)
	if err != nil {
		return err
	}

	shared := make(map[int64]bool, len(sharedIDs))
	for _, id := range sharedIDs {
		shared[id] = true
	}
	for _, p := range projects {
		if shared[p.ID] {
			p.IsShared = true
		}
	}
	return nil
}

func addMaxPermissionToProjects(s *xorm.Session, projects []*Project, u *user.User) (err error) {
	projectIDs := make([]int64, 0, len(projects))
	for _, project := range projects {
		// No row to look up; must agree with checkReadPermissionsForProjects.
		if project.ID == FavoritesPseudoProjectID {
			project.MaxPermission = Ptr(PermissionRead)
			continue
		}
		if GetSavedFilterIDFromProjectID(project.ID) > 0 {
			project.MaxPermission = Ptr(PermissionAdmin)
			continue
		}
		projectIDs = append(projectIDs, project.ID)
	}

	permissions, err := checkPermissionsForProjects(s, u, projectIDs)
	if err != nil {
		return err
	}

	for _, project := range projects {
		permission, has := permissions[project.ID]
		if has {
			project.MaxPermission = Ptr(permission)
		}
	}

	return
}

// CheckIsArchived returns an ErrProjectIsArchived if the project is archived.
// is_archived is materialized down the tree (archiving a parent flags all
// descendants), so the project's own row is authoritative. A new project
// (ID == 0) is checked against its parent's row instead.
func (p *Project) CheckIsArchived(s *xorm.Session) (err error) {
	id := p.ID
	if id == 0 {
		id = p.parentID()
		if id <= 0 {
			return nil
		}
	}

	project, err := GetProjectSimpleByID(s, id)
	if err != nil {
		return err
	}
	if project.IsArchived {
		return ErrProjectIsArchived{ProjectID: id}
	}
	return nil
}

func checkProjectBeforeUpdateOrDelete(s *xorm.Session, project *Project) (err error) {
	parentID := project.parentID()
	if parentID < 0 {
		return &ErrProjectCannotBelongToAPseudoParentProject{ProjectID: project.ID, ParentProjectID: parentID}
	}

	// Check if the parent project exists
	if parentID > 0 {
		if parentID == project.ID {
			return &ErrProjectCannotBeChildOfItself{
				ProjectID: project.ID,
			}
		}

		allProjects, err := GetAllParentProjects(s, parentID)
		if err != nil {
			return err
		}

		parent := allProjects[parentID]
		if parent == nil {
			// Un-archiving sends the whole project back, so a dangling stored parent
			// must pass; a newly requested parent still has to exist.
			echoesStoredParent := false
			if project.ID != 0 {
				stored, err := GetProjectSimpleByID(s, project.ID)
				if err != nil {
					return err
				}
				echoesStoredParent = stored.parentID() == parentID
			}
			if !echoesStoredParent {
				return ErrProjectDoesNotExist{ID: parentID}
			}
		}

		// Check if there's a cycle in the parent relation
		parentsVisited := make(map[int64]bool)
		parentsVisited[project.ID] = true
		for parent != nil && parent.parentID() != 0 {

			parent = allProjects[parent.parentID()]
			if parent == nil {
				break
			}

			if parentsVisited[parent.ID] {
				return &ErrProjectCannotHaveACyclicRelationship{
					ProjectID: project.ID,
				}
			}

			parentsVisited[parent.ID] = true
		}
	}

	// Identifiers are stored uppercase so lookups and the uniqueness check
	// below behave consistently across DBs (Postgres/SQLite are
	// case-sensitive by default, MySQL is not).
	project.Identifier = strings.ToUpper(project.Identifier)

	return nil
}

// Uniqueness is scoped to what the given users can reach; later shares can still collide.
func checkProjectIdentifierIsAvailable(s *xorm.Session, project *Project, userIDs ...int64) error {
	if project.Identifier == "" {
		return nil
	}

	for _, userID := range slices.Compact(userIDs) {
		// Trashed projects keep theirs so a restore can't collide
		access, err := getProjectAccessIncludingTrash(s, userID)
		if err != nil {
			return err
		}
		exists, err := s.
			Unscoped().
			Where("identifier = ?", project.Identifier).
			And("id != ?", project.ID).
			And(access.cond("id", PermissionRead)).
			Exist(&Project{})
		if err != nil {
			return err
		}
		if exists {
			return ErrProjectIdentifierIsNotUnique{Identifier: project.Identifier}
		}
	}

	return nil
}

func CreateProject(s *xorm.Session, project *Project, auth web.Auth, createBacklogBucket bool, createDefaultViews bool) (err error) {
	err = project.CheckIsArchived(s)
	if err != nil {
		return err
	}

	doer, err := user.GetFromAuth(auth)
	if err != nil {
		return err
	}

	project.ID = 0
	project.BackgroundFileID = 0
	project.BackgroundBlurHash = ""
	if doer.IsBot() {
		project.OwnerID = doer.BotOwnerID
		owner, err := user.GetUserByID(s, doer.BotOwnerID)
		if err != nil {
			return err
		}
		project.Owner = owner
	} else {
		project.OwnerID = doer.ID
		project.Owner = doer
	}

	err = checkProjectBeforeUpdateOrDelete(s, project)
	if err != nil {
		return
	}

	err = checkProjectIdentifierIsAvailable(s, project, doer.ID, project.OwnerID)
	if err != nil {
		return err
	}

	project.HexColor = utils.NormalizeHex(project.HexColor)

	if project.ParentProjectID == nil {
		project.ParentProjectID = noParentProjectID()
	}

	// Nullable maps the 0 sentinel to a stored NULL, keeping the index on
	// parent_project_id to real children; the struct keeps the plain 0 the API returns.
	_, err = s.Nullable("parent_project_id").Insert(project)
	if err != nil {
		return
	}
	_, err = s.Insert(&ProjectTaskCounter{ProjectID: project.ID})
	if err != nil {
		return
	}

	// Give the bot continued access to the project it created.
	if doer.IsBot() {
		pu := &ProjectUser{
			ProjectID:  project.ID,
			Username:   doer.Username,
			Permission: PermissionAdmin,
		}
		if err = pu.Create(s, auth); err != nil {
			return err
		}
	}

	err = insertProjectAncestors(s, project.ID, project.parentID())
	if err != nil {
		return err
	}

	project.Position = calculateDefaultPosition(project.ID, project.Position)
	_, err = s.Where("id = ?", project.ID).Nullable("parent_project_id").Update(project)
	if err != nil {
		return
	}
	if project.IsFavorite {
		if err := addToFavorites(s, project.ID, auth, FavoriteKindProject); err != nil {
			return err
		}
	}

	if createDefaultViews {
		err = CreateDefaultViewsForProject(s, project, auth, createBacklogBucket, true)
		if err != nil {
			return
		}
	}

	events.DispatchOnCommit(s, &ProjectCreatedEvent{
		Project: project,
		Doer:    doerFromAuth(s, auth),
	})
	return nil
}

// CreateNewProjectForUser creates a new inbox project for a user. To prevent import cycles, we can't do that
// directly in the user.Create function.
func CreateNewProjectForUser(s *xorm.Session, u *user.User) (err error) {
	p := &Project{
		Title: "Inbox",
	}
	err = p.Create(s, u)
	if err != nil {
		return err
	}

	if u.DefaultProjectID != 0 {
		return err
	}

	u.DefaultProjectID = p.ID
	_, err = s.ID(u.ID).Cols("default_project_id").Update(u)
	return err
}

// RegisterUser creates a user plus their default inbox project; shared by /register and the admin create-user route.
func RegisterUser(s *xorm.Session, u *user.User, options ...user.CreateUserOptions) (*user.User, error) {
	newUser, err := user.CreateUser(s, u, options...)
	if err != nil {
		return nil, err
	}

	if err := CreateNewProjectForUser(s, newUser); err != nil {
		return nil, err
	}

	if err := CreateDefaultSavedFiltersForUser(s, newUser); err != nil {
		return nil, err
	}

	return newUser, nil
}

func effectiveParentID(project, storedProject *Project) int64 {
	if project.ParentProjectID != nil {
		return *project.ParentProjectID
	}
	return storedProject.parentID()
}

func isReparent(project, storedProject *Project) bool {
	return project.ParentProjectID != nil && project.parentID() != storedProject.parentID()
}

// checkProjectParentBeforeUpdate gates reparenting and un-archiving. Both are
// enforced here and not in CanUpdate: that short-circuits for instance admins
// and is bypassed entirely by direct UpdateProject callers.
//
// GHSA-2vq4-854f-5c72 / CVE-2026-35595 and GHSA-44v6-7fxq-vgf4 /
// CVE-2026-55064: permission resolution cascades Admin from any
// owned ancestor, so moving a shared child under an attacker-owned root
// grants Admin on the child, and detaching a child to the top level
// severs an owner's inherited-permission chain. Both are reparent
// operations that must require Admin on the moved project.
func checkProjectParentBeforeUpdate(s *xorm.Session, project, storedProject *Project, auth web.Auth) (err error) {
	reparenting := isReparent(project, storedProject)
	isUnarchive := storedProject.IsArchived && !project.IsArchived
	if !reparenting && !isUnarchive {
		return nil
	}

	parentID := effectiveParentID(project, storedProject)

	var parent *Project
	if parentID > 0 {
		parent, err = GetProjectSimpleByID(s, parentID)
		// An orphaned stored parent must not block un-archiving; a missing
		// ancestor is no ancestor. A request-supplied target stays strict.
		if IsErrProjectDoesNotExist(err) && !reparenting {
			parent, err = nil, nil
		}
		if err != nil {
			return err
		}
	}

	if reparenting {
		canAdminMoved, err := project.IsAdmin(s, auth)
		if err != nil {
			return err
		}
		if !canAdminMoved {
			return ErrGenericForbidden{}
		}

		// Attaching under a new parent additionally requires Admin on
		// that parent; detaching to the top level (0) has no new parent.
		if parent != nil {
			canAdminNewParent, err := parent.IsAdmin(s, auth)
			if err != nil {
				return err
			}
			if !canAdminNewParent {
				return ErrGenericForbidden{}
			}

			if parent.IsArchived {
				return ErrParentProjectIsArchived{ProjectID: project.ID, ParentProjectID: parent.ID}
			}
		}
	}

	if isUnarchive && parent != nil && parent.IsArchived {
		return ErrParentProjectIsArchived{ProjectID: project.ID, ParentProjectID: parent.ID}
	}

	return nil
}

func UpdateProject(s *xorm.Session, project *Project, auth web.Auth, updateProjectBackground bool) (err error) {
	err = checkProjectBeforeUpdateOrDelete(s, project)
	if err != nil {
		return
	}

	storedProject, err := GetProjectSimpleByID(s, project.ID)
	if err != nil {
		return err
	}

	// Only on change: a collision caused by a later share must not block unrelated edits.
	if project.Identifier != storedProject.Identifier {
		userIDs := []int64{storedProject.OwnerID}
		if _, isShare := auth.(*LinkSharing); !isShare {
			userIDs = append(userIDs, auth.GetID())
		}
		err = checkProjectIdentifierIsAvailable(s, project, userIDs...)
		if err != nil {
			return err
		}
	}

	err = checkProjectParentBeforeUpdate(s, project, storedProject, auth)
	if err != nil {
		return err
	}

	if project.IsArchived {
		isDefaultProject, err := project.isDefaultProject(s)
		if err != nil {
			return err
		}

		if isDefaultProject {
			return &ErrCannotArchiveDefaultProject{ProjectID: project.ID}
		}
	}

	// Only cascade on an actual state change: a plain edit of an unarchived
	// parent must not un-archive individually archived children.
	if project.IsArchived != storedProject.IsArchived {
		err = SetArchiveStateForProjectDescendants(s, project.ID, project.IsArchived)
		if err != nil {
			return err
		}
	}

	// We need to specify the cols we want to update here to be able to un-archive projects
	colsToUpdate := []string{
		"title",
		"is_archived",
		"identifier",
		"hex_color",
		"position",
	}
	// Only touch parent_project_id when it was actually sent, otherwise a
	// partial update (nil) would silently detach the project to the top level.
	parentChanged := false
	if project.ParentProjectID != nil {
		colsToUpdate = append(colsToUpdate, "parent_project_id")
		parentChanged = isReparent(project, storedProject)
	}
	if project.Description != "" {
		colsToUpdate = append(colsToUpdate, "description")
	}

	if updateProjectBackground {
		colsToUpdate = append(colsToUpdate, "background_file_id", "background_blur_hash")
	}

	wasFavorite, err := isFavorite(s, project.ID, auth, FavoriteKindProject)
	if err != nil {
		return err
	}
	if project.IsFavorite && !wasFavorite {
		if err := addToFavorites(s, project.ID, auth, FavoriteKindProject); err != nil {
			return err
		}
	}

	if !project.IsFavorite && wasFavorite {
		if err := removeFromFavorite(s, project.ID, auth, FavoriteKindProject); err != nil {
			return err
		}
	}

	var accessBeforeMove *projectMoveAccess
	if parentChanged {
		accessBeforeMove, err = projectAccessBeforeMove(s, project.ID)
		if err != nil {
			return err
		}
	}

	project.HexColor = utils.NormalizeHex(project.HexColor)

	_, err = s.
		ID(project.ID).
		Cols(colsToUpdate...).
		Nullable("parent_project_id").
		Update(project)
	if err != nil {
		return err
	}

	if parentChanged {
		err = moveProjectAncestors(s, project.ID, project.parentID())
		if err != nil {
			return err
		}

		err = cleanupProjectAccessLoss(s, auth, accessBeforeMove.userIDs, accessBeforeMove.projects, nil, accessBeforeMove.access, project.AccessLossCleanup, project.AskBeforeAccessLoss)
		if err != nil {
			return err
		}
	}

	events.DispatchOnCommit(s, &ProjectUpdatedEvent{
		Project: project,
		Doer:    doerFromAuth(s, auth),
	})

	l, err := GetProjectSimpleByID(s, project.ID)
	if err != nil {
		return err
	}

	// Healing before the write would leave the project at its tiny position and every
	// further move to the top would trigger another recalculation.
	if l.Position < 0.1 {
		err = recalculateProjectPositions(s, auth, l.parentID(), l.ID)
		if err != nil {
			return err
		}

		l, err = GetProjectSimpleByID(s, project.ID)
		if err != nil {
			return err
		}
	}

	*project = *l
	err = project.ReadOne(s, auth)
	return
}

// Positions are global, so siblings the doer can only read keep theirs.
func recalculateProjectPositions(s *xorm.Session, a web.Auth, parentProjectID, projectID int64) (err error) {

	// Root projects may store their parent as NULL instead of 0 and would never be healed.
	var parentCond builder.Cond = builder.Eq{"parent_project_id": parentProjectID}
	if parentProjectID == 0 {
		parentCond = builder.Or(parentCond, builder.IsNull{"parent_project_id"})
	}

	writable, err := projectIDsWithPermissionCond(s, a, "id", PermissionWrite)
	if err != nil {
		return err
	}

	allProjects := []*Project{}
	err = s.
		// Instance admins pass CanUpdate without any grant on the project.
		Where(builder.And(parentCond, builder.Or(writable, builder.Eq{"id": projectID}))).
		OrderBy("position asc, id asc").
		Find(&allProjects)
	if err != nil {
		return
	}

	maxPosition := math.Pow(2, 32)

	for i, project := range allProjects {

		currentPosition := maxPosition / float64(len(allProjects)) * (float64(i + 1))

		_, err = s.Cols("position").
			Where("id = ?", project.ID).
			Update(&Project{Position: currentPosition})
		if err != nil {
			return
		}
	}

	return
}

// Update implements the update method of CRUDable
// @Summary Updates a project
// @Description Updates a project. This does not include adding a task (see below).
// @tags project
// @Accept json
// @Produce json
// @Security JWTKeyAuth
// @Param id path int true "Project ID"
// @Param project body models.Project true "The project with updated values you want to update."
// @Success 200 {object} models.Project "The updated project."
// @Failure 400 {object} web.HTTPError "Invalid project object provided."
// @Failure 403 {object} web.HTTPError "The user does not have access to the project"
// @Failure 500 {object} models.Message "Internal error"
// @Router /projects/{id} [post]
func (p *Project) Update(s *xorm.Session, a web.Auth) (err error) {
	fid := GetSavedFilterIDFromProjectID(p.ID)
	if fid > 0 {
		f, err := GetSavedFilterSimpleByID(s, fid)
		if err != nil {
			return err
		}

		f.Title = p.Title
		f.Description = p.Description
		f.IsFavorite = p.IsFavorite
		err = f.Update(s, a)
		if err != nil {
			return err
		}

		*p = *f.ToProject()
		return nil
	}

	return UpdateProject(s, p, a, false)
}

func updateProjectLastUpdated(s *xorm.Session, project *Project) error {
	_, err := s.ID(project.ID).Cols("updated").Update(project)
	return err
}

func updateProjectByTaskID(s *xorm.Session, taskID int64) (err error) {
	// need to get the task to update the project last updated timestamp
	task, err := GetTaskByIDSimple(s, taskID)
	if err != nil {
		return err
	}

	return updateProjectLastUpdated(s, &Project{ID: task.ProjectID})
}

// Create implements the create method of CRUDable
// @Summary Creates a new project
// @Description Creates a new project. If a parent project is provided the user needs to have write access to that project.
// @tags project
// @Accept json
// @Produce json
// @Security JWTKeyAuth
// @Param project body models.Project true "The project you want to create."
// @Success 201 {object} models.Project "The created project."
// @Failure 400 {object} web.HTTPError "Invalid project object provided."
// @Failure 403 {object} web.HTTPError "The user does not have access to the project"
// @Failure 500 {object} models.Message "Internal error"
// @Router /projects [put]
func (p *Project) Create(s *xorm.Session, a web.Auth) (err error) {
	err = CreateProject(s, p, a, true, true)
	if err != nil {
		return
	}

	fullProject, err := GetProjectSimpleByID(s, p.ID)
	if err != nil {
		return
	}

	return fullProject.ReadOne(s, a)
}

// Others' defaults don't count: anyone with write access can set one.
func (p *Project) isDefaultProject(s *xorm.Session) (is bool, err error) {
	return s.
		Table("users").
		Join("INNER", "projects", "projects.id = users.default_project_id AND projects.owner_id = users.id").
		Where("projects.id = ?", p.ID).
		Exist()
}

// Delete implements the delete method of CRUDable
// @Summary Deletes a project
// @Description Moves a project and all its sub-projects to the trash. They are deleted permanently after 30 days.
// @tags project
// @Produce json
// @Security JWTKeyAuth
// @Param id path int true "Project ID"
// @Success 200 {object} models.Message "The project was successfully deleted."
// @Failure 400 {object} web.HTTPError "Invalid project object provided."
// @Failure 403 {object} web.HTTPError "The user does not have access to the project"
// @Failure 500 {object} models.Message "Internal error"
// @Router /projects/{id} [delete]
func (p *Project) Delete(s *xorm.Session, a web.Auth) (err error) {
	// The handler passes a stub without owner_id.
	fullProject, err := GetProjectSimpleByID(s, p.ID)
	if err != nil {
		return
	}

	return trashProject(s, fullProject, a)
}

// DeleteBackgroundFileIfExists drops the file row of the project background, if any.
func (p *Project) DeleteBackgroundFileIfExists(s *xorm.Session) (err error) {
	if p.BackgroundFileID == 0 {
		return
	}

	if err = RemoveUnsplashPhoto(s, p.BackgroundFileID); err != nil {
		return err
	}

	file := files.File{ID: p.BackgroundFileID}
	err = file.DeleteOnCommit(s)
	if err != nil && files.IsErrFileDoesNotExist(err) {
		return nil
	}

	return err
}

// SetProjectBackground sets a background file as project background in the db
func SetProjectBackground(s *xorm.Session, projectID int64, background *files.File, blurHash string) (err error) {
	l := &Project{
		ID:                 projectID,
		BackgroundFileID:   background.ID,
		BackgroundBlurHash: blurHash,
	}
	_, err = s.
		Where("id = ?", l.ID).
		Cols("background_file_id", "background_blur_hash").
		Update(l)
	return
}

// ClearProjectBackground clears the background fields for a project without touching other columns.
func ClearProjectBackground(s *xorm.Session, projectID int64) (err error) {
	_, err = s.
		Where("id = ?", projectID).
		Cols("background_file_id", "background_blur_hash").
		Update(&Project{})
	return
}

// RemoveBackground deletes the background file and clears the background fields.
func (p *Project) RemoveBackground(s *xorm.Session) error {
	if err := p.DeleteBackgroundFileIfExists(s); err != nil {
		return err
	}
	if err := ClearProjectBackground(s, p.ID); err != nil {
		return err
	}
	p.BackgroundFileID = 0
	p.BackgroundBlurHash = ""
	return nil
}

const archiveStateUpdateBatch = 500

func SetArchiveStateForProjectDescendants(s *xorm.Session, parentProjectID int64, shouldBeArchived bool) error {
	var descendantIDs []int64
	err := s.
		Table(&ProjectAncestor{}).
		Where(builder.Eq{"ancestor_id": parentProjectID}.And(builder.Gt{"depth": 0})).
		Cols("project_id").
		Find(&descendantIDs)
	if err != nil {
		log.Errorf("Error finding descendant projects for parent ID %d: %v", parentProjectID, err)
		return fmt.Errorf("failed to find descendant projects for parent ID %d: %w", parentProjectID, err)
	}

	if len(descendantIDs) == 0 {
		return nil
	}

	for chunk := range slices.Chunk(descendantIDs, archiveStateUpdateBatch) {
		_, err = s.In("id", chunk).
			And("is_archived != ?", shouldBeArchived).
			Cols("is_archived").
			Update(&Project{IsArchived: shouldBeArchived})
		if err != nil {
			log.Errorf("Error updating is_archived for descendant projects for parent ID %d to %t: %v", parentProjectID, shouldBeArchived, err)
			return fmt.Errorf("failed to update is_archived for descendant projects for parent ID %d to %t: %w", parentProjectID, shouldBeArchived, err)
		}
	}
	return nil
}
