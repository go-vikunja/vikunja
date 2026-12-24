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

package doctor

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"time"

	"code.vikunja.io/api/pkg/config"
	"code.vikunja.io/api/pkg/modules/auth/ldap"
	"code.vikunja.io/api/pkg/modules/auth/openid"
	"code.vikunja.io/api/pkg/red"
	"code.vikunja.io/api/pkg/utils"
)

// CheckOptionalServices runs the checks for all enabled optional services, passing
// each group to emit as it completes.
func CheckOptionalServices(emit func(CheckGroup)) {
	if config.RedisEnabled.GetBool() {
		emit(checkRedis())
	}

	if config.MailerEnabled.GetBool() {
		emit(checkMailer())
	}

	if config.AuthLdapEnabled.GetBool() {
		emit(checkLDAP())
	}

	if config.AuthOpenIDEnabled.GetBool() {
		emit(checkOpenID())
	}
}

func checkRedis() CheckGroup {
	group := CheckGroup{Name: "Redis"}

	// Initialize Redis
	red.InitRedis()

	r := red.GetRedis()
	if r == nil {
		group.Results = []CheckResult{fail("Connection", errors.New("Redis client not initialized"))}
		return group
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := r.Ping(ctx).Err(); err != nil {
		group.Results = []CheckResult{fail("Connection", err)}
		return group
	}

	group.Results = []CheckResult{pass("Connection", fmt.Sprintf("OK (%s)", config.RedisHost.GetString()))}
	return group
}

func checkMailer() CheckGroup {
	group := CheckGroup{Name: "Mailer"}

	host := config.MailerHost.GetString()
	port := config.MailerPort.GetInt()

	if host == "" {
		group.Results = []CheckResult{fail("SMTP connection", errors.New("mailer host not configured"))}
		return group
	}

	address := net.JoinHostPort(host, fmt.Sprintf("%d", port))

	// Simple TCP dial test with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	dialer := &net.Dialer{}
	conn, err := dialer.DialContext(ctx, "tcp", address)
	if err != nil {
		group.Results = []CheckResult{fail("SMTP connection", err)}
		return group
	}
	defer conn.Close()

	group.Results = []CheckResult{pass("SMTP connection", fmt.Sprintf("OK (%s)", address))}
	return group
}

func checkLDAP() CheckGroup {
	group := CheckGroup{Name: "LDAP"}

	host := config.AuthLdapHost.GetString()
	port := config.AuthLdapPort.GetInt()
	useTLS := config.AuthLdapUseTLS.GetBool()

	address := net.JoinHostPort(host, fmt.Sprintf("%d", port))

	protocol := "ldap"
	if useTLS {
		protocol = "ldaps"
	}

	// Use the actual LDAP connection function which tests bind credentials
	l, err := ldap.ConnectAndBindToLDAPDirectory()
	if err != nil {
		group.Results = []CheckResult{fail("Connection", err)}
		return group
	}
	defer l.Close()

	group.Results = []CheckResult{pass("Connection", fmt.Sprintf("OK (%s://%s)", protocol, address))}
	return group
}

func checkOpenID() CheckGroup {
	group := CheckGroup{Name: "OpenID Connect"}

	// Parse raw config to get all providers (including ones that fail to connect)
	rawProviders := config.AuthOpenIDProviders.Get()
	if rawProviders == nil {
		group.Results = []CheckResult{pass("Providers", "none configured")}
		return group
	}

	// Convert to map[string]interface{}
	var providerMap map[string]interface{}
	switch p := rawProviders.(type) {
	case map[string]interface{}:
		providerMap = p
	case map[interface{}]interface{}:
		providerMap = make(map[string]interface{}, len(p))
		for k, v := range p {
			if key, ok := k.(string); ok {
				providerMap[key] = v
			}
		}
	default:
		group.Results = []CheckResult{fail("Configuration", errors.New("invalid provider configuration format"))}
		return group
	}

	if len(providerMap) == 0 {
		group.Results = []CheckResult{pass("Providers", "none configured")}
		return group
	}

	providerIssuers := make(map[string]string)
	for key, p := range providerMap {
		result, issuer := checkOpenIDProvider(key, p)
		group.Results = append(group.Results, result)
		if issuer != "" {
			providerIssuers[key] = issuer
		}
	}

	// Check for duplicate issuers among successful providers
	for _, dup := range openid.FindDuplicateIssuers(providerIssuers) {
		group.Results = append(group.Results, fail("Duplicate Issuer", &dup))
	}

	return group
}

func checkOpenIDProvider(key string, rawProvider interface{}) (CheckResult, string) {
	name := "Provider: " + key

	// Extract provider config
	var pi map[string]interface{}
	switch p := rawProvider.(type) {
	case map[string]interface{}:
		pi = p
	case map[interface{}]interface{}:
		pi = make(map[string]interface{}, len(p))
		for k, v := range p {
			if kStr, ok := k.(string); ok {
				pi[kStr] = v
			}
		}
	default:
		return fail(name, errors.New("invalid configuration format")), ""
	}

	if n, ok := pi["name"].(string); ok {
		name = "Provider: " + n
	}

	// Get auth URL
	authURL, ok := pi["authurl"].(string)
	if !ok || authURL == "" {
		return fail(name, errors.New("authurl not configured")), ""
	}

	// Check if the provider's discovery endpoint is reachable
	// OpenID Connect discovery is at /.well-known/openid-configuration
	discoveryURL := authURL
	if authURL[len(authURL)-1] != '/' {
		discoveryURL += "/"
	}
	discoveryURL += ".well-known/openid-configuration"

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, discoveryURL, nil)
	if err != nil {
		return fail(name, err), ""
	}

	client := utils.NewUnguardedHTTPClient()
	client.Timeout = 5 * time.Second
	client.CheckRedirect = func(next *http.Request, via []*http.Request) error {
		if next.URL.Scheme != req.URL.Scheme || !strings.EqualFold(next.URL.Host, req.URL.Host) {
			return fmt.Errorf("refusing redirect to %s outside the configured provider origin", next.URL.Redacted())
		}
		if len(via) >= 10 {
			return errors.New("stopped after 10 redirects")
		}
		return nil
	}
	resp, err := client.Do(req) // #nosec G704 -- URL is from configured OIDC provider endpoints
	if err != nil {
		return fail(name, err), ""
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fail(name, fmt.Errorf("discovery endpoint returned status %d", resp.StatusCode)), ""
	}

	// Parse the issuer from the discovery response for duplicate detection
	var issuer string
	body, err := io.ReadAll(resp.Body)
	if err == nil {
		var discovery struct {
			Issuer string `json:"issuer"`
		}
		if json.Unmarshal(body, &discovery) == nil {
			issuer = discovery.Issuer
		}
	}

	return pass(name, "OK"), issuer
}
