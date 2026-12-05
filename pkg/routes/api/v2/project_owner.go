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

	"code.vikunja.io/api/pkg/models"
	"code.vikunja.io/api/pkg/web/handler"

	"github.com/danielgtaylor/huma/v2"
)

func RegisterProjectOwnerRoutes(api huma.API) {
	Register(api, huma.Operation{
		OperationID: "projects-transfer-owner",
		Summary:     "Transfer project ownership",
		Description: "Hands the project over to a user it is already shared with directly; team membership or access inherited from a parent project does not count. Only the current owner may do this, not project admins, link shares or instance admins (admins have a separate admin endpoint). The new owner's share is removed and the previous owner keeps admin access through a user share. Subprojects keep their own owners. The new owner is notified. Refused for the owner's default project and for archived projects; the new owner must be an active, non-bot user not scheduled for deletion. Returns the updated project in project.",
		Method:      http.MethodPut,
		Path:        "/projects/{id}/owner",
		Tags:        []string{"projects"},
	}, projectsTransferOwner)
}

func init() { AddRouteRegistrar(RegisterProjectOwnerRoutes) }

func projectsTransferOwner(ctx context.Context, in *struct {
	ID   int64 `path:"id" doc:"The numeric ID of the project."`
	Body models.ProjectOwnerTransfer
}) (*singleBody[models.ProjectOwnerTransfer], error) {
	a, err := authFromCtx(ctx)
	if err != nil {
		return nil, err
	}
	pt := &in.Body
	pt.ProjectID = in.ID
	if err := handler.DoUpdate(ctx, pt, a); err != nil {
		return nil, translateDomainError(err)
	}
	return &singleBody[models.ProjectOwnerTransfer]{Body: pt}, nil
}
