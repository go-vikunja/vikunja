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

package cmd

import (
	"os"
	"os/signal"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The web server must shut down gracefully on SIGTERM, which is what docker stop and systemd send.
// Listening for SIGINT only let them kill the process after their grace period.
func TestWebServerShutsDownOnSIGTERM(t *testing.T) {
	// Checked first so an unfixed signal set fails here, before the SIGTERM below could reach the
	// process with its default (terminate) disposition and kill the test run.
	require.Contains(t, shutdownSignals, os.Signal(syscall.SIGTERM),
		"SIGTERM must be a shutdown signal so docker stop / systemd stop shut down gracefully")

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, shutdownSignals...)
	t.Cleanup(func() { signal.Stop(quit) })

	require.NoError(t, syscall.Kill(syscall.Getpid(), syscall.SIGTERM))

	select {
	case got := <-quit:
		assert.Equal(t, os.Signal(syscall.SIGTERM), got)
	case <-time.After(2 * time.Second):
		t.Fatal("SIGTERM was not delivered to the shutdown channel")
	}
}
