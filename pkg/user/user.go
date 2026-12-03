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
	"encoding/json"
	"errors"
	"fmt"
	"net/mail"
	"reflect"
	"strconv"
	"time"

	"code.vikunja.io/api/pkg/config"
	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/events"
	"code.vikunja.io/api/pkg/log"
	"code.vikunja.io/api/pkg/modules/keyvalue"
	"code.vikunja.io/api/pkg/notifications"
	"code.vikunja.io/api/pkg/web"

	"github.com/golang-jwt/jwt/v5"
	"github.com/labstack/echo/v5"
	"golang.org/x/crypto/bcrypt"
	"xorm.io/builder"
	"xorm.io/xorm"
	"xorm.io/xorm/schemas"
)

// IsErrUserStatusError returns true if the error is an ErrAccountDisabled or ErrAccountLocked.
func IsErrUserStatusError(err error) bool {
	return IsErrAccountDisabled(err) || IsErrAccountLocked(err)
}

// Login Object to recive user credentials in JSON format
type Login struct {
	// The username used to log in.
	Username string `json:"username"`
	// The password for the user.
	Password string `json:"password"`
	// The totp passcode of a user. Only needs to be provided when enabled.
	TOTPPasscode string `json:"totp_passcode"`
	// If true, the token returned will be valid a lot longer than default. Useful for "remember me" style logins.
	LongToken bool `json:"long_token"`
}

type Status int

func (s Status) String() string {
	switch s {
	case StatusActive:
		return "Active"
	case StatusEmailConfirmationRequired:
		return "Email Confirmation required"
	case StatusDisabled:
		return "Disabled"
	case StatusAccountLocked:
		return "Locked"
	}

	return "Unknown"
}

const (
	StatusActive Status = iota
	StatusEmailConfirmationRequired
	StatusDisabled
	StatusAccountLocked
)

// User holds information about an user
type User struct {
	// The unique, numeric id of this user.
	ID int64 `xorm:"bigint autoincr not null unique pk" json:"id" param:"bot" readOnly:"true" doc:"The unique, numeric id of this user."`
	// The full name of the user.
	Name string `xorm:"text null" json:"name" doc:"The full name of the user."`
	// The username of the user. Is always unique.
	Username string `xorm:"varchar(250) not null unique" json:"username" valid:"length(1|250)" minLength:"1" maxLength:"250" doc:"The username of the user. Is always unique. For bot users it must start with the 'bot-' prefix."`
	Password string `xorm:"varchar(250) null" json:"-"`
	// The user's email address.
	Email string `xorm:"varchar(250) null" json:"email,omitempty" valid:"email,length(0|250)" maxLength:"250" doc:"The user's email address. Always empty for bot users."`
	// New address awaiting confirmation; only becomes Email once the confirm token is used.
	PendingEmail string `xorm:"varchar(250) null" json:"-"`

	Status Status `xorm:"default 0" json:"-"`

	IsAdmin bool `xorm:"not null default false" json:"-"`

	// Guests can only access the one project they are bound to.
	IsGuest bool `xorm:"not null default false" json:"is_guest" readOnly:"true" doc:"Whether this user is a guest, limited to a single project."`

	AvatarProvider string `xorm:"varchar(255) null" json:"-"`
	AvatarFileID   int64  `xorm:"null index" json:"-"`

	// Issuer and Subject contain the issuer and subject from the source the user authenticated with.
	Issuer  string `xorm:"text null" json:"-"`
	Subject string `xorm:"text null" json:"-"`

	EmailRemindersEnabled        bool   `xorm:"bool default true" json:"-"`
	DiscoverableByName           bool   `xorm:"bool default false index" json:"-"`
	DiscoverableByEmail          bool   `xorm:"bool default false index" json:"-"`
	OverdueTasksRemindersEnabled bool   `xorm:"bool default true index" json:"-"`
	OverdueTasksRemindersTime    string `xorm:"varchar(5) not null default '09:00'" json:"-"`
	DefaultProjectID             int64  `xorm:"bigint null index" json:"-"`
	// BotOwnerID is the ID of the owning (human) user if this user is a bot.
	// A non-zero value means this user is a bot and cannot authenticate via password.
	BotOwnerID int64  `xorm:"bigint null index" json:"bot_owner_id,omitempty" readOnly:"true" doc:"The id of the owning (human) user. Set by the server on creation; a non-zero value means this user is a bot."`
	WeekStart  int    `xorm:"null" json:"-"`
	Language   string `xorm:"varchar(50) null" json:"-" valid:"language"`
	Timezone   string `xorm:"varchar(255) null" json:"-"`

	// The user who created this bot. Only set for bot users.
	BotOwner *User `xorm:"-" json:"bot_owner,omitempty" readOnly:"true" doc:"The user who created this bot. Only set for bot users."`

	DeletionScheduledAt      time.Time `xorm:"datetime null" json:"-"`
	DeletionLastReminderSent time.Time `xorm:"datetime null" json:"-"`

	FrontendSettings   interface{}    `xorm:"json null" json:"-"`
	ExtraSettingsLinks map[string]any `xorm:"json null" json:"-"`

	ExportFileID int64 `xorm:"bigint null index" json:"-"`

	// A timestamp when this task was created. You cannot change this value.
	Created time.Time `xorm:"created not null" json:"created" readOnly:"true" doc:"A timestamp when this user was created. You cannot change this value."`
	// A timestamp when this task was last updated. You cannot change this value.
	Updated time.Time `xorm:"updated not null" json:"updated" readOnly:"true" doc:"A timestamp when this user was last updated. You cannot change this value."`

	web.Auth `xorm:"-" json:"-"`
}

// RouteForMail routes all notifications for a user to its email address
func (u *User) RouteForMail() (string, error) {

	if u.Email == "" {
		s := db.NewSession()
		defer s.Close()
		user, err := getUser(s, &User{ID: u.ID}, true)
		if err != nil && !IsErrUserStatusError(err) {
			return "", err
		}
		return user.Email, nil
	}

	return u.Email, nil
}

// RouteForDB routes all notifications for a user to their id
func (u *User) RouteForDB() int64 {
	return u.ID
}

// deliveredToLockedAccount marks notifications a locked account needs to recover from the lock.
type deliveredToLockedAccount interface {
	deliveredToLockedAccount()
}

// DeliveredToDisabledGuest marks the notifications a disabled guest may still receive.
type DeliveredToDisabledGuest interface {
	DeliveredToDisabledGuest()
}

func (u *User) ShouldNotify(notification notifications.Notification, sessions ...*xorm.Session) (bool, error) {
	if u.IsBot() {
		return false, nil
	}
	var s *xorm.Session
	if len(sessions) > 0 && sessions[0] != nil {
		s = sessions[0]
	} else {
		s = db.NewSession()
		defer s.Close()
	}
	loaded, err := getUser(s, &User{ID: u.ID}, true)
	if err == nil && loaded.IsPendingGuest() {
		// The invite mail is the only mail an unconfirmed address may get.
		_, invite := notification.(DeliveredToPendingGuest)
		return invite, nil
	}
	if _, recovery := notification.(deliveredToLockedAccount); recovery && IsErrAccountLocked(err) {
		return true, nil
	}
	if _, unbound := notification.(DeliveredToDisabledGuest); unbound && IsErrAccountDisabled(err) {
		return true, nil
	}
	if IsErrUserStatusError(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

func (u *User) Lang() string {
	return u.Language
}

// GetID implements the Auth interface
func (u *User) GetID() int64 {
	return u.ID
}

// IsBot reports whether this user is a bot (owned by another user).
func (u *User) IsBot() bool {
	return u.BotOwnerID > 0
}

// OwnsAvatarFile is false for the default avatar file, which every new account shares.
func (u *User) OwnsAvatarFile() bool {
	return u.AvatarFileID != 0 && u.AvatarFileID != config.DefaultSettingsAvatarFileID.GetInt64()
}

// TableName returns the table name for users
func (*User) TableName() string {
	return "users"
}

// GetName returns the name if the user has one and the username otherwise.
func (u *User) GetName() string {
	if u.Name != "" {
		return u.Name
	}

	return u.Username
}

// GetNameAndFromEmail returns the name and email address for a user. Useful to use in notifications.
func (u *User) GetNameAndFromEmail() string {
	// Use RFC 5322 compliant address formatting to properly handle special characters like @ in names
	addr := mail.Address{
		Name:    u.GetName() + " via Vikunja",
		Address: config.MailerFromEmail.GetString(),
	}
	return addr.String()
}

func (u *User) GetFailedTOTPAttemptsKey() string {
	return "failed_totp_attempts_" + strconv.FormatInt(u.ID, 10)
}

func (u *User) GetFailedPasswordAttemptsKey() string {
	return "failed_password_attempts_" + strconv.FormatInt(u.ID, 10)
}

// GetFromAuth returns a user object from a web.Auth object and returns an error if the underlying type
// is not a user object
func GetFromAuth(a web.Auth) (*User, error) {
	u, is := a.(*User)
	if !is {
		typ := reflect.TypeOf(a)
		if typ.String() == "*models.LinkSharing" {
			return nil, &ErrMustNotBeLinkShare{}
		}
		return &User{}, fmt.Errorf("user is not user element, is %s", typ)
	}
	return u, nil
}

// APIUserPassword represents a user object without timestamps and a json password field.
type APIUserPassword struct {
	// The user's username. Cannot contain anything that looks like an url or whitespaces.
	Username string `json:"username" valid:"length(3|250),username" minLength:"3" maxLength:"250"`
	// The user's password in clear text. Only used when registering the user. The maximum limi is 72 bytes, which may be less than 72 characters. This is due to the limit in the bcrypt hashing algorithm used to store passwords in Vikunja.
	Password string `json:"password" valid:"bcrypt_password" minLength:"8" maxLength:"72"`
	// The user's email address
	Email string `json:"email" valid:"email,length(0|250)" maxLength:"250"`
}

func userMemoKey(id int64) string { return "user-" + strconv.FormatInt(id, 10) }

// GetUserByID returns user by its ID
func GetUserByID(s *xorm.Session, id int64) (user *User, err error) {
	// Apparently xorm does otherwise look for all users but return only one, which leads to returning one even if the ID is 0
	if id < 1 {
		return &User{}, ErrUserDoesNotExist{}
	}

	// The memo holds the raw row, shared with GetUsersByIDs, so the status gate runs on every hit.
	raw, err := db.Remember(s, userMemoKey(id), func() (*User, error) {
		return loadUser(s, &User{ID: id}, false)
	})
	if err != nil {
		return &User{}, err
	}

	u := *raw
	if err := AttachBotOwners(s, &u); err != nil {
		return &User{}, err
	}
	return &u, finishLoadedUser(&u)
}

// Unlike GetUserByID, also refuses accounts awaiting email confirmation, which is how admins freeze one.
func GetUserByIDForAuth(s *xorm.Session, id int64) (*User, error) {
	u, err := GetUserByID(s, id)
	if err != nil {
		return u, err
	}
	return u, checkUserAndBotOwnerCanAuthenticate(s, u)
}

func GetUserByUsernameForAuth(s *xorm.Session, username string) (*User, error) {
	u, err := GetUserByUsername(s, username)
	if err != nil {
		return u, err
	}
	return u, checkUserAndBotOwnerCanAuthenticate(s, u)
}

// Disabling an owner doesn't touch their bots' status, so a bot inherits the owner's gate.
func checkUserAndBotOwnerCanAuthenticate(s *xorm.Session, u *User) error {
	if err := CheckUserCanAuthenticate(u); err != nil || !u.IsBot() {
		return err
	}
	_, err := GetUserByIDForAuth(s, u.BotOwnerID)
	return err
}

func CheckUserCanAuthenticate(u *User) error {
	switch u.Status {
	case StatusEmailConfirmationRequired:
		return ErrEmailNotConfirmed{UserID: u.ID}
	case StatusDisabled:
		return &ErrAccountDisabled{UserID: u.ID}
	case StatusAccountLocked:
		return &ErrAccountLocked{UserID: u.ID}
	case StatusActive:
	}
	return nil
}

func IsErrUserCannotAuthenticate(err error) bool {
	return IsErrUserStatusError(err) || IsErrEmailNotConfirmed(err)
}

// GetUserByUsername gets a user from its username. This is an extra function to be able to add an extra error check.
func GetUserByUsername(s *xorm.Session, username string) (user *User, err error) {
	if username == "" {
		return &User{}, ErrUserDoesNotExist{}
	}

	return getUser(s, &User{Username: username}, false)
}

// GetUsersByUsername returns a slice of users with the provided usernames
func GetUsersByUsername(s *xorm.Session, usernames []string, withEmails bool) (users map[int64]*User, err error) {
	if len(usernames) == 0 {
		return
	}

	users = make(map[int64]*User)
	err = s.In("username", usernames).Find(&users)
	if err != nil {
		return
	}

	if !withEmails {
		for _, u := range users {
			u.Email = ""
		}
	}

	return
}

// GetUserWithEmail returns a user object with email
func GetUserWithEmail(s *xorm.Session, user *User) (userOut *User, err error) {
	return getUser(s, user, true)
}

// GetUsersByIDs returns a map of users from a slice of user ids
func GetUsersByIDs(s *xorm.Session, userIDs []int64) (users map[int64]*User, err error) {
	loaded, err := db.RememberEach(s, userIDs, userMemoKey, func(missing []int64) (map[int64]*User, error) {
		return GetUsersByCond(s, builder.In("id", missing))
	})
	if err != nil {
		return nil, err
	}

	users = make(map[int64]*User, len(loaded))
	for id, u := range loaded {
		copied := *u
		users[id] = &copied
	}

	bots := make([]*User, 0, len(users))
	for _, u := range users {
		bots = append(bots, u)
	}
	if err := AttachBotOwners(s, bots...); err != nil {
		return nil, err
	}
	return users, nil
}

// AttachBotOwners sets BotOwner on every bot in users, loading all owners in one query.
// Owners skip the disabled/locked gate: a bot's activity stays visible after its owner is disabled.
func AttachBotOwners(s *xorm.Session, users ...*User) error {
	ownerIDs := make([]int64, 0, len(users))
	for _, u := range users {
		if u.IsBot() && u.BotOwner == nil {
			ownerIDs = append(ownerIDs, u.BotOwnerID)
		}
	}
	if len(ownerIDs) == 0 {
		return nil
	}

	owners, err := db.RememberEach(s, ownerIDs, userMemoKey, func(missing []int64) (map[int64]*User, error) {
		return GetUsersByCond(s, builder.In("id", missing))
	})
	if err != nil {
		return err
	}

	copies := make(map[int64]*User, len(owners))
	for id, o := range owners {
		copied := *o
		copies[id] = &copied
	}
	for _, u := range users {
		if u.IsBot() && u.BotOwner == nil {
			u.BotOwner = copies[u.BotOwnerID]
		}
	}
	return nil
}

func GetUsersByCond(s *xorm.Session, cond builder.Cond) (users map[int64]*User, err error) {
	users = make(map[int64]*User)

	err = s.Where(cond).Find(&users)
	if err != nil {
		return
	}

	// Obfuscate all user emails
	for _, u := range users {
		u.Email = ""
	}

	return
}

func loadUser(s *xorm.Session, user *User, withEmail bool) (userOut *User, err error) {
	userOut = &User{} // To prevent a panic if user is nil
	*userOut = *user
	exists, err := s.Get(userOut)
	if err != nil {
		return nil, err
	}
	if !exists {
		return &User{}, ErrUserDoesNotExist{UserID: user.ID}
	}

	if !withEmail {
		userOut.Email = ""
	}

	return userOut, nil
}

func getUser(s *xorm.Session, user *User, withEmail bool) (userOut *User, err error) {
	userOut, err = loadUser(s, user, withEmail)
	if err != nil {
		return userOut, err
	}

	return userOut, finishLoadedUser(userOut)
}

func finishLoadedUser(u *User) error {
	if u.OverdueTasksRemindersTime == "" {
		u.OverdueTasksRemindersTime = "09:00"
	}

	if u.Status == StatusDisabled {
		return &ErrAccountDisabled{UserID: u.ID}
	}

	if u.Status == StatusAccountLocked {
		return &ErrAccountLocked{UserID: u.ID}
	}

	return nil
}

func getUserByUsernameOrEmail(s *xorm.Session, usernameOrEmail string) (u *User, err error) {
	u = &User{}
	exists, err := s.
		Where("username = ? OR email = ?", usernameOrEmail, usernameOrEmail).
		Get(u)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, ErrUserDoesNotExist{}
	}

	u.Email = ""
	return
}

// CheckUserCredentials checks user credentials. The context carries request
// metadata for the audit trail of failed attempts. Rolls s back on a wrong password.
func CheckUserCredentials(ctx context.Context, s *xorm.Session, u *Login) (*User, error) {
	// Check if we have any credentials
	if u.Password == "" || u.Username == "" {
		return nil, ErrNoUsernamePassword{}
	}

	// Check if the user exists
	user, err := getUserByUsernameOrEmail(s, u.Username)
	if err != nil {
		// hashing the password takes a long time, so we hash something to not make it clear if the username was wrong
		_, _ = bcrypt.GenerateFromPassword([]byte(u.Username), config.ServiceBcryptRounds.GetInt())
		return nil, ErrWrongUsernameOrPassword{}
	}

	if user.Issuer != IssuerLocal {
		return user, &ErrAccountIsNotLocal{UserID: user.ID}
	}

	// The user is invalid if they need to verify their email address
	if user.Status == StatusEmailConfirmationRequired {
		return &User{}, ErrEmailNotConfirmed{UserID: user.ID}
	}

	if err := CheckUserPasswordCountingFailures(ctx, s, user, u.Password); err != nil {
		return user, err
	}

	// After successful password verification, check if the account is disabled or locked
	if user.Status == StatusDisabled {
		return nil, &ErrAccountDisabled{UserID: user.ID}
	}
	if user.Status == StatusAccountLocked {
		return nil, &ErrAccountLocked{UserID: user.ID}
	}

	return user, nil
}

func (u *User) IsLocalUser() bool {
	return u.Issuer == IssuerLocal
}

// CheckUserPasswordCountingFailures is CheckUserPassword, but a wrong password
// counts toward the account lockout. It rolls back s on a wrong password.
func CheckUserPasswordCountingFailures(ctx context.Context, s *xorm.Session, user *User, password string) error {
	err := CheckUserPassword(user, password)
	if IsErrWrongUsernameOrPassword(err) {
		// Rolled back first: a lockout needs its own write lock on SQLite.
		_ = s.Rollback()
		handleFailedPassword(ctx, user)
	}
	return err
}

func handleFailedPassword(ctx context.Context, user *User) {
	if err := events.DispatchWithContext(ctx, &LoginFailedEvent{User: user}); err != nil {
		log.Errorf("Could not dispatch login failed event: %s", err)
	}

	// Already locked or disabled: counting on would resend the lockout mail.
	if user.Status != StatusActive {
		return
	}

	key := user.GetFailedPasswordAttemptsKey()
	err := keyvalue.IncrBy(key, 1)
	if err != nil {
		log.Errorf("Could not set failed password attempts: %s", err)
		return
	}

	attempts, _, err := keyvalue.GetInt64(key)
	if err != nil {
		log.Errorf("Could not get failed password attempts for user %d: %s", user.ID, err)
		return
	}
	if attempts == 3 {
		err = notifications.Notify(user, &FailedLoginAttemptNotification{
			User: user,
		})
		if err != nil {
			log.Errorf("Could not send invalid password mail to user: %s", err)
		}
		return
	}

	if attempts < maxFailedLoginAttempts {
		return
	}

	lockAccount(user, key, &AccountLockedAfterInvalidPasswordNotification{User: user})
}

// CheckUserPassword checks and verifies a user's password. The user object needs to contain the hashed password from the database.
func CheckUserPassword(user *User, password string) error {
	err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))
	if err != nil {
		if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
			return ErrWrongUsernameOrPassword{}
		}
		return err
	}

	return nil
}

// GetCurrentUserFromDB gets a user from jwt claims and returns the full user from the db.
func GetCurrentUserFromDB(s *xorm.Session, c *echo.Context) (user *User, err error) {
	u, err := GetCurrentUser(c)
	if err != nil {
		return nil, err
	}

	return GetUserByID(s, u.ID)
}

// GetCurrentUser returns the current user based on its jwt token
func GetCurrentUser(c *echo.Context) (user *User, err error) {
	if apiUser, ok := c.Get("api_user").(*User); ok {
		return apiUser, nil
	}

	jwtinf, is := c.Get("user").(*jwt.Token)
	if jwtinf == nil {
		log.Error("No user found in context")
		return nil, ErrInvalidUserContext{Reason: "no user found in context"}
	}

	if !is {
		log.Errorf("User in context is not a JWT token, got type: %T", jwtinf)
		return nil, ErrInvalidUserContext{Reason: "user in context is not a JWT token"}
	}

	claims := jwtinf.Claims.(jwt.MapClaims)
	return GetUserFromClaims(claims)
}

// AuthTypeUser is the value of the `type` claim in a user JWT
const AuthTypeUser int = 1

// GetUserFromClaims Returns a new user from jwt claims
func GetUserFromClaims(claims jwt.MapClaims) (user *User, err error) {
	typ, ok := claims["type"].(float64)
	if !ok || int64(typ) != int64(AuthTypeUser) {
		return nil, ErrInvalidUserContext{Reason: "token is not a user token"}
	}

	userID, err := getClaimAsInt(claims, "id")
	if err != nil {
		return nil, err
	}
	username, err := getClaimAsString(claims, "username")
	if err != nil {
		return nil, err
	}

	isAdmin, _ := claims["is_admin"].(bool)
	isGuest, _ := claims["is_guest"].(bool)

	return &User{
		ID:       userID,
		Username: username,
		IsAdmin:  isAdmin,
		IsGuest:  isGuest,
	}, nil
}

func getClaimAsInt(claims jwt.MapClaims, field string) (int64, error) {
	_, exists := claims[field]
	if !exists {
		return 0, &ErrInvalidClaimData{
			Field: field,
			Type:  "missing",
		}
	}

	value, ok := claims[field].(float64)
	if !ok {
		return 0, &ErrInvalidClaimData{
			Field: field,
			Type:  fmt.Sprintf("%T", claims[field]),
		}
	}
	return int64(value), nil
}

func getClaimAsString(claims jwt.MapClaims, field string) (string, error) {
	_, exists := claims[field]
	if !exists {
		return "", &ErrInvalidClaimData{
			Field: field,
			Type:  "missing",
		}
	}

	value, ok := claims[field].(string)
	if !ok {
		return "", &ErrInvalidClaimData{
			Field: field,
			Type:  fmt.Sprintf("%T", claims[field]),
		}
	}
	return value, nil
}

var baseUserUpdateColumns = [...]string{
	"username",
	"email",
	"avatar_provider",
	"avatar_file_id",
	"name",
	"email_reminders_enabled",
	"discoverable_by_name",
	"discoverable_by_email",
	"overdue_tasks_reminders_enabled",
	"default_project_id",
	"week_start",
	"language",
	"timezone",
	"overdue_tasks_reminders_time",
	"extra_settings_links",
}

func premarshalFrontendSettings(settings interface{}) (*string, error) {
	if settings == nil {
		return nil, nil
	}

	settingsJSON, err := json.Marshal(settings)
	if err != nil {
		return nil, fmt.Errorf("marshal frontend settings: %w", err)
	}
	settingsString := string(settingsJSON)
	return &settingsString, nil
}

func userUpdateColumns(s *xorm.Session, user, theUser *User, forceOverride bool) (cols []string, err error) {
	cols = baseUserUpdateColumns[:]

	if user.Email != "" && user.Email != theUser.Email {
		// A direct change supersedes a pending one, the link already mailed out must not work anymore.
		user.PendingEmail = ""
		cols = append(cols, "pending_email")
		if err := removeTokens(s, user, TokenEmailConfirm); err != nil {
			return nil, err
		}
	}

	if forceOverride {
		// forceOverride is set in paths where we should apply the FrontendSettings update.
		cols = append(cols, "frontend_settings")
	}

	return cols, nil
}

// userUpdateRow marshals FrontendSettings into a copy so the caller keeps its decoded value.
func userUpdateRow(user *User, forceOverride bool) (*User, error) {
	row := *user
	if !forceOverride {
		return &row, nil
	}
	var err error
	row.FrontendSettings, err = premarshalFrontendSettings(user.FrontendSettings)
	return &row, err
}

// UpdateUser updates a user
func UpdateUser(s *xorm.Session, user *User, forceOverride bool) (updatedUser *User, err error) {

	// Check if it exists
	theUser, err := GetUserWithEmail(s, &User{ID: user.ID})
	if err != nil && !IsErrUserStatusError(err) {
		return &User{}, err
	}

	// Check if we have at least a username
	if user.Username == "" {
		user.Username = theUser.Username // Dont change the username if we dont have one
	} else {
		// Check if the new username already exists
		uu, err := getUser(s, &User{Username: user.Username}, false)
		if err != nil && !IsErrUserDoesNotExist(err) {
			return nil, err
		}
		if uu.ID != 0 && uu.ID != user.ID {
			return nil, &ErrUsernameExists{Username: user.Username, UserID: uu.ID}
		}
	}

	// Check if we have a name
	if user.Name == "" && !forceOverride {
		user.Name = theUser.Name
	}

	// Check if the email is already used
	if user.Email == "" {
		user.Email = theUser.Email
	} else {
		uu, err := getUser(s, &User{
			Email:   user.Email,
			Issuer:  user.Issuer,
			Subject: user.Subject,
		}, true)
		if err != nil && !IsErrUserDoesNotExist(err) {
			return nil, err
		}
		if uu.ID != 0 && uu.ID != user.ID {
			return nil, &ErrUserEmailExists{Email: user.Email, UserID: uu.ID}
		}
	}

	// Validate the avatar type
	if user.AvatarProvider != "" {
		if user.AvatarProvider != "default" &&
			user.AvatarProvider != "gravatar" &&
			user.AvatarProvider != "initials" &&
			user.AvatarProvider != "upload" &&
			user.AvatarProvider != "marble" &&
			user.AvatarProvider != "ldap" &&
			user.AvatarProvider != "openid" {
			return updatedUser, &ErrInvalidAvatarProvider{AvatarProvider: user.AvatarProvider}
		}
	}

	// Check if we have a valid time zone
	if user.Timezone == "" {
		user.Timezone = config.GetTimeZone().String()
	}

	_, err = time.LoadLocation(user.Timezone)
	if err != nil {
		return nil, &ErrInvalidTimezone{Name: user.Timezone, LoadError: err}
	}

	updateCols, err := userUpdateColumns(s, user, theUser, forceOverride)
	if err != nil {
		return nil, err
	}

	row, err := userUpdateRow(user, forceOverride)
	if err != nil {
		return nil, err
	}

	_, err = s.
		ID(user.ID).
		Cols(updateCols...).
		Update(row)
	if err != nil {
		return &User{}, err
	}

	updatedUser, err = GetUserByID(s, user.ID)
	if err != nil && !IsErrUserStatusError(err) {
		return &User{}, err
	}

	return updatedUser, err
}

// setStatusIf moves the user from one status to another only if the row still
// has the expected one, and reports whether it did.
func (u *User) setStatusIf(s *xorm.Session, from, to Status) (changed bool, err error) {
	n, err := s.
		Where("id = ? AND status = ?", u.ID, from).
		Cols("status").
		Update(&User{Status: to})
	if err != nil || n == 0 {
		return false, err
	}
	u.Status = to
	return true, InvalidateSessionAuthCacheOnCommit(s, u.ID)
}

func SetUserStatus(s *xorm.Session, user *User, status Status) (err error) {
	_, err = s.Where("id = ?", user.ID).
		Cols("status").
		Update(&User{Status: status})
	if err != nil {
		return err
	}
	return InvalidateSessionAuthCacheOnCommit(s, user.ID)
}

// GuardLastAdmin refuses demoting or deleting the last reachable admin; only active, non-deletion-scheduled admins count since the rest cannot log in.
// SELECT ... FOR UPDATE closes the TOCTOU race between concurrent demotions on MySQL (xorm only emits it for MySQL; SQLite serializes writes, postgres relies on serializable isolation).
func GuardLastAdmin(s *xorm.Session, target *User) error {
	if !target.IsAdmin {
		return nil
	}
	// target is not in the counted "reachable admin" set — removing them
	// doesn't change the invariant, so the guard is a no-op.
	if target.Status != StatusActive || !target.DeletionScheduledAt.IsZero() {
		return nil
	}

	session := s.Where("is_admin = ?", true).
		And("status = ?", StatusActive).
		And("deletion_scheduled_at IS NULL")
	if db.Type() == schemas.MYSQL {
		session = session.ForUpdate()
	}

	count, err := session.Count(&User{})
	if err != nil {
		return err
	}
	if count <= 1 {
		return ErrLastAdmin{}
	}
	return nil
}

// UpdateUserPassword updates the password of a user
func UpdateUserPassword(s *xorm.Session, user *User, newPassword string) (err error) {

	if newPassword == "" {
		return ErrEmptyNewPassword{}
	}

	// Get all user details
	theUser, err := GetUserByID(s, user.ID)
	if err != nil && !IsErrUserStatusError(err) {
		return err
	}

	// Hash the new password and set it
	hashed, err := HashPassword(newPassword)
	if err != nil {
		return err
	}
	theUser.Password = hashed

	// Update it
	_, err = s.
		Where("id = ?", user.ID).
		Update(&User{Password: hashed})
	if err != nil {
		return err
	}

	return err
}

// SetStatus sets a users status in the database
func (u *User) SetStatus(s *xorm.Session, status Status) (err error) {
	u.Status = status
	_, err = s.
		Where("id = ?", u.ID).
		Cols("status").
		Update(u)
	if err != nil {
		return err
	}
	return InvalidateSessionAuthCacheOnCommit(s, u.ID)
}
