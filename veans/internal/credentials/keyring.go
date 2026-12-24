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

package credentials

import "github.com/zalando/go-keyring"

const service = "veans"

type KeyringBackend struct{}

func NewKeyringBackend() *KeyringBackend { return &KeyringBackend{} }
func (*KeyringBackend) Name() string     { return "keyring" }

func (*KeyringBackend) Get(server, account string) (string, error) {
	tok, err := keyring.Get(service, key(server, account))
	if err != nil {
		// A missing keychain daemon must not stop the fallthrough to the file backend.
		return "", ErrNotFound
	}
	return tok, nil
}

func (*KeyringBackend) Set(server, account, token string) error {
	return keyring.Set(service, key(server, account), token)
}

func key(server, account string) string {
	return server + "::" + account
}
