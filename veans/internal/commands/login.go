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
	"errors"
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"code.vikunja.io/veans/internal/auth"
	"code.vikunja.io/veans/internal/client"
	"code.vikunja.io/veans/internal/config"
	"code.vikunja.io/veans/internal/credentials"
	"code.vikunja.io/veans/internal/output"
	"code.vikunja.io/veans/internal/trust"
)

func newLoginCmd() *cobra.Command {
	var opts auth.LoginOptions
	cmd := &cobra.Command{
		Use:   "login",
		Short: "Mint a fresh API token for the bot user (rotation)",
		Long: `Re-authenticates as you (the bot's owner) and mints a new API token
for the bot configured in .veans.yml. The new token replaces the
existing one in the credential store.

The default flow is OAuth 2.0 Authorization Code + PKCE — veans opens
the authorize URL in your browser and catches the redirect. If the
browser runs on another machine, paste the URL it was redirected to
back into the terminal instead. Use
--token to paste in a personal API token, or --use-password (or
--username with --password) to force POST /login instead.

Use this after revoking the bot's token in Vikunja's UI, or any time
you want to rotate.`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			path, err := config.Find("")
			if err != nil {
				if errors.Is(err, config.ErrNotFound) {
					return output.Wrap(output.CodeNotConfigured, err,
						"no .veans.yml found — run `veans init` first")
				}
				return err
			}
			cfg, err := config.Load(path)
			if err != nil {
				return err
			}

			p := auth.NewStdPrompter()
			return runLogin(cmd.Context(), cfg, defaultGate(p), opts, p)
		},
	}
	addLoginFlags(cmd, &opts)
	return cmd
}

func addLoginFlags(cmd *cobra.Command, opts *auth.LoginOptions) {
	cmd.Flags().StringVar(&opts.Token, "token", "", "JWT or personal API token (skips OAuth/password; useful for SSO/OIDC instances)")
	cmd.Flags().BoolVar(&opts.UsePassword, "use-password", false, "use POST /login instead of the default OAuth flow; asks for a missing username or password")
	cmd.Flags().StringVar(&opts.Username, "username", "", "your Vikunja username (needs --password or --use-password)")
	cmd.Flags().StringVar(&opts.Password, "password", "", "your Vikunja password (needs --username or --use-password)")
	cmd.Flags().StringVar(&opts.TOTP, "totp", "", "TOTP code if your account requires 2FA")
}

func runLogin(ctx context.Context, cfg *config.Config, gate *trust.Gate, opts auth.LoginOptions, p auth.Prompter) error {
	// Before any credential leaves: the server comes from the repo.
	if err := gate.Check(cfg.Server); err != nil {
		return err
	}

	human := client.New(cfg.Server, "")
	tok, err := auth.AcquireHumanToken(ctx, human, opts, p, os.Stderr)
	if err != nil {
		return err
	}
	human.Token = tok

	botToken, err := human.MintBotToken(ctx, "veans (rotated)", cfg.Bot.UserID)
	if err != nil {
		return err
	}

	if err := credentials.Default().Set(cfg.Server, cfg.Bot.Username, botToken); err != nil {
		return err
	}

	fmt.Fprintf(os.Stderr, "Rotated token for %s on %s\n", cfg.Bot.Username, cfg.Server)
	return nil
}
