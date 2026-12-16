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

//nolint:dupl // The list/create/delete shape every v2 share resource has; a shared helper needs its own PR moving all copies.
package apiv2

import (
	"context"
	"fmt"
	"net/http"

	"code.vikunja.io/api/pkg/models"
	"code.vikunja.io/api/pkg/user"
	"code.vikunja.io/api/pkg/web/handler"

	"github.com/danielgtaylor/huma/v2"
)

// ReadAll yields the users, not the join rows: []*user.User.
type savedFilterUserListBody struct {
	Body Paginated[*user.User]
}

// RegisterSavedFilterUserRoutes registers the saved filter<->user share routes. {user} is
// the username (a string), not a numeric id. There is no read-one and no update: a share
// is always read only.
func RegisterSavedFilterUserRoutes(api huma.API) {
	tags := []string{"sharing"}

	Register(api, huma.Operation{
		OperationID: "filter-users-list",
		Summary:     "List the users a saved filter is shared with",
		Description: "Returns the users the saved filter is shared with. Only the owner of the filter may list them. Pass q to filter by username.",
		Method:      http.MethodGet,
		Path:        "/filters/{filter}/users",
		Tags:        tags,
	}, savedFilterUsersList)

	Register(api, huma.Operation{
		OperationID: "filter-users-create",
		Summary:     "Share a saved filter with a user",
		Description: "Shares the saved filter read only with the user named by username in the body. The user sees the filter in their project list, with its views and the owner's kanban buckets, but only the tasks of projects they can read themselves; they cannot change the filter, its views or buckets, or move tasks in them. Only the owner of the filter may share it, and not with themselves.",
		Method:      http.MethodPost,
		Path:        "/filters/{filter}/users",
		Tags:        tags,
	}, savedFilterUsersCreate)

	Register(api, huma.Operation{
		OperationID: "filter-users-delete",
		Summary:     "Stop sharing a saved filter with a user",
		Description: "Removes the share of the saved filter with the user named by username in the path. Only the owner of the filter may do this.",
		Method:      http.MethodDelete,
		Path:        "/filters/{filter}/users/{user}",
		Tags:        tags,
	}, savedFilterUsersDelete)
}

func init() { AddRouteRegistrar(RegisterSavedFilterUserRoutes) }

func savedFilterUsersList(ctx context.Context, in *struct {
	FilterID int64 `path:"filter"`
	ListParams
}) (*savedFilterUserListBody, error) {
	a, err := authFromCtx(ctx)
	if err != nil {
		return nil, err
	}
	result, _, total, err := handler.DoReadAll(ctx, &models.SavedFilterUser{FilterID: in.FilterID}, a, in.Q, in.Page, in.PerPage)
	if err != nil {
		return nil, translateDomainError(err)
	}
	items, ok := result.([]*user.User)
	if !ok {
		return nil, fmt.Errorf("savedFilterUsers.ReadAll returned unexpected type %T (expected []*user.User)", result)
	}
	return &savedFilterUserListBody{Body: NewPaginated(items, total, in.Page, in.PerPage)}, nil
}

func savedFilterUsersCreate(ctx context.Context, in *struct {
	FilterID int64 `path:"filter"`
	Body     models.SavedFilterUser
}) (*singleBody[models.SavedFilterUser], error) {
	a, err := authFromCtx(ctx)
	if err != nil {
		return nil, err
	}
	in.Body.FilterID = in.FilterID // URL wins over body
	if err := handler.DoCreate(ctx, &in.Body, a); err != nil {
		return nil, translateDomainError(err)
	}
	return &singleBody[models.SavedFilterUser]{Body: &in.Body}, nil
}

func savedFilterUsersDelete(ctx context.Context, in *struct {
	FilterID int64  `path:"filter"`
	Username string `path:"user"`
}) (*emptyBody, error) {
	a, err := authFromCtx(ctx)
	if err != nil {
		return nil, err
	}
	if err := handler.DoDelete(ctx, &models.SavedFilterUser{FilterID: in.FilterID, Username: in.Username}, a); err != nil {
		return nil, translateDomainError(err)
	}
	return &emptyBody{}, nil
}
