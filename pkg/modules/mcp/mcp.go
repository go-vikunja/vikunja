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

// Package mcp derives MCP tools from the v2 OpenAPI document and dispatches them through REST handlers.
package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sync"

	"code.vikunja.io/api/pkg/log"
	"code.vikunja.io/api/pkg/models"
	"code.vikunja.io/api/pkg/modules/auth/oauth2server"
	"code.vikunja.io/api/pkg/modules/humabridge"
	apiv2 "code.vikunja.io/api/pkg/routes/api/v2"
	"code.vikunja.io/api/pkg/version"

	"github.com/danielgtaylor/huma/v2"
	"github.com/labstack/echo/v5"
	"github.com/modelcontextprotocol/go-sdk/extensions/skills"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const (
	routeSuffix = "/mcp"
	RoutePrefix = apiv2.GroupPrefix + routeSuffix
)

const (
	maxRequestBytes       = 4 << 20
	maxMessagesPerRequest = 20
)

type toolset struct {
	index  map[string]*tool
	order  []*tool
	skills []*skill
}

type Module struct {
	api       huma.API
	tools     func() *toolset
	authorize func(token *models.APIToken, path, method string) bool

	streamable  http.Handler
	origin      *http.CrossOriginProtection
	allowOrigin func(origin string) bool
}

// Tools are built on first use from api's operations, so apiv2.RegisterAll must have run by then — AutoPatch adds its PATCH ops there.
// allowOrigin (nil trusts none) admits the wildcard-port origins Vikunja's CORS config allows and the stdlib check does not.
func New(api huma.API, allowOrigin func(origin string) bool) *Module {
	m := &Module{
		api: api,
		tools: sync.OnceValue(func() *toolset {
			index, order, err := buildTools(api.OpenAPI(), apiv2.GroupPrefix)
			if err != nil {
				panic(err)
			}
			loaded, err := loadSkills()
			if err != nil {
				panic(err)
			}
			return &toolset{index: index, order: order, skills: loaded}
		}),
		authorize:   (*models.APIToken).CanUseRoute,
		origin:      http.NewCrossOriginProtection(),
		allowOrigin: allowOrigin,
	}
	m.streamable = m.newStreamableHandler()
	return m
}

// MustBuildTools makes a broken tool spec fail at startup instead of on the first MCP request.
func (m *Module) MustBuildTools() {
	m.tools()
}

func (m *Module) Register(group *echo.Group) {
	group.POST(routeSuffix, m.handler)
}

func (m *Module) newServerForRequest(req *http.Request) *mcp.Server {
	token := tokenFrom(humabridge.EchoContextFrom(req.Context()))
	visibleSkills := m.skillsAuthorizedBy(token)
	opts := &mcp.ServerOptions{Instructions: serverInstructions}
	if len(visibleSkills) > 0 {
		opts.Capabilities = &mcp.ServerCapabilities{}
		opts.Capabilities.AddExtension(skills.ExtensionID, nil)
	}
	srv := mcp.NewServer(&mcp.Implementation{
		Name:    "vikunja",
		Version: version.Version,
	}, opts)
	catalog := m.addToolsAuthorizedBy(srv, token)
	srv.AddReceivingMiddleware(catalogCallHint(catalog))
	if len(visibleSkills) > 0 {
		installSkills(srv, visibleSkills)
	}
	return srv
}

func tokenFrom(ec *echo.Context) *models.APIToken {
	if ec == nil {
		return nil
	}
	token, _ := ec.Get("api_token").(*models.APIToken)
	return token
}

func (m *Module) addToolsAuthorizedBy(srv *mcp.Server, token *models.APIToken) (catalog []*tool) {
	takesFilter := false
	direct := map[string]bool{}
	for _, t := range m.tools().order {
		if !m.authorized(t, token) {
			continue
		}
		takesFilter = takesFilter || t.spec.takesFilter()
		if !t.typed {
			catalog = append(catalog, t)
			continue
		}
		direct[t.name] = true
		srv.AddTool(&mcp.Tool{
			Name:        t.name,
			Description: t.description,
			InputSchema: t.spec.schema,
		}, m.rawToolHandler(t.name))
	}
	m.installCatalogTools(srv, catalog, direct)
	if takesFilter {
		installDocs(srv)
	}
	return catalog
}

func (m *Module) rawToolHandler(name string) mcp.ToolHandler {
	return func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		result, err := m.callTool(ctx, name, req.Params.Arguments)
		if err != nil {
			//nolint:nilerr // Domain errors use MCP tool results.
			return &mcp.CallToolResult{
				IsError: true,
				Content: []mcp.Content{&mcp.TextContent{Text: err.Error()}},
			}, nil
		}
		body, err := json.Marshal(result)
		if err != nil {
			return nil, fmt.Errorf("mcp: marshal %s result: %w", name, err)
		}
		res := &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: string(body)}}}
		if _, isObject := result.(map[string]any); isObject {
			res.StructuredContent = result
		}
		return res, nil
	}
}

// Stateless builds a server per request, so tools/list is filtered by the caller's token; localhost protection would reject deployments behind a loopback reverse proxy.
func (m *Module) newStreamableHandler() http.Handler {
	return mcp.NewStreamableHTTPHandler(m.newServerForRequest, &mcp.StreamableHTTPOptions{
		Stateless:                  true,
		DisableLocalhostProtection: true,
	})
}

// handler rejects JWTs, which bypass API-token route scopes.
func (m *Module) handler(c *echo.Context) error {
	req := c.Request()
	// MCP is not a browser transport; the origin is checked before the body is read, after the token middleware has authenticated.
	if err := m.origin.Check(req); err != nil && !m.originIsTrustedByCORS(req) {
		return echo.NewHTTPError(http.StatusForbidden, err.Error())
	}
	tokenAny := c.Get("api_token")
	if tokenAny == nil {
		return echo.NewHTTPError(http.StatusUnauthorized, "MCP requires an API token")
	}
	token, ok := tokenAny.(*models.APIToken)
	if !ok || token == nil {
		log.Errorf("[mcp] api_token has unexpected type %T", tokenAny)
		return echo.NewHTTPError(http.StatusInternalServerError, "invalid token in context")
	}
	if !token.HasMCPAccess() {
		setChallenge(c.Response().Header(), errInsufficientScope)
		return echo.NewHTTPError(http.StatusForbidden, "token does not have mcp:access scope")
	}
	if token.OAuthResource != "" && !oauth2server.SameResource(token.OAuthResource, m.ResourceURL()) {
		return echo.NewHTTPError(http.StatusUnauthorized, "token was issued for a different resource")
	}
	if proceed, err := limitRequestBody(c, req); !proceed {
		return err
	}
	http.StripPrefix(RoutePrefix, m.streamable).ServeHTTP(c.Response(), req)
	return nil
}

func (m *Module) originIsTrustedByCORS(req *http.Request) bool {
	origin := req.Header.Get("Origin")
	return origin != "" && m.allowOrigin != nil && m.allowOrigin(origin)
}

// Written instead of returned: error_handler.go rewrites a returned 413 into the generic "file is too large" error.
func limitRequestBody(c *echo.Context, req *http.Request) (proceed bool, err error) {
	req.Body = http.MaxBytesReader(c.Response(), req.Body, maxRequestBytes)
	body, err := io.ReadAll(req.Body)
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			return false, c.JSON(http.StatusRequestEntityTooLarge, map[string]string{
				"message": fmt.Sprintf("MCP request body must not exceed %d bytes", maxRequestBytes),
			})
		}
		return false, echo.NewHTTPError(http.StatusBadRequest, "could not read request body")
	}
	if count, isBatch := countBatchMessages(body); isBatch && count > maxMessagesPerRequest {
		return false, echo.NewHTTPError(http.StatusBadRequest, fmt.Sprintf("MCP requests are limited to %d batched messages", maxMessagesPerRequest))
	}
	req.Body = io.NopCloser(bytes.NewReader(body))
	req.ContentLength = int64(len(body))
	return true, nil
}
func countBatchMessages(body []byte) (count int, isBatch bool) {
	dec := json.NewDecoder(bytes.NewReader(body))
	tok, err := dec.Token()
	if err != nil {
		return 0, false
	}
	if delim, ok := tok.(json.Delim); !ok || delim != '[' {
		return 0, false
	}
	for dec.More() {
		count++
		if count > maxMessagesPerRequest {
			return count, true
		}
		var msg json.RawMessage
		if err := dec.Decode(&msg); err != nil {
			return 0, false
		}
	}
	return count, true
}
