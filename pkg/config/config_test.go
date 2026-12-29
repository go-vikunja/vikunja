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

package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// initConfigFromYAML runs InitConfig against a config file in a temporary directory.
// cors.enable is turned off because InitConfig aborts when it is on without a publicurl.
func initConfigFromYAML(t *testing.T, config string) {
	t.Helper()

	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "config.yml"), []byte("cors:\n  enable: false\n"+config), 0600))

	cwd, err := os.Getwd()
	require.NoError(t, err)
	require.NoError(t, os.Chdir(dir))
	t.Cleanup(func() {
		require.NoError(t, os.Chdir(cwd))
		viper.Reset()
	})

	viper.Reset()
	InitConfig()
}

func TestAdditionalLinkProtocols(t *testing.T) {
	const env = "VIKUNJA_SERVICE_ADDITIONALLINKPROTOCOLS"
	const yaml = "service:\n  additionallinkprotocols: [Codex, true, 123, null, custom-app]\n"

	t.Run("defaults to an empty list", func(t *testing.T) {
		t.Setenv(env, "")
		initConfigFromYAML(t, "")
		assert.Equal(t, []string{}, GetAdditionalLinkProtocols())
	})
	t.Run("reads only string values from YAML", func(t *testing.T) {
		t.Setenv(env, "")
		initConfigFromYAML(t, yaml)
		assert.Equal(t, []string{"Codex", "custom-app"}, GetAdditionalLinkProtocols())
	})
	t.Run("overrides YAML with space-separated environment values", func(t *testing.T) {
		t.Setenv(env, "vscode custom-app")
		initConfigFromYAML(t, yaml)
		assert.Equal(t, []string{"vscode", "custom-app"}, GetAdditionalLinkProtocols())
	})
}

func TestServiceSecret(t *testing.T) {
	t.Run("service.jwtsecret is migrated to service.secret", func(t *testing.T) {
		initConfigFromYAML(t, "service:\n  jwtsecret: legacy-secret\n")

		assert.Equal(t, "legacy-secret", ServiceSecret.GetString())
	})
	t.Run("service.jwtsecret is migrated from the environment", func(t *testing.T) {
		t.Setenv("VIKUNJA_SERVICE_JWTSECRET", "legacy-env-secret")
		initConfigFromYAML(t, "")

		assert.Equal(t, "legacy-env-secret", ServiceSecret.GetString())
	})
	t.Run("service.secret wins over service.jwtsecret", func(t *testing.T) {
		initConfigFromYAML(t, "service:\n  secret: new-secret\n  jwtsecret: legacy-secret\n")

		assert.Equal(t, "new-secret", ServiceSecret.GetString())
	})
	t.Run("a secret is generated when none is configured", func(t *testing.T) {
		initConfigFromYAML(t, "")

		assert.Len(t, ServiceSecret.GetString(), 64)
	})
	t.Run("InitDefaultConfig generates a secret on its own", func(t *testing.T) {
		viper.Reset()
		t.Cleanup(viper.Reset)
		InitDefaultConfig()

		assert.Len(t, ServiceSecret.GetString(), 64)
	})
}

func TestLogLevelDefaults(t *testing.T) {
	t.Run("category levels inherit log.level", func(t *testing.T) {
		initConfigFromYAML(t, "log:\n  level: WARNING\n")

		assert.Equal(t, "WARNING", LogDatabaseLevel.GetString())
		assert.Equal(t, "WARNING", LogHTTPLevel.GetString())
		assert.Equal(t, "WARNING", LogEventsLevel.GetString())
		assert.Equal(t, "WARNING", LogMailLevel.GetString())
	})
	t.Run("explicit category level wins", func(t *testing.T) {
		initConfigFromYAML(t, "log:\n  level: WARNING\n  httplevel: DEBUG\n")

		assert.Equal(t, "DEBUG", LogHTTPLevel.GetString())
		assert.Equal(t, "WARNING", LogDatabaseLevel.GetString())
	})
	t.Run("category level from the environment wins", func(t *testing.T) {
		t.Setenv("VIKUNJA_LOG_HTTPLEVEL", "ERROR")
		initConfigFromYAML(t, "log:\n  level: WARNING\n")

		assert.Equal(t, "ERROR", LogHTTPLevel.GetString())
	})
}

func TestGetRootpathLocation(t *testing.T) {
	// The function should return the current working directory
	expected, err := os.Getwd()
	require.NoError(t, err)

	result := getRootpathLocation()
	assert.Equal(t, expected, result)
}

func TestResolvePath(t *testing.T) {
	// Save and restore rootpath
	original := ServiceRootpath.GetString()
	defer ServiceRootpath.Set(original)
	ServiceRootpath.Set("/var/lib/vikunja")

	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "absolute path returned as-is",
			input:    "/etc/vikunja/config.yml",
			expected: "/etc/vikunja/config.yml",
		},
		{
			name:     "relative path joined with rootpath",
			input:    "files",
			expected: "/var/lib/vikunja/files",
		},
		{
			name:     "relative subdir path joined with rootpath",
			input:    "data/vikunja.db",
			expected: "/var/lib/vikunja/data/vikunja.db",
		},
		{
			name:     "empty string returns rootpath",
			input:    "",
			expected: "/var/lib/vikunja",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ResolvePath(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestDeprecatedWebhookKeysMigration(t *testing.T) {
	t.Run("migrates webhooks.* from the config file", func(t *testing.T) {
		initConfigFromYAML(t, "webhooks:\n  proxyurl: http://mole:8080\n  proxypassword: secret\n  allownonroutableips: true\n")

		assert.Equal(t, "http://mole:8080", OutgoingRequestsProxyURL.GetString())
		assert.Equal(t, "secret", OutgoingRequestsProxyPassword.GetString())
		assert.True(t, OutgoingRequestsAllowNonRoutableIPs.GetBool())
	})
	t.Run("migrates webhooks.* from the environment", func(t *testing.T) {
		t.Setenv("VIKUNJA_WEBHOOKS_PROXYURL", "http://mole:8080")
		t.Setenv("VIKUNJA_WEBHOOKS_PROXYPASSWORD", "secret")
		t.Setenv("VIKUNJA_WEBHOOKS_ALLOWNONROUTABLEIPS", "true")
		initConfigFromYAML(t, "")

		assert.Equal(t, "http://mole:8080", OutgoingRequestsProxyURL.GetString())
		assert.Equal(t, "secret", OutgoingRequestsProxyPassword.GetString())
		assert.True(t, OutgoingRequestsAllowNonRoutableIPs.GetBool())
	})
	t.Run("outgoingrequests.* wins over webhooks.*", func(t *testing.T) {
		initConfigFromYAML(t, "webhooks:\n  proxyurl: http://old:8080\n  proxypassword: old\noutgoingrequests:\n  proxyurl: http://new:8080\n  proxypassword: new\n")

		assert.Equal(t, "http://new:8080", OutgoingRequestsProxyURL.GetString())
		assert.Equal(t, "new", OutgoingRequestsProxyPassword.GetString())
	})
}

func TestDeprecatedMigrationKeysMigration(t *testing.T) {
	t.Run("migrates migration.vikunjafile.maxuserstorage", func(t *testing.T) {
		initConfigFromYAML(t, "migration:\n  vikunjafile:\n    maxuserstorage: 5GB\n")

		assert.Equal(t, "5GB", MigrationMaxUserStorage.GetString())
	})
	t.Run("migration.maxuserstorage wins over migration.vikunjafile.maxuserstorage", func(t *testing.T) {
		initConfigFromYAML(t, "migration:\n  maxuserstorage: 2GB\n  vikunjafile:\n    maxuserstorage: 5GB\n")

		assert.Equal(t, "2GB", MigrationMaxUserStorage.GetString())
	})
}

func TestTimezoneFallback(t *testing.T) {
	t.Run("empty service.timezone falls back to UTC", func(t *testing.T) {
		initConfigFromYAML(t, "service:\n  timezone: \"\"\n")
		assert.Equal(t, "UTC", ServiceTimeZone.GetString())
		assert.Equal(t, "UTC", DefaultSettingsTimezone.GetString())
	})
	t.Run("invalid service.timezone falls back to UTC", func(t *testing.T) {
		initConfigFromYAML(t, "service:\n  timezone: Invalid/Nonexistent\n")
		assert.Equal(t, "UTC", ServiceTimeZone.GetString())
		assert.Equal(t, "UTC", DefaultSettingsTimezone.GetString())
	})
	t.Run("valid service.timezone is preserved", func(t *testing.T) {
		initConfigFromYAML(t, "service:\n  timezone: America/New_York\n")
		assert.Equal(t, "America/New_York", ServiceTimeZone.GetString())
		assert.Equal(t, "America/New_York", DefaultSettingsTimezone.GetString())
	})
	t.Run("invalid defaultsettings.timezone falls back to service.timezone", func(t *testing.T) {
		initConfigFromYAML(t, "service:\n  timezone: Europe/Berlin\ndefaultsettings:\n  timezone: Bad/Timezone\n")
		assert.Equal(t, "Europe/Berlin", DefaultSettingsTimezone.GetString())
	})
}

func TestPathsFollowRootpath(t *testing.T) {
	assertPathsUnder := func(t *testing.T, root string) {
		t.Helper()
		assert.Equal(t, filepath.Join(root, "vikunja.db"), DatabasePath.GetString())
		assert.Equal(t, filepath.Join(root, "logs"), LogPath.GetString())
		assert.Equal(t, filepath.Join(root, "plugins"), PluginsDir.GetString())
	}

	t.Run("rootpath from a search-path config file", func(t *testing.T) {
		initConfigFromYAML(t, "service:\n  rootpath: /pinned/root\n")

		assertPathsUnder(t, "/pinned/root")
	})
	t.Run("rootpath from the environment", func(t *testing.T) {
		t.Setenv("VIKUNJA_SERVICE_ROOTPATH", "/env/root")
		initConfigFromYAML(t, "")

		assertPathsUnder(t, "/env/root")
	})
	t.Run("rootpath from a pinned config file", func(t *testing.T) {
		dir := t.TempDir()
		configPath := filepath.Join(dir, "config.yml")
		require.NoError(t, os.WriteFile(configPath, []byte("cors:\n  enable: false\nservice:\n  rootpath: /pinned/root\n"), 0600))
		SetConfigFile(configPath)
		t.Cleanup(func() {
			SetConfigFile("")
			viper.Reset()
		})

		viper.Reset()
		InitConfig()

		assertPathsUnder(t, "/pinned/root")
	})
	t.Run("explicit paths win", func(t *testing.T) {
		initConfigFromYAML(t, "service:\n  rootpath: /pinned/root\nlog:\n  path: /var/log/vikunja\n")

		assert.Equal(t, "/var/log/vikunja", LogPath.GetString())
	})
	t.Run("relative plugins.dir is resolved against rootpath", func(t *testing.T) {
		initConfigFromYAML(t, "service:\n  rootpath: /pinned/root\nplugins:\n  dir: custom-plugins\n")

		assert.Equal(t, "/pinned/root/custom-plugins", PluginsDir.GetString())
	})
}

func TestGetLegalLinks(t *testing.T) {
	t.Run("from the config file, sorted by key", func(t *testing.T) {
		initConfigFromYAML(t, "legal:\n  imprinturl: https://example.com/old\n  terms:\n    text: Terms\n    url: https://example.com/terms\n  imprint:\n    text: Imprint\n    url: https://example.com/imprint\n  incomplete:\n    text: No url\n")

		assert.Equal(t, []LegalLink{
			{
				Text: "Imprint",
				URL:  "https://example.com/imprint",
			},
			{
				Text: "Terms",
				URL:  "https://example.com/terms",
			},
		}, GetLegalLinks())
	})
	t.Run("from the environment, with underscores in the link key", func(t *testing.T) {
		t.Setenv("VIKUNJA_LEGAL_FOOBAR_TEXT", "foobar")
		t.Setenv("VIKUNJA_LEGAL_FOOBAR_URL", "https://foo.bar")
		t.Setenv("VIKUNJA_LEGAL_TERMS_OF_SERVICE_TEXT", "Terms of Service")
		t.Setenv("VIKUNJA_LEGAL_TERMS_OF_SERVICE_URL", "https://example.com/tos")
		initConfigFromYAML(t, "")

		assert.Equal(t, []LegalLink{
			{
				Text: "foobar",
				URL:  "https://foo.bar",
			},
			{
				Text: "Terms of Service",
				URL:  "https://example.com/tos",
			},
		}, GetLegalLinks())
	})
}

func TestGetMaxFileSizeInMBytes(t *testing.T) {
	prev := maxFileSizeInBytes
	t.Cleanup(func() { maxFileSizeInBytes = prev })

	require.NoError(t, SetMaxFileSizeMBytesFromString("500KB"))
	assert.Equal(t, uint64(1), GetMaxFileSizeInMBytes())
	require.NoError(t, SetMaxFileSizeMBytesFromString("20MB"))
	assert.Equal(t, uint64(20), GetMaxFileSizeInMBytes())
}
