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

// Package credentials stores bot tokens; the human's token is never persisted.
package credentials

import (
	"errors"
	"fmt"
	"io"
	"os"
)

var ChainStderr io.Writer = os.Stderr

var ErrNotFound = errors.New("credential not found")

type Store interface {
	Get(server, account string) (string, error)
	Set(server, account, token string) error
	Name() string
}

type Chain struct {
	Backends []Store
}

func (c *Chain) Name() string { return "chain" }

func (c *Chain) Get(server, account string) (string, error) {
	var lastErr error
	for _, b := range c.Backends {
		tok, err := b.Get(server, account)
		if err == nil {
			return tok, nil
		}
		if !errors.Is(err, ErrNotFound) {
			lastErr = fmt.Errorf("%s: %w", b.Name(), err)
		}
	}
	if lastErr != nil {
		return "", lastErr
	}
	return "", ErrNotFound
}

// Set warns when it falls through: a stale entry in the failed backend still wins on Get.
func (c *Chain) Set(server, account, token string) error {
	var (
		failedName string
		failedErr  error
	)
	for _, b := range c.Backends {
		err := b.Set(server, account, token)
		if errors.Is(err, errReadOnly) {
			continue
		}
		if err != nil {
			failedName, failedErr = b.Name(), err
			continue
		}
		if failedErr != nil {
			fmt.Fprintf(ChainStderr,
				"veans: credential store: %s rejected write (%v); falling back to %s\n",
				failedName, failedErr, b.Name())
		}
		return nil
	}
	if failedErr != nil {
		return fmt.Errorf("%s: %w", failedName, failedErr)
	}
	return errors.New("no writable backend available")
}

var errReadOnly = errors.New("read-only backend")

// VEANS_NO_KEYRING drops the keychain, e.g. for a HOME without one, where macOS
// prompts to reset the login keychain on every access.
func Default() *Chain {
	var backends []Store
	if os.Getenv("VEANS_NO_KEYRING") == "" {
		backends = append(backends, NewKeyringBackend())
	}
	return &Chain{Backends: append(backends, NewEnvBackend(), NewFileBackend(""))}
}
