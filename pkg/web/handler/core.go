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

package handler

import (
	"context"

	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/events"
	"code.vikunja.io/api/pkg/log"
	"code.vikunja.io/api/pkg/web"

	"xorm.io/xorm"
)

// DoCreate runs the permission check + model Create + commit pipeline for a
// CObject. Framework-agnostic: callable from both Echo (CreateWeb) and Huma.
// Caller is responsible for body/path binding and validation before calling.
func DoCreate(ctx context.Context, obj CObject, a web.Auth) error {
	return events.Transaction(ctx, func(s *xorm.Session) error {
		return doWrite(s, a, "create", obj.CanCreate, obj.Create)
	})
}

// DoReadOne runs the permission check + model ReadOne pipeline for a
// CObject. obj should have its identifying fields set before call. On success,
// obj is fully populated.
func DoReadOne(ctx context.Context, obj CObject, a web.Auth) (maxPermission int, err error) {
	s := db.NewReadSession()
	defer func() {
		if cerr := s.Close(); cerr != nil {
			log.Errorf("Could not close session: %s", cerr)
		}
	}()
	defer events.CleanupPending(s)

	canRead, maxPermission, err := obj.CanRead(s, a)
	if err != nil {
		return 0, err
	}
	if !canRead {
		log.Warningf("Tried to read while not having the permissions for it (User: %v)", a.GetID())
		return 0, ErrReadForbidden()
	}

	if err := obj.ReadOne(s, a); err != nil {
		return 0, err
	}

	events.DispatchPending(ctx, s)
	return maxPermission, nil
}

// DoReadAll runs the model ReadAll for a CObject. obj may carry
// scoping context (e.g., TaskID on LabelTask). Returns the result slice/
// interface, the result count, and total count. Pagination header math and
// nil-slice normalization remain the caller's responsibility.
func DoReadAll(ctx context.Context, obj CObject, a web.Auth, search string, page, perPage int) (result any, resultCount int, total int64, err error) {
	s := db.NewReadSession()
	defer func() {
		if cerr := s.Close(); cerr != nil {
			log.Errorf("Could not close session: %s", cerr)
		}
	}()
	defer events.CleanupPending(s)

	result, resultCount, total, err = obj.ReadAll(s, a, search, page, perPage)
	if err != nil {
		return nil, 0, 0, err
	}

	events.DispatchPending(ctx, s)
	return result, resultCount, total, nil
}

// DoUpdate runs the permission check + model Update + commit pipeline for a
// CObject. Framework-agnostic. Caller is responsible for body/path binding
// and validation before calling.
func DoUpdate(ctx context.Context, obj CObject, a web.Auth) error {
	return events.Transaction(ctx, func(s *xorm.Session) error {
		return doWrite(s, a, "update", obj.CanUpdate, obj.Update)
	})
}

// DoDelete runs the permission check + model Delete + commit pipeline for a
// CObject. Framework-agnostic. Caller is responsible for path binding before
// calling.
func DoDelete(ctx context.Context, obj CObject, a web.Auth) error {
	return events.Transaction(ctx, func(s *xorm.Session) error {
		return doWrite(s, a, "delete", obj.CanDelete, obj.Delete)
	})
}

func doWrite(
	s *xorm.Session,
	a web.Auth,
	verb string,
	can func(*xorm.Session, web.Auth) (bool, error),
	write func(*xorm.Session, web.Auth) error,
) error {
	allowed, err := can(s, a)
	if err != nil {
		return err
	}
	if !allowed {
		log.Warningf("Tried to %s while not having the permissions for it (User: %v)", verb, a.GetID())
		return ErrGenericForbidden{}
	}
	return write(s, a)
}
