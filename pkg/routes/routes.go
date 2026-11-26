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

// @title Vikunja API
// @description This is the documentation for the [Vikunja](https://vikunja.io) API. Vikunja is a cross-platform To-do-application with a lot of features, such as sharing projects with users or teams. <!-- ReDoc-Inject: <security-definitions> -->

// @description # Pagination
// @description Every endpoint capable of pagination will return two headers:
// @description * `x-pagination-total-pages`: The total number of available pages for this request
// @description * `x-pagination-result-count`: The number of items returned for this request.
// @description # Permissions
// @description All endpoints which return a single item (project, task, etc.) - no array - will also return a `x-max-permission` header with the max permission the user has on this item as an int where `0` is `Read Only`, `1` is `Read & Write` and `2` is `Admin`.
// @description This can be used to show or hide ui elements based on the permissions the user has.
// @description # Errors
// @description All errors have an error code and a human-readable error message in addition to the http status code. You should always check for the status code in the response, not only the http status code.
// @description Due to limitations in the swagger library we're using for this document, only one error per http status code is documented here. Make sure to check the [error docs](https://vikunja.io/docs/errors/) in Vikunja's documentation for a full list of available error codes.
// @description # Authorization
// @description **JWT-Auth:** Main authorization method, used for most of the requests. Needs `Authorization: Bearer <jwt-token>`-header to authenticate successfully.
// @description
// @description **API Token:** You can create scoped API tokens for your user and use the token to make authenticated requests in the context of that user. The token must be provided via an `Authorization: Bearer <token>` header, similar to jwt auth. See the documentation for the `api` group to manage token creation and revocation.
// @description
// @description **BasicAuth:** Only used when requesting tasks via CalDAV.
// @description <!-- ReDoc-Inject: <security-definitions> -->
// @BasePath /api/v1

// @license.url https://code.vikunja.io/api/src/branch/main/LICENSE
// @license.name AGPL-3.0-or-later

// @contact.url https://vikunja.io/contact/
// @contact.name General Vikunja contact
// @contact.email hello@vikunja.io

// @securityDefinitions.basic BasicAuth

// @securityDefinitions.apikey JWTKeyAuth
// @in header
// @name Authorization

package routes

import (
	"context"
	"log/slog"
	"mime"
	"net/http"
	"net/url"
	"strings"
	"time"

	"code.vikunja.io/api/pkg/config"
	"code.vikunja.io/api/pkg/license"
	"code.vikunja.io/api/pkg/log"
	"code.vikunja.io/api/pkg/models"
	"code.vikunja.io/api/pkg/modules/auth"
	"code.vikunja.io/api/pkg/modules/auth/oauth2server"
	"code.vikunja.io/api/pkg/modules/auth/openid"
	"code.vikunja.io/api/pkg/modules/background"
	backgroundHandler "code.vikunja.io/api/pkg/modules/background/handler"
	"code.vikunja.io/api/pkg/modules/background/unsplash"
	"code.vikunja.io/api/pkg/modules/background/upload"
	mcpmodule "code.vikunja.io/api/pkg/modules/mcp"
	"code.vikunja.io/api/pkg/modules/migration"
	csvmigrator "code.vikunja.io/api/pkg/modules/migration/csv"
	migrationHandler "code.vikunja.io/api/pkg/modules/migration/handler"
	microsofttodo "code.vikunja.io/api/pkg/modules/migration/microsoft-todo"
	"code.vikunja.io/api/pkg/modules/migration/ticktick"
	"code.vikunja.io/api/pkg/modules/migration/todoist"
	"code.vikunja.io/api/pkg/modules/migration/trello"
	vikunja_file "code.vikunja.io/api/pkg/modules/migration/vikunja-file"
	"code.vikunja.io/api/pkg/modules/migration/wekan"
	"code.vikunja.io/api/pkg/plugins"
	apiv1 "code.vikunja.io/api/pkg/routes/api/v1"
	adminapi "code.vikunja.io/api/pkg/routes/api/v1/admin"
	apiv2 "code.vikunja.io/api/pkg/routes/api/v2"
	"code.vikunja.io/api/pkg/routes/caldav"
	"code.vikunja.io/api/pkg/routes/feeds"
	vmiddleware "code.vikunja.io/api/pkg/routes/middleware"
	"code.vikunja.io/api/pkg/utils"
	"code.vikunja.io/api/pkg/version"
	"code.vikunja.io/api/pkg/web/handler"
	ws "code.vikunja.io/api/pkg/websocket"

	"github.com/getsentry/sentry-go"
	"github.com/golang-jwt/jwt/v5"
	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
)

// matchCORSPattern checks if an origin matches any of the allowed origin patterns.
// It supports wildcards in the port position (e.g., "http://127.0.0.1:*").
// wildcardPort is true when the origin matched only through such a pattern.
func matchCORSPattern(origin string, allowedOrigins []string) (matched, wildcardPort bool) {
	for _, pattern := range allowedOrigins {
		// Exact match or allow all
		if origin == pattern || pattern == "*" {
			return true, false
		}
		// Handle wildcard port patterns like "http://127.0.0.1:*" or "http://localhost:*"
		if prefix, ok := strings.CutSuffix(pattern, ":*"); ok &&
			// Also match if origin has no port but pattern allows any port
			(strings.HasPrefix(origin, prefix+":") || origin == prefix) {
			wildcardPort = true
		}
	}
	return wildcardPort, wildcardPort
}

func matchCORSOrigin(origin string, allowedOrigins []string) (string, bool, error) {
	if matched, _ := matchCORSPattern(origin, allowedOrigins); matched {
		return origin, true, nil
	}
	return "", false, nil
}

// refreshOriginGuard refuses the cookie refresh when the request Origin is
// allowed only by a wildcard-port CORS pattern (the localhost defaults), so
// another local web page can't use the refresh cookie. The instance's own
// origin, service.publicurl and exact cors.origins entries pass.
func refreshOriginGuard() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			origin := c.Request().Header.Get("Origin")
			if origin == "" || !config.CorsEnable.GetBool() || origin == c.Scheme()+"://"+c.Request().Host {
				return next(c)
			}
			if u, err := url.Parse(config.ServicePublicURL.GetString()); err == nil && u.Host != "" && origin == u.Scheme+"://"+u.Host {
				return next(c)
			}
			if _, wildcardPort := matchCORSPattern(origin, config.CorsOrigins.GetStringSlice()); wildcardPort {
				return &models.ErrNoRefreshToken{}
			}
			return next(c)
		}
	}
}

func corsOriginAllowed(origin string) bool {
	if !config.CorsEnable.GetBool() {
		return false
	}
	_, ok, err := matchCORSOrigin(origin, config.CorsOrigins.GetStringSlice())
	return ok && err == nil
}

// NewEcho registers a new Echo instance
func NewEcho() *echo.Echo {
	// Configure Echo with a router that unescapes path parameters.
	// This is needed because Echo v5 does not unescape path params by default.
	// Without this, path parameters like usernames with spaces or apostrophes
	// would remain URL-encoded (e.g., "John%20D%27Urso" instead of "John D'Urso").
	// See https://kolaente.dev/vikunja/vikunja/issues/1224
	e := echo.NewWithConfig(echo.Config{
		Router: echo.NewRouter(echo.RouterConfig{
			UnescapePathParamValues: true,
		}),
		// Since echo v5.3.0 groups implicitly register 404 routes when middleware
		// is added. Our route setup creates multiple groups with the same prefix
		// (e.g. rate-limit subgroups of /api/v1), which would panic as duplicates.
		NoGroupAutoRegister404Routes: true,
		JSONSerializer:               jsonSerializer{},
	})

	e.IPExtractor = newIPExtractor(config.ServiceIPExtractionMethod.GetString(), config.ServiceTrustedProxies.GetString())

	e.Logger = log.NewEchoLogger(config.LogEnabled.GetBool(), config.LogHTTP.GetString(), config.LogHTTPLevel.GetString(), config.LogFormat.GetString())

	// First middleware in the chain so every request has an ID — reuses the
	// X-Request-Id header from a proxy or generates one — and everything
	// downstream (logging, audit) sees the same value.
	e.Use(middleware.RequestID())

	// Logger
	if config.LogEnabled.GetBool() && config.LogHTTP.GetString() != "off" {
		httpLogger := log.NewHTTPLogger(config.LogEnabled.GetBool(), config.LogHTTP.GetString(), config.LogHTTPLevel.GetString(), config.LogFormat.GetString())
		e.Use(httpRequestLogger(httpLogger))
	}

	// panic recover
	e.Use(middleware.Recover())

	// Normalize PHP-style `foo[]=...` query params to `foo=...` before any
	// handler binds them. Runs globally so both /api/v1 and /api/v2 benefit.
	e.Use(vmiddleware.NormalizeArrayParams())

	if config.AuditEnabled.GetBool() {
		e.Use(vmiddleware.RequestMeta())
	}

	setupSentry(e)

	e.Binder = &bodyBinder{}

	// Validation
	e.Validator = &CustomValidator{}

	// Set body limit to allow file uploads up to the configured size
	// Add some overhead for multipart form data (headers, boundaries, etc.)
	maxFileSize := config.GetMaxFileSizeInMBytes()
	// #nosec G115 - maxFileSize is a configuration value that won't exceed int64 max in practice
	e.Use(middleware.BodyLimit((int64(maxFileSize) + 2) * 1024 * 1024))

	// Set up centralized error handler
	e.HTTPErrorHandler = CreateHTTPErrorHandler(e, config.SentryEnabled.GetBool())

	return e
}

func setupSentry(e *echo.Echo) {
	if !config.SentryEnabled.GetBool() {
		return
	}

	if err := sentry.Init(sentry.ClientOptions{
		Dsn:              config.SentryDsn.GetString(),
		AttachStacktrace: true,
		Release:          version.Version,
	}); err != nil {
		log.Criticalf("Sentry init failed: %s", err)
	}
	defer sentry.Flush(5 * time.Second)

	e.Use(SentryMiddleware(SentryOptions{
		Repanic: true,
	}))
}

type routeOptions struct {
	oauthMetadataHTTPClient *http.Client
}

// Option customizes RegisterRoutes.
type Option func(*routeOptions)

// WithOAuthMetadataHTTPClient replaces the SSRF-safe client that fetches OAuth client metadata documents.
func WithOAuthMetadataHTTPClient(client *http.Client) Option {
	return func(o *routeOptions) {
		o.oauthMetadataHTTPClient = client
	}
}

// RegisterRoutes registers all routes for the application.
// The MCP module is returned with its tools unbuilt: building them costs too much for tests, which register routes per request.
func RegisterRoutes(e *echo.Echo, opts ...Option) *mcpmodule.Module {
	options := routeOptions{}
	for _, opt := range opts {
		opt(&options)
	}
	if options.oauthMetadataHTTPClient == nil {
		options.oauthMetadataHTTPClient = utils.NewSSRFSafeHTTPClient()
	}

	// One instance keeps every BasicAuth route on the same failure budget.
	noAuthRateLimit := unauthRateLimit()
	refreshRateLimit := tokenRefreshRateLimit()
	basicAuthRateLimit := basicAuthRateLimit()

	if config.ServiceEnableCaldav.GetBool() {
		// Caldav routes
		wkg := e.Group("/.well-known")
		// Reserve the failure budget before bcrypt runs.
		wkg.Use(basicAuthRateLimit)
		c := e.Group("/dav")
		c.Use(basicAuthRateLimit)
		caldav.RegisterRoutes(c, wkg)
	}

	// Feeds routes (Atom feed for user notifications)
	f := e.Group("/feeds")
	f.Use(basicAuthRateLimit)
	f.Use(middleware.BasicAuth(feeds.BasicAuth))
	f.GET("/notifications.atom", feeds.NotificationsAtomFeed)

	e.GET("/.well-known/change-password", ChangePasswordRedirect)
	registerOAuthDiscoveryRoutes(e)

	// healthcheck
	var healthMiddleware []echo.MiddlewareFunc
	if auth := healthBasicAuth(); auth != nil {
		healthMiddleware = append(healthMiddleware, auth)
	}
	e.GET("/health", HealthcheckHandler, healthMiddleware...)

	setupStaticFrontendFilesHandler(e)

	// CORS
	if config.CorsEnable.GetBool() {
		allowedOrigins := config.CorsOrigins.GetStringSlice()
		log.Infof("CORS enabled with origins: %s", strings.Join(allowedOrigins, ", "))

		// Echo v5 CORS middleware is stricter and doesn't accept wildcards in ports like "http://127.0.0.1:*"
		// We use UnsafeAllowOriginFunc to handle these patterns for backwards compatibility
		e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
			AllowOrigins: []string{}, // Empty because we use UnsafeAllowOriginFunc
			UnsafeAllowOriginFunc: func(_ *echo.Context, origin string) (string, bool, error) {
				return matchCORSOrigin(origin, allowedOrigins)
			},
			AllowCredentials: true,
			ExposeHeaders: []string{
				echo.HeaderRetryAfter,
				// Browser-based MCP clients discover OAuth through the MCP endpoint's challenge.
				echo.HeaderWWWAuthenticate,
			},
			MaxAge: config.CorsMaxAge.GetInt(),
			Skipper: func(context *echo.Context) bool {
				// Since it is not possible to register this middleware just for the api group,
				// we just disable it when for caldav requests.
				// Caldav requires OPTIONS requests to be answered in a specific manner,
				// not doing this would break the caldav implementation.
				// Feed readers are server-side and don't need CORS either.
				p := context.Path()
				return strings.HasPrefix(p, "/dav") || strings.HasPrefix(p, "/feeds") || skipsInstanceCORS(p)
			},
		}))
	}

	e.Use(anyOriginCORS)

	// /api/v2 — Huma-backed API. Registered first: v1's OAuth endpoints need the MCP module it builds.
	a2 := e.Group(apiv2.GroupPrefix)
	// Share the BasicAuth failure budget with CalDAV and feeds.
	a2.Use(pathScoped(func(p string) bool { return p == "/api/v2/notifications.atom" }, basicAuthRateLimit))
	mcp, oauthServer := registerAPIRoutesV2(e, a2, noAuthRateLimit, refreshRateLimit, oauth2server.NewMetadataFetcher(options.oauthMetadataHTTPClient))

	// API Routes
	a := e.Group("/api/v1")
	registerAPIRoutes(a, noAuthRateLimit, refreshRateLimit)
	registerOAuthRoutes(e, a, refreshRateLimit, oauthServer)
	setupPprof(e)

	// Collect routes for API token permissions
	// In Echo v5, we collect routes after registration using e.Router().Routes()
	collectRoutesForAPITokens(e)
	return mcp
}

// unauthenticatedAPIPaths contains paths that don't require JWT authentication
var unauthenticatedAPIPaths = map[string]bool{
	"/api/v1/register":                       true,
	"/api/v1/user/password/token":            true,
	"/api/v1/user/password/reset":            true,
	"/api/v1/user/confirm":                   true,
	"/api/v1/login":                          true,
	auth.RefreshTokenPathV1:                  true,
	"/api/v1/auth/openid/:provider/callback": true,
	"/api/v1/test/:table":                    true,
	"/api/v1/info":                           true,
	"/api/v1/shares/:share/auth":             true,
	"/api/v1/docs.json":                      true,
	"/api/v1/docs":                           true,
	"/api/v1/docs/redoc.standalone.js":       true,
	"/api/v1/metrics":                        true,
	"/api/v1/oauth/token":                    true,

	"/api/v2/openapi.json":              true,
	"/api/v2/openapi.yaml":              true,
	"/api/v2/openapi-3.0.json":          true,
	"/api/v2/openapi-3.0.yaml":          true,
	"/api/v2/docs":                      true,
	"/api/v2/docs/scalar.standalone.js": true,
	"/api/v2/schemas/:schema":           true,
	"/api/v2/info":                      true,

	"/api/v2/register":                       true,
	"/api/v2/invite-links/check":             true,
	"/api/v2/user/password/token":            true,
	"/api/v2/user/password/reset":            true,
	"/api/v2/user/confirm":                   true,
	"/api/v2/shares/:share/auth":             true,
	"/api/v2/oauth/token":                    true,
	"/api/v2/login":                          true,
	auth.RefreshTokenPathV2:                  true,
	"/api/v2/auth/openid/:provider/callback": true,

	// Testing endpoints authenticate with the testing token via a custom
	// Authorization header, not a JWT; mounted only when that token is set.
	"/api/v2/test/all":    true,
	"/api/v2/test/:table": true,

	// Public infra healthcheck (a Huma op that opts out of the global auth).
	"/api/v2/health": true,

	// Atom feed (a Huma op) authenticates itself with HTTP Basic auth (a
	// feeds-scoped API token), like its /feeds counterpart, not a JWT.
	"/api/v2/notifications.atom": true,

	// WebSocket upgrade (a raw echo route — OpenAPI can't model WebSockets);
	// it authenticates via its first message, so the upgrade needs no JWT.
	"/api/v2/ws": true,
}

// collectRoutesForAPITokens collects all routes for API token permission checking.
// In Echo v5, OnAddRouteHandler was removed, so we collect routes after registration.
func collectRoutesForAPITokens(e *echo.Echo) {
	routeList := e.Router().Routes()
	log.Debugf("Collecting %d routes for API token usage", len(routeList))
	for _, route := range routeList {
		// Only process API routes
		if !strings.HasPrefix(route.Path, "/api/v1") && !strings.HasPrefix(route.Path, "/api/v2") {
			continue
		}

		// Check if this route requires JWT authentication
		requiresJWT := !unauthenticatedAPIPaths[route.Path]

		models.CollectRoutesForAPITokenUsage(route, requiresJWT)
	}
}

// noStoreCacheControl returns middleware that sets `Cache-Control: no-store`
// on all responses. Without this, browsers may heuristically cache JSON
// responses which causes stale data (e.g. newly team-shared projects not
// appearing until a hard refresh). Applied to both /api/v1 and /api/v2.
func noStoreCacheControl() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			c.Response().Header().Set("Cache-Control", "no-store")
			return next(c)
		}
	}
}

// Cross-site <form>s skip CORS preflight (GHSA-frf4-3prf-3vch); RFC 6749 requires them on the token endpoint.
var formBodyAllowedPaths = map[string]bool{
	"/api/v1/oauth/token": true,
	"/api/v2/oauth/token": true,
}

func rejectFormBodies() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			mediaType, _, _ := mime.ParseMediaType(c.Request().Header.Get(echo.HeaderContentType))
			if mediaType == echo.MIMEApplicationForm && !formBodyAllowedPaths[c.Path()] {
				return echo.NewHTTPError(http.StatusUnsupportedMediaType, "application/x-www-form-urlencoded bodies are not accepted")
			}
			return next(c)
		}
	}
}

// match receives the matched echo route template, not the request URL.
// v2 can't use an Echo sub-group here: that would split the Huma API and drop
// the scoped ops from the OpenAPI spec.
func pathScoped(match func(string) bool, mw echo.MiddlewareFunc) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		scoped := mw(next)
		return func(c *echo.Context) error {
			if match(c.Path()) {
				return scoped(c)
			}
			return next(c)
		}
	}
}

type pathSet map[string]bool

func (s pathSet) has(p string) bool { return s[p] }

// Panics on a path that isn't JWT-exempt: such an entry is a typo, and a typo
// here silently means no rate limit at all.
func unauthenticatedPathSet(paths ...string) pathSet {
	s := make(pathSet, len(paths))
	for _, p := range paths {
		if !unauthenticatedAPIPaths[p] {
			panic("rate limited path " + p + " is not in unauthenticatedAPIPaths")
		}
		s[p] = true
	}
	return s
}

// The v2 counterparts of v1's unauthenticated route group - credential
// endpoints only, never the docs/info/health ones.
var v2CredentialPaths = unauthenticatedPathSet(
	"/api/v2/invite-links/check",
	"/api/v2/register",
	"/api/v2/user/password/token",
	"/api/v2/user/password/reset",
	"/api/v2/user/confirm",
	"/api/v2/login",
	"/api/v2/auth/openid/:provider/callback",
	"/api/v2/shares/:share/auth",
)

var v2SessionRenewalPaths = unauthenticatedPathSet(
	auth.RefreshTokenPathV2,
	"/api/v2/oauth/token",
)

const v2AdminPathPrefix = "/api/v2/admin"

// gateV2AdminRoutes reuses v1's RequireFeature/RequireInstanceAdmin gate, both
// of which 404 on failure.
func gateV2AdminRoutes() echo.MiddlewareFunc {
	feature := RequireFeature(license.FeatureAdminPanel)
	admin := RequireInstanceAdmin()
	invites := pathScoped(func(p string) bool {
		return p == v2AdminPathPrefix+"/teams" || p == v2AdminPathPrefix+"/invite-links" || strings.HasPrefix(p, v2AdminPathPrefix+"/invite-links/")
	}, RequireFeature(license.FeatureUserInvites))
	return pathScoped(
		func(p string) bool { return strings.HasPrefix(p, v2AdminPathPrefix) },
		func(next echo.HandlerFunc) echo.HandlerFunc { return feature(admin(invites(next))) },
	)
}

// registerAPIRoutesV2 wires the /api/v2 Echo group. Token middleware is
// attached before any route so Huma's spec and Scalar docs share the
// resource handlers' stack; unauthenticatedAPIPaths keeps them public.
func registerAPIRoutesV2(e *echo.Echo, a *echo.Group, noAuthRateLimit, refreshRateLimit echo.MiddlewareFunc, oauthMetadata *oauth2server.MetadataFetcher) (*mcpmodule.Module, *oauth2server.Server) {
	// First, so it sees every 401 written after it.
	a.Use(mcpmodule.Challenge)
	a.Use(rejectFormBodies())
	a.Use(noStoreCacheControl())
	a.Use(apiv2.PatchFormatQueryAsHeader())
	a.Use(SetupTokenMiddleware())
	a.Use(pathScoped(v2SessionRenewalPaths.has, refreshRateLimit))
	a.Use(pathScoped(func(p string) bool { return p == auth.RefreshTokenPathV2 }, refreshOriginGuard()))
	a.Use(pathScoped(v2CredentialPaths.has, noAuthRateLimit))
	// Match the authenticated v1 group: rate limiting and route metrics
	// apply to v2 resource endpoints too.
	setupRateLimit(a, config.RateLimitKind.GetString())
	setupMetricsMiddleware(a)
	// Must come after rate limiting: the gate does a per-request admin DB read,
	// so an unauthenticated flood to /api/v2/admin/* would otherwise be unbounded.
	a.Use(gateV2AdminRoutes())
	if auth := healthBasicAuth(); auth != nil {
		a.Use(pathScoped(func(p string) bool { return p == "/api/v2/health" }, auth))
	}

	api := apiv2.NewAPI(e, a)

	// Scalar docs UI — embedded, no CDN. See pkg/routes/api/v2/docs.go.
	a.GET("/docs", apiv2.ScalarUI)
	a.GET("/docs/scalar.standalone.js", apiv2.ScalarJS)

	// WebSockets can't be modeled in OpenAPI and Huma has no WS support, so the
	// upgrade endpoint stays a raw echo route (outside the Huma spec). It
	// authenticates via its first message, so unauthenticatedAPIPaths exempts it
	// from the group's JWT middleware. Health and the Atom feed are Huma ops and
	// self-register via init()/RegisterAll.
	a.GET("/ws", ws.UpgradeHandler, noAuthRateLimit)

	// Resources self-register via init(); RegisterAll runs them all + AutoPatch.
	apiv2.RegisterAll(api)
	m := mcpmodule.New(api, corsOriginAllowed)
	m.Register(a)
	apiv2.RegisterMCPInfo(api, m.ConnectionInfo)
	oauthServer := oauth2server.NewServer(m, oauthMetadata)
	apiv2.RegisterOAuthRoutes(api, oauthServer)
	return m, oauthServer
}

func registerOAuthRoutes(e *echo.Echo, a *echo.Group, refreshRateLimit echo.MiddlewareFunc, oauthServer *oauth2server.Server) {
	// OAuth 2.0 token endpoint — unauthenticated because it validates
	// credentials (authorization code or refresh token) itself.
	tr := e.Group("/api/v1", noStoreCacheControl(), rejectFormBodies(), refreshRateLimit)
	tr.POST("/oauth/token", oauthServer.HandleToken)

	// OAuth 2.0 authorize endpoint — requires authentication.
	a.POST("/oauth/authorize", oauthServer.HandleAuthorize)
}

func registerAPIRoutes(a *echo.Group, noAuthRateLimit, refreshRateLimit echo.MiddlewareFunc) {

	// Prevent browsers from caching API responses. Without an explicit
	// Cache-Control header browsers may heuristically cache JSON responses
	// which causes stale data (e.g. newly team-shared projects not appearing
	// until a hard refresh).
	a.Use(noStoreCacheControl())
	a.Use(rejectFormBodies())

	// This is the group with no auth
	// It is its own group to be able to rate limit this based on different heuristics
	n := a.Group("")
	setupRateLimit(n, "ip")

	// Docs
	n.GET("/docs.json", apiv1.DocsJSON)
	n.GET("/docs", apiv1.RedocUI)
	n.GET("/docs/redoc.standalone.js", apiv1.RedocJS)

	// WebSocket (auth happens after upgrade via first message)
	n.GET("/ws", ws.UpgradeHandler, noAuthRateLimit)

	// Prometheus endpoint
	setupMetrics(n)

	// Separate route for unauthenticated routes to enable rate limits for it
	ur := a.Group("")
	ur.Use(noAuthRateLimit)

	if config.AuthLocalEnabled.GetBool() {
		ur.POST("/register", apiv1.RegisterUser)
		ur.POST("/user/password/token", apiv1.UserRequestResetPasswordToken)
		ur.POST("/user/password/reset", apiv1.UserResetPassword)
		ur.POST("/user/confirm", apiv1.UserConfirmEmail)
	}

	if config.AuthLocalEnabled.GetBool() || config.AuthLdapEnabled.GetBool() {
		ur.POST("/login", apiv1.Login)
	}

	if config.AuthOpenIDEnabled.GetBool() {
		ur.POST("/auth/openid/:provider/callback", openid.HandleCallback)
	}

	tr := a.Group("")
	tr.Use(refreshRateLimit)

	// Refresh token endpoint — unauthenticated because it uses the refresh
	// token cookie instead of a JWT bearer token.
	tr.POST("/user/token/refresh", apiv1.RefreshToken, refreshOriginGuard())

	// Testing
	if config.ServiceTestingtoken.GetString() != "" {
		n.DELETE("/test/all", apiv1.HandleTestingTruncateAll)
		n.PATCH("/test/:table", apiv1.HandleTesting)
	}

	// Info endpoint
	n.GET("/info", apiv1.Info)

	// Link share auth
	if config.ServiceEnableLinkSharing.GetBool() {
		ur.POST("/shares/:share/auth", apiv1.AuthenticateLinkShare)
	}

	// ===== Routes with Authentication =====
	a.Use(SetupTokenMiddleware())

	// Rate limit
	setupRateLimit(a, config.RateLimitKind.GetString())

	// Middleware to collect metrics
	setupMetricsMiddleware(a)

	a.GET("/token/test", apiv1.TestToken)
	a.POST("/token/test", apiv1.CheckToken)
	a.GET("/routes", models.GetAvailableAPIRoutesForToken)

	// Avatar endpoint
	a.GET("/avatar/:username", apiv1.GetAvatar)

	// User stuff
	u := a.Group("/user")

	u.GET("", apiv1.UserShow)
	u.POST("/password", apiv1.UserChangePassword)
	u.GET("s", apiv1.UserList)
	u.POST("/token", apiv1.RenewToken)
	u.POST("/logout", apiv1.Logout)
	u.POST("/settings/email", apiv1.UpdateUserEmail)
	u.GET("/settings/avatar", apiv1.GetUserAvatarProvider)
	u.POST("/settings/avatar", apiv1.ChangeUserAvatarProvider)
	u.PUT("/settings/avatar/upload", apiv1.UploadAvatar)
	u.POST("/settings/general", apiv1.UpdateGeneralUserSettings)
	u.POST("/export/request", apiv1.RequestUserDataExport)
	u.POST("/export/download", apiv1.DownloadUserDataExport)
	u.GET("/export", apiv1.GetUserExportStatus)
	u.GET("/timezones", apiv1.GetAvailableTimezones)
	u.PUT("/settings/token/caldav", apiv1.GenerateCaldavToken)
	u.GET("/settings/token/caldav", apiv1.GetCaldavTokens)
	u.DELETE("/settings/token/caldav/:id", apiv1.DeleteCaldavToken)

	sessionProvider := &handler.WebHandler{
		EmptyStruct: func() handler.CObject {
			return &models.Session{}
		},
	}
	u.GET("/sessions", sessionProvider.ReadAllWeb)
	u.DELETE("/sessions/:session", sessionProvider.DeleteWeb)

	// User-level webhooks
	if config.WebhooksEnabled.GetBool() {
		u.GET("/settings/webhooks", apiv1.GetUserWebhooks)
		u.GET("/settings/webhooks/events", apiv1.GetUserDirectedWebhookEvents)
		u.PUT("/settings/webhooks", apiv1.CreateUserWebhook)
		u.POST("/settings/webhooks/:webhook", apiv1.UpdateUserWebhook)
		u.DELETE("/settings/webhooks/:webhook", apiv1.DeleteUserWebhook)
	}

	if config.ServiceEnableTotp.GetBool() {
		u.GET("/settings/totp", apiv1.UserTOTP)
		u.POST("/settings/totp/enroll", apiv1.UserTOTPEnroll)
		u.POST("/settings/totp/enable", apiv1.UserTOTPEnable)
		u.POST("/settings/totp/disable", apiv1.UserTOTPDisable)
		u.GET("/settings/totp/qrcode", apiv1.UserTOTPQrCode)
	}

	// User deletion
	if config.ServiceEnableUserDeletion.GetBool() {
		u.POST("/deletion/request", apiv1.UserRequestDeletion)
		u.POST("/deletion/confirm", apiv1.UserConfirmDeletion)
		u.POST("/deletion/cancel", apiv1.UserCancelDeletion)
	}

	// Bot users
	botHandler := &handler.WebHandler{
		EmptyStruct: func() handler.CObject {
			return &models.BotUser{}
		},
	}
	u.PUT("/bots", botHandler.CreateWeb)
	u.GET("/bots", botHandler.ReadAllWeb)
	u.GET("/bots/:bot", botHandler.ReadOneWeb)
	u.POST("/bots/:bot", botHandler.UpdateWeb)
	u.DELETE("/bots/:bot", botHandler.DeleteWeb)

	projectHandler := &handler.WebHandler{
		EmptyStruct: func() handler.CObject {
			return &models.Project{}
		},
	}
	a.GET("/projects", projectHandler.ReadAllWeb)
	a.GET("/projects/:project", projectHandler.ReadOneWeb)
	a.POST("/projects/:project", projectHandler.UpdateWeb)
	a.DELETE("/projects/:project", projectHandler.DeleteWeb)
	a.PUT("/projects", projectHandler.CreateWeb)
	a.GET("/projects/:project/projectusers", apiv1.ListUsersForProject)

	if config.ServiceEnableLinkSharing.GetBool() {
		projectSharingHandler := &handler.WebHandler{
			EmptyStruct: func() handler.CObject {
				return &models.LinkSharing{}
			},
		}
		a.PUT("/projects/:project/shares", projectSharingHandler.CreateWeb)
		a.GET("/projects/:project/shares", projectSharingHandler.ReadAllWeb)
		a.GET("/projects/:project/shares/:share", projectSharingHandler.ReadOneWeb)
		a.DELETE("/projects/:project/shares/:share", projectSharingHandler.DeleteWeb)
	}

	taskCollectionHandler := &handler.WebHandler{
		EmptyStruct: func() handler.CObject {
			return &models.TaskCollection{}
		},
	}
	a.GET("/projects/:project/views/:view/tasks", taskCollectionHandler.ReadAllWeb)
	a.GET("/projects/:project/tasks", taskCollectionHandler.ReadAllWeb)

	kanbanBucketHandler := &handler.WebHandler{
		EmptyStruct: func() handler.CObject {
			return &models.Bucket{}
		},
	}
	a.GET("/projects/:project/views/:view/buckets", kanbanBucketHandler.ReadAllWeb)
	a.PUT("/projects/:project/views/:view/buckets", kanbanBucketHandler.CreateWeb)
	a.POST("/projects/:project/views/:view/buckets/:bucket", kanbanBucketHandler.UpdateWeb)
	a.DELETE("/projects/:project/views/:view/buckets/:bucket", kanbanBucketHandler.DeleteWeb)

	projectDuplicateHandler := &handler.WebHandler{
		EmptyStruct: func() handler.CObject {
			return &models.ProjectDuplicate{}
		},
	}
	a.PUT("/projects/:projectid/duplicate", projectDuplicateHandler.CreateWeb)

	taskHandler := &handler.WebHandler{
		EmptyStruct: func() handler.CObject {
			return &models.Task{}
		},
	}
	a.PUT("/projects/:project/tasks", taskHandler.CreateWeb)
	a.GET("/tasks/:projecttask", taskHandler.ReadOneWeb)
	a.GET("/projects/:project/tasks/by-index/:index", taskHandler.ReadOneWeb, ResolveProjectIdentifier())
	a.GET("/tasks", taskCollectionHandler.ReadAllWeb)
	a.DELETE("/tasks/:projecttask", taskHandler.DeleteWeb)
	a.POST("/tasks/:projecttask", taskHandler.UpdateWeb)

	taskDuplicateHandler := &handler.WebHandler{
		EmptyStruct: func() handler.CObject {
			return &models.TaskDuplicate{}
		},
	}
	a.PUT("/tasks/:projecttask/duplicate", taskDuplicateHandler.CreateWeb)

	taskUnreadStatusHandler := &handler.WebHandler{
		EmptyStruct: func() handler.CObject {
			return &models.TaskUnreadStatus{}
		},
	}

	a.POST("/tasks/:projecttask/read", taskUnreadStatusHandler.UpdateWeb)

	taskPositionHandler := &handler.WebHandler{
		EmptyStruct: func() handler.CObject {
			return &models.TaskPosition{}
		},
	}
	a.POST("/tasks/:task/position", taskPositionHandler.UpdateWeb)

	bulkTaskHandler := &handler.WebHandler{
		EmptyStruct: func() handler.CObject {
			return &models.BulkTask{}
		},
	}
	a.POST("/tasks/bulk", bulkTaskHandler.UpdateWeb)

	assigneeTaskHandler := &handler.WebHandler{
		EmptyStruct: func() handler.CObject {
			return &models.TaskAssginee{}
		},
	}
	a.PUT("/tasks/:projecttask/assignees", assigneeTaskHandler.CreateWeb)
	a.DELETE("/tasks/:projecttask/assignees/:user", assigneeTaskHandler.DeleteWeb)
	a.GET("/tasks/:projecttask/assignees", assigneeTaskHandler.ReadAllWeb)

	bulkAssigneeHandler := &handler.WebHandler{
		EmptyStruct: func() handler.CObject {
			return &models.BulkAssignees{}
		},
	}
	a.POST("/tasks/:projecttask/assignees/bulk", bulkAssigneeHandler.CreateWeb)

	labelTaskHandler := &handler.WebHandler{
		EmptyStruct: func() handler.CObject {
			return &models.LabelTask{}
		},
	}
	a.PUT("/tasks/:projecttask/labels", labelTaskHandler.CreateWeb)
	a.DELETE("/tasks/:projecttask/labels/:label", labelTaskHandler.DeleteWeb)
	a.GET("/tasks/:projecttask/labels", labelTaskHandler.ReadAllWeb)

	bulkLabelTaskHandler := &handler.WebHandler{
		EmptyStruct: func() handler.CObject {
			return &models.LabelTaskBulk{}
		},
	}
	a.POST("/tasks/:projecttask/labels/bulk", bulkLabelTaskHandler.CreateWeb)

	taskRelationHandler := &handler.WebHandler{
		EmptyStruct: func() handler.CObject {
			return &models.TaskRelation{}
		},
	}
	a.PUT("/tasks/:task/relations", taskRelationHandler.CreateWeb)
	a.DELETE("/tasks/:task/relations/:relationKind/:otherTask", taskRelationHandler.DeleteWeb)

	if config.ServiceEnableTaskAttachments.GetBool() {
		taskAttachmentHandler := &handler.WebHandler{
			EmptyStruct: func() handler.CObject {
				return &models.TaskAttachment{}
			},
		}
		a.GET("/tasks/:task/attachments", taskAttachmentHandler.ReadAllWeb)
		a.DELETE("/tasks/:task/attachments/:attachment", taskAttachmentHandler.DeleteWeb)
		a.PUT("/tasks/:task/attachments", apiv1.UploadTaskAttachment)
		a.GET("/tasks/:task/attachments/:attachment", apiv1.GetTaskAttachment)
	}

	if config.ServiceEnableTaskComments.GetBool() {
		taskCommentHandler := &handler.WebHandler{
			EmptyStruct: func() handler.CObject {
				return &models.TaskComment{}
			},
		}
		a.GET("/tasks/:task/comments", taskCommentHandler.ReadAllWeb)
		a.PUT("/tasks/:task/comments", taskCommentHandler.CreateWeb)
		a.DELETE("/tasks/:task/comments/:commentid", taskCommentHandler.DeleteWeb)
		a.POST("/tasks/:task/comments/:commentid", taskCommentHandler.UpdateWeb)
		a.GET("/tasks/:task/comments/:commentid", taskCommentHandler.ReadOneWeb)
	}

	labelHandler := &handler.WebHandler{
		EmptyStruct: func() handler.CObject {
			return &models.Label{}
		},
	}
	a.GET("/labels", labelHandler.ReadAllWeb)
	a.GET("/labels/:label", labelHandler.ReadOneWeb)
	a.PUT("/labels", labelHandler.CreateWeb)
	a.DELETE("/labels/:label", labelHandler.DeleteWeb)
	a.POST("/labels/:label", labelHandler.UpdateWeb)

	projectTeamHandler := &handler.WebHandler{
		EmptyStruct: func() handler.CObject {
			return &models.TeamProject{}
		},
	}
	a.GET("/projects/:project/teams", projectTeamHandler.ReadAllWeb)
	a.PUT("/projects/:project/teams", projectTeamHandler.CreateWeb)
	a.DELETE("/projects/:project/teams/:team", projectTeamHandler.DeleteWeb)
	a.POST("/projects/:project/teams/:team", projectTeamHandler.UpdateWeb)

	projectUserHandler := &handler.WebHandler{
		EmptyStruct: func() handler.CObject {
			return &models.ProjectUser{}
		},
	}
	a.GET("/projects/:project/users", projectUserHandler.ReadAllWeb)
	a.PUT("/projects/:project/users", projectUserHandler.CreateWeb)
	a.DELETE("/projects/:project/users/:user", projectUserHandler.DeleteWeb)
	a.POST("/projects/:project/users/:user", projectUserHandler.UpdateWeb)

	savedFiltersHandler := &handler.WebHandler{
		EmptyStruct: func() handler.CObject {
			return &models.SavedFilter{}
		},
	}
	a.GET("/filters/:filter", savedFiltersHandler.ReadOneWeb)
	a.PUT("/filters", savedFiltersHandler.CreateWeb)
	a.DELETE("/filters/:filter", savedFiltersHandler.DeleteWeb)
	a.POST("/filters/:filter", savedFiltersHandler.UpdateWeb)

	teamHandler := &handler.WebHandler{
		EmptyStruct: func() handler.CObject {
			return &models.Team{}
		},
	}
	a.GET("/teams", teamHandler.ReadAllWeb)
	a.GET("/teams/:team", teamHandler.ReadOneWeb)
	a.PUT("/teams", teamHandler.CreateWeb)
	a.POST("/teams/:team", teamHandler.UpdateWeb)
	a.DELETE("/teams/:team", teamHandler.DeleteWeb)

	teamMemberHandler := &handler.WebHandler{
		EmptyStruct: func() handler.CObject {
			return &models.TeamMember{}
		},
	}
	a.PUT("/teams/:team/members", teamMemberHandler.CreateWeb)
	a.DELETE("/teams/:team/members/:user", teamMemberHandler.DeleteWeb)
	a.POST("/teams/:team/members/:user/admin", teamMemberHandler.UpdateWeb)

	// Subscriptions
	subscriptionHandler := &handler.WebHandler{
		EmptyStruct: func() handler.CObject {
			return &models.Subscription{}
		},
	}
	a.PUT("/subscriptions/:entity/:entityID", subscriptionHandler.CreateWeb)
	a.DELETE("/subscriptions/:entity/:entityID", subscriptionHandler.DeleteWeb)

	// Notifications
	notificationHandler := &handler.WebHandler{
		EmptyStruct: func() handler.CObject {
			return &models.DatabaseNotifications{}
		},
	}
	a.GET("/notifications", notificationHandler.ReadAllWeb)
	a.POST("/notifications/:notificationid", notificationHandler.UpdateWeb)
	a.POST("/notifications", apiv1.MarkAllNotificationsAsRead)
	a.DELETE("/notifications", notificationHandler.DeleteWeb)

	// Migrations
	m := a.Group("/migration")
	registerMigrations(m)

	// Project Backgrounds
	if config.BackgroundsEnabled.GetBool() {
		a.GET("/projects/:project/background", backgroundHandler.GetProjectBackground)
		a.DELETE("/projects/:project/background", backgroundHandler.RemoveProjectBackground)
		if config.BackgroundsUploadEnabled.GetBool() {
			uploadBackgroundProvider := &backgroundHandler.BackgroundProvider{
				Provider: func() background.Provider {
					return &upload.Provider{}
				},
			}
			a.PUT("/projects/:project/backgrounds/upload", uploadBackgroundProvider.UploadBackground)
		}
		if config.BackgroundsUnsplashEnabled.GetBool() {
			unsplashBackgroundProvider := &backgroundHandler.BackgroundProvider{
				Provider: func() background.Provider {
					return &unsplash.Provider{}
				},
			}
			a.GET("/backgrounds/unsplash/search", unsplashBackgroundProvider.SearchBackgrounds)
			a.POST("/projects/:project/backgrounds/unsplash", unsplashBackgroundProvider.SetBackground)
			a.GET("/backgrounds/unsplash/images/:image/thumb", unsplash.ProxyUnsplashThumb)
			a.GET("/backgrounds/unsplash/images/:image", unsplash.ProxyUnsplashImage)
		}
	}

	// API Tokens
	apiTokenProvider := &handler.WebHandler{
		EmptyStruct: func() handler.CObject {
			return &models.APIToken{}
		},
	}
	a.GET("/tokens", apiTokenProvider.ReadAllWeb)
	a.PUT("/tokens", apiTokenProvider.CreateWeb)
	a.DELETE("/tokens/:token", apiTokenProvider.DeleteWeb)

	// Webhooks
	if config.WebhooksEnabled.GetBool() {
		webhookProvider := &handler.WebHandler{
			EmptyStruct: func() handler.CObject {
				return &models.Webhook{}
			},
		}
		a.GET("/projects/:project/webhooks", webhookProvider.ReadAllWeb)
		a.PUT("/projects/:project/webhooks", webhookProvider.CreateWeb)
		a.DELETE("/projects/:project/webhooks/:webhook", webhookProvider.DeleteWeb)
		a.POST("/projects/:project/webhooks/:webhook", webhookProvider.UpdateWeb)
		a.GET("/webhooks/events", apiv1.GetAvailableWebhookEvents)
	}

	// Reactions
	reactionProvider := &handler.WebHandler{
		EmptyStruct: func() handler.CObject {
			return &models.Reaction{}
		},
	}
	a.GET("/:entitykind/:entityid/reactions", reactionProvider.ReadAllWeb)
	a.POST("/:entitykind/:entityid/reactions/delete", reactionProvider.DeleteWeb)
	a.PUT("/:entitykind/:entityid/reactions", reactionProvider.CreateWeb)

	// Project views
	projectViewProvider := &handler.WebHandler{
		EmptyStruct: func() handler.CObject {
			return &models.ProjectView{}
		},
	}
	a.GET("/projects/:project/views", projectViewProvider.ReadAllWeb)
	a.GET("/projects/:project/views/:view", projectViewProvider.ReadOneWeb)
	a.PUT("/projects/:project/views", projectViewProvider.CreateWeb)
	a.DELETE("/projects/:project/views/:view", projectViewProvider.DeleteWeb)
	a.POST("/projects/:project/views/:view", projectViewProvider.UpdateWeb)

	// Kanban Task Bucket Relation
	taskBucketProvider := &handler.WebHandler{
		EmptyStruct: func() handler.CObject {
			return &models.TaskBucket{}
		},
	}
	a.POST("/projects/:project/views/:view/buckets/:bucket/tasks", taskBucketProvider.UpdateWeb)

	admin := a.Group("/admin",
		RequireFeature(license.FeatureAdminPanel),
		RequireInstanceAdmin(),
	)
	adminProjectListHandler := &handler.WebHandler{
		EmptyStruct: func() handler.CObject {
			return &models.AdminProjectList{}
		},
	}
	adminUserListHandler := &handler.WebHandler{
		EmptyStruct: func() handler.CObject {
			return &adminapi.UserList{}
		},
	}
	admin.GET("/overview", adminapi.GetOverview)
	admin.GET("/users", adminUserListHandler.ReadAllWeb)
	admin.POST("/users", adminapi.CreateUser)
	admin.PATCH("/users/:id/admin", adminapi.PatchAdmin)
	admin.PATCH("/users/:id/status", adminapi.PatchStatus)
	admin.DELETE("/users/:id", adminapi.DeleteUser)
	admin.GET("/projects", adminProjectListHandler.ReadAllWeb)
	admin.PATCH("/projects/:id/owner", adminapi.PatchProjectOwner)

	// Plugin routes
	if config.PluginsEnabled.GetBool() {
		// Authenticated plugin routes
		authenticatedPluginGroup := a.Group("/plugins")

		// Unauthenticated plugin routes (with basic IP rate limiting)
		unauthenticatedPluginGroup := n.Group("/plugins")

		plugins.RegisterPluginRoutes(authenticatedPluginGroup, unauthenticatedPluginGroup)
	}
}

func registerMigrations(m *echo.Group) {
	// Todoist
	if config.MigrationTodoistEnable.GetBool() {
		todoistMigrationHandler := &migrationHandler.MigrationWeb{
			MigrationStruct: func() migration.OAuthMigrator {
				return &todoist.Migration{}
			},
		}
		todoistMigrationHandler.RegisterMigrator(m)
	}

	// Trello
	if config.MigrationTrelloEnable.GetBool() {
		trelloMigrationHandler := &migrationHandler.MigrationWeb{
			MigrationStruct: func() migration.OAuthMigrator {
				return &trello.Migration{}
			},
		}
		trelloMigrationHandler.RegisterMigrator(m)
	}

	// Microsoft Todo
	if config.MigrationMicrosoftTodoEnable.GetBool() {
		microsoftTodoMigrationHandler := &migrationHandler.MigrationWeb{
			MigrationStruct: func() migration.OAuthMigrator {
				return &microsofttodo.Migration{}
			},
		}
		microsoftTodoMigrationHandler.RegisterMigrator(m)
	}

	// Vikunja File Migrator
	vikunjaFileMigrationHandler := &migrationHandler.FileMigratorWeb{
		MigrationStruct: func() migration.FileMigrator {
			return &vikunja_file.FileMigrator{}
		},
	}
	vikunjaFileMigrationHandler.RegisterRoutes(m)

	// TickTick File Migrator
	tickTickFileMigrator := migrationHandler.FileMigratorWeb{
		MigrationStruct: func() migration.FileMigrator {
			return &ticktick.Migrator{}
		},
	}
	tickTickFileMigrator.RegisterRoutes(m)

	// WeKan File Migrator
	wekanFileMigrator := migrationHandler.FileMigratorWeb{
		MigrationStruct: func() migration.FileMigrator {
			return &wekan.Migrator{}
		},
	}
	wekanFileMigrator.RegisterRoutes(m)

	// CSV File Migrator (always enabled - generic import)
	csvFileMigrator := &csvmigrator.MigratorWeb{}
	csvFileMigrator.RegisterRoutes(m)
}

// Never the raw URI: share hashes ride in the path and reset/confirm tokens in the query.
func httpRequestLogger(httpLogger *slog.Logger) echo.MiddlewareFunc {
	return middleware.RequestLoggerWithConfig(middleware.RequestLoggerConfig{
		LogStatus:    true,
		LogMethod:    true,
		LogLatency:   true,
		LogRemoteIP:  true,
		LogUserAgent: true,
		HandleError:  true,
		LogValuesFunc: func(c *echo.Context, v middleware.RequestLoggerValues) error {
			route := c.Path()
			if asset, ok := c.Get(staticAssetLogPathKey).(string); ok && route == "" {
				route = asset
			}
			attrs := []slog.Attr{
				slog.String("remote_ip", v.RemoteIP),
				slog.String("method", v.Method),
				slog.String("route", route),
				slog.Int("status", v.Status),
				slog.Duration("latency", v.Latency),
				slog.String("user_agent", v.UserAgent),
				slog.String("auth", requestAuthKind(c)),
			}
			if v.Error != nil {
				attrs = append(attrs, slog.String("err", v.Error.Error()))
			}
			httpLogger.LogAttrs(context.Background(), httpLogLevel(v.Status), "", attrs...)
			return nil
		},
	})
}

// Lets operators tell browser sessions, API automation and MCP clients apart.
func requestAuthKind(c *echo.Context) string {
	if c.Path() == mcpmodule.RoutePrefix || mcpmodule.IsLoopback(c.Request().Context()) {
		return "mcp"
	}
	if c.Get("api_token") != nil {
		return "api_token"
	}
	if c.Get("userBasicAuth") != nil {
		return "caldav"
	}
	if token, ok := c.Get("user").(*jwt.Token); ok {
		if auth.IsUserToken(token) {
			return "session"
		}
		return "link_share"
	}
	return "none"
}

// Level by status so log.httplevel can filter successful requests out
// while keeping failed ones.
func httpLogLevel(status int) slog.Level {
	switch {
	case status >= 500:
		return slog.LevelError
	case status >= 400:
		return slog.LevelWarn
	default:
		return slog.LevelInfo
	}
}
