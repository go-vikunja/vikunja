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
	"code.vikunja.io/api/pkg/modules/humabridge"
	"code.vikunja.io/api/pkg/routes/api/shared"

	"github.com/danielgtaylor/huma/v2"
)

func init() { AddRouteRegistrar(RegisterRefreshTokenRoutes) }

// RegisterRefreshTokenRoutes wires the refresh-token endpoint. It authenticates
// via the HttpOnly refresh cookie rather than a JWT, so it is a public operation.
func RegisterRefreshTokenRoutes(api huma.API) {
	Register(api, huma.Operation{
		OperationID:   "auth-refresh-token",
		Summary:       "Refresh user token",
		Description:   "Exchanges the refresh-token cookie for a new short-lived JWT. The refresh token is rotated on every call, so the previous one stops working. A new HttpOnly refresh cookie is set on the response.",
		Method:        http.MethodPost,
		Path:          "/user/token/refresh",
		DefaultStatus: http.StatusOK,
		Tags:          []string{"auth"},
		Security:      publicSecurity,
	}, authRefreshToken)
}

func authRefreshToken(ctx context.Context, _ *struct{}) (*authTokenBody, error) {
	ec := humabridge.EchoContextFrom(ctx)
	if ec == nil {
		return nil, &models.ErrNoRefreshToken{}
	}

	token, err := shared.RefreshUserToken(ec)
	if err != nil {
		return nil, err
	}

	out := &authTokenBody{CacheControl: "no-store"}
	out.Body.Token = token
	return out, nil
}
