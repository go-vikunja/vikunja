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
	"encoding/json"
	"fmt"
	"time"

	"code.vikunja.io/api/pkg/config"
	"code.vikunja.io/api/pkg/utils"
	"code.vikunja.io/api/pkg/web"
	"code.vikunja.io/api/pkg/web/handler"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/conditional"
)

// Paginated is the standard list-response envelope for every /api/v2 list operation.
type Paginated[T any] struct {
	Items      []T   `json:"items"`
	Total      int64 `json:"total"`
	Page       int   `json:"page"`
	PerPage    int   `json:"per_page"`
	TotalPages int64 `json:"total_pages"`
}

// NewPaginated builds a Paginated envelope. Nil items become an empty
// slice so the JSON response is [] rather than null.
func NewPaginated[T any](items []T, total int64, page, perPage int) Paginated[T] {
	if items == nil {
		items = []T{}
	}
	var totalPages int64
	if perPage > 0 {
		totalPages = (total + int64(perPage) - 1) / int64(perPage)
	}
	return Paginated[T]{
		Items:      items,
		Total:      total,
		Page:       page,
		PerPage:    perPage,
		TotalPages: totalPages,
	}
}

type listBody[T any] struct {
	Body Paginated[T]
}

// listAll expects obj.ReadAll to return a []T.
func listAll[T any](ctx context.Context, obj handler.CObject, a web.Auth, p ListParams) (*listBody[T], error) {
	result, _, total, err := handler.DoReadAll(ctx, obj, a, p.Q, p.Page, p.PerPage)
	if err != nil {
		return nil, err
	}
	items, ok := result.([]T)
	if !ok {
		return nil, fmt.Errorf("%T.ReadAll returned unexpected type %T (expected %T)", obj, result, items)
	}
	return &listBody[T]{Body: NewPaginated(items, total, p.Page, p.PerPage)}, nil
}

// PageParams carries the (page, per_page) query shape for list operations without search.
// per_page has no schema default or maximum: both come from service.maxitemsperpage in Resolve.
type PageParams struct {
	Page    int `query:"page"     default:"1" minimum:"1" doc:"1-based page number."`
	PerPage int `query:"per_page" minimum:"1" doc:"Items per page. Defaults to the instance's configured maximum (service.maxitemsperpage, reported as max_items_per_page by /info) and is silently capped at it; asking for more is not an error."`
}

// ListParams carries the standard (page, per_page, q) query shape for list operations.
type ListParams struct {
	PageParams
	Q string `query:"q" doc:"Search query; filters the list to items matching this string."`
}

// A signature drift would make Huma silently stop applying the cap.
var _ huma.Resolver = (*PageParams)(nil)

// Resolve defaults and caps per_page to service.maxitemsperpage, like /api/v1.
func (l *PageParams) Resolve(huma.Context) []error {
	maxItems := config.ServiceMaxItemsPerPage.GetInt()
	if l.PerPage <= 0 || l.PerPage > maxItems {
		l.PerPage = maxItems
	}
	return nil
}

// singleBody is the create/update response envelope (no ETag).
type singleBody[T any] struct {
	Body *T
}

// singleReadBody is the read response envelope; carries ETag for If-None-Match.
type singleReadBody[T any] struct {
	ETag string `header:"ETag"`
	Body *T
}

// body must carry the caller's max_permission so a share/role change invalidates the cache.
func conditionalReadResponse[T any](p *conditional.Params, body *T, modified time.Time) (*singleReadBody[T], error) {
	encoded, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}
	e := utils.ETag(encoded)
	if p.HasConditionalParams() {
		if err := p.PreconditionFailed(e, modified); err != nil {
			return nil, err
		}
	}
	return &singleReadBody[T]{ETag: `"` + e + `"`, Body: body}, nil
}

// emptyBody marks delete / no-content operations.
type emptyBody struct{}

// Without it, Huma documents a binary body as a base64 string in JSON.
func binaryResponse(description string, contentTypes ...string) *huma.Response {
	content := make(map[string]*huma.MediaType, len(contentTypes))
	for _, contentType := range contentTypes {
		content[contentType] = &huma.MediaType{
			Schema: &huma.Schema{
				Type:   huma.TypeString,
				Format: "binary",
			},
		}
	}
	return &huma.Response{
		Description: description,
		Content:     content,
	}
}

// AccessRemovalParams carries the cleanup options for operations that revoke project access.
type AccessRemovalParams struct {
	DeleteWebhooks   bool `query:"delete_webhooks" default:"true" doc:"Delete the webhooks owned by users who lose access. Set to false to keep them: they transfer to you with the same destination if you can write to the project; otherwise they are disabled. Your own webhooks are deleted if you lose access."`
	RevokeLinkShares bool `query:"revoke_link_shares" doc:"Delete the link shares created by users who lose access. By default they keep working."`
}
