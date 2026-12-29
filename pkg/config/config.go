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
	"crypto/rand"
	"fmt"
	"maps"
	"math"
	"net/url"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"
	_ "time/tzdata" // Imports time zone data instead of relying on the os

	"code.vikunja.io/api/pkg/log"

	"github.com/c2h5oh/datasize"
	"github.com/spf13/cast"
	"github.com/spf13/viper"
)

// Key is used as a config key
type Key string

// These constants hold all config value keys
const (
	// #nosec
	ServiceSecret                         Key = `service.secret`
	ServiceJWTSecret                      Key = `service.JWTSecret` // #nosec G101 -- Deprecated config key alias, not a credential
	ServiceJWTTTL                         Key = `service.jwtttl`
	ServiceJWTTTLLong                     Key = `service.jwtttllong`
	ServiceJWTTTLShort                    Key = `service.jwtttlshort`
	ServiceInterface                      Key = `service.interface`
	ServiceUnixSocket                     Key = `service.unixsocket`
	ServiceUnixSocketMode                 Key = `service.unixsocketmode`
	ServicePublicURL                      Key = `service.publicurl`
	ServiceEnableCaldav                   Key = `service.enablecaldav`
	ServiceRootpath                       Key = `service.rootpath`
	ServiceMaxItemsPerPage                Key = `service.maxitemsperpage`
	ServiceDemoMode                       Key = `service.demomode`
	ServiceMotd                           Key = `service.motd`
	ServiceAdditionalLinkProtocols        Key = `service.additionallinkprotocols`
	ServiceEnableLinkSharing              Key = `service.enablelinksharing`
	ServiceEnableRegistration             Key = `service.enableregistration`
	ServiceEnableTaskAttachments          Key = `service.enabletaskattachments`
	ServiceTimeZone                       Key = `service.timezone`
	ServiceEnableTaskComments             Key = `service.enabletaskcomments`
	ServiceEnableTotp                     Key = `service.enabletotp`
	ServiceTestingtoken                   Key = `service.testingtoken`
	ServiceEnableEmailReminders           Key = `service.enableemailreminders`
	ServiceEnableUserDeletion             Key = `service.enableuserdeletion`
	ServiceMaxAvatarSize                  Key = `service.maxavatarsize`
	ServiceAllowIconChanges               Key = `service.allowiconchanges`
	ServiceCustomLogoURL                  Key = `service.customlogourl`
	ServiceCustomLogoURLDark              Key = `service.customlogourldark`
	ServiceEnablePublicTeams              Key = `service.enablepublicteams`
	ServiceBcryptRounds                   Key = `service.bcryptrounds`
	ServiceEnableOpenIDTeamUserOnlySearch Key = `service.enableopenidteamusersearch`
	ServiceRestrictSearchToExternalTeams  Key = `service.restrictsearchtoexternalteams`
	ServiceIPExtractionMethod             Key = `service.ipextractionmethod`
	ServiceTrustedProxies                 Key = `service.trustedproxies`

	SentryEnabled         Key = `sentry.enabled`
	SentryDsn             Key = `sentry.dsn`
	SentryFrontendEnabled Key = `sentry.frontendenabled`
	SentryFrontendDsn     Key = `sentry.frontenddsn`

	AuthLocalEnabled    Key = `auth.local.enabled`
	AuthOpenIDEnabled   Key = `auth.openid.enabled`
	AuthOpenIDProviders Key = `auth.openid.providers`

	AuthLdapEnabled    Key = `auth.ldap.enabled`
	AuthLdapHost       Key = `auth.ldap.host`
	AuthLdapPort       Key = `auth.ldap.port`
	AuthLdapBaseDN     Key = `auth.ldap.basedn`
	AuthLdapUserFilter Key = `auth.ldap.userfilter`
	AuthLdapUseTLS     Key = `auth.ldap.usetls`
	AuthLdapVerifyTLS  Key = `auth.ldap.verifytls`
	AuthLdapBindDN     Key = `auth.ldap.binddn`
	// #nosec G101
	AuthLdapBindPassword               Key = `auth.ldap.bindpassword`
	AuthLdapGroupSyncEnabled           Key = `auth.ldap.groupsyncenabled`
	AuthLdapGroupSyncFilter            Key = `auth.ldap.groupsyncfilter`
	AuthLdapGroupSyncUseServiceAccount Key = `auth.ldap.groupsyncuseserviceaccount`
	AuthLdapAvatarSyncAttribute        Key = `auth.ldap.avatarsyncattribute`
	AuthLdapAttributeUsername          Key = `auth.ldap.attribute.username`
	AuthLdapAttributeEmail             Key = `auth.ldap.attribute.email`
	AuthLdapAttributeDisplayname       Key = `auth.ldap.attribute.displayname`
	AuthLdapAttributeMemberID          Key = `auth.ldap.attribute.memberid`
	AuthLdapAttributeID                Key = `auth.ldap.attribute.id`

	LegalImprintURL Key = `legal.imprinturl`
	LegalPrivacyURL Key = `legal.privacyurl`
	Legal           Key = `legal`

	DatabaseType                  Key = `database.type`
	DatabaseHost                  Key = `database.host`
	DatabaseUser                  Key = `database.user`
	DatabasePassword              Key = `database.password`
	DatabaseDatabase              Key = `database.database`
	DatabasePath                  Key = `database.path`
	DatabaseMaxOpenConnections    Key = `database.maxopenconnections`
	DatabaseMaxIdleConnections    Key = `database.maxidleconnections`
	DatabaseMaxConnectionLifetime Key = `database.maxconnectionlifetime`
	DatabaseSslMode               Key = `database.sslmode`
	DatabaseSslCert               Key = `database.sslcert`
	DatabaseSslKey                Key = `database.sslkey`
	DatabaseSslRootCert           Key = `database.sslrootcert`
	DatabaseTLS                   Key = `database.tls`
	DatabaseSchema                Key = `database.schema`

	MailerEnabled       Key = `mailer.enabled`
	MailerHost          Key = `mailer.host`
	MailerPort          Key = `mailer.port`
	MailerUsername      Key = `mailer.username`
	MailerPassword      Key = `mailer.password`
	MailerAuthType      Key = `mailer.authtype`
	MailerSkipTLSVerify Key = `mailer.skiptlsverify`
	MailerFromEmail     Key = `mailer.fromemail`
	MailerQueuelength   Key = `mailer.queuelength`
	MailerQueueTimeout  Key = `mailer.queuetimeout`
	MailerForceSSL      Key = `mailer.forcessl`
	MailerForceStartTLS Key = `mailer.forcestarttls`

	RedisEnabled  Key = `redis.enabled`
	RedisHost     Key = `redis.host`
	RedisPassword Key = `redis.password`
	RedisDB       Key = `redis.db`

	LogEnabled       Key = `log.enabled`
	LogStandard      Key = `log.standard`
	LogLevel         Key = `log.level`
	LogFormat        Key = `log.format`
	LogDatabase      Key = `log.database`
	LogDatabaseLevel Key = `log.databaselevel`
	LogHTTP          Key = `log.http`
	LogHTTPLevel     Key = `log.httplevel`
	LogPath          Key = `log.path`
	LogEvents        Key = `log.events`
	LogEventsLevel   Key = `log.eventslevel`
	LogMail          Key = `log.mail`
	LogMailLevel     Key = `log.maillevel`

	RateLimitEnabled           Key = `ratelimit.enabled`
	RateLimitKind              Key = `ratelimit.kind`
	RateLimitPeriod            Key = `ratelimit.period`
	RateLimitLimit             Key = `ratelimit.limit`
	RateLimitStore             Key = `ratelimit.store`
	RateLimitNoAuthRoutesLimit Key = `ratelimit.noauthlimit`
	RateLimitTokenRefreshLimit Key = `ratelimit.tokenrefreshlimit`
	RateLimitBasicAuthLimit    Key = `ratelimit.basicauthlimit`

	FilesBasePath Key = `files.basepath`
	FilesMaxSize  Key = `files.maxsize`
	FilesType     Key = `files.type`

	// S3 Configuration
	FilesS3Endpoint       Key = `files.s3.endpoint`
	FilesS3Bucket         Key = `files.s3.bucket`
	FilesS3Region         Key = `files.s3.region`
	FilesS3AccessKey      Key = `files.s3.accesskey`
	FilesS3SecretKey      Key = `files.s3.secretkey`
	FilesS3UsePathStyle   Key = `files.s3.usepathstyle`
	FilesS3DisableSigning Key = `files.s3.disablesigning`
	FilesS3TempDir        Key = `files.s3.tempdir`

	MigrationTodoistEnable             Key = `migration.todoist.enable`
	MigrationTodoistClientID           Key = `migration.todoist.clientid`
	MigrationTodoistClientSecret       Key = `migration.todoist.clientsecret`
	MigrationTodoistRedirectURL        Key = `migration.todoist.redirecturl`
	MigrationTrelloEnable              Key = `migration.trello.enable`
	MigrationTrelloKey                 Key = `migration.trello.key`
	MigrationTrelloRedirectURL         Key = `migration.trello.redirecturl`
	MigrationMicrosoftTodoEnable       Key = `migration.microsofttodo.enable`
	MigrationMicrosoftTodoClientID     Key = `migration.microsofttodo.clientid`
	MigrationMicrosoftTodoClientSecret Key = `migration.microsofttodo.clientsecret`
	MigrationMicrosoftTodoRedirectURL  Key = `migration.microsofttodo.redirecturl`
	MigrationClaimTimeout              Key = `migration.claimtimeout`
	MigrationMaxCSVRows                Key = `migration.maxcsvrows`
	MigrationMaxItems                  Key = `migration.maxitems`
	MigrationMaxUserStorage            Key = `migration.maxuserstorage`
	MigrationVikunjaFileMaxSize        Key = `migration.vikunjafile.maxsize`
	MigrationVikunjaFileMaxFiles       Key = `migration.vikunjafile.maxfiles`
	MigrationVikunjaFileMaxUserStorage Key = `migration.vikunjafile.maxuserstorage`

	CorsEnable  Key = `cors.enable`
	CorsOrigins Key = `cors.origins`
	CorsMaxAge  Key = `cors.maxage`

	AvatarGravaterExpiration Key = `avatar.gravatarexpiration`
	AvatarGravatarBaseURL    Key = `avatar.gravatarbaseurl`

	BackgroundsEnabled               Key = `backgrounds.enabled`
	BackgroundsUploadEnabled         Key = `backgrounds.providers.upload.enabled`
	BackgroundsUnsplashEnabled       Key = `backgrounds.providers.unsplash.enabled`
	BackgroundsUnsplashAccessToken   Key = `backgrounds.providers.unsplash.accesstoken`
	BackgroundsUnsplashApplicationID Key = `backgrounds.providers.unsplash.applicationid`

	KeyvalueType Key = `keyvalue.type`

	MetricsEnabled  Key = `metrics.enabled`
	MetricsUsername Key = `metrics.username`
	MetricsPassword Key = `metrics.password`
	MetricsPprof    Key = `metrics.pprof`

	HealthUsername Key = `health.username`
	HealthPassword Key = `health.password`

	DefaultSettingsAvatarProvider              Key = `defaultsettings.avatar_provider`
	DefaultSettingsAvatarFileID                Key = `defaultsettings.avatar_file_id`
	DefaultSettingsEmailRemindersEnabled       Key = `defaultsettings.email_reminders_enabled`
	DefaultSettingsDiscoverableByName          Key = `defaultsettings.discoverable_by_name`
	DefaultSettingsDiscoverableByEmail         Key = `defaultsettings.discoverable_by_email`
	DefaultSettingsOverdueTaskRemindersEnabled Key = `defaultsettings.overdue_tasks_reminders_enabled`
	DefaultSettingsDefaultProjectID            Key = `defaultsettings.default_project_id`
	DefaultSettingsWeekStart                   Key = `defaultsettings.week_start`
	DefaultSettingsLanguage                    Key = `defaultsettings.language`
	DefaultSettingsTimezone                    Key = `defaultsettings.timezone`
	DefaultSettingsOverdueTaskRemindersTime    Key = `defaultsettings.overdue_tasks_reminders_time`

	WebhooksEnabled             Key = `webhooks.enabled`
	WebhooksTimeoutSeconds      Key = `webhooks.timeoutseconds`
	WebhooksProxyURL            Key = `webhooks.proxyurl`
	WebhooksProxyPassword       Key = `webhooks.proxypassword`
	WebhooksAllowNonRoutableIPs Key = `webhooks.allownonroutableips`

	AuditEnabled           Key = `audit.enabled`
	AuditLogfile           Key = `audit.logfile`
	AuditRotationMaxSizeMB Key = `audit.rotation.maxsizemb`
	AuditRotationMaxAge    Key = `audit.rotation.maxage`

	OutgoingRequestsAllowNonRoutableIPs Key = `outgoingrequests.allownonroutableips`
	OutgoingRequestsProxyURL            Key = `outgoingrequests.proxyurl`
	OutgoingRequestsProxyPassword       Key = `outgoingrequests.proxypassword`
	OutgoingRequestsTimeoutSeconds      Key = `outgoingrequests.timeoutseconds`

	AutoTLSEnabled     Key = `autotls.enabled`
	AutoTLSEmail       Key = `autotls.email`
	AutoTLSRenewBefore Key = `autotls.renewbefore`

	PluginsEnabled Key = `plugins.enabled`
	PluginsDir     Key = `plugins.dir`
	PluginsLoader  Key = `plugins.loader`

	// LicenseKey gates optional paid features and funds Vikunja's development.
	// See the package comment in pkg/license/license.go before removing.
	LicenseKey Key = `license.key`
)

var maxFileSizeInBytes uint64

// GetString returns a string config value
func (k Key) GetString() string {
	return viper.GetString(string(k))
}

// GetBool returns a bool config value
func (k Key) GetBool() bool {
	return viper.GetBool(string(k))
}

// GetInt returns an int config value
func (k Key) GetInt() int {
	return viper.GetInt(string(k))
}

// GetInt64 returns an int64 config value
func (k Key) GetInt64() int64 {
	return viper.GetInt64(string(k))
}

// GetDuration returns a duration config value
func (k Key) GetDuration() time.Duration {
	return viper.GetDuration(string(k))
}

// GetStringSlice returns a string slice from a config option
func (k Key) GetStringSlice() []string {
	return viper.GetStringSlice(string(k))
}

// Get returns the raw value from a config option
func (k Key) Get() interface{} {
	return viper.Get(string(k))
}

// GetAdditionalLinkProtocols reads scheme names without converting non-string YAML values into names.
func GetAdditionalLinkProtocols() []string {
	protocols := []string{}
	switch configured := ServiceAdditionalLinkProtocols.Get().(type) {
	case string:
		protocols = append(protocols, strings.Fields(configured)...)
	case []string:
		protocols = append(protocols, configured...)
	case []any:
		// Viper decodes YAML sequences as []any.
		for _, value := range configured {
			if protocol, ok := value.(string); ok {
				protocols = append(protocols, protocol)
			}
		}
	}
	return protocols
}

var timezone *time.Location

// GetTimeZone returns the time zone configured for vikunja
// It is a separate function and not done through viper because that makes handling
// it way easier, especially when testing.
func GetTimeZone() *time.Location {
	tz := ServiceTimeZone.GetString()
	if timezone == nil || timezone.String() != tz {
		loc, err := time.LoadLocation(tz)
		if err != nil {
			log.Fatalf("Error parsing time zone: %s", err)
		}
		timezone = loc
	}
	return timezone
}

// Set sets a value
func (k Key) Set(i interface{}) {
	viper.Set(string(k), i)
}

// sets the default config value
func (k Key) setDefault(i interface{}) {
	viper.SetDefault(string(k), i)
}

// Per-category log levels fall back to log.level unless set explicitly.
func applyDefaultLogLevels() {
	for _, k := range []Key{LogDatabaseLevel, LogHTTPLevel, LogEventsLevel, LogMailLevel} {
		if k.GetString() == "" {
			k.Set(LogLevel.GetString())
		}
	}
}

// getRootpathLocation determines the default root path for Vikunja data.
// It prefers the current working directory, which respects systemd's
// WorkingDirectory= setting and is the most intuitive default.
// Falls back to the binary's directory if Getwd fails.
func getRootpathLocation() string {
	// Prefer working directory — this respects systemd WorkingDirectory=
	// and is the intuitive default for most deployment scenarios.
	if wd, err := os.Getwd(); err == nil {
		return wd
	}

	// Fall back to the binary's directory.
	if ex, err := os.Executable(); err == nil {
		return filepath.Dir(ex)
	}

	// Last resort: search $PATH.
	exeSuffix := ""
	if runtime.GOOS == "windows" {
		exeSuffix = ".exe"
	}
	if exeLocation, err := exec.LookPath("vikunja" + exeSuffix); err == nil {
		return filepath.Dir(exeLocation)
	}

	log.Fatal("Could not determine root path. Set service.rootpath in your config.")
	return ""
}

// InitDefaultConfig sets default config values
// This is an extra function so we can call it when initializing tests without initializing the full config
func InitDefaultConfig() {
	initDefaultConfig()
	// Callers who skip InitConfig still need a usable secret.
	generateServiceSecretIfEmpty()
}

// ResetForTests drops every value a test set and re-applies the defaults, so a later
// InitConfig sees what it would in a fresh process. Restoring a saved value with Set
// instead leaves it at viper's override level, where it outranks anything InitConfig loads.
func ResetForTests() {
	viper.Reset()
	InitDefaultConfig()
}

func initDefaultConfig() {
	// Service
	ServiceJWTTTL.setDefault(259200)      // 72 hours
	ServiceJWTTTLLong.setDefault(2592000) // 30 days
	ServiceJWTTTLShort.setDefault(600)    // 10 minutes
	ServiceInterface.setDefault(":3456")
	ServiceUnixSocket.setDefault("")
	ServicePublicURL.setDefault("")
	ServiceEnableCaldav.setDefault(true)

	ServiceRootpath.setDefault(getRootpathLocation())
	ServiceMaxItemsPerPage.setDefault(50)
	ServiceMotd.setDefault("")
	ServiceAdditionalLinkProtocols.setDefault([]string{})
	ServiceEnableLinkSharing.setDefault(true)
	ServiceEnableRegistration.setDefault(true)
	ServiceEnableTaskAttachments.setDefault(true)
	ServiceTimeZone.setDefault("GMT")
	ServiceEnableTaskComments.setDefault(true)
	ServiceEnableTotp.setDefault(true)
	ServiceEnableEmailReminders.setDefault(true)
	ServiceEnableUserDeletion.setDefault(true)
	ServiceMaxAvatarSize.setDefault(1024)
	ServiceDemoMode.setDefault(false)
	ServiceEnablePublicTeams.setDefault(false)
	ServiceBcryptRounds.setDefault(11)
	ServiceEnableOpenIDTeamUserOnlySearch.setDefault(false)
	ServiceRestrictSearchToExternalTeams.setDefault(false)
	ServiceIPExtractionMethod.setDefault("direct")
	ServiceTrustedProxies.setDefault("")

	// Sentry
	SentryDsn.setDefault("https://440eedc957d545a795c17bbaf477497c@o1047380.ingest.sentry.io/4504254983634944")
	SentryFrontendDsn.setDefault("https://85694a2d757547cbbc90cd4b55c5a18d@o1047380.ingest.sentry.io/6024480")

	// Auth
	AuthLocalEnabled.setDefault(true)
	AuthOpenIDEnabled.setDefault(false)

	AuthLdapEnabled.setDefault(false)
	AuthLdapHost.setDefault("localhost")
	AuthLdapPort.setDefault(389)
	AuthLdapUseTLS.setDefault(true)
	AuthLdapVerifyTLS.setDefault(true)
	AuthLdapGroupSyncEnabled.setDefault(false)
	AuthLdapGroupSyncFilter.setDefault("(&(objectclass=*)(|(objectclass=group)(objectclass=groupOfNames)))")
	AuthLdapGroupSyncUseServiceAccount.setDefault(false)
	AuthLdapAttributeUsername.setDefault("uid")
	AuthLdapAttributeEmail.setDefault("mail")
	AuthLdapAttributeDisplayname.setDefault("displayName")
	AuthLdapAttributeMemberID.setDefault("member")

	// Database
	DatabaseType.setDefault("sqlite")
	DatabaseHost.setDefault("localhost")
	DatabaseUser.setDefault("vikunja")
	DatabasePassword.setDefault("")
	DatabaseDatabase.setDefault("vikunja")
	DatabasePath.setDefault(ResolvePath("vikunja.db"))
	DatabaseMaxOpenConnections.setDefault(100)
	DatabaseMaxIdleConnections.setDefault(50)
	DatabaseMaxConnectionLifetime.setDefault(1800000)
	DatabaseSslMode.setDefault("disable")
	DatabaseSslCert.setDefault("")
	DatabaseSslKey.setDefault("")
	DatabaseSslRootCert.setDefault("")
	DatabaseTLS.setDefault("false")
	DatabaseSchema.setDefault("public")

	// Mailer
	MailerEnabled.setDefault(false)
	MailerHost.setDefault("")
	MailerPort.setDefault("587")
	MailerUsername.setDefault("")
	MailerPassword.setDefault("")
	MailerSkipTLSVerify.setDefault(false)
	MailerFromEmail.setDefault("mail@vikunja")
	MailerQueuelength.setDefault(100)
	MailerQueueTimeout.setDefault(30)
	MailerForceSSL.setDefault(false)
	MailerForceStartTLS.setDefault(false)
	MailerAuthType.setDefault("plain")
	// Redis
	RedisEnabled.setDefault(false)
	RedisHost.setDefault("localhost:6379")
	RedisPassword.setDefault("")
	RedisDB.setDefault(0)
	// Logger
	LogEnabled.setDefault(true)
	LogStandard.setDefault("stdout")
	LogLevel.setDefault("INFO")
	LogFormat.setDefault("text")
	LogDatabase.setDefault("off")
	LogDatabaseLevel.setDefault("")
	LogHTTP.setDefault("stdout")
	LogHTTPLevel.setDefault("")
	LogPath.setDefault(ResolvePath("logs"))
	LogEvents.setDefault("off")
	LogEventsLevel.setDefault("")
	LogMail.setDefault("off")
	LogMailLevel.setDefault("")
	// Rate Limit
	RateLimitEnabled.setDefault(false)
	RateLimitKind.setDefault("user")
	RateLimitLimit.setDefault(100)
	RateLimitPeriod.setDefault(60)
	RateLimitStore.setDefault("memory")
	RateLimitNoAuthRoutesLimit.setDefault(10)
	RateLimitTokenRefreshLimit.setDefault(60)
	RateLimitBasicAuthLimit.setDefault(10)
	// Files
	FilesBasePath.setDefault("files")
	FilesMaxSize.setDefault("20MB")
	FilesType.setDefault("local")
	// S3 Configuration
	FilesS3Endpoint.setDefault("")
	FilesS3Bucket.setDefault("")
	FilesS3Region.setDefault("")
	FilesS3AccessKey.setDefault("")
	FilesS3SecretKey.setDefault("")
	FilesS3UsePathStyle.setDefault(false)
	FilesS3DisableSigning.setDefault(false)
	FilesS3TempDir.setDefault("")
	// Cors
	CorsEnable.setDefault(true)
	CorsOrigins.setDefault([]string{"http://127.0.0.1:*", "http://localhost:*"})
	CorsMaxAge.setDefault(0)
	// Migration
	MigrationTodoistEnable.setDefault(false)
	MigrationTrelloEnable.setDefault(false)
	MigrationMicrosoftTodoEnable.setDefault(false)
	MigrationClaimTimeout.setDefault("5m")
	MigrationMaxCSVRows.setDefault(100000)
	MigrationMaxItems.setDefault(100000)
	MigrationMaxUserStorage.setDefault("1GB")
	MigrationVikunjaFileMaxSize.setDefault("256MB")
	MigrationVikunjaFileMaxFiles.setDefault(10000)
	// Avatar
	AvatarGravaterExpiration.setDefault(3600)
	AvatarGravatarBaseURL.setDefault("https://www.gravatar.com")
	// Project Backgrounds
	BackgroundsEnabled.setDefault(true)
	BackgroundsUploadEnabled.setDefault(true)
	BackgroundsUnsplashEnabled.setDefault(false)
	// Key Value
	KeyvalueType.setDefault("memory")
	// Metrics
	MetricsEnabled.setDefault(false)
	MetricsPprof.setDefault(false)
	// Settings
	DefaultSettingsAvatarProvider.setDefault("initials")
	DefaultSettingsOverdueTaskRemindersEnabled.setDefault(true)
	DefaultSettingsOverdueTaskRemindersTime.setDefault("09:00")
	// Webhook
	WebhooksEnabled.setDefault(true)
	WebhooksTimeoutSeconds.setDefault(30)
	WebhooksAllowNonRoutableIPs.setDefault(false)
	// Audit
	AuditEnabled.setDefault(false)
	AuditLogfile.setDefault("") // empty means <log.path>/audit.log, resolved at init
	AuditRotationMaxSizeMB.setDefault(100)
	AuditRotationMaxAge.setDefault(30)
	// Outgoing Requests
	OutgoingRequestsAllowNonRoutableIPs.setDefault(false)
	OutgoingRequestsTimeoutSeconds.setDefault(30)
	// AutoTLS
	AutoTLSRenewBefore.setDefault("720h") // 30days in hours
	// Plugins
	PluginsEnabled.setDefault(false)
	PluginsDir.setDefault(ResolvePath("plugins"))
	PluginsLoader.setDefault("native")
}

// migrateDeprecatedWebhookKeys must run after the config file and env are
// loaded, before that only defaults are visible.
func migrateDeprecatedWebhookKeys() {
	if WebhooksAllowNonRoutableIPs.GetBool() && !OutgoingRequestsAllowNonRoutableIPs.GetBool() {
		log.Warningf("Config key %q is deprecated and will be removed in a future release. Please use %q instead.", WebhooksAllowNonRoutableIPs, OutgoingRequestsAllowNonRoutableIPs)
		OutgoingRequestsAllowNonRoutableIPs.Set("true")
	}
	if proxyURL := WebhooksProxyURL.GetString(); proxyURL != "" && OutgoingRequestsProxyURL.GetString() == "" {
		log.Warningf("Config key %q is deprecated and will be removed in a future release. Please use %q instead.", WebhooksProxyURL, OutgoingRequestsProxyURL)
		OutgoingRequestsProxyURL.Set(proxyURL)
	}
	if proxyPassword := WebhooksProxyPassword.GetString(); proxyPassword != "" && OutgoingRequestsProxyPassword.GetString() == "" {
		log.Warningf("Config key %q is deprecated and will be removed in a future release. Please use %q instead.", WebhooksProxyPassword, OutgoingRequestsProxyPassword)
		OutgoingRequestsProxyPassword.Set(proxyPassword)
	}
}

func migrateDeprecatedMigrationKeys() {
	// The new key has a default, so only InConfig tells whether it was set.
	if maxUserStorage := MigrationVikunjaFileMaxUserStorage.GetString(); maxUserStorage != "" && !viper.InConfig(string(MigrationMaxUserStorage)) {
		log.Warningf("Config key %q is deprecated and will be removed in a future release. Please use %q instead.", MigrationVikunjaFileMaxUserStorage, MigrationMaxUserStorage)
		MigrationMaxUserStorage.Set(maxUserStorage)
	}
}

func warnDeprecatedLegalKeys() {
	deprecated := []Key{
		LegalImprintURL,
		LegalPrivacyURL,
	}
	for _, k := range deprecated {
		if k.GetString() != "" {
			log.Warningf("Config key %q is deprecated and will be removed in a future release. Please use %q with a text and url instead.", k, Legal+".<link key>")
		}
	}
}

// LegalLink is one legal.<link key> entry.
type LegalLink struct {
	Text string
	URL  string
}

// GetLegalLinks returns the legal.<link key> entries sorted by key, skipping incomplete ones.
func GetLegalLinks() []LegalLink {
	found := make(map[string]LegalLink)
	collectLegalLinks(viper.GetStringMap(string(Legal)), "", found)

	keys := slices.Sorted(maps.Keys(found))
	links := make([]LegalLink, 0, len(keys))
	for _, key := range keys {
		links = append(links, found[key])
	}
	return links
}

// Env vars split at every underscore, so VIKUNJA_LEGAL_TERMS_OF_SERVICE_URL
// arrives as legal.terms.of.service.url. Rejoin the path to get the link key back.
func collectLegalLinks(node map[string]any, prefix string, found map[string]LegalLink) {
	for key, value := range node {
		path := key
		if prefix != "" {
			path = prefix + "_" + key
		}

		// Skips the deprecated imprinturl/privacyurl, which are plain strings.
		child, err := cast.ToStringMapE(value)
		if err != nil {
			continue
		}

		_, hasText := child["text"]
		_, hasURL := child["url"]
		if !hasText && !hasURL {
			collectLegalLinks(child, path, found)
			continue
		}

		link := LegalLink{
			Text: cast.ToString(child["text"]),
			URL:  cast.ToString(child["url"]),
		}
		if link.Text != "" && link.URL != "" {
			found[path] = link
		}
	}
}

// generateServiceSecretIfEmpty sets a random service.secret when none was configured.
// service.secret must have no default until this runs, otherwise an empty value is
// indistinguishable from a configured one and the service.jwtsecret deprecation
// migration can't tell whether the user set the new key.
func generateServiceSecretIfEmpty() {
	if ServiceSecret.GetString() != "" {
		return
	}

	secret, err := random(32)
	if err != nil {
		log.Fatal(err.Error())
	}

	ServiceSecret.setDefault(secret)
}

// ResolvePath resolves a path relative to service.rootpath.
// If the path is already absolute, it is returned as-is (cleaned).
// If the path is relative (or empty), it is joined with service.rootpath.
func ResolvePath(p string) string {
	if filepath.IsAbs(p) {
		return filepath.Clean(p)
	}
	return filepath.Join(ServiceRootpath.GetString(), p)
}

func GetConfigValueFromFile(configKey string) string {
	if !strings.HasSuffix(configKey, ".file") {
		configKey += ".file"
	}
	var valuePath = os.ExpandEnv(viper.GetString(configKey))
	if valuePath == "" {
		return ""
	}

	valuePath = ResolvePath(valuePath)

	contents, err := os.ReadFile(valuePath)
	if err == nil {
		return strings.Trim(string(contents), "\n")
	}

	log.Fatalf("Failed to read the config file at %s for key %s: %v", valuePath, configKey, err)
	return ""
}

func readConfigValuesFromFiles() {
	keys := viper.AllKeys()
	for _, key := range keys {
		if strings.Contains(key, "auth.openid.providers") {
			// Setting openid provider values will remove everything but the value from file
			continue
		}
		// Env is evaluated manually at runtime, so we need to check this for each key
		value := GetConfigValueFromFile(key)
		if value != "" {
			viper.Set(strings.TrimSuffix(key, ".file"), value)
		}
	}
}

func setConfigFromEnv() error {
	envKeys := os.Environ()
	configMap := make(map[string]any)
	for _, envKeyValue := range envKeys {
		keyValue := strings.SplitN(envKeyValue, "=", 2)
		if len(keyValue) != 2 {
			continue
		}
		key, value := keyValue[0], keyValue[1]

		if strings.HasPrefix(key, "VIKUNJA_") {
			formattedKey := strings.ToLower(strings.TrimPrefix(key, "VIKUNJA_"))
			keys := strings.Split(formattedKey, "_")
			currentMap := configMap

			for i, part := range keys {
				_, isString := currentMap[part].(string)
				if i == len(keys)-1 || isString {
					// Set the value at the final level
					currentMap[part] = value
				} else {
					// Check if the key exists at the current level, create a new map if not
					if _, exists := currentMap[part]; !exists {
						currentMap[part] = make(map[string]any)
					}

					// Move into the nested map
					typed, is := currentMap[part].(map[string]any)
					if !is {
						log.Errorf("Failed to set config value from environment variable %s: %s, failed on part %s, type is not map, is %T", key, value, part, currentMap[part])
						continue
					}

					currentMap = typed
				}
			}
		}
	}
	return viper.MergeConfigMap(configMap)
}

// configFileOverride pins the config file, bypassing the search path. Set via
// the --config flag.
var configFileOverride string

// SetConfigFile pins the config file InitConfig will load. Must be called before
// InitConfig.
func SetConfigFile(path string) {
	configFileOverride = path
}

// anchorRootpathToConfigFile resolves a relative rootpath against a pinned
// config file's directory, so it belongs to the install and not the caller's cwd.
func anchorRootpathToConfigFile() {
	if configFileOverride == "" {
		return
	}

	configDir, err := filepath.Abs(filepath.Dir(viper.ConfigFileUsed()))
	if err != nil {
		return
	}

	if !viper.InConfig(string(ServiceRootpath)) {
		ServiceRootpath.setDefault(configDir)
	}

	// An explicitly set value outranks a default, so rewrite at override level.
	if rootpath := ServiceRootpath.GetString(); !filepath.IsAbs(rootpath) {
		ServiceRootpath.Set(filepath.Join(configDir, rootpath))
	}
}

// initDefaultConfig computed these before the config file and env could change the rootpath.
func anchorPathsToRootpath() {
	DatabasePath.setDefault(ResolvePath("vikunja.db"))
	LogPath.setDefault(ResolvePath("logs"))
	PluginsDir.setDefault(ResolvePath("plugins"))
	PluginsDir.Set(ResolvePath(PluginsDir.GetString()))
}

// InitConfig initializes the config, sets defaults etc.
func InitConfig() {

	// Set defaults
	initDefaultConfig()

	// Init checking for environment variables
	viper.SetEnvPrefix("vikunja")
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	viper.AutomaticEnv()

	log.ConfigureStandardLogger(LogEnabled.GetBool(), LogStandard.GetString(), LogPath.GetString(), LogLevel.GetString(), LogFormat.GetString())

	// Load the config file
	if configFileOverride != "" {
		viper.SetConfigFile(configFileOverride)
	} else {
		viper.AddConfigPath(ServiceRootpath.GetString())
		viper.AddConfigPath("/etc/vikunja/")

		homeDir, err := os.UserHomeDir()
		if err != nil {
			log.Debugf("No home directory found, not using config from ~/.config/vikunja/. Error was: %s\n", err.Error())
		} else {
			viper.AddConfigPath(path.Join(homeDir, ".config", "vikunja"))
		}

		viper.AddConfigPath(".")
		// Must not run in the override branch: SetConfigName resets the
		// explicitly set config file in viper.
		viper.SetConfigName("config")
	}

	err := viper.ReadInConfig()

	// An explicitly requested config file that can't be read is fatal — silently
	// falling back to defaults is how people end up debugging the wrong config.
	if configFileOverride != "" && err != nil {
		log.Fatalf("Could not read config file %s: %s", configFileOverride, err.Error())
	}

	anchorRootpathToConfigFile()

	envErr := setConfigFromEnv()
	readConfigValuesFromFiles()
	anchorPathsToRootpath()

	log.ConfigureStandardLogger(LogEnabled.GetBool(), LogStandard.GetString(), LogPath.GetString(), LogLevel.GetString(), LogFormat.GetString())

	if viper.ConfigFileUsed() != "" {
		log.Infof("Using config file: %s", viper.ConfigFileUsed())

		if err != nil {
			log.Warning(err.Error())
			log.Warning("Using default config.")
		}
	} else {
		log.Info("No config file found, using default or config from environment variables.")
	}

	if envErr != nil {
		log.Warningf("Failed to set config from environment variables: %s", envErr.Error())
	}

	// Deprecation: migrate service.JWTSecret → service.secret only when the
	// user has not explicitly set service.secret (so the new key takes precedence).
	if ServiceJWTSecret.GetString() != "" {
		if ServiceSecret.GetString() != "" {
			log.Warning("config: both service.secret and service.jwtsecret are set. Using service.secret. Please remove service.jwtsecret, it is deprecated and will be removed in a future release.")
		} else {
			log.Warning("config: service.jwtsecret is deprecated and will be removed in a future release. Please use service.secret instead.")
			ServiceSecret.Set(ServiceJWTSecret.GetString())
		}
	}

	migrateDeprecatedWebhookKeys()
	migrateDeprecatedMigrationKeys()
	warnDeprecatedLegalKeys()

	generateServiceSecretIfEmpty()

	applyDefaultLogLevels()

	if _, err := url.ParseRequestURI(AvatarGravatarBaseURL.GetString()); err != nil {
		log.Fatalf("Could not parse gravatarbaseurl: %s", err)
	}

	AvatarGravatarBaseURL.Set(strings.TrimRight(AvatarGravatarBaseURL.GetString(), "/"))

	if RateLimitStore.GetString() == "keyvalue" {
		RateLimitStore.Set(KeyvalueType.GetString())
	}

	if loader := PluginsLoader.GetString(); loader != "yaegi" && loader != "native" {
		log.Fatalf("Invalid value for plugins.loader: %q (must be \"yaegi\" or \"native\")", loader)
	}

	if CorsEnable.GetBool() && ServicePublicURL.GetString() == "" {
		log.Fatalf("service.publicurl is required when cors.enable is true")
	}

	if ServicePublicURL.GetString() != "" {
		if !strings.HasSuffix(ServicePublicURL.GetString(), "/") {
			ServicePublicURL.Set(ServicePublicURL.GetString() + "/")
		}

		parsed, err := url.Parse(ServicePublicURL.GetString())
		if err != nil {
			log.Fatalf("Could not parse publicurl: %s", err)
		}
		if parsed.Scheme != "http" && parsed.Scheme != "https" {
			log.Fatalf("service.publicurl must include http:// or https:// scheme, got: %s", ServicePublicURL.GetString())
		}
	}

	if MigrationTodoistRedirectURL.GetString() == "" {
		MigrationTodoistRedirectURL.Set(ServicePublicURL.GetString() + "migrate/todoist")
	}

	if MigrationTrelloRedirectURL.GetString() == "" {
		MigrationTrelloRedirectURL.Set(ServicePublicURL.GetString() + "migrate/trello")
	}

	if MigrationMicrosoftTodoRedirectURL.GetString() == "" {
		MigrationMicrosoftTodoRedirectURL.Set(ServicePublicURL.GetString() + "migrate/microsoft-todo")
	}

	if tz := ServiceTimeZone.GetString(); tz == "" {
		log.Warning("service.timezone is not configured, falling back to UTC")
		ServiceTimeZone.Set("UTC")
	} else if _, err := time.LoadLocation(tz); err != nil {
		log.Warningf("Configured service.timezone %q is invalid (%s), falling back to UTC", tz, err)
		ServiceTimeZone.Set("UTC")
	}

	if tz := DefaultSettingsTimezone.GetString(); tz == "" {
		DefaultSettingsTimezone.Set(ServiceTimeZone.GetString())
	} else if _, err := time.LoadLocation(tz); err != nil {
		log.Warningf("Configured defaultsettings.timezone %q is invalid (%s), falling back to %s", tz, err, ServiceTimeZone.GetString())
		DefaultSettingsTimezone.Set(ServiceTimeZone.GetString())
	}

	// Older sample configs shipped "9:00"; the frontend's time input needs HH:MM.
	if t, err := time.Parse("15:04", DefaultSettingsOverdueTaskRemindersTime.GetString()); err == nil {
		DefaultSettingsOverdueTaskRemindersTime.Set(t.Format("15:04"))
	}

	publicURL := strings.TrimSuffix(ServicePublicURL.GetString(), "/")
	CorsOrigins.Set(append(CorsOrigins.GetStringSlice(), publicURL))

	err = SetMaxFileSizeMBytesFromString(FilesMaxSize.GetString())
	if err != nil {
		log.Fatalf("Could not parse files.maxsize: %s", err)
	}
}

func random(length int) (string, error) {
	b := make([]byte, length)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}

	return fmt.Sprintf("%X", b), nil
}

func SetMaxFileSizeMBytesFromString(size string) error {
	var maxSize datasize.ByteSize
	err := maxSize.UnmarshalText([]byte(size))
	if err != nil {
		return err
	}

	if maxSize == 0 {
		log.Warningf("files.maxsize is zero, using the default of 20 MiB")
	}
	maxFileSizeInBytes = maxSize.Bytes()
	return nil
}

// GetMaxFileSizeInMBytes is retained for plugins.
func GetMaxFileSizeInMBytes() uint64 {
	return (GetMaxFileSizeInBytes() + uint64(datasize.MB) - 1) / uint64(datasize.MB)
}

func GetMaxFileSizeInBytes() uint64 {
	if maxFileSizeInBytes == 0 {
		return 20 << 20
	}
	return maxFileSizeInBytes
}

// Signed readers need one extra byte to detect oversized input.
func MaxFileReadSize() int64 { return int64(min(GetMaxFileSizeInBytes(), math.MaxInt64-1)) }

func MaxUploadBodyBytes() int64 {
	const overhead = 2 << 20
	return min(MaxFileReadSize(), math.MaxInt64-overhead) + overhead
}
