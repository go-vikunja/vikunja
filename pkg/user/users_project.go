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
	"strings"

	"code.vikunja.io/api/pkg/config"

	"code.vikunja.io/api/pkg/db"

	"xorm.io/builder"
	"xorm.io/xorm"
	"xorm.io/xorm/schemas"
)

type ProjectUserOpts struct {
	AdditionalCond              builder.Cond
	ReturnAllIfNoSearchProvided bool
	MatchFuzzily                bool
	IncludeEmployeeNumber       bool
}

// SearchUsers performs the global user search shared by both API versions:
// it lists users matching the search string and obfuscates their email
// addresses before returning.
func SearchUsers(s *xorm.Session, search string, currentUser *User) (users []*User, err error) {
	users, err = ListUsers(s, search, currentUser, nil)
	if err != nil {
		return nil, err
	}
	for i := range users {
		users[i].Email = ""
	}
	return users, nil
}

// ListUsers returns a list with all users, filtered by an optional search string
func ListUsers(s *xorm.Session, search string, currentUser *User, opts *ProjectUserOpts) (users []*User, err error) {
	if opts == nil {
		opts = &ProjectUserOpts{}
	}

	// Prevent searching for placeholders
	if opts.IncludeEmployeeNumber {
		search = strings.TrimSpace(search)
	} else {
		search = strings.ReplaceAll(search, "%", "")
	}

	if (search == "" || strings.ReplaceAll(search, " ", "") == "") && !opts.ReturnAllIfNoSearchProvided {
		return
	}

	conds := []builder.Cond{}

	// v2 directory searches treat SQL wildcard characters literally.
	contains := db.ILIKE
	if opts.IncludeEmployeeNumber {
		contains = func(field, term string) builder.Cond {
			return db.SearchTerms(term, field)
		}
	}

	queryParts := strings.Split(search, ",")
	if opts.IncludeEmployeeNumber && search != "" {
		queryParts = queryParts[:0]
		for _, part := range strings.Split(search, ",") {
			if part = strings.TrimSpace(part); part != "" {
				queryParts = append(queryParts, part)
			}
		}
		if len(queryParts) == 0 {
			return nil, nil
		}
	}

	teamOnly := config.ServiceEnableOpenIDTeamUserOnlySearch.GetBool()
	teamMemberCond := directoryTeamMembers(currentUser.ID)
	nameVisible := builder.Or(
		builder.Eq{"discoverable_by_name": true},
		builder.In("id", externalTeamMemberIDs(currentUser.ID)),
	)
	if opts.IncludeEmployeeNumber {
		// The supplemental lookup sees only names whose existing textual
		// equivalents are searchable. It never uses the full-email exception.
		var nameScope builder.Cond = nameVisible
		if opts.MatchFuzzily {
			nameScope = opts.AdditionalCond
		}
		if teamOnly {
			nameScope = builder.And(nameScope, teamMemberCond)
		}
		match, err := directoryPinyinMatch(s, queryParts, nameScope)
		if err != nil {
			return nil, err
		}
		if match != nil {
			conds = append(conds, match)
		}
	}

	if search != "" {
		for _, queryPart := range queryParts {

			if opts.MatchFuzzily {
				if opts.IncludeEmployeeNumber {
					conds = append(conds, db.SearchTerms(queryPart, "name", "username", "email", "employee_number"))
					continue
				}
				conds = append(conds,
					contains("name", queryPart),
					contains("username", queryPart),
					contains("email", queryPart),
				)
				continue
			}

			var usernameCond builder.Cond = builder.Eq{"username": queryPart}
			if db.Type() == schemas.POSTGRES {
				usernameCond = builder.Expr("username ILIKE ?", queryPart)
			}
			if db.Type() == schemas.SQLITE {
				usernameCond = builder.Expr("username = ? COLLATE NOCASE", queryPart)
			}

			if opts.IncludeEmployeeNumber {
				usernameCond = contains("username", queryPart)
				if len([]rune(queryPart)) < 2 {
					usernameCond = builder.Expr("LOWER(username) = LOWER(?)", queryPart)
				}
				conds = append(conds, builder.And(
					contains("employee_number", queryPart),
					builder.Or(
						builder.Eq{"discoverable_by_name": true},
						builder.Eq{"id": currentUser.ID},
						builder.In("id", externalTeamMemberIDs(currentUser.ID)),
					),
				))
			}

			conds = append(conds,
				usernameCond,
				builder.And(
					contains("name", queryPart),
					builder.Eq{"discoverable_by_name": true},
				),
				// External team bypass: match by name or email without discoverability check
				builder.And(
					builder.In("id", externalTeamMemberIDs(currentUser.ID)),
					builder.Or(
						contains("name", queryPart),
						builder.Eq{"email": queryPart},
					),
				),
			)
		}
	}

	if !opts.MatchFuzzily {
		conds = append(conds,
			builder.And(
				builder.In("email", queryParts),
				builder.Eq{"discoverable_by_email": true},
			),
		)
	}

	cond := builder.Or(conds...)

	if opts.AdditionalCond != nil {
		cond = builder.And(
			cond,
			opts.AdditionalCond,
		)
	}

	if teamOnly {
		if !opts.MatchFuzzily {
			cond = builder.And(
				cond,
				builder.Or(
					teamMemberCond,
					builder.And(
						builder.In("email", queryParts),
						builder.Eq{"discoverable_by_email": true},
					),
				),
			)
		} else {
			cond = builder.And(
				cond,
				teamMemberCond,
			)
		}
	}

	notSomeoneElsesBot := builder.Or(
		builder.IsNull{"bot_owner_id"},
		builder.Eq{"bot_owner_id": 0},
		builder.Eq{"bot_owner_id": currentUser.ID},
	)

	// Own bots: filtered by the search string when one is provided (matched
	// against username and name), but bypass the discoverable_by_name flag
	// regular users have. Without a search, ListUsers only returns rows when
	// ReturnAllIfNoSearchProvided is set, so we surface own bots there too.
	var ownBotCond builder.Cond = builder.Eq{"bot_owner_id": currentUser.ID}
	if search != "" {
		botSearchConds := []builder.Cond{}
		for _, queryPart := range queryParts {
			if opts.MatchFuzzily {
				botSearchConds = append(botSearchConds,
					contains("name", queryPart),
					contains("username", queryPart),
				)
				continue
			}

			botSearchConds = append(botSearchConds,
				contains("username", queryPart),
				contains("name", queryPart),
			)
		}
		ownBotCond = builder.And(
			builder.Eq{"bot_owner_id": currentUser.ID},
			builder.Or(botSearchConds...),
		)
	}

	query := s.Where(builder.Or(
		builder.And(cond, notSomeoneElsesBot),
		ownBotCond,
	))
	if opts.IncludeEmployeeNumber && len(queryParts) == 1 && search != "" {
		// Global ranking must not reveal hidden names or employee numbers.
		fields := []string{"username"}
		if opts.MatchFuzzily {
			fields = append(fields, "name", "employee_number")
		}
		order, args := db.SearchRelevanceOrder(queryParts[0], fields...)
		query = query.OrderBy(order, args...)
	}
	err = query.OrderBy("id").Find(&users)

outer:
	for _, u := range users {
		for _, part := range strings.Split(search, ",") {
			if u.Email == part {
				continue outer
			}
		}
		u.Email = ""
	}
	return
}

// SearchDirectoryUsers searches the v2 directory without exposing employee
// numbers for users who are not discoverable even when found by username/email.
func SearchDirectoryUsers(s *xorm.Session, search string, currentUser *User) ([]*User, error) {
	users, err := ListUsers(s, search, currentUser, &ProjectUserOpts{IncludeEmployeeNumber: true})
	if err != nil {
		return nil, err
	}

	var privateIDs []int64
	for _, match := range users {
		match.Email = ""
		if match.EmployeeNumber != nil && !match.DiscoverableByName && match.ID != currentUser.ID {
			privateIDs = append(privateIDs, match.ID)
		}
	}
	if len(privateIDs) == 0 {
		return users, nil
	}

	var visibleIDs []int64
	if err := s.Table("users").Cols("id").Where(builder.And(
		builder.In("id", privateIDs),
		builder.In("id", externalTeamMemberIDs(currentUser.ID)),
	)).Find(&visibleIDs); err != nil {
		return nil, err
	}
	visible := make(map[int64]bool, len(visibleIDs))
	for _, id := range visibleIDs {
		visible[id] = true
	}
	for _, match := range users {
		if !match.DiscoverableByName && match.ID != currentUser.ID && !visible[match.ID] {
			match.EmployeeNumber = nil
		}
	}
	return users, nil
}

func directoryTeamMembers(currentUserID int64) builder.Cond {
	return builder.In("id", builder.Select("user_id").
		From("team_members").
		Where(builder.In("team_id", builder.Select("team_id").
			From("team_members").
			Where(builder.Eq{"team_members.user_id": currentUserID}),
		)),
	)
}

func externalTeamMemberIDs(currentUserID int64) *builder.Builder {
	return builder.Select("tm2.user_id").
		From("team_members tm1").
		Join("INNER", "team_members tm2", "tm1.team_id = tm2.team_id").
		Join("INNER", "teams t", "t.id = tm1.team_id").
		Where(builder.And(
			builder.Eq{"tm1.user_id": currentUserID},
			builder.Neq{"t.external_id": ""},
			builder.Neq{"tm2.user_id": currentUserID},
		))

}

// ListAllUsers returns all users
func ListAllUsers(s *xorm.Session) (users []*User, err error) {
	err = s.Find(&users)
	return
}
