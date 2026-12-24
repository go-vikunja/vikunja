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
	"cmp"
	"net/http"
	"slices"
	"strings"

	"code.vikunja.io/api/pkg/license"
	"code.vikunja.io/api/pkg/log"

	"github.com/labstack/echo/v5"
)

var apiTokenRoutes = map[string]APITokenRoute{}

// apiTokenRoutesV2 holds /api/v2 routes under the same (group, permission)
// keys as v1, so a token granted e.g. labels.read_one authorises both
// versions. CanDoAPIRoute consults both tables; GetAPITokenRoutes (the /routes
// exposure the frontend reads) merges v2-only groups so they're discoverable.
var apiTokenRoutesV2 = map[string]APITokenRoute{}

func init() {
	apiTokenRoutes["caldav"] = APITokenRoute{
		"access": &RouteDetail{
			Path:   "/dav/*",
			Method: "ANY",
		},
	}
	apiTokenRoutesV2["mcp"] = APITokenRoute{
		"access": &RouteDetail{
			Path:   "/api/v2/mcp",
			Method: http.MethodPost,
		},
	}
	apiTokenRoutes["feeds"] = APITokenRoute{
		"access": &RouteDetail{
			Path:   "/feeds/*",
			Method: "GET",
		},
	}
}

type APITokenRoute map[string]*RouteDetail

type RouteDetail struct {
	Path   string `json:"path"`
	Method string `json:"method"`
}

// isV2Path reports whether the given route path lives under /api/v2.
func isV2Path(path string) bool {
	return strings.HasPrefix(path, "/api/v2/") || path == "/api/v2"
}

// stripAPIVersion removes the /api/v1/ or /api/v2/ prefix so both
// versions normalise to the same token-permission group name.
func stripAPIVersion(path string) string {
	if stripped := strings.TrimPrefix(path, "/api/v1/"); stripped != path {
		return stripped
	}
	if stripped := strings.TrimPrefix(path, "/api/v2/"); stripped != path {
		return stripped
	}
	return path
}

// canonicalAPITokenGroup snake_cases a permission group name. The frontend
// snake_cases request payloads, so a hyphenated group slug (e.g. from
// /api/v2/time-entries) can't round-trip and fails validation on save.
func canonicalAPITokenGroup(group string) string {
	return strings.ReplaceAll(group, "-", "_")
}

func getRouteGroupName(path string) (finalName string, filteredParts []string) {
	parts := strings.Split(stripAPIVersion(path), "/")
	filteredParts = []string{}
	for _, part := range parts {
		if strings.HasPrefix(part, ":") {
			continue
		}

		filteredParts = append(filteredParts, canonicalAPITokenGroup(part))
	}

	finalName = strings.Join(filteredParts, "_")
	switch finalName {
	case "projects_tasks":
		fallthrough
	case "tasks_all":
		return "tasks", []string{"tasks"}
	case "projects_tasks_bulk":
		// CollectRoutesForAPITokenUsage strips _bulk, filing this as group "tasks" + permission "create_bulk".
		return "tasks_bulk", []string{"tasks_bulk"}
	default:
		return finalName, filteredParts
	}
}

// getRouteDetail determines the API permission type from the route's HTTP method and path.
// In Echo v5, route.Name is auto-generated as METHOD:PATH, so we derive permissions from
// the HTTP method and path structure instead of the handler function name.
func getRouteDetail(route echo.RouteInfo) (method string, detail *RouteDetail) {
	detail = &RouteDetail{
		Path:   route.Path,
		Method: route.Method,
	}

	switch route.Method {
	case http.MethodGet:
		// Check if path ends with a parameter (e.g., /:id, /:task, /:project)
		pathParts := strings.Split(route.Path, "/")
		if strings.HasPrefix(pathParts[len(pathParts)-1], ":") {
			return "read_one", detail
		}
		return "read_all", detail
	case http.MethodPut, http.MethodPost, http.MethodPatch, http.MethodDelete:
		return routeAction(detail), detail
	}

	return "", detail
}

func ensureAPITokenRoutesGroup(target map[string]APITokenRoute, group string) {
	if _, has := target[group]; !has {
		target[group] = make(APITokenRoute)
	}
}

// isStandardCRUDRoute checks if a route group follows the standard CRUD pattern of the
// WebHandler. All other routes get a permission named after their path.
func isStandardCRUDRoute(routeGroupName string) bool {
	crudResources := map[string]bool{
		"projects":             true,
		"tasks":                true,
		"teams":                true,
		"labels":               true,
		"filters":              true,
		"notifications":        true,
		"reactions":            true,
		"time_entries":         true,
		"projects_views":       true,
		"projects_teams":       true,
		"projects_users":       true,
		"projects_shares":      true,
		"projects_webhooks":    true,
		"tasks_attachments":    true,
		"tasks_assignees":      true,
		"tasks_labels":         true,
		"tasks_comments":       true,
		"tasks_references":     true,
		"tasks_relations":      true,
		"teams_members":        true,
		"projects_views_tasks": true,
	}

	return crudResources[strings.TrimSuffix(routeGroupName, "_bulk")]
}

// CollectRoutesForAPITokenUsage records a route for token authorisation.
// v1 and v2 share group/permission keys derived from the prefix-stripped
// path, each in its own table.
func CollectRoutesForAPITokenUsage(route echo.RouteInfo, requiresJWT bool) {

	if route.Method == "echo_route_not_found" {
		return
	}

	if !requiresJWT {
		return
	}

	routeGroupName, routeParts := getRouteGroupName(route.Path)

	if routeGroupName == "token_test" ||
		routeGroupName == "subscriptions" ||
		routeGroupName == "tokens" ||
		strings.HasPrefix(routeGroupName, "tokens_") ||
		routeGroupName == "*" ||
		routeGroupName == "oauth_authorize" ||
		routeGroupName == "mcp" ||
		strings.HasPrefix(routeGroupName, "mcp_") ||
		strings.HasPrefix(routeGroupName, "user_") {
		return
	}

	target := apiTokenRoutes
	if isV2Path(route.Path) {
		target = apiTokenRoutesV2
		// AutoPatch's synthesised PATCH and the original PUT both derive the
		// "update" permission and would clobber each other on the map. Store
		// only PUT; CanDoAPIRoute accepts PATCH as its alias on the same path.
		if route.Method == http.MethodPatch {
			return
		}
	}

	// Both versions would otherwise file it under the single-notification key.
	if route.Method == http.MethodPost && stripAPIVersion(route.Path) == "notifications" {
		ensureAPITokenRoutesGroup(target, "notifications")
		target["notifications"]["mark_all_as_read"] = &RouteDetail{Path: route.Path, Method: route.Method}
		return
	}

	if !isStandardCRUDRoute(routeGroupName) {
		if len(routeParts) == 1 {
			addNonCRUDRoute("other", routeGroupName, route)
			return
		}
		addNonCRUDRoute(routeParts[0], strings.Join(routeParts[1:], "_"), route)
		return
	}

	if strings.HasSuffix(routeGroupName, "_bulk") {
		parent := strings.TrimSuffix(routeGroupName, "_bulk")
		ensureAPITokenRoutesGroup(target, parent)

		method, routeDetail := getRouteDetail(route)
		target[parent][method+"_bulk"] = routeDetail
		return
	}

	ensureAPITokenRoutesGroup(target, routeGroupName)

	method, routeDetail := getRouteDetail(route)
	if method != "" {
		target[routeGroupName][method] = routeDetail
	}
}

// Keys derive from all v1 and v2 routes, not registration order (GHSA-j5v7-qcwp-5g32).
var nonCRUDRoutes = map[string]map[string][]*RouteDetail{}

// Routes whose verb breaks their version's create/update convention.
var routeActionOverrides = map[string]string{
	"POST /api/v1/admin/users":                            "create",
	"POST /api/v1/:entitykind/:entityid/reactions/delete": "delete",
	"POST /api/v2/:entitykind/:entityid/reactions/delete": "delete",
	"PUT /api/v2/projects/:project/backgrounds/upload":    "create",
	"POST /api/v2/teams/:team/members/:user/admin":        "update",
}

// v1 uses PUT for create and POST for update, v2 follows REST conventions
// (POST create, PUT/PATCH update).
func routeAction(rd *RouteDetail) string {
	if action, has := routeActionOverrides[rd.Method+" "+rd.Path]; has {
		return action
	}
	v2 := isV2Path(rd.Path)
	switch rd.Method {
	case http.MethodGet:
		return "read"
	case http.MethodDelete:
		return "delete"
	case http.MethodPatch:
		return "update"
	case http.MethodPut:
		if v2 {
			return "update"
		}
		return "create"
	case http.MethodPost:
		if v2 {
			return "create"
		}
		return "update"
	}
	return strings.ToLower(rd.Method)
}

func isPluginPath(path string) bool {
	p := stripAPIVersion(path)
	return p == "plugins" || strings.HasPrefix(p, "plugins/")
}

// Mixed actions get subkey_<action>, except read stays bare so existing read scopes stay valid.
func addNonCRUDRoute(group, subkey string, route echo.RouteInfo) {
	if nonCRUDRoutes[group] == nil {
		nonCRUDRoutes[group] = make(map[string][]*RouteDetail)
	}
	routes := nonCRUDRoutes[group][subkey]
	for _, rd := range routes {
		if rd.Method == route.Method && rd.Path == route.Path {
			return
		}
	}
	added := &RouteDetail{Path: route.Path, Method: route.Method}
	routes = append(routes, added)
	nonCRUDRoutes[group][subkey] = routes

	actions := make(map[string]bool)
	for _, rd := range routes {
		actions[routeAction(rd)] = true
	}

	for _, table := range []map[string]APITokenRoute{apiTokenRoutes, apiTokenRoutesV2} {
		delete(table[group], subkey)
	}
	// Sorted (core before plugin) so a collision's winner doesn't depend on registration order.
	slices.SortFunc(routes, func(a, b *RouteDetail) int {
		if aPlugin := isPluginPath(a.Path); aPlugin != isPluginPath(b.Path) {
			if aPlugin {
				return 1
			}
			return -1
		}
		return cmp.Or(strings.Compare(a.Path, b.Path), strings.Compare(a.Method, b.Method))
	})
	assigned := map[bool]map[string]*RouteDetail{false: {}, true: {}}
	for _, rd := range routes {
		v2 := isV2Path(rd.Path)
		key := subkey
		if action := routeAction(rd); len(actions) > 1 && action != "read" {
			key += "_" + action
		}
		if other := assigned[v2][key]; other != nil {
			msg := "API token permission " + group + "." + key + " would cover both " +
				other.Method + " " + other.Path + " and " + rd.Method + " " + rd.Path
			if !isPluginPath(rd.Path) {
				panic(msg)
			}
			// Every later route on this subkey re-runs the loop.
			if rd == added || other == added {
				log.Errorf("%s; %s %s is not available to API tokens", msg, rd.Method, rd.Path)
			}
			continue
		}
		assigned[v2][key] = rd

		table := apiTokenRoutes
		if v2 {
			table = apiTokenRoutesV2
		}
		ensureAPITokenRoutesGroup(table, group)
		table[group][key] = rd
	}
}

// Keep discovery in sync with the request-time license gates.
func licenseFeaturesForRoute(path string) []license.Feature {
	switch {
	case strings.HasPrefix(path, "/api/v2/admin/invite-links"), path == "/api/v2/admin/teams":
		return []license.Feature{license.FeatureAdminPanel, license.FeatureUserInvites}
	case strings.HasPrefix(path, "/api/v1/admin/"), strings.HasPrefix(path, "/api/v2/admin/"):
		return []license.Feature{license.FeatureAdminPanel}
	case strings.Contains(path, "/time-entries"):
		return []license.Feature{license.FeatureTimeTracking}
	}
	return nil
}

// GetAPITokenRoutes exposes the registered scoped-token routes for the /routes
// handler and tests. v1 is the base; v2-only groups and permissions (a v2-only
// resource like time-entries has no v1 counterpart) are merged in so tokens can
// discover and grant them. Shared (group, permission) keys keep their v1 entry —
// CanDoAPIRoute authorises both versions off the same key regardless.
//
// License-gated routes are filtered out here, per call, because license state
// changes at runtime. PermissionsAreValid stays unfiltered: existing tokens
// keep validating across a license lapse; the request-time gates make them inert.
func GetAPITokenRoutes() map[string]APITokenRoute {
	merged := make(map[string]APITokenRoute, len(apiTokenRoutes))
	featureEnabled := make(map[license.Feature]bool)
	add := func(group, perm string, rd *RouteDetail) {
		for _, feature := range licenseFeaturesForRoute(rd.Path) {
			enabled, checked := featureEnabled[feature]
			if !checked {
				enabled = license.IsFeatureEnabled(feature)
				featureEnabled[feature] = enabled
			}
			if !enabled {
				return
			}
		}
		if merged[group] == nil {
			merged[group] = make(APITokenRoute)
		}
		if merged[group][perm] == nil {
			merged[group][perm] = rd
		}
	}
	for group, perms := range apiTokenRoutes {
		for perm, rd := range perms {
			add(group, perm, rd)
		}
	}
	for group, perms := range apiTokenRoutesV2 {
		for perm, rd := range perms {
			add(group, perm, rd)
		}
	}
	return merged
}

// GetAvailableAPIRoutesForToken returns a list of all API routes which are available for token usage.
// @Summary Get a list of all token api routes
// @Description Returns a list of all API routes which are available to use with an api token, not a user login.
// @tags api
// @Produce json
// @Security JWTKeyAuth
// @Success 200 {array} models.APITokenRoute "The list of all routes."
// @Router /routes [get]
func GetAvailableAPIRoutesForToken(c *echo.Context) error {
	return c.JSON(http.StatusOK, GetAPITokenRoutes())
}

// CanDoAPIRoute checks if a token is allowed to use the current api route.
//
// Each permission is authoritative: the request is allowed only if the
// stored (Path, Method) for that permission matches exactly. This closes
// GHSA-v479-vf79-mg83 and the wider method/sub-resource confusion it
// enabled. The one exception is the tasks.read_all quirk handled below.
// One (group, permission) pair can legitimately match both v1 and v2
// routes; we walk apiTokenRoutes and apiTokenRoutesV2 in turn. On v2,
// PATCH is accepted as an alias for the stored PUT on the same path
// (AutoPatch collapses both onto the "update" permission).
//
// Expansion scopes are enforced after the route match (GHSA-9rg3-v78m-26q8).
func CanDoAPIRoute(c *echo.Context, token *APIToken) (can bool) {
	path := c.Path()
	if path == "" {
		// c.Path() is empty during testing, but returns the path which
		// the route used during registration which is what we need.
		path = c.Request().URL.Path
	}
	method := c.Request().Method

	if !tokenAuthorizesRoute(token, path, method) {
		log.Debugf("[auth] Token %d tried to use route %s %s which is not covered by its permissions %v",
			token.ID, method, path, token.APIPermissions)
		return false
	}

	return expandScopesSatisfied(c, token, path, method)
}

// CanUseRoute checks route scopes; query-dependent expand scopes stay in CanDoAPIRoute.
func (t *APIToken) CanUseRoute(path, method string) bool {
	return t != nil && tokenAuthorizesRoute(t, path, method)
}

func tokenAuthorizesRoute(token *APIToken, path, method string) bool {
	for rawGroup, perms := range token.APIPermissions {
		group := canonicalAPITokenGroup(rawGroup)
		tables := []APITokenRoute{apiTokenRoutes[group], apiTokenRoutesV2[group]}
		for _, routes := range tables {
			if routes == nil {
				continue
			}
			for _, p := range perms {
				rd := routes[p]
				if rd == nil {
					continue
				}
				if rd.Method == method && rd.Path == path {
					return true
				}
				// v2: AutoPatch mirrors every PUT as a PATCH on the same
				// path. PATCH isn't stored (it would clobber PUT under
				// the same "update" key), so accept it as an alias here.
				if isV2Path(rd.Path) && rd.Method == http.MethodPut &&
					method == http.MethodPatch && rd.Path == path {
					return true
				}
				// Two list endpoints share tasks.read_all but only one
				// survives collection, so allow either explicitly.
				if group == "tasks" && p == "read_all" && method == http.MethodGet &&
					(path == "/api/v1/tasks" || path == "/api/v1/projects/:project/tasks" ||
						path == "/api/v2/tasks" || path == "/api/v2/projects/:project/tasks") {
					return true
				}
			}
		}
	}

	return false
}

// Unlisted routes ignore expand and need no expansion scopes.
var expandScopeRoutes = map[string]bool{
	"/api/v1/tasks":                                       true,
	"/api/v1/tasks/:projecttask":                          true,
	"/api/v1/projects/:project/tasks":                     true,
	"/api/v1/projects/:project/tasks/by-index/:index":     true,
	"/api/v1/projects/:project/views/:view/tasks":         true,
	"/api/v1/projects/:project/views/:view/buckets":       true,
	"/api/v2/tasks":                                       true,
	"/api/v2/tasks/:task":                                 true,
	"/api/v2/projects/:project/tasks":                     true,
	"/api/v2/projects/:project/tasks/by-index/:index":     true,
	"/api/v2/projects/:project/views/:view/tasks":         true,
	"/api/v2/projects/:project/views/:view/buckets/tasks": true,
}

// ExpandScopeRoutes exposes the keys so pkg/webtests can assert they still match
// registered echo routes; pkg/models cannot import pkg/routes to check itself.
func ExpandScopeRoutes() []string {
	paths := make([]string, 0, len(expandScopeRoutes))
	for path := range expandScopeRoutes {
		paths = append(paths, path)
	}
	return paths
}

func requiredScopeForExpand(value string) (group, permission string, needsScope bool) {
	switch TaskCollectionExpandable(value) {
	case TaskCollectionExpandComments, TaskCollectionExpandCommentCount:
		return "tasks_comments", "read_all", true
	case TaskCollectionExpandReactions:
		return "reactions", "read_all", true
	case TaskCollectionExpandTimeEntriesCount:
		return "time_entries", "read_all", true
	case TaskCollectionExpandSubtasks, TaskCollectionExpandBuckets, TaskCollectionExpandIsUnread:
		return "", "", false
	}
	return "", "", false
}

// Task scopes must not unlock embedded comments, reactions, or time entries (GHSA-9rg3-v78m-26q8).
func expandScopesSatisfied(c *echo.Context, token *APIToken, path, method string) bool {
	if method != http.MethodGet || !expandScopeRoutes[path] {
		return true
	}

	var rawExpands []string
	for key, values := range c.Request().URL.Query() {
		if strings.EqualFold(key, "expand") {
			rawExpands = append(rawExpands, values...)
		}
	}

	for _, raw := range rawExpands {
		for _, value := range strings.Split(raw, ",") {
			group, permission, needsScope := requiredScopeForExpand(value)
			if !needsScope {
				continue
			}
			if !token.HasPermission(group, permission) {
				log.Debugf("[auth] Token %d tried to expand %q on %s which is not covered by its permissions %v",
					token.ID, value, path, token.APIPermissions)
				return false
			}
		}
	}
	return true
}

func PermissionsAreValid(permissions APIPermissions) (err error) {

	for key, methods := range permissions {
		// A permission is valid if the group exists in either table. v2-only
		// resources (no v1 counterpart) live solely in apiTokenRoutesV2, so
		// validating against the union lets tokens grant them. CanDoAPIRoute
		// already consults both tables when authorising.
		group := canonicalAPITokenGroup(key)
		v1Routes := apiTokenRoutes[group]
		v2Routes := apiTokenRoutesV2[group]
		if v1Routes == nil && v2Routes == nil {
			return &ErrInvalidAPITokenPermission{
				Group: key,
			}
		}

		for _, method := range methods {
			if v1Routes[method] == nil && v2Routes[method] == nil {
				return &ErrInvalidAPITokenPermission{
					Group:      key,
					Permission: method,
				}
			}
		}
	}

	return nil
}
