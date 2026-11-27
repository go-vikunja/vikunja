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

package mcp

import (
	"net/http"
	"slices"
	"sort"
	"strings"

	"code.vikunja.io/api/pkg/config"
	"code.vikunja.io/api/pkg/models"
	apiv2 "code.vikunja.io/api/pkg/routes/api/v2"
)

// ConnectionInfo reports which token permissions the tools of this module can actually use.
func (m *Module) ConnectionInfo() apiv2.ConnectionSettings {
	routes := map[string]models.APITokenRoute{
		"mcp": {"access": {Path: RoutePrefix, Method: "ANY"}},
	}
	typed := models.APIPermissions{}
	// "*" covers CRUD reads only; GETs filed under named permissions (e.g. other.user) need listing.
	readOnly := map[string][]string{}
	for group, permissions := range models.GetAPITokenRoutes() {
		for permission := range permissions {
			token := &models.APIToken{APIPermissions: models.APIPermissions{group: {permission}}}
			for _, t := range m.tools().order {
				if !token.CanUseRoute(t.echoPath, t.op.Method) {
					continue
				}
				if routes[group] == nil {
					routes[group] = models.APITokenRoute{}
				}
				routes[group][permission] = &models.RouteDetail{
					Path:   t.echoPath,
					Method: t.op.Method,
				}
				if t.typed && !slices.Contains(typed[group], permission) {
					typed[group] = append(typed[group], permission)
				}
				if t.op.Method == http.MethodGet && permission != "read_one" && permission != "read_all" &&
					!slices.Contains(readOnly[group], permission) {
					readOnly[group] = append(readOnly[group], permission)
				}
			}
		}
	}
	for _, permissions := range typed {
		sort.Strings(permissions)
	}
	for _, permissions := range readOnly {
		sort.Strings(permissions)
	}
	readOnly["*"] = []string{"read_one", "read_all"}
	return apiv2.ConnectionSettings{
		Endpoint: strings.TrimRight(config.ServicePublicURL.GetString(), "/") + RoutePrefix,
		Routes:   routes,
		Presets: apiv2.TokenPresets{
			ReadOnly: readOnly,
			Typed:    typed,
			Full:     map[string]string{"*": "*"},
		},
	}
}
