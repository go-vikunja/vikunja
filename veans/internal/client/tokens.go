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
	"time"

	"code.vikunja.io/veans/internal/output"
)

// MintBotToken returns a new API token for the bot, limited to the scopes
// veans needs. Only the bot's owner can do this.
func (c *Client) MintBotToken(ctx context.Context, title string, botID int64) (string, error) {
	routes, err := c.Routes(ctx)
	if err != nil {
		return "", output.Wrap(output.CodeUnknown, err, "fetch /routes: %v", err)
	}
	perms := PermissionsForBot(routes)
	if len(perms) == 0 {
		return "", output.New(output.CodeUnknown, "no API token permissions available — Vikunja /routes returned no matching groups")
	}
	var minted APIToken
	if err := c.Do(ctx, "POST", "/tokens", nil, &APIToken{
		Title:       title,
		Permissions: perms,
		// The server has no "never" and requires a date.
		ExpiresAt: time.Date(9999, time.December, 31, 0, 0, 0, 0, time.UTC),
		OwnerID:   botID,
	}, &minted); err != nil {
		return "", err
	}
	if minted.Token == "" {
		return "", output.New(output.CodeUnknown, "POST /tokens did not return a token plaintext")
	}
	return minted.Token, nil
}
