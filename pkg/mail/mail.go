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

package mail

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"time"

	"code.vikunja.io/api/pkg/config"
	"code.vikunja.io/api/pkg/log"

	"github.com/wneessen/go-mail"
)

// Queue is the mail queue
var Queue chan *mail.Msg

// daemonDone is closed by the daemon goroutine once it has drained the queue and returned.
var daemonDone chan struct{}

func getClient() (*mail.Client, error) {

	var authType mail.SMTPAuthType
	switch config.MailerAuthType.GetString() {
	case "plain":
		authType = mail.SMTPAuthPlain
	case "login":
		authType = mail.SMTPAuthLogin
	case "cram-md5":
		authType = mail.SMTPAuthCramMD5
	}

	tlsPolicy := mail.TLSOpportunistic
	if config.MailerForceSSL.GetBool() || config.MailerForceStartTLS.GetBool() {
		tlsPolicy = mail.TLSMandatory
	}

	opts := []mail.Option{
		mail.WithTLSPortPolicy(tlsPolicy),
		mail.WithTLSConfig(&tls.Config{
			//#nosec G402
			InsecureSkipVerify: config.MailerSkipTLSVerify.GetBool(),
			ServerName:         config.MailerHost.GetString(),
		}),
		mail.WithPort(config.MailerPort.GetInt()),
		mail.WithTimeout((config.MailerQueueTimeout.GetDuration() + 3) * time.Second), // 3s more for us to close before mail server timeout
		mail.WithLogger(log.NewMailLogger(config.LogEnabled.GetBool(), config.LogMail.GetString(), config.LogMailLevel.GetString(), config.LogFormat.GetString())),
		mail.WithDebugLog(),
	}

	if config.MailerForceSSL.GetBool() {
		opts = append(opts, mail.WithSSLPort(true))
	}

	if config.MailerUsername.GetString() != "" && config.MailerPassword.GetString() != "" {
		opts = append(opts, mail.WithSMTPAuth(authType))
	}

	if config.MailerUsername.GetString() != "" {
		opts = append(opts, mail.WithUsername(config.MailerUsername.GetString()))
	}

	if config.MailerPassword.GetString() != "" {
		opts = append(opts, mail.WithPassword(config.MailerPassword.GetString()))
	}

	return mail.NewClient(
		config.MailerHost.GetString(),
		opts...,
	)
}

// StartMailDaemon starts the mail daemon
func StartMailDaemon() {
	Queue = nil

	if !config.MailerEnabled.GetBool() {
		return
	}

	if config.MailerHost.GetString() == "" {
		log.Warning("Mailer seems to be not configured! Please see the config docs for more details.")
		return
	}

	c, err := getClient()
	if err != nil {
		log.Errorf("Could not create mail client: %v", err)
		return
	}

	// Read from local copies so StopMailDaemon can reset the package vars without racing the daemon.
	queue := make(chan *mail.Msg, config.MailerQueuelength.GetInt())
	done := make(chan struct{})
	Queue = queue
	daemonDone = done

	go func() {
		defer close(done)
		open := false
		for {
			select {
			case m, ok := <-queue:
				if !ok {
					if open {
						if err := c.Close(); err != nil {
							log.Errorf("Error closing the mail server connection: %s", err)
						}
					}
					return
				}
				var err error
				open, err = sendMailWithRetry(c, m, open)
				if err != nil {
					log.Errorf("Error when sending mail: %s", err)
				}
				// Close the connection to the SMTP server if no email was sent in
				// the last 30 seconds.
			case <-time.After(config.MailerQueueTimeout.GetDuration() * time.Second):
				if open {
					open = false
					if err := c.Close(); err != nil {
						log.Errorf("Error closing the mail server connection: %s\n", err)
						break
					}
					log.Info("Closed connection to mail server")
				}
			}
		}
	}()
}

// sendMailWithRetry delivers m, dialing first if the connection is not open. On any send error it
// drops the connection so the next mail reconnects, and only when the server had closed the
// connection (go-mail reports ErrConnCheck) does it retry once on a fresh one. A message the server
// actively refused is not retried, so it is never delivered twice. Returns whether the connection
// is left open.
func sendMailWithRetry(c *mail.Client, m *mail.Msg, open bool) (bool, error) {
	if !open {
		if err := c.DialWithContext(context.Background()); err != nil {
			return false, fmt.Errorf("could not connect to smtp server: %w", err)
		}
	}

	err := c.Send(m)
	if err == nil {
		return true, nil
	}
	_ = c.Close()

	var sendErr *mail.SendError
	if !errors.As(err, &sendErr) || sendErr.Reason != mail.ErrConnCheck {
		return false, err
	}

	if err := c.DialWithContext(context.Background()); err != nil {
		return false, fmt.Errorf("could not reconnect to smtp server: %w", err)
	}
	if err := c.Send(m); err != nil {
		_ = c.Close()
		return false, err
	}
	return true, nil
}

// StopMailDaemon closes the mail queue and blocks until the daemon has sent all
// queued messages, so short-lived processes (CLI commands) don't exit before
// pending mails went out. Safe to call unconditionally: it is a no-op when the
// mailer is disabled, the daemon was never started or it was already stopped.
func StopMailDaemon() {
	if Queue == nil {
		return
	}

	queue := Queue
	done := daemonDone
	Queue = nil
	daemonDone = nil

	// The daemon keeps receiving buffered messages from the closed channel until it is empty.
	close(queue)

	if done == nil {
		return
	}

	timeout := (config.MailerQueueTimeout.GetDuration() + 10) * time.Second
	select {
	case <-done:
	case <-time.After(timeout):
		log.Errorf("Timed out after %s waiting for the mail queue to be sent, some queued mails were not delivered", timeout)
	}
}
