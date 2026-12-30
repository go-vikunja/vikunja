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

package user

import (
	"context"
	"regexp"
	"testing"
	"testing/synctest"
	"time"

	"code.vikunja.io/api/pkg/config"
	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/mail"
	"code.vikunja.io/api/pkg/modules/keyvalue"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"xorm.io/xorm"
)

func confirmTokenFromSentMail(t *testing.T) string {
	t.Helper()
	return tokenFromSentMail(t, "userEmailConfirm")
}

func tokenFromSentMail(t *testing.T, action string) string {
	t.Helper()
	pattern := regexp.MustCompile(`#` + regexp.QuoteMeta(action) + `=([^"'\s<&]+)`)
	for _, sent := range mail.SentMails() {
		matches := pattern.FindStringSubmatch(sent.Message + sent.HTMLMessage)
		if len(matches) == 2 {
			return matches[1]
		}
	}
	t.Fatalf("no mail with a %s link was sent", action)
	return ""
}

func resetEmailConfirmationCooldown(t *testing.T, userID int64) {
	require.NoError(t, keyvalue.Del(emailConfirmationCooldownKey(userID)))
}

func backdateToken(t *testing.T, s *xorm.Session, tokenID int64, created time.Time) {
	_, err := s.Where("id = ?", tokenID).Cols("created").Update(&Token{Created: created})
	require.NoError(t, err)
}

func TestUpdateEmail(t *testing.T) {
	t.Run("mailer enabled keeps old email until confirmed", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		config.MailerEnabled.Set(true)
		defer config.MailerEnabled.Set(false)

		resetEmailConfirmationCooldown(t, 1)
		mail.ResetSent()
		err := UpdateEmail(s, &EmailUpdate{User: &User{ID: 1}, NewEmail: "new1@example.com"})
		require.NoError(t, err)
		require.NoError(t, s.Commit())

		sent := mail.SentMails()
		require.Len(t, sent, 2)
		assert.Equal(t, "new1@example.com", sent[0].To)

		s2 := db.NewSession()
		defer s2.Close()
		updated, err := GetUserWithEmail(s2, &User{ID: 1})
		require.NoError(t, err)
		assert.Equal(t, StatusActive, updated.Status)
		assert.Equal(t, "user1@example.com", updated.Email)
		assert.Equal(t, "new1@example.com", updated.PendingEmail)

		tokens, err := getTokensForKind(s2, updated, TokenEmailConfirm)
		require.NoError(t, err)
		assert.Len(t, tokens, 1)

		// User can still log in with the old address.
		_, err = CheckUserCredentials(context.Background(), s2, &Login{Username: "user1@example.com", Password: "12345678"})
		require.NoError(t, err)
	})

	t.Run("mailer enabled second change replaces pending", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		config.MailerEnabled.Set(true)
		defer config.MailerEnabled.Set(false)

		resetEmailConfirmationCooldown(t, 1)
		require.NoError(t, UpdateEmail(s, &EmailUpdate{User: &User{ID: 1}, NewEmail: "typo@example.com"}))
		resetEmailConfirmationCooldown(t, 1)
		require.NoError(t, UpdateEmail(s, &EmailUpdate{User: &User{ID: 1}, NewEmail: "fixed@example.com"}))
		require.NoError(t, s.Commit())

		s2 := db.NewSession()
		defer s2.Close()
		updated, err := GetUserWithEmail(s2, &User{ID: 1})
		require.NoError(t, err)
		assert.Equal(t, "fixed@example.com", updated.PendingEmail)

		tokens, err := getTokensForKind(s2, updated, TokenEmailConfirm)
		require.NoError(t, err)
		assert.Len(t, tokens, 1)
	})

	t.Run("mailer disabled applies immediately", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		config.MailerEnabled.Set(false)

		err := UpdateEmail(s, &EmailUpdate{User: &User{ID: 2}, NewEmail: "new2@example.com"})
		require.NoError(t, err)
		require.NoError(t, s.Commit())

		s2 := db.NewSession()
		defer s2.Close()
		updated, err := GetUserWithEmail(s2, &User{ID: 2})
		require.NoError(t, err)
		assert.Equal(t, StatusActive, updated.Status)
		assert.Equal(t, "new2@example.com", updated.Email)
		assert.Empty(t, updated.PendingEmail)
	})

	t.Run("email already taken", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		err := UpdateEmail(s, &EmailUpdate{User: &User{ID: 1}, NewEmail: "user2@example.com"})
		require.Error(t, err)
		assert.True(t, IsErrUserEmailExists(err))
	})

	t.Run("own email rejected", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		err := UpdateEmail(s, &EmailUpdate{User: &User{ID: 1}, NewEmail: "user1@example.com"})
		require.Error(t, err)
		assert.True(t, IsErrUserEmailExists(err))
	})

	t.Run("second change within cooldown", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		config.MailerEnabled.Set(true)
		defer config.MailerEnabled.Set(false)

		resetEmailConfirmationCooldown(t, 1)
		require.NoError(t, UpdateEmail(s, &EmailUpdate{User: &User{ID: 1}, NewEmail: "new1@example.com"}))

		err := UpdateEmail(s, &EmailUpdate{User: &User{ID: 1}, NewEmail: "other1@example.com"})
		require.Error(t, err)
		assert.True(t, IsErrEmailConfirmationCooldown(err))
	})

	t.Run("cooldown survives cancel", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		config.MailerEnabled.Set(true)
		defer config.MailerEnabled.Set(false)

		resetEmailConfirmationCooldown(t, 2)
		require.NoError(t, UpdateEmail(s, &EmailUpdate{User: &User{ID: 2}, NewEmail: "new2@example.com"}))
		require.NoError(t, CancelEmailUpdate(s, &User{ID: 2}))

		err := UpdateEmail(s, &EmailUpdate{User: &User{ID: 2}, NewEmail: "other2@example.com"})
		require.Error(t, err)
		assert.True(t, IsErrEmailConfirmationCooldown(err))
	})

	t.Run("notifies the current address", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		config.MailerEnabled.Set(true)
		defer config.MailerEnabled.Set(false)

		resetEmailConfirmationCooldown(t, 1)
		mail.ResetSent()
		require.NoError(t, UpdateEmail(s, &EmailUpdate{User: &User{ID: 1}, NewEmail: "new1@example.com"}))

		sent := mail.SentMails()
		require.Len(t, sent, 2)
		assert.Equal(t, "new1@example.com", sent[0].To)
		assert.Equal(t, "user1@example.com", sent[1].To)
	})
}

func TestCancelEmailUpdate(t *testing.T) {
	t.Run("discards pending change", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		config.MailerEnabled.Set(true)
		defer config.MailerEnabled.Set(false)

		resetEmailConfirmationCooldown(t, 1)
		require.NoError(t, UpdateEmail(s, &EmailUpdate{User: &User{ID: 1}, NewEmail: "new1@example.com"}))
		require.NoError(t, CancelEmailUpdate(s, &User{ID: 1}))
		require.NoError(t, s.Commit())

		s2 := db.NewSession()
		defer s2.Close()
		updated, err := GetUserWithEmail(s2, &User{ID: 1})
		require.NoError(t, err)
		assert.Equal(t, "user1@example.com", updated.Email)
		assert.Empty(t, updated.PendingEmail)

		tokens, err := getTokensForKind(s2, updated, TokenEmailConfirm)
		require.NoError(t, err)
		assert.Empty(t, tokens)
	})

	t.Run("nothing pending", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		err := CancelEmailUpdate(s, &User{ID: 1})
		require.Error(t, err)
		assert.True(t, IsErrNoPendingEmail(err))
	})
}

func TestResendEmailConfirmation(t *testing.T) {
	t.Run("nothing pending", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		err := ResendEmailConfirmation(s, &User{ID: 1})
		require.Error(t, err)
		assert.True(t, IsErrNoPendingEmail(err))
	})

	t.Run("pending rotates token", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		config.MailerEnabled.Set(true)
		defer config.MailerEnabled.Set(false)

		resetEmailConfirmationCooldown(t, 1)
		require.NoError(t, UpdateEmail(s, &EmailUpdate{User: &User{ID: 1}, NewEmail: "new1@example.com"}))
		before, err := getTokensForKind(s, &User{ID: 1}, TokenEmailConfirm)
		require.NoError(t, err)
		require.Len(t, before, 1)
		resetEmailConfirmationCooldown(t, 1)

		mail.ResetSent()
		require.NoError(t, ResendEmailConfirmation(s, &User{ID: 1}))
		after, err := getTokensForKind(s, &User{ID: 1}, TokenEmailConfirm)
		require.NoError(t, err)
		require.Len(t, after, 1)
		assert.NotEqual(t, before[0].Token, after[0].Token)

		sent := mail.LastSent()
		require.NotNil(t, sent)
		assert.Equal(t, "new1@example.com", sent.To)
	})

	t.Run("within cooldown", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		config.MailerEnabled.Set(true)
		defer config.MailerEnabled.Set(false)

		resetEmailConfirmationCooldown(t, 1)
		require.NoError(t, UpdateEmail(s, &EmailUpdate{User: &User{ID: 1}, NewEmail: "new1@example.com"}))
		before, err := getTokensForKind(s, &User{ID: 1}, TokenEmailConfirm)
		require.NoError(t, err)
		require.Len(t, before, 1)

		mail.ResetSent()
		err = ResendEmailConfirmation(s, &User{ID: 1})
		require.Error(t, err)
		assert.True(t, IsErrEmailConfirmationCooldown(err))
		assert.Nil(t, mail.LastSent())

		after, err := getTokensForKind(s, &User{ID: 1}, TokenEmailConfirm)
		require.NoError(t, err)
		require.Len(t, after, 1)
		assert.Equal(t, before[0].Token, after[0].Token)
	})

	t.Run("after the cooldown", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		config.MailerEnabled.Set(true)
		defer config.MailerEnabled.Set(false)
		resetEmailConfirmationCooldown(t, 1)

		synctest.Test(t, func(t *testing.T) {
			s := db.NewSession()
			defer s.Close()

			require.NoError(t, UpdateEmail(s, &EmailUpdate{User: &User{ID: 1}, NewEmail: "new1@example.com"}))
			time.Sleep(emailConfirmationResendCooldown)
			require.NoError(t, ResendEmailConfirmation(s, &User{ID: 1}))
		})
	})
}

func TestChangeUserEmail(t *testing.T) {
	t.Run("verifies the password of the authenticated account", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		require.NoError(t, UpdateUserPassword(s, &User{ID: 2}, "user2password"))

		// The username points at another account, e.g. a stale token claim.
		err := ChangeUserEmail(context.Background(), s, &User{ID: 1, Username: "user2"}, "user2password", "new1@example.com")
		require.Error(t, err)
		assert.True(t, IsErrWrongUsernameOrPassword(err))

		s2 := db.NewSession()
		defer s2.Close()
		updated, err := GetUserWithEmail(s2, &User{ID: 1})
		require.NoError(t, err)
		assert.Equal(t, "user1@example.com", updated.Email)
		assert.Empty(t, updated.PendingEmail)
	})
	t.Run("changes the email", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		require.NoError(t, ChangeUserEmail(context.Background(), s, &User{ID: 1}, "12345678", "new1@example.com"))

		updated, err := GetUserWithEmail(s, &User{ID: 1})
		require.NoError(t, err)
		assert.Equal(t, "new1@example.com", updated.Email)
	})
}
