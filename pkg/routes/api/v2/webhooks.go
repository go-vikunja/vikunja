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
	"fmt"
	"net/http"

	"code.vikunja.io/api/pkg/config"
	"code.vikunja.io/api/pkg/models"
	"code.vikunja.io/api/pkg/web/handler"

	"github.com/danielgtaylor/huma/v2"
)

// models.Webhook.ReadAll returns []*models.Webhook, so that's the element type.
type webhookListBody struct {
	Body Paginated[*models.Webhook]
}

type webhookUpdate struct {
	// Older clients send the complete webhook, including immutable fields.
	_          struct{} `json:"-" additionalProperties:"true"`
	Events     []string `json:"events" valid:"required" doc:"The webhook events to subscribe to."`
	IsDisabled *bool    `json:"is_disabled,omitempty" doc:"Omit to preserve the disabled state. Explicitly enabling a disabled webhook transfers it to the acting user."`
	// Declared only so typed clients written against the full webhook keep compiling.
	TargetURL         string `json:"target_url,omitempty" doc:"Ignored. The target URL cannot be changed."`
	Secret            string `json:"secret,omitempty" writeOnly:"true" doc:"Ignored. The secret cannot be changed."`
	BasicAuthUser     string `json:"basic_auth_user,omitempty" writeOnly:"true" doc:"Ignored. The basic auth user cannot be changed."`
	BasicAuthPassword string `json:"basic_auth_password,omitempty" writeOnly:"true" doc:"Ignored. The basic auth password cannot be changed."`
}

// RegisterWebhookRoutes wires the nested project-webhook CRUD onto the Huma API.
// Project webhooks are gated by the webhooks.enabled config flag; the check runs
// here (not at init()) because RegisterAll fires after config is loaded. There is
// deliberately no ReadOne — webhooks carry secrets, so v1 never exposed a
// single-fetch route and v2 keeps that. Without a GET-one, AutoPatch synthesises
// no PATCH for this resource, so update is PUT only.
func RegisterWebhookRoutes(api huma.API) {
	if !config.WebhooksEnabled.GetBool() {
		return
	}

	tags := []string{"webhooks"}

	Register(api, huma.Operation{
		OperationID: "webhooks-list",
		Summary:     "List a project's webhooks",
		Description: "Returns the webhook targets configured for the given project, paginated. Requires write access to the project, because target URLs often carry the receiver's credential. Secret and basic-auth credentials are never included.",
		Method:      http.MethodGet,
		Path:        "/projects/{project}/webhooks",
		Tags:        tags,
	}, webhooksList)

	Register(api, huma.Operation{
		OperationID: "webhooks-create",
		Summary:     "Create a webhook target in a project",
		Description: "Creates a webhook target that receives POST requests about the subscribed events of the given project. The parent project is taken from the URL, not the body. Requires write access to the project. The secret and basic-auth credentials are write-only and not returned in the response.",
		Method:      http.MethodPost,
		Path:        "/projects/{project}/webhooks",
		Tags:        tags,
	}, webhooksCreate)

	Register(api, huma.Operation{
		OperationID: "webhooks-update",
		Summary:     "Update a webhook target",
		Description: "Changes the subscribed events and optionally is_disabled. Omitting is_disabled preserves its state. Explicitly enabling a disabled webhook transfers it to the acting user. The target URL and credentials remain unchanged. The webhook must belong to the project in the path, and write access to that project is required.",
		Method:      http.MethodPut,
		Path:        "/projects/{project}/webhooks/{webhook}",
		Tags:        tags,
	}, webhooksUpdate)

	Register(api, huma.Operation{
		OperationID: "webhooks-delete",
		Summary:     "Delete a webhook target",
		Description: "Deletes a webhook target. The webhook must belong to the project in the path, and write access to that project is required.",
		Method:      http.MethodDelete,
		Path:        "/projects/{project}/webhooks/{webhook}",
		Tags:        tags,
	}, webhooksDelete)
}

func init() { AddRouteRegistrar(RegisterWebhookRoutes) }

func webhooksList(ctx context.Context, in *struct {
	ProjectID int64 `path:"project"`
	ListParams
}) (*webhookListBody, error) {
	a, err := authFromCtx(ctx)
	if err != nil {
		return nil, err
	}
	result, _, total, err := handler.DoReadAll(ctx, &models.Webhook{ProjectID: in.ProjectID}, a, in.Q, in.Page, in.PerPage)
	if err != nil {
		return nil, translateDomainError(err)
	}
	items, ok := result.([]*models.Webhook)
	if !ok {
		return nil, fmt.Errorf("webhooks.ReadAll returned unexpected type %T (expected []*models.Webhook)", result)
	}
	return &webhookListBody{Body: NewPaginated(items, total, in.Page, in.PerPage)}, nil
}

func webhooksCreate(ctx context.Context, in *struct {
	ProjectID int64 `path:"project"`
	Body      models.Webhook
}) (*singleBody[models.Webhook], error) {
	a, err := authFromCtx(ctx)
	if err != nil {
		return nil, err
	}
	in.Body.ProjectID = in.ProjectID // URL wins over body
	in.Body.UserID = 0
	if err := handler.DoCreate(ctx, &in.Body, a); err != nil {
		return nil, translateDomainError(err)
	}
	return &singleBody[models.Webhook]{Body: &in.Body}, nil
}

func webhooksUpdate(ctx context.Context, in *struct {
	ProjectID int64 `path:"project"`
	ID        int64 `path:"webhook"`
	Body      webhookUpdate
}) (*singleBody[models.Webhook], error) {
	a, err := authFromCtx(ctx)
	if err != nil {
		return nil, err
	}
	webhook := &models.Webhook{
		ID:          in.ID,
		ProjectID:   in.ProjectID,
		Events:      in.Body.Events,
		SetDisabled: in.Body.IsDisabled,
	}
	if err := handler.DoUpdate(ctx, webhook, a); err != nil {
		return nil, translateDomainError(err)
	}
	return &singleBody[models.Webhook]{Body: webhook}, nil
}

func webhooksDelete(ctx context.Context, in *struct {
	ProjectID int64 `path:"project"`
	ID        int64 `path:"webhook"`
}) (*emptyBody, error) {
	a, err := authFromCtx(ctx)
	if err != nil {
		return nil, err
	}
	if err := handler.DoDelete(ctx, &models.Webhook{ID: in.ID, ProjectID: in.ProjectID}, a); err != nil {
		return nil, translateDomainError(err)
	}
	return &emptyBody{}, nil
}
