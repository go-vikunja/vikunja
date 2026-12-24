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
	"sync"
	"testing"
	"time"

	"code.vikunja.io/api/pkg/config"
	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/i18n"
	"code.vikunja.io/api/pkg/mail"
	"code.vikunja.io/api/pkg/modules/keyvalue"
	"code.vikunja.io/api/pkg/notifications"
	"code.vikunja.io/api/pkg/utils"

	"github.com/pquerna/otp/totp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"xorm.io/xorm"
)

func TestTOTPPasscodeCannotBeReused(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	s := db.NewSession()
	defer s.Close()

	// Generate a valid TOTP passcode for user10's secret from the fixture
	// user10 has TOTP enabled with this secret in pkg/db/fixtures/totp.yml
	secret := "JBSWY3DPEHPK3PXP" //nolint:gosec // fixture secret, not a real credential
	passcode, err := totp.GenerateCode(secret, time.Now())
	require.NoError(t, err)

	user := &User{ID: 10}

	// First use should succeed
	_, err = ValidateTOTPPasscode(s, &TOTPPasscode{
		User:     user,
		Passcode: passcode,
	})
	require.NoError(t, err)

	// Second use of the same passcode should fail
	_, err = ValidateTOTPPasscode(s, &TOTPPasscode{
		User:     user,
		Passcode: passcode,
	})
	require.Error(t, err)
	assert.True(t, IsErrTOTPPasscodeUsed(err), "expected ErrTOTPPasscodeUsed, got: %v", err)
}

func TestTOTPPasscodeConcurrentUseSucceedsOnce(t *testing.T) {
	db.LoadAndAssertFixtures(t)

	const usedPrefix = "totp_used_10_"
	t.Cleanup(func() { require.NoError(t, keyvalue.DelPrefix(usedPrefix)) })

	const workers = 8
	sessions := make([]*xorm.Session, workers)
	for i := range sessions {
		sessions[i] = db.NewSession()
		defer sessions[i].Close()
	}

	// A non-atomic claim only loses the race in about 1 of 200 rounds.
	for range 2000 {
		require.NoError(t, keyvalue.DelPrefix(usedPrefix))
		passcode, err := totp.GenerateCode("JBSWY3DPEHPK3PXP", time.Now())
		require.NoError(t, err)

		errs := make([]error, workers)
		start := make(chan struct{})
		var wg sync.WaitGroup
		for i, s := range sessions {
			wg.Go(func() {
				<-start
				_, errs[i] = ValidateTOTPPasscode(s, &TOTPPasscode{User: &User{ID: 10}, Passcode: passcode})
			})
		}
		close(start)
		wg.Wait()

		succeeded := 0
		for _, err := range errs {
			if err == nil {
				succeeded++
				continue
			}
			require.True(t, IsErrTOTPPasscodeUsed(err), "expected ErrTOTPPasscodeUsed, got: %v", err)
		}
		require.Equal(t, 1, succeeded)
	}
}

func TestTOTPPasscodeWhitespaceVariantsCannotBeReused(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	s := db.NewSession()
	defer s.Close()

	secret := "JBSWY3DPEHPK3PXP" //nolint:gosec // fixture secret, not a real credential
	// Previous window: still valid, but not consumed by TestTOTPPasscodeCannotBeReused.
	passcode, err := totp.GenerateCode(secret, time.Now().Add(-30*time.Second))
	require.NoError(t, err)

	user := &User{ID: 10}

	_, err = ValidateTOTPPasscode(s, &TOTPPasscode{User: user, Passcode: " " + passcode + "\t"})
	require.NoError(t, err)

	for _, variant := range []string{passcode, " " + passcode, passcode + " ", "\n" + passcode + "\n"} {
		_, err = ValidateTOTPPasscode(s, &TOTPPasscode{User: user, Passcode: variant})
		require.Error(t, err, "variant %q", variant)
		assert.True(t, IsErrTOTPPasscodeUsed(err), "variant %q: expected ErrTOTPPasscodeUsed, got: %v", variant, err)
	}

	for _, invalid := range []string{passcode[:3] + " " + passcode[3:], "+" + passcode[1:], passcode + "0", ""} {
		_, err = ValidateTOTPPasscode(s, &TOTPPasscode{User: user, Passcode: invalid})
		require.Error(t, err, "invalid %q", invalid)
		assert.True(t, IsErrInvalidTOTPPasscode(err), "invalid %q: expected ErrInvalidTOTPPasscode, got: %v", invalid, err)
	}
}

func TestHandleFailedTOTPAuthLocksAccount(t *testing.T) {
	db.LoadAndAssertFixtures(t)

	user := &User{ID: 10}

	// keyvalue store is process-global; reset counter between runs.
	_ = keyvalue.Del(user.GetFailedTOTPAttemptsKey())
	gen := sessionAuthGeneration(t, user.ID)

	for i := 0; i < 10; i++ {
		s := db.NewSession()
		HandleFailedTOTPAuth(user)
		require.NoError(t, s.Rollback())
		require.NoError(t, s.Close())
	}

	s := db.NewSession()
	defer s.Close()
	fresh, err := GetUserByID(s, user.ID)
	require.Error(t, err)
	assert.True(t, IsErrAccountLocked(err), "expected ErrAccountLocked, got: %v", err)
	assert.Equal(t, StatusAccountLocked, fresh.Status)
	assert.Equal(t, gen+2, sessionAuthGeneration(t, user.ID), "must invalidate before and after commit")
}

func TestFailedLoginNotifications(t *testing.T) {
	config.MailerEnabled.Set(true)
	t.Cleanup(func() { config.MailerEnabled.Set(false) })
	t.Cleanup(mail.ResetSent)

	for _, tc := range []struct {
		name    string
		fail    func(*User)
		key     func(*User) string
		warning string
		lockout notifications.Notification
	}{
		{
			name:    "password",
			fail:    func(u *User) { handleFailedPassword(context.Background(), u) },
			key:     (*User).GetFailedPasswordAttemptsKey,
			warning: "notifications.login.failed.message",
			lockout: &AccountLockedAfterInvalidPasswordNotification{},
		},
		{
			name:    "totp",
			fail:    HandleFailedTOTPAuth,
			key:     (*User).GetFailedTOTPAttemptsKey,
			warning: "notifications.totp.invalid.message",
			lockout: &PasswordAccountLockedAfterInvalidTOTPNotification{},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db.LoadAndAssertFixtures(t)
			s := db.NewSession()
			u, err := GetUserWithEmail(s, &User{ID: 10})
			require.NoError(t, err)
			require.NoError(t, s.Close())
			require.NoError(t, keyvalue.Del(tc.key(u)))
			mail.ResetSent()

			var sent []int
			for range 9 {
				tc.fail(u)
				sent = append(sent, len(mail.SentMails()))
			}
			require.Equal(t, []int{0, 0, 1, 1, 1, 1, 1, 1, 1}, sent)
			assert.Contains(t, mail.SentMails()[0].Message, i18n.T("en", tc.warning))

			notifications.Fake()
			t.Cleanup(notifications.Unfake)
			tc.fail(u)
			notifications.AssertSent(t, tc.lockout)
		})
	}
}

func TestHandleFailedTOTPAuthLockoutCanBeUnlockedByPasswordReset(t *testing.T) {
	db.LoadAndAssertFixtures(t)

	user := &User{ID: 10}
	// keyvalue store is process-global; reset counter between runs.
	_ = keyvalue.Del(user.GetFailedTOTPAttemptsKey())

	for i := 0; i < 10; i++ {
		s := db.NewSession()
		HandleFailedTOTPAuth(user)
		require.NoError(t, s.Rollback())
		require.NoError(t, s.Close())
	}

	// Fetch the token from the DB (not a fresh one) so regressions where
	// the lockout flow fails to persist a reset token are caught.
	s := db.NewSession()
	defer s.Close()
	full, err := GetUserByID(s, user.ID)
	require.Error(t, err)
	require.True(t, IsErrAccountLocked(err))
	require.Equal(t, StatusAccountLocked, full.Status)

	tokens, err := getTokensForKind(s, full, TokenPasswordReset)
	require.NoError(t, err)
	require.NotEmpty(t, tokens, "HandleFailedTOTPAuth should have persisted a password reset token")
	token := tokens[len(tokens)-1]
	// Tokens are stored hashed and the cleartext is never persisted, so overwrite
	// the stored hash with a known value's hash to exercise the reset end-to-end.
	const rawToken = "totp-lockout-reset-token"
	token.Token = utils.Sha256Hex(rawToken)
	_, err = s.Where("id = ?", token.ID).Cols("token").Update(token)
	require.NoError(t, err)
	require.NoError(t, s.Commit())

	s2 := db.NewSession()
	defer s2.Close()
	_, err = ResetPassword(s2, &PasswordReset{
		Token:       rawToken,
		NewPassword: "new-password-123",
	})
	require.NoError(t, err)
	require.NoError(t, s2.Commit())

	s3 := db.NewSession()
	defer s3.Close()
	unlocked, err := GetUserByID(s3, user.ID)
	require.NoError(t, err)
	assert.Equal(t, StatusActive, unlocked.Status)
}

func TestEnrollTOTPRequiresPassword(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	s := db.NewSession()
	defer s.Close()

	u, err := GetUserByID(s, 2)
	require.NoError(t, err)
	_ = keyvalue.Del(reauthAttemptsKey(u.ID))

	_, err = EnrollTOTP(context.Background(), s, u, "wrong")
	assert.True(t, IsErrWrongUsernameOrPassword(err), "got %v", err)
	assert.Equal(t, int64(1), kvCount(t, reauthAttemptsKey(u.ID)))
	db.AssertMissing(t, "totp", map[string]any{"user_id": u.ID})

	enrolled, err := EnrollTOTP(context.Background(), s, u, "12345678")
	require.NoError(t, err)
	assert.False(t, enrolled.Enabled)
}

func TestEnableTOTPRequiresPassword(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	s := db.NewSession()
	defer s.Close()

	u, err := GetUserByID(s, 1)
	require.NoError(t, err)
	_ = keyvalue.Del(reauthAttemptsKey(u.ID))

	passcode, err := totp.GenerateCode("HXDMVJECJJWSRB3HWIZR4IFUGFTMXBOZ", time.Now())
	require.NoError(t, err)

	err = EnableTOTP(context.Background(), s, u, "wrong", passcode)
	assert.True(t, IsErrWrongUsernameOrPassword(err), "got %v", err)

	err = EnableTOTP(context.Background(), s, u, "12345678", passcode)
	require.NoError(t, err)
	enabled, err := TOTPEnabledForUser(s, u)
	require.NoError(t, err)
	assert.True(t, enabled)
}

func TestTOTPPasswordChange(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	s := db.NewSession()
	defer s.Close()
	for _, id := range []int64{1, 10} {
		u, err := GetUserByID(s, id)
		require.NoError(t, err)
		require.NoError(t, UpdateUserPassword(s, u, "new-password"))
		row, err := GetTOTPForUser(s, u)
		if id == 1 {
			require.ErrorAs(t, err, &ErrTOTPNotEnabled{})
			continue
		}
		require.NoError(t, err)
		require.True(t, row.Enabled)
		u, err = GetUserWithEmail(s, &User{ID: id})
		require.NoError(t, err)
		_, err = EnrollTOTP(context.Background(), s, u, "new-password")
		require.ErrorAs(t, err, &ErrTOTPAlreadyEnabled{})
	}
}
