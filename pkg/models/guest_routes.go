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

import "slices"

// methods. Everything else, including all of /api/v1, is denied. A PATCH
// entry needs the matching GET and PUT entries too: autopatch dispatches both.
var GuestAllowedRoutes = map[string][]string{
	// Projects and views: read only.
	"/api/v2/projects":                                            {"GET"},
	"/api/v2/projects/:id":                                        {"GET"},
	"/api/v2/projects/:project/background":                        {"GET"},
	"/api/v2/projects/:project/views":                             {"GET"},
	"/api/v2/projects/:project/views/:view":                       {"GET"},
	"/api/v2/projects/:project/views/:view/buckets":               {"GET"},
	"/api/v2/projects/:project/views/:view/buckets/tasks":         {"GET"},
	"/api/v2/projects/:project/views/:view/tasks":                 {"GET"},
	"/api/v2/projects/:project/views/:view/buckets/:bucket/tasks": {"PUT"},
	"/api/v2/projects/:project/users/search":                      {"GET"},

	// Tasks and everything hanging off them.
	"/api/v2/tasks":                                          {"GET"},
	"/api/v2/tasks/bulk":                                     {"PUT"},
	"/api/v2/projects/:project/tasks":                        {"GET", "POST"},
	"/api/v2/projects/:project/tasks/bulk":                   {"POST"},
	"/api/v2/projects/:project/tasks/by-index/:index":        {"GET"},
	"/api/v2/tasks/:task":                                    {"GET", "PUT", "PATCH", "DELETE"},
	"/api/v2/tasks/:task/duplicate":                          {"POST"},
	"/api/v2/tasks/:task/position":                           {"PUT"},
	"/api/v2/tasks/:task/read":                               {"PUT"},
	"/api/v2/tasks/:task/assignees":                          {"GET", "POST"},
	"/api/v2/tasks/:task/assignees/bulk":                     {"PUT"},
	"/api/v2/tasks/:task/assignees/:user":                    {"DELETE"},
	"/api/v2/tasks/:task/attachments":                        {"GET", "POST"},
	"/api/v2/tasks/:task/attachments/:attachment":            {"GET", "DELETE"},
	"/api/v2/tasks/:task/attachments/:attachment/preview":    {"GET"},
	"/api/v2/tasks/:task/comments":                           {"GET", "POST"},
	"/api/v2/tasks/:task/comments/:commentid":                {"GET", "PUT", "PATCH", "DELETE"},
	"/api/v2/tasks/:task/labels":                             {"GET", "POST"},
	"/api/v2/tasks/:task/labels/bulk":                        {"PUT"},
	"/api/v2/tasks/:task/labels/:label":                      {"DELETE"},
	"/api/v2/tasks/:task/relations":                          {"POST"},
	"/api/v2/tasks/:task/relations/:relationKind/:otherTask": {"DELETE"},
	"/api/v2/:entitykind/:entityid/reactions":                {"GET", "POST"},
	"/api/v2/:entitykind/:entityid/reactions/delete":         {"POST"},

	// Labels: full access.
	"/api/v2/labels":     {"GET", "POST"},
	"/api/v2/labels/:id": {"GET", "PUT", "PATCH", "DELETE"},

	// Notifications, subscriptions, websocket.
	"/api/v2/notifications":                   {"GET", "POST", "DELETE"},
	"/api/v2/notifications/:notificationid":   {"PUT"},
	"/api/v2/subscriptions/:entity/:entityID": {"POST", "DELETE"},
	"/api/v2/ws": {"GET"},

	// Session basics.
	"/api/v2/user":               {"GET"},
	"/api/v2/logout":             {"POST"},
	"/api/v2/user/token/refresh": {"POST"},
	"/api/v2/token/test":         {"GET", "POST"},
	"/api/v2/routes":             {"GET"},
	"/api/v2/avatar/:username":   {"GET"},
	"/api/v2/user/timezones":     {"GET"},

	// Own account.
	"/api/v2/user/settings/general":          {"GET", "PUT", "PATCH"},
	"/api/v2/user/settings/avatar":           {"PUT"},
	"/api/v2/user/settings/avatar/provider":  {"GET", "PUT", "PATCH"},
	"/api/v2/user/settings/email":            {"PUT", "DELETE"},
	"/api/v2/user/settings/email/resend":     {"POST"},
	"/api/v2/user/password":                  {"POST"},
	"/api/v2/user/settings/totp":             {"GET"},
	"/api/v2/user/settings/totp/qrcode":      {"GET"},
	"/api/v2/user/settings/totp/enroll":      {"POST"},
	"/api/v2/user/settings/totp/enable":      {"POST"},
	"/api/v2/user/settings/totp/disable":     {"POST"},
	"/api/v2/user/sessions":                  {"GET"},
	"/api/v2/user/sessions/:session":         {"DELETE"},
	"/api/v2/tokens":                         {"GET", "POST"},
	"/api/v2/tokens/:id":                     {"DELETE"},
	"/api/v2/tokens/:id/rotate":              {"POST"},
	"/api/v2/user/settings/token/caldav":     {"GET", "POST"},
	"/api/v2/user/settings/token/caldav/:id": {"DELETE"},
	"/api/v2/user/export":                    {"GET"},
	"/api/v2/user/export/request":            {"POST"},
	"/api/v2/user/export/download":           {"POST"},
	"/api/v2/user/deletion/request":          {"POST"},
	"/api/v2/user/deletion/confirm":          {"POST"},
	"/api/v2/user/deletion/cancel":           {"POST"},
}

// IsGuestRouteAllowed takes the registered route path, not the request URL.
func IsGuestRouteAllowed(method, path string) bool {
	return slices.Contains(GuestAllowedRoutes[path], method)
}

// FilterAPITokenRoutesForGuest drops every route a guest may not call.
func FilterAPITokenRoutesForGuest(in map[string]APITokenRoute) map[string]APITokenRoute {
	out := make(map[string]APITokenRoute, len(in))
	for group, perms := range in {
		for perm, rd := range perms {
			if !IsGuestRouteAllowed(rd.Method, rd.Path) {
				continue
			}
			if out[group] == nil {
				out[group] = make(APITokenRoute)
			}
			out[group][perm] = rd
		}
	}
	return out
}
