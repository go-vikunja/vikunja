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

package commands

import (
	"context"
	"strings"

	"code.vikunja.io/veans/internal/client"
)

// Keeps the agent's labels apart from the user's own.
const labelNamespace = "veans:"

func normalizeLabelTitle(raw string) string {
	t := strings.TrimSpace(raw)
	if t == "" {
		return ""
	}
	if strings.HasPrefix(t, labelNamespace) {
		return t
	}
	return labelNamespace + t
}

// Labels are per user, so this only sees those visible to the bot.
func getOrCreateLabelByTitle(ctx context.Context, c *client.Client, title string) (*client.Label, error) {
	existing, err := c.ListLabels(ctx, title)
	if err != nil {
		return nil, err
	}
	for _, l := range existing {
		if l.Title == title {
			return l, nil
		}
	}
	created, err := c.CreateLabel(ctx, &client.Label{Title: title})
	if err != nil {
		return nil, err
	}
	return created, nil
}

// attachLabels records one step per label, named stepPrefix plus the title.
func attachLabels(ctx context.Context, rt *runtime, taskID int64, labels []string, stepPrefix string, progress *steps) error {
	for _, raw := range labels {
		title := normalizeLabelTitle(raw)
		step := stepPrefix + title
		l, err := getOrCreateLabelByTitle(ctx, rt.client, title)
		if err != nil {
			return progress.fail(step, err)
		}
		if err := rt.client.AddLabelToTask(ctx, taskID, l.ID); err != nil {
			return progress.fail(step, err)
		}
		progress.done(step)
	}
	return nil
}

func findLabelOnTask(t *client.Task, title string) *client.Label {
	for _, l := range t.Labels {
		if l.Title == title {
			return l
		}
	}
	return nil
}
