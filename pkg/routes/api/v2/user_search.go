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

package apiv2

import (
	"context"
	"net/http"

	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/models"
	"code.vikunja.io/api/pkg/user"

	"github.com/danielgtaylor/huma/v2"
)

type userSearchResult struct {
	user.User
	EmployeeNumber *string `json:"employee_number,omitempty" doc:"Employee number, when visible to the caller."`
}

type userListBody struct {
	Body Paginated[*userSearchResult]
}

func userSearchResponse(users []*user.User) *userListBody {
	results := make([]*userSearchResult, 0, len(users))
	for _, u := range users {
		results = append(results, &userSearchResult{User: *u, EmployeeNumber: u.EmployeeNumber})
	}
	return &userListBody{Body: NewPaginated(results, int64(len(results)), 1, len(results))}
}

// RegisterUserSearchRoutes wires the two user-search endpoints onto the Huma API:
// a global search and a per-project search used for share autocomplete.
func RegisterUserSearchRoutes(api huma.API) {
	Register(api, huma.Operation{
		OperationID: "users-search",
		Summary:     "Search users",
		Description: "Searches users by username, name, employee number or full email. Visibility of employee numbers follows name discoverability and shared external (OIDC/LDAP) team membership. Email addresses are never returned.",
		Method:      http.MethodGet,
		Path:        "/users",
		Tags:        []string{"user"},
	}, usersSearch)

	Register(api, huma.Operation{
		OperationID: "projects-users-search",
		Summary:     "Search users with access to a project",
		Description: "Returns the users who can access the project — through ownership, a direct share or a team — optionally filtered by a search string. Intended for share autocomplete. Requires read access to the project.",
		Method:      http.MethodGet,
		Path:        "/projects/{project}/users/search",
		Tags:        []string{"sharing"},
	}, projectUsersSearch)
}

func init() { AddRouteRegistrar(RegisterUserSearchRoutes) }

func usersSearch(ctx context.Context, in *struct {
	Q string `query:"q" doc:"Search query matched against username, name, employee number or full email."`
}) (*userListBody, error) {
	a, err := authFromCtx(ctx)
	if err != nil {
		return nil, err
	}

	s := db.NewSession()
	defer s.Close()

	currentUser, err := user.GetFromAuth(a)
	if err != nil {
		_ = s.Rollback()
		return nil, translateDomainError(err)
	}

	users, err := user.SearchDirectoryUsers(s, in.Q, currentUser)
	if err != nil {
		_ = s.Rollback()
		return nil, translateDomainError(err)
	}
	if err := s.Commit(); err != nil {
		return nil, translateDomainError(err)
	}

	return userSearchResponse(users), nil
}

func projectUsersSearch(ctx context.Context, in *struct {
	ProjectID int64  `path:"project"`
	Q         string `query:"q" doc:"Search query matched against username, name, email or employee number."`
}) (*userListBody, error) {
	a, err := authFromCtx(ctx)
	if err != nil {
		return nil, err
	}

	s := db.NewSession()
	defer s.Close()

	currentUser, err := user.GetFromAuth(a)
	if err != nil {
		_ = s.Rollback()
		return nil, translateDomainError(err)
	}

	project := &models.Project{ID: in.ProjectID}
	users, canRead, err := models.SearchDirectoryUsersForProject(s, project, a, currentUser, in.Q)
	if err != nil {
		_ = s.Rollback()
		return nil, translateDomainError(err)
	}
	if !canRead {
		_ = s.Rollback()
		return nil, huma.Error403Forbidden("forbidden")
	}
	if err := s.Commit(); err != nil {
		return nil, translateDomainError(err)
	}

	return userSearchResponse(users), nil
}
