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
	"bufio"
	"fmt"
	"net"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"code.vikunja.io/api/pkg/config"
	"code.vikunja.io/api/pkg/log"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/wneessen/go-mail"
)

// startSMTPSink runs a minimal SMTP server which accepts everything and
// pushes each received DATA payload into the returned channel.
func startSMTPSink(t *testing.T) (port int, received chan string) {
	t.Helper()

	l, err := new(net.ListenConfig).Listen(t.Context(), "tcp", "127.0.0.1:0")
	require.NoError(t, err)
	t.Cleanup(func() {
		_ = l.Close()
	})

	received = make(chan string, 100)

	go func() {
		for {
			conn, err := l.Accept()
			if err != nil {
				return
			}
			go func(conn net.Conn) {
				defer conn.Close()
				r := bufio.NewReader(conn)
				fmt.Fprintf(conn, "220 sink ESMTP\r\n")
				for {
					line, err := r.ReadString('\n')
					if err != nil {
						return
					}
					cmd := strings.ToUpper(strings.TrimSpace(line))
					switch {
					case strings.HasPrefix(cmd, "EHLO"), strings.HasPrefix(cmd, "HELO"):
						fmt.Fprintf(conn, "250-sink\r\n250 8BITMIME\r\n")
					case strings.HasPrefix(cmd, "DATA"):
						fmt.Fprintf(conn, "354 go ahead\r\n")
						var body strings.Builder
						for {
							dl, err := r.ReadString('\n')
							if err != nil {
								return
							}
							if strings.TrimRight(dl, "\r\n") == "." {
								break
							}
							body.WriteString(dl)
						}
						received <- body.String()
						fmt.Fprintf(conn, "250 ok\r\n")
					case strings.HasPrefix(cmd, "QUIT"):
						fmt.Fprintf(conn, "221 bye\r\n")
						return
					default:
						fmt.Fprintf(conn, "250 ok\r\n")
					}
				}
			}(conn)
		}
	}()

	return l.Addr().(*net.TCPAddr).Port, received
}

// startSMTPSinkClosingAfterFirst behaves like startSMTPSink but drops the connection right after
// the first delivered message, so a client reusing the connection for a second mail hits a closed
// connection and must reconnect.
func startSMTPSinkClosingAfterFirst(t *testing.T) (port int, received chan string) {
	t.Helper()

	l, err := new(net.ListenConfig).Listen(t.Context(), "tcp", "127.0.0.1:0")
	require.NoError(t, err)
	t.Cleanup(func() {
		_ = l.Close()
	})

	received = make(chan string, 100)
	var served atomic.Int32

	go func() {
		for {
			conn, err := l.Accept()
			if err != nil {
				return
			}
			go serveSMTPSinkClosingAfterFirst(conn, received, &served)
		}
	}()

	return l.Addr().(*net.TCPAddr).Port, received
}

// serveSMTPSinkClosingAfterFirst handles one connection. served is shared across all connections, so
// only the first RSET (served.Add(1) == 1) drops its connection; later ones keep serving.
func serveSMTPSinkClosingAfterFirst(conn net.Conn, received chan string, served *atomic.Int32) {
	defer conn.Close()
	r := bufio.NewReader(conn)
	fmt.Fprintf(conn, "220 sink ESMTP\r\n")
	for {
		line, err := r.ReadString('\n')
		if err != nil {
			return
		}
		cmd := strings.ToUpper(strings.TrimSpace(line))
		switch {
		case strings.HasPrefix(cmd, "EHLO"), strings.HasPrefix(cmd, "HELO"):
			fmt.Fprintf(conn, "250-sink\r\n250 8BITMIME\r\n")
		case strings.HasPrefix(cmd, "DATA"):
			fmt.Fprintf(conn, "354 go ahead\r\n")
			var body strings.Builder
			for {
				dl, err := r.ReadString('\n')
				if err != nil {
					return
				}
				if strings.TrimRight(dl, "\r\n") == "." {
					break
				}
				body.WriteString(dl)
			}
			received <- body.String()
			fmt.Fprintf(conn, "250 ok\r\n")
		case strings.HasPrefix(cmd, "RSET"):
			// go-mail sends RSET after each delivered message. Answer it so the first
			// mail fully succeeds, then drop the connection so the next mail finds it closed.
			fmt.Fprintf(conn, "250 ok\r\n")
			if served.Add(1) == 1 {
				return
			}
		case strings.HasPrefix(cmd, "QUIT"):
			fmt.Fprintf(conn, "221 bye\r\n")
			return
		default:
			fmt.Fprintf(conn, "250 ok\r\n")
		}
	}
}

// startSMTPSinkRefusing rejects every MAIL FROM with a permanent 550 and counts the attempts, so a
// test can prove a refused mail is not resent.
func startSMTPSinkRefusing(t *testing.T) (port int, mailFroms *atomic.Int32) {
	t.Helper()

	l, err := new(net.ListenConfig).Listen(t.Context(), "tcp", "127.0.0.1:0")
	require.NoError(t, err)
	t.Cleanup(func() {
		_ = l.Close()
	})

	mailFroms = &atomic.Int32{}

	go func() {
		for {
			conn, err := l.Accept()
			if err != nil {
				return
			}
			go func(conn net.Conn) {
				defer conn.Close()
				r := bufio.NewReader(conn)
				fmt.Fprintf(conn, "220 sink ESMTP\r\n")
				for {
					line, err := r.ReadString('\n')
					if err != nil {
						return
					}
					cmd := strings.ToUpper(strings.TrimSpace(line))
					switch {
					case strings.HasPrefix(cmd, "EHLO"), strings.HasPrefix(cmd, "HELO"):
						fmt.Fprintf(conn, "250-sink\r\n250 8BITMIME\r\n")
					case strings.HasPrefix(cmd, "MAIL FROM"):
						mailFroms.Add(1)
						fmt.Fprintf(conn, "550 go away\r\n")
					case strings.HasPrefix(cmd, "QUIT"):
						fmt.Fprintf(conn, "221 bye\r\n")
						return
					default:
						fmt.Fprintf(conn, "250 ok\r\n")
					}
				}
			}(conn)
		}
	}()

	return l.Addr().(*net.TCPAddr).Port, mailFroms
}

func setupMailerConfig(t *testing.T, host string, port int) {
	t.Helper()

	config.InitDefaultConfig()
	log.InitLogger()
	config.MailerEnabled.Set(true)
	config.MailerHost.Set(host)
	config.MailerPort.Set(port)
	config.MailerFromEmail.Set("mail@vikunja")
	config.MailerQueueTimeout.Set(2)
	// Set() overrides InitDefaultConfig's defaults, so reset the TLS forcing a prior test may have set.
	config.MailerForceStartTLS.Set(false)
	config.MailerForceSSL.Set(false)

	wasUnderTest := isUnderTest
	isUnderTest = false
	t.Cleanup(func() {
		isUnderTest = wasUnderTest
		StopMailDaemon()
	})
}

func TestStopMailDaemonDrainsQueue(t *testing.T) {
	port, received := startSMTPSink(t)
	setupMailerConfig(t, "127.0.0.1", port)

	StartMailDaemon()

	for i := range 3 {
		require.NoError(t, SendMail(&Opts{
			To:          fmt.Sprintf("test%d@example.com", i),
			Subject:     fmt.Sprintf("Test %d", i),
			Message:     "Hello",
			ContentType: ContentTypePlain,
		}))
	}

	StopMailDaemon()

	assert.Len(t, received, 3, "expected all queued mails to be delivered before StopMailDaemon returns")
	assert.Nil(t, Queue)
}

func TestStopMailDaemonMailerDisabled(t *testing.T) {
	config.InitDefaultConfig()
	config.MailerEnabled.Set(false)

	StartMailDaemon()
	assert.Nil(t, Queue)

	assert.NotPanics(t, StopMailDaemon)
}

func TestStopMailDaemonNeverStarted(t *testing.T) {
	setupMailerConfig(t, "", 587)

	StartMailDaemon()
	assert.Nil(t, Queue)

	assert.NotPanics(t, StopMailDaemon)
	assert.Nil(t, Queue)
}

func TestStopMailDaemonCalledTwice(t *testing.T) {
	port, _ := startSMTPSink(t)
	setupMailerConfig(t, "127.0.0.1", port)

	StartMailDaemon()

	assert.NotPanics(t, StopMailDaemon)
	assert.NotPanics(t, StopMailDaemon)
}

func TestStartMailDaemonClientInitFails(t *testing.T) {
	setupMailerConfig(t, "127.0.0.1", 0)

	StartMailDaemon()

	assert.Nil(t, Queue)
	require.NoError(t, SendMail(&Opts{To: "test@example.com", ContentType: ContentTypePlain}))
}

func TestSendMailQueueFullTimesOut(t *testing.T) {
	setupMailerConfig(t, "127.0.0.1", 587)

	original := enqueueTimeout
	enqueueTimeout = 10 * time.Millisecond
	Queue = make(chan *mail.Msg)
	t.Cleanup(func() {
		enqueueTimeout = original
		Queue = nil
	})

	err := SendMail(&Opts{To: "test@example.com", ContentType: ContentTypePlain})

	require.Error(t, err)
}

func TestForceStartTLSRefusesPlaintextServer(t *testing.T) {
	port, _ := startSMTPSink(t)

	dial := func(t *testing.T) error {
		c, err := getClient()
		require.NoError(t, err)
		defer c.Close()
		return c.DialWithContext(t.Context())
	}

	t.Run("opportunistic by default", func(t *testing.T) {
		setupMailerConfig(t, "127.0.0.1", port)
		require.NoError(t, dial(t))
	})

	t.Run("mandatory when forced", func(t *testing.T) {
		setupMailerConfig(t, "127.0.0.1", port)
		config.MailerForceStartTLS.Set(true)
		require.Error(t, dial(t))
	})
}

func TestSendMailWithRetryReconnectsAfterServerClosedConnection(t *testing.T) {
	port, received := startSMTPSinkClosingAfterFirst(t)
	setupMailerConfig(t, "127.0.0.1", port)

	c, err := getClient()
	require.NoError(t, err)
	t.Cleanup(func() { _ = c.Close() })

	first := getMessage(&Opts{To: "first@example.com", Subject: "first", Message: "one", ContentType: ContentTypePlain})
	open, err := sendMailWithRetry(c, first, false)
	require.NoError(t, err)
	require.True(t, open)

	// The server closed the connection after the first mail; the second must still go out on a
	// freshly dialed connection instead of failing until the idle timeout closes the socket.
	second := getMessage(&Opts{To: "second@example.com", Subject: "second", Message: "two", ContentType: ContentTypePlain})
	open, err = sendMailWithRetry(c, second, open)
	require.NoError(t, err)
	require.True(t, open)

	assert.Len(t, received, 2, "both mails must be delivered, the second after a reconnect")
}

func TestSendMailWithRetryDoesNotResendRefusedMail(t *testing.T) {
	port, mailFroms := startSMTPSinkRefusing(t)
	setupMailerConfig(t, "127.0.0.1", port)

	c, err := getClient()
	require.NoError(t, err)
	t.Cleanup(func() { _ = c.Close() })

	m := getMessage(&Opts{To: "refused@example.com", Subject: "refused", Message: "no", ContentType: ContentTypePlain})
	open, err := sendMailWithRetry(c, m, false)

	require.Error(t, err, "a refused mail must surface its error")
	assert.False(t, open)
	assert.Equal(t, int32(1), mailFroms.Load(), "a mail the server refused must not be sent a second time")
}
