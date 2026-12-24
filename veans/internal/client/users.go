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

package client

import (
	"context"
	"errors"

	"code.vikunja.io/veans/internal/output"
)

// A server without /user/bots answers 404, surfaced as BOT_USERS_UNAVAILABLE.
func (c *Client) CreateBotUser(ctx context.Context, username, name string) (*BotUser, error) {
	var out BotUser
	err := c.Do(ctx, "POST", "/user/bots", nil, &BotUserCreate{Username: username, Name: name}, &out)
	if err != nil {
		var oe *output.Error
		if errors.As(err, &oe) && oe.Code == output.CodeNotFound {
			return nil, output.Wrap(output.CodeBotUsersUnavailable, err,
				"this Vikunja instance does not expose /user/bots — upgrade to a newer version")
		}
		return nil, err
	}
	return &out, nil
}

func (c *Client) ListBotUsers(ctx context.Context) ([]*BotUser, error) {
	return doListAll[*BotUser](ctx, c, "/user/bots", nil)
}

// FindMyBotByUsername returns nil if the caller owns no bot of that name.
func (c *Client) FindMyBotByUsername(ctx context.Context, username string) (*BotUser, error) {
	bots, err := c.ListBotUsers(ctx)
	if err != nil {
		return nil, err
	}
	for _, b := range bots {
		if b.Username == username {
			return b, nil
		}
	}
	return nil, nil
}
