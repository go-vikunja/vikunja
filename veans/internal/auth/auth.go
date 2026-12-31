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

// Package auth obtains the human's transient token for init and login.
package auth

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/muesli/cancelreader"
	"golang.org/x/term"

	"code.vikunja.io/veans/internal/client"
	"code.vikunja.io/veans/internal/output"
)

type Prompter interface {
	ReadLine(prompt string) (string, error)
	// ReadLineContext returns ctx.Err() once ctx is done, leaving unread
	// input for the next prompt, and io.EOF when stdin is exhausted.
	ReadLineContext(ctx context.Context, prompt string) (string, error)
	ReadPassword(prompt string) (string, error)
}

// The bufio.Reader is shared: one per call would read ahead and starve later prompts.
type StdPrompter struct {
	stdin *bufio.Reader
}

func NewStdPrompter() *StdPrompter {
	return &StdPrompter{stdin: bufio.NewReader(os.Stdin)}
}

func (p *StdPrompter) ReadLine(prompt string) (string, error) {
	line, err := p.ReadLineContext(context.Background(), prompt)
	if errors.Is(err, io.EOF) {
		return "", nil
	}
	return line, err
}

func (p *StdPrompter) ReadLineContext(ctx context.Context, prompt string) (string, error) {
	if _, err := fmt.Fprint(os.Stderr, prompt); err != nil {
		return "", err
	}
	if p.stdin.Buffered() == 0 && ctx.Done() != nil {
		if err := waitForStdin(ctx); err != nil {
			return "", err
		}
	}
	line, err := p.stdin.ReadString('\n')
	if err != nil && (!errors.Is(err, io.EOF) || line == "") {
		return "", err
	}
	return strings.TrimRight(line, "\r\n"), nil
}

// waitForStdin blocks until stdin is readable without consuming any of it,
// so an abandoned read can't swallow the next prompt's (or the picker's) input.
func waitForStdin(ctx context.Context) error {
	r, err := cancelreader.NewReader(os.Stdin)
	if err != nil {
		// Regular files can't be polled, but reading them never blocks.
		return nil //nolint:nilerr
	}
	defer r.Close()
	stop := context.AfterFunc(ctx, func() { r.Cancel() })
	defer stop()
	if _, err := r.Read(nil); err != nil {
		if errors.Is(err, cancelreader.ErrCanceled) {
			return ctx.Err()
		}
		return err
	}
	return nil
}

func (p *StdPrompter) ReadPassword(prompt string) (string, error) {
	if _, err := fmt.Fprint(os.Stderr, prompt); err != nil {
		return "", err
	}
	if term.IsTerminal(int(os.Stdin.Fd())) {
		buf, err := term.ReadPassword(int(os.Stdin.Fd()))
		fmt.Fprintln(os.Stderr)
		if err != nil {
			return "", err
		}
		return string(buf), nil
	}
	// Non-TTY (CI, scripted test) — read a plain line.
	return p.ReadLine("")
}

type LoginOptions struct {
	Token       string
	UsePassword bool
	// With Username and Password set, /login is used even without UsePassword.
	Username string
	Password string
	TOTP     string
}

func AcquireHumanToken(ctx context.Context, c *client.Client, opts LoginOptions, p Prompter, w io.Writer) (string, error) {
	if opts.Token != "" {
		return opts.Token, nil
	}

	usePassword := opts.UsePassword || (opts.Username != "" && opts.Password != "")
	if usePassword {
		return loginWithPassword(ctx, c, opts, p)
	}

	return runOAuthFlow(ctx, c, p, w)
}

func loginWithPassword(ctx context.Context, c *client.Client, opts LoginOptions, p Prompter) (string, error) {
	if opts.Username == "" {
		u, err := p.ReadLine("Vikunja username: ")
		if err != nil {
			return "", output.Wrap(output.CodeAuth, err, "read username: %v", err)
		}
		opts.Username = strings.TrimSpace(u)
	}
	if opts.Password == "" {
		pw, err := p.ReadPassword("Vikunja password: ")
		if err != nil {
			return "", output.Wrap(output.CodeAuth, err, "read password: %v", err)
		}
		opts.Password = pw
	}
	if opts.Username == "" || opts.Password == "" {
		return "", output.New(output.CodeAuth, "username and password are required for password login")
	}
	resp, err := c.Login(ctx, &client.LoginRequest{
		Username:     opts.Username,
		Password:     opts.Password,
		TOTPPasscode: opts.TOTP,
		LongToken:    true,
	})
	if err != nil {
		return "", err
	}
	if resp.Token == "" {
		return "", output.New(output.CodeAuth, "login returned empty token")
	}
	return resp.Token, nil
}
