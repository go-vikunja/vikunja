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
	"encoding/json"
	"strings"

	"github.com/spf13/cobra"

	"code.vikunja.io/veans/internal/client"
	"code.vikunja.io/veans/internal/output"
)

func newReferenceCmd() *cobra.Command {
	var taskIDArg int64
	var ref client.TaskReference
	var status client.TaskReferenceStatus
	cmd := &cobra.Command{
		Use:   "reference <PROJ-NN|#NN|NN> --url URL --title TITLE",
		Short: "Link an external item to a task, replacing all fields for the same URL",
		RunE: func(cmd *cobra.Command, args []string) error {
			if strings.TrimSpace(ref.URL) == "" || strings.TrimSpace(ref.Title) == "" {
				return output.New(output.CodeValidation, "--url and --title are required")
			}
			if strings.TrimSpace(status.Label) != "" {
				ref.Status = &status
			} else if status.Tone != "" {
				return output.New(output.CodeValidation, "--tone requires --status")
			}
			ctx := cmd.Context()
			rt, err := loadRuntime(ctx)
			if err != nil {
				return err
			}
			id, err := rt.taskID(ctx, args, taskIDArg)
			if err != nil {
				return err
			}
			saved, err := rt.client.UpsertTaskReference(ctx, id, &ref)
			if err != nil {
				return err
			}
			return json.NewEncoder(cmd.OutOrStdout()).Encode(saved)
		},
	}
	cmd.Args = addTaskIDFlag(cmd, &taskIDArg)
	flags := cmd.Flags()
	flags.StringVar(&ref.URL, "url", "", "HTTP or HTTPS URL of the external item")
	flags.StringVar(&ref.Title, "title", "", "display title")
	flags.StringVar(&ref.Provider, "provider", "", "external system, e.g. github")
	flags.StringVar(&ref.Kind, "kind", "", "item type, e.g. pull_request")
	flags.StringVar(&ref.MimeType, "mime-type", "", "media type for a file")
	flags.StringVar(&status.Label, "status", "", "external status, e.g. open or merged")
	flags.StringVar(&status.Tone, "tone", "", "status color (neutral, info, success, warning, danger)")
	return cmd
}
