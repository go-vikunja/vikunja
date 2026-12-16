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
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/events"
	"code.vikunja.io/api/pkg/initialize"
	"code.vikunja.io/api/pkg/license"
	"code.vikunja.io/api/pkg/log"
	"code.vikunja.io/api/pkg/mail"
	"code.vikunja.io/api/pkg/models"
	"code.vikunja.io/api/pkg/user"

	"github.com/asaskevich/govalidator"
	"github.com/olekukonko/tablewriter"
	"github.com/olekukonko/tablewriter/tw"
	"github.com/spf13/cobra"
	"golang.org/x/term"
	"xorm.io/xorm"
)

var (
	userFlagUsername              string
	userFlagEmail                 string
	userFlagPassword              string
	userFlagAvatar                = "default"
	userFlagResetPasswordDirectly bool
	userFlagEnableUser            bool
	userFlagDisableUser           bool
	userFlagDeleteNow             bool
	userFlagDeleteConfirm         bool
	userFlagMakeAdmin             bool
	userFlagRemoveAdmin           bool
)

func init() {
	// List flags
	userListCmd.Flags().StringVarP(&userFlagEmail, "email", "e", "", "Filter users by an email address (exact match).")

	// User create flags
	userCreateCmd.Flags().StringVarP(&userFlagUsername, "username", "u", "", "The username of the new user.")
	_ = userCreateCmd.MarkFlagRequired("username")
	userCreateCmd.Flags().StringVarP(&userFlagEmail, "email", "e", "", "The email address of the new user.")
	_ = userCreateCmd.MarkFlagRequired("email")
	userCreateCmd.Flags().StringVarP(&userFlagPassword, "password", "p", "", "The password of the new user. You will be asked to enter it if not provided through the flag.")
	userCreateCmd.Flags().StringVarP(&userFlagAvatar, "avatar-provider", "a", "", "The avatar provider of the new user. Optional.")

	// User update flags
	userUpdateCmd.Flags().StringVarP(&userFlagUsername, "username", "u", "", "The new username of the user.")
	userUpdateCmd.Flags().StringVarP(&userFlagEmail, "email", "e", "", "The new email address of the user.")
	userUpdateCmd.Flags().StringVarP(&userFlagAvatar, "avatar-provider", "a", "", "The new avatar provider of the new user.")

	// Reset PW flags
	userResetPasswordCmd.Flags().BoolVarP(&userFlagResetPasswordDirectly, "direct", "d", false, "If provided, reset the password directly instead of sending the user a reset mail.")
	userResetPasswordCmd.Flags().StringVarP(&userFlagPassword, "password", "p", "", "The new password of the user. Only used in combination with --direct. You will be asked to enter it if not provided through the flag.")

	// Change status flags
	userChangeStatusCmd.Flags().BoolVarP(&userFlagDisableUser, "disable", "d", false, "Disable the user.")
	userChangeStatusCmd.Flags().BoolVarP(&userFlagEnableUser, "enable", "e", false, "Enable the user.")

	// User deletion flags
	userDeleteCmd.Flags().BoolVarP(&userFlagDeleteNow, "now", "n", false, "If provided, deletes the user immediately instead of sending them an email first.")

	// Bypass confirm prompt
	userDeleteCmd.Flags().BoolVarP(&userFlagDeleteConfirm, "confirm", "c", false, "Bypasses any prompts confirming the deletion request, use with caution!")

	userSetAdminCmd.Flags().BoolVar(&userFlagMakeAdmin, "admin", false, "Promote the user to instance admin.")
	userSetAdminCmd.Flags().BoolVar(&userFlagRemoveAdmin, "no-admin", false, "Revoke instance admin from the user.")
	userSetAdminCmd.MarkFlagsMutuallyExclusive("admin", "no-admin")
	userSetAdminCmd.MarkFlagsOneRequired("admin", "no-admin")

	userCmd.AddCommand(userListCmd, userCreateCmd, userUpdateCmd, userResetPasswordCmd, userChangeStatusCmd, userDeleteCmd, userSetAdminCmd)
	rootCmd.AddCommand(userCmd)
}

func setUserAdmin(s *xorm.Session, identifier string, value bool) error {
	filter := &user.User{}
	id, err := strconv.ParseInt(identifier, 10, 64)
	if err != nil {
		filter.Username = identifier
	} else {
		filter.ID = id
	}
	u, err := user.GetUserWithEmail(s, filter)
	if err != nil && !user.IsErrUserStatusError(err) {
		return err
	}
	if value && u.IsGuest {
		return user.ErrGuestCannotBeAdmin{UserID: u.ID}
	}
	if !value {
		if err := user.GuardLastAdmin(s, u); err != nil {
			return err
		}
	}
	u.IsAdmin = value
	_, err = s.ID(u.ID).Cols("is_admin").Update(u)
	return err
}

var userSetAdminCmd = &cobra.Command{
	Use:   "set-admin [username-or-id]",
	Short: "Set or remove the instance-admin flag on a user.",
	Args:  cobra.ExactArgs(1),
	PreRun: func(_ *cobra.Command, _ []string) {
		initialize.FullInit()
	},
	Run: func(_ *cobra.Command, args []string) {
		// Refuse on a free instance; the is_admin bypass is gated by the admin-panel entitlement everywhere else.
		if !license.IsFeatureEnabled(license.FeatureAdminPanel) {
			log.Fatalf("The admin-panel license feature is not active; refusing to change the is_admin flag.")
		}

		s := db.NewSession()
		defer s.Close()
		value := userFlagMakeAdmin
		if err := setUserAdmin(s, args[0], value); err != nil {
			_ = s.Rollback()
			log.Fatalf("Could not update admin flag: %s", err)
		}
		if err := s.Commit(); err != nil {
			log.Fatalf("Could not commit: %s", err)
		}
		if value {
			fmt.Printf("User %q is now an instance admin.\n", args[0])
		} else {
			fmt.Printf("User %q is no longer an instance admin.\n", args[0])
		}
	},
}

func getPasswordFromFlagOrInput() (pw string) {
	pw = userFlagPassword
	if userFlagPassword == "" {
		fmt.Print("Enter Password: ")
		bytePW, err := term.ReadPassword(int(os.Stdin.Fd()))
		if err != nil {
			log.Fatalf("Error reading password: %s", err)
		}
		fmt.Printf("\nConfirm Password: ")
		byteConfirmPW, err := term.ReadPassword(int(os.Stdin.Fd()))
		if err != nil {
			log.Fatalf("Error reading password: %s", err)
		}
		if string(bytePW) != string(byteConfirmPW) {
			log.Critical("Passwords don't match!")
		}
		fmt.Printf("\n")
		pw = strings.TrimSpace(string(bytePW))
	}
	return
}

func getUserFromArg(s *xorm.Session, arg string) *user.User {
	filter := user.User{}
	id, err := strconv.ParseInt(arg, 10, 64)
	if err != nil {
		log.Infof("Invalid user ID [%s], assuming username instead", arg)
		filter.Username = arg
	} else {
		filter.ID = id
	}

	u, err := user.GetUserWithEmail(s, &filter)
	if err != nil && !user.IsErrUserStatusError(err) {
		log.Fatalf("Could not get user: %s", err)
	}
	return u
}

var userCmd = &cobra.Command{
	Use:   "user",
	Short: "Manage users locally through the cli.",
	// Mail sending is async via the queue; without draining it the process would
	// exit before notification mails (password reset, deletion request, email
	// confirmation) reach the SMTP server.
	PersistentPostRun: func(_ *cobra.Command, _ []string) {
		mail.StopMailDaemon()
	},
}

var userListCmd = &cobra.Command{
	Use:   "list",
	Short: "Shows a list of all users.",
	PreRun: func(_ *cobra.Command, _ []string) {
		initialize.FullInit()
	},
	Run: func(_ *cobra.Command, _ []string) {
		s := db.NewSession()
		defer s.Close()

		var users []*user.User

		if userFlagEmail != "" {
			u, err := user.GetUserWithEmail(s, &user.User{Email: userFlagEmail})
			if err != nil && !user.IsErrUserStatusError(err) {
				if user.IsErrUserDoesNotExist(err) {
					log.Fatalf("No user found with email %s", userFlagEmail)
				}
				log.Fatalf("Error getting user: %s", err)
			}

			users = []*user.User{u}
		} else {
			var err error
			users, err = user.ListAllUsers(s)
			if err != nil {
				log.Fatalf("Error getting users: %s", err)
			}
		}

		table := tablewriter.NewTable(
			os.Stdout,
			tablewriter.WithHeader([]string{
				"ID",
				"Username",
				"Email",
				"Status",
				"Issuer",
				"Subject",
				"Created",
				"Updated",
			}),
			tablewriter.WithAlignment(tw.Alignment{tw.AlignLeft}),
		)

		for _, u := range users {
			_ = table.Append([]string{
				strconv.FormatInt(u.ID, 10),
				u.Username,
				u.Email,
				u.Status.String(),
				u.Issuer,
				u.Subject,
				u.Created.Format(time.RFC3339),
				u.Updated.Format(time.RFC3339),
			})
		}

		_ = table.Render()
	},
}

var userCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a new user.",
	PreRun: func(_ *cobra.Command, _ []string) {
		initialize.FullInit()
	},
	Run: func(cmd *cobra.Command, _ []string) {
		s := db.NewSession()
		defer s.Close()
		defer events.CleanupPending(s)

		u := &user.User{
			Username: userFlagUsername,
			Email:    userFlagEmail,
			Password: getPasswordFromFlagOrInput(),
		}

		if !govalidator.IsEmail(userFlagEmail) {
			log.Fatalf("Provided email is invalid.")
		}

		newUser, err := user.CreateUser(s, u)
		if err != nil {
			_ = s.Rollback()
			log.Fatalf("Error creating new user: %s", err)
		}

		err = models.CreateNewProjectForUser(s, newUser)
		if err != nil {
			_ = s.Rollback()
			log.Fatalf("Error creating new project for user: %s", err)
		}

		if err := s.Commit(); err != nil {
			log.Fatalf("Error saving everything: %s", err)
		}

		events.DispatchPending(cmd.Context(), s)

		fmt.Printf("\nUser was created successfully.\n")
	},
}

var userUpdateCmd = &cobra.Command{
	Use:   "update [user id]",
	Short: "Update an existing user.",
	Args:  cobra.ExactArgs(1),
	PreRun: func(_ *cobra.Command, _ []string) {
		initialize.FullInit()
	},
	Run: func(_ *cobra.Command, args []string) {
		s := db.NewSession()
		defer s.Close()

		u := getUserFromArg(s, args[0])

		if userFlagUsername != "" {
			u.Username = userFlagUsername
		}
		if userFlagEmail != "" {
			u.Email = userFlagEmail
		}
		if userFlagAvatar != "default" {
			u.AvatarProvider = userFlagAvatar
		}

		_, err := user.UpdateUser(s, u, false)
		if err != nil {
			_ = s.Rollback()
			log.Fatalf("Error updating the user: %s", err)
		}

		if err := s.Commit(); err != nil {
			log.Fatalf("Error saving everything: %s", err)
		}

		fmt.Println("User updated successfully.")
	},
}

var userResetPasswordCmd = &cobra.Command{
	Use:   "reset-password [user id]",
	Short: "Reset a users password, either through mailing them a reset link or directly.",
	PreRun: func(_ *cobra.Command, _ []string) {
		initialize.FullInit()
	},
	Args: cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		s := db.NewSession()
		defer s.Close()
		defer events.CleanupPending(s)

		u := getUserFromArg(s, args[0])

		// By default we reset as usual, only with specific flag directly.
		if userFlagResetPasswordDirectly {
			err := models.SetUserPasswordAndInvalidateSessions(s, u, getPasswordFromFlagOrInput())
			if err != nil {
				_ = s.Rollback()
				log.Fatalf("Could not update user password: %s", err)
			}
			fmt.Println("Password updated successfully.")
		} else {
			err := user.RequestUserPasswordResetToken(s, u)
			if err != nil {
				_ = s.Rollback()
				log.Fatalf("Could not send password reset email: %s", err)
			}
			fmt.Println("Password reset email sent successfully.")
		}

		if err := s.Commit(); err != nil {
			log.Fatalf("Could not send password reset email: %s", err)
		}

		events.DispatchPending(cmd.Context(), s)
	},
}

var userChangeStatusCmd = &cobra.Command{
	Use:   "change-status [user id]",
	Short: "Enable or disable a user. Will toggle the current status if no flag (--enable or --disable) is provided.",
	PreRun: func(_ *cobra.Command, _ []string) {
		initialize.FullInit()
	},
	Args: cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		s := db.NewSession()
		defer s.Close()

		u := getUserFromArg(s, args[0])

		var status user.Status
		if userFlagEnableUser {
			status = user.StatusActive
		} else if userFlagDisableUser {
			status = user.StatusDisabled
		} else {
			if u.Status == user.StatusActive {
				status = user.StatusDisabled
			} else {
				status = user.StatusActive
			}
		}
		oldStatus := u.Status
		if err := models.ChangeUserStatus(s, nil, u, status); err != nil {
			_ = s.Rollback()
			log.Fatalf("Could not change the user status: %s", err)
		}

		if err := s.Commit(); err != nil {
			log.Fatalf("Error saving everything: %s", err)
		}

		events.DispatchPending(cmd.Context(), s)

		if u.Status == oldStatus {
			fmt.Printf("User status unchanged, status is \"%s\"\n", u.Status)
			return
		}
		fmt.Printf("User status successfully changed, status is now \"%s\"\n", u.Status)
	},
}

var userDeleteCmd = &cobra.Command{
	Use:   "delete [user id]",
	Short: "Delete an existing user.",
	Long:  "Kick off the user deletion process. If call without the --now flag, this command will only trigger an email to the user in order for them to confirm and start the deletion process. With the flag the user is deleted immediately. USE WITH CAUTION.",
	Args:  cobra.ExactArgs(1),
	PreRun: func(_ *cobra.Command, _ []string) {
		initialize.FullInit()
	},
	Run: func(cmd *cobra.Command, args []string) {
		if userFlagDeleteNow && !userFlagDeleteConfirm {
			fmt.Println("You requested to delete the user immediately. Are you sure?")
			fmt.Println(`To confirm, please type "yes, I confirm" in all uppercase:`)

			cr := bufio.NewReader(os.Stdin)
			text, err := cr.ReadString('\n')
			if err != nil {
				log.Fatalf("could not read confirmation message: %s", err)
			}

			// On Windows <ENTER> a newline is \r\n, while on Linux it is only \n.
			text = strings.TrimRight(text, "\r\n")

			if text != "YES, I CONFIRM" {
				log.Fatalf("invalid confirmation message")
			}
		}

		s := db.NewSession()
		defer s.Close()
		defer events.CleanupPending(s)

		u := getUserFromArg(s, args[0])

		if userFlagDeleteNow {
			if err := user.GuardLastAdmin(s, u); err != nil {
				_ = s.Rollback()
				log.Fatalf("Error removing the user: %s", err)
			}
			err := models.DeleteUser(s, u)
			if err != nil {
				_ = s.Rollback()
				log.Fatalf("Error removing the user: %s", err)
			}
		} else {
			if err := user.GuardLastAdmin(s, u); err != nil {
				_ = s.Rollback()
				log.Fatalf("Could not request user deletion: %s", err)
			}
			if u.IsGuest {
				_ = s.Rollback()
				log.Fatalf("Guests can only be deleted with --now.")
			}
			err := user.RequestDeletion(s, u)
			if err != nil {
				_ = s.Rollback()
				log.Fatalf("Could not request user deletion: %s", err)
			}
		}

		if err := s.Commit(); err != nil {
			log.Fatalf("Error saving everything: %s", err)
		}

		events.DispatchPending(cmd.Context(), s)

		if userFlagDeleteNow {
			fmt.Println("User deleted successfully.")
		} else {
			fmt.Println("User scheduled for deletion successfully.")
		}
	},
}
