// Copyright(C) 2019-2026 PHCP Technologies. All rights reserved.

// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at

// 	http://www.apache.org/licenses/LICENSE-2.0

// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package safeerror

import (
	"context"
	"database/sql"
	"errors"
	"net"
	"net/url"

	"github.com/phcp-tech/common-library-golang/dto"
)

// Classify turns any error into a safe response and a log line. A *SafeError
// keeps its own Code and message; other errors get a best-effort Code with
// the default message. Unrecognized errors and unknown Codes (a Code not
// defined in this package) become INTERNAL: less detail, never a leak; the
// original Code stays in the log line. The response is a fresh value on
// every call.
func Classify(err error) (resp *dto.ResponseMessage, logLine string) {
	if err == nil {
		return nil, ""
	}
	if se, ok := errors.AsType[*SafeError](err); ok {
		code := se.Code
		// Context errors win even if they were wrapped by mistake.
		switch {
		case errors.Is(se.Internal, context.Canceled):
			code = CodeCanceled
		case errors.Is(se.Internal, context.DeadlineExceeded):
			code = CodeTimeout
		case !code.known():
			code = CodeInternal
		}
		msg := se.Error()
		if code != se.Code {
			msg = code.DefaultMessage()
		}
		return newResp(code, msg), se.LogString()
	}
	return newResp(classifyRaw(err), ""), err.Error()
}

func classifyRaw(err error) Code {
	var netErr net.Error
	var urlErr *url.Error
	switch {
	case errors.Is(err, context.Canceled):
		return CodeCanceled
	case errors.Is(err, context.DeadlineExceeded):
		return CodeTimeout
	case errors.Is(err, sql.ErrNoRows):
		return CodeNotFound
	case conflictStates[sqlState(err)]:
		return CodeConflict
	case isDatabaseError(err):
		return CodeDatabase
	case errors.As(err, &urlErr), errors.As(err, &netErr):
		return CodeExternal
	default:
		return CodeInternal
	}
}

// conflictStates are the PostgreSQL SQLSTATEs reported as CONFLICT: the
// request clashes with other data or another request, retrying may succeed.
var conflictStates = map[string]bool{
	"23505": true, // unique_violation
	"55P03": true, // lock_not_available (lock_timeout)
}

// sqlState returns the SQLSTATE of a driver error, or "". It needs no driver
// import: pgx (*pgconn.PgError) exposes SQLState().
func sqlState(err error) string {
	var state interface{ SQLState() string }
	if errors.As(err, &state) {
		return state.SQLState()
	}
	return ""
}

// isDatabaseError recognizes database errors: any error with a SQLSTATE, and
// the database/sql sentinels.
func isDatabaseError(err error) bool {
	return sqlState(err) != "" ||
		errors.Is(err, sql.ErrConnDone) ||
		errors.Is(err, sql.ErrTxDone)
}

func newResp(code Code, msg string) *dto.ResponseMessage {
	if msg == "" {
		msg = code.DefaultMessage()
	}
	return &dto.ResponseMessage{Code: code.HTTPStatus(), ErrorCode: string(code), Message: msg}
}
