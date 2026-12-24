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
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"code.vikunja.io/veans/internal/auth"
	"code.vikunja.io/veans/internal/bootstrap"
	"code.vikunja.io/veans/internal/config"
)

func newInitCmd() *cobra.Command {
	opts := bootstrap.Options{Out: os.Stderr}
	cmd := &cobra.Command{
		Use:   "init",
		Short: "Provision a Vikunja bot user and write .veans.yml",
		Long: `Onboards veans into the current repository:

  1. Authenticate as you (--token, or username/password)
  2. Pick a Vikunja project and Kanban view
  3. Bootstrap canonical buckets (Todo / In Progress / In Review / Done / Scrapped)
  4. Create a 'bot-<repo>' user, share the project with it, mint its API token
  5. Store the bot's token in your keychain (or ~/.config/veans/credentials.yml)
  6. Write .veans.yml to the repository root

The token stored locally belongs to the bot, not to you — you can rotate or
revoke it at any time without affecting your own session.`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if opts.ConfigPath == "" {
				root, err := config.RepoRoot(cmd.Context())
				if err != nil {
					return err
				}
				opts.ConfigPath = filepath.Join(root, config.Filename)
			}
			opts.ClaudeCodeFlagSet = cmd.Flags().Changed("install-claude")
			p := auth.NewStdPrompter()
			opts.Prompter = p
			opts.Trust = defaultGate(p)
			res, err := bootstrap.Init(cmd.Context(), &opts)
			if err != nil {
				return err
			}
			printPostInitSummary(cmd.OutOrStdout(), res)
			return nil
		},
	}

	addLoginFlags(cmd, &opts.Login)
	cmd.Flags().StringVar(&opts.Server, "server", "", "Vikunja server URL")
	cmd.Flags().StringVar(&opts.BotUsername, "bot-username", "", "override the bot-<repo> default")
	cmd.Flags().Int64Var(&opts.ProjectID, "project", 0, "skip the interactive project picker")
	cmd.Flags().Int64Var(&opts.ViewID, "view", 0, "skip the interactive view picker")
	cmd.Flags().BoolVar(&opts.AutoApproveBuckets, "yes-buckets", false, "auto-approve canonical bucket bootstrap")
	cmd.Flags().BoolVar(&opts.SkipBucketBootstrap, "skip-buckets", false, "do not prompt or create buckets (assumes they exist)")
	cmd.Flags().StringVar(&opts.ConfigPath, "config", "", "where to write .veans.yml (defaults to the repo root)")
	cmd.Flags().BoolVar(&opts.InstallClaudeCode, "install-claude", false, "wire `veans prime` into .claude/settings.json (skip prompt)")
	cmd.Flags().BoolVar(&opts.NoHooks, "no-hooks", false, "don't offer to install the Claude Code hook; just print the snippet")

	return cmd
}

func printPostInitSummary(w io.Writer, res *bootstrap.Result) {
	fmt.Fprintf(w, "\nveans is ready. Bot user: %s\n", res.BotUser.Username)
	fmt.Fprintf(w, "Config:    %s\n", res.Config.Path())
	fmt.Fprintf(w, "Project:   #%d %s\n", res.Config.ProjectID, identOrFallback(res.Config.ProjectIdentifier))

	if res.InstallHook {
		return
	}
	fmt.Fprintf(w, `
To wire veans into Claude Code later, paste this snippet into %s:

  %s
`, bootstrap.ClaudeCodeSettingsRelPath, strings.ReplaceAll(bootstrap.ClaudeCodeHookSnippet(), "\n", "\n  "))
}

func identOrFallback(s string) string {
	if s == "" {
		return "(no identifier — task IDs render as #NN)"
	}
	return s
}
