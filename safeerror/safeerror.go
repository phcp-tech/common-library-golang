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

// Package safeerror separates the message a client may see from the internal
// cause that only logs may see. A *SafeError's Error() returns only UserMsg,
// and it deliberately has no Unwrap(), so the internal cause cannot leak
// through err.Error() or be reached by errors.Is/errors.As.
package safeerror

import "fmt"

// Code is the machine-readable error kind sent to clients as "errorCode".
type Code string

const (
	CodeValidation      Code = "VALIDATION"
	CodeUnauthorized    Code = "UNAUTHORIZED"
	CodeForbidden       Code = "FORBIDDEN"
	CodeNotFound        Code = "NOT_FOUND"
	CodeConflict        Code = "CONFLICT"
	CodeVersionConflict Code = "VERSION_CONFLICT"
	CodeQuotaExceeded   Code = "QUOTA_EXCEEDED"
	CodeCanceled        Code = "CANCELED"
	CodeDatabase        Code = "DATABASE"
	CodeInternal        Code = "INTERNAL"
	CodeExternal        Code = "EXTERNAL"
	CodeLLM             Code = "LLM"
	CodeTimeout         Code = "TIMEOUT"
)

// StatusClientClosedRequest is the nginx convention for a client that
// disconnected before the response was written.
const StatusClientClosedRequest = 499

// httpStatus is the single source of truth for Code -> HTTP status.
var httpStatus = map[Code]int{
	CodeValidation:      400,
	CodeUnauthorized:    401,
	CodeForbidden:       403,
	CodeNotFound:        404,
	CodeConflict:        409,
	CodeVersionConflict: 409,
	CodeQuotaExceeded:   429,
	CodeCanceled:        StatusClientClosedRequest,
	CodeDatabase:        500,
	CodeInternal:        500,
	CodeExternal:        502,
	CodeLLM:             502,
	CodeTimeout:         504,
}

// defaultMsg is the user message used when none is given.
var defaultMsg = map[Code]string{
	CodeValidation:      "invalid request",
	CodeUnauthorized:    "authentication required",
	CodeForbidden:       "permission denied",
	CodeNotFound:        "record not found",
	CodeConflict:        "request conflicts with the current state",
	CodeVersionConflict: "content has been modified",
	CodeQuotaExceeded:   "quota exceeded, please retry later",
	CodeCanceled:        "request canceled",
	CodeDatabase:        "database error, please retry later",
	CodeInternal:        "internal server error",
	CodeExternal:        "dependent service unavailable, please retry later",
	CodeLLM:             "AI assistant is temporarily unavailable, please retry later",
	CodeTimeout:         "request timed out, please retry later",
}

// known reports whether c is defined in this package.
func (c Code) known() bool {
	_, ok := httpStatus[c]
	return ok
}

// HTTPStatus returns the HTTP status for c; unknown codes map to 500.
func (c Code) HTTPStatus() int {
	if s, ok := httpStatus[c]; ok {
		return s
	}
	return 500
}

// DefaultMessage returns the default user message for c.
func (c Code) DefaultMessage() string {
	if m, ok := defaultMsg[c]; ok {
		return m
	}
	return defaultMsg[CodeInternal]
}

// SafeError carries a user-safe message and an internal cause, kept apart.
// Put log context (ids, keys) into Internal with fmt.Errorf("...: %w", err).
type SafeError struct {
	Code     Code   // machine-readable kind, sent to the client
	UserMsg  string // safe English message, sent to the client
	Internal error  // raw cause; logged only, never sent
}

// Error returns only the user message, so Internal can never leak via Error().
func (e *SafeError) Error() string {
	if e.UserMsg == "" {
		return e.Code.DefaultMessage()
	}
	return e.UserMsg
}

// Is matches by Code only, so errors.Is(err, ErrNotFound) works without
// exposing Internal.
func (e *SafeError) Is(target error) bool {
	t, ok := target.(*SafeError)
	return ok && t.Code == e.Code
}

// LogString returns the full context for internal logs.
func (e *SafeError) LogString() string {
	return fmt.Sprintf("code=%s msg=%q internal=%v", e.Code, e.Error(), e.Internal)
}

// Sentinels for errors.Is comparison. Never return them directly: they carry
// no Internal. Use the constructors instead.
var (
	ErrValidation      = &SafeError{Code: CodeValidation}
	ErrUnauthorized    = &SafeError{Code: CodeUnauthorized}
	ErrForbidden       = &SafeError{Code: CodeForbidden}
	ErrNotFound        = &SafeError{Code: CodeNotFound}
	ErrConflict        = &SafeError{Code: CodeConflict}
	ErrVersionConflict = &SafeError{Code: CodeVersionConflict}
	ErrQuotaExceeded   = &SafeError{Code: CodeQuotaExceeded}
	ErrCanceled        = &SafeError{Code: CodeCanceled}
	ErrDatabase        = &SafeError{Code: CodeDatabase}
	ErrInternal        = &SafeError{Code: CodeInternal}
	ErrExternal        = &SafeError{Code: CodeExternal}
	ErrLLM             = &SafeError{Code: CodeLLM}
	ErrTimeout         = &SafeError{Code: CodeTimeout}
)

// New builds a SafeError of any Code; an empty userMsg falls back to the
// code's default. Each Code also has its own constructor below.
func New(code Code, userMsg string, internal error) *SafeError {
	return &SafeError{Code: code, UserMsg: userMsg, Internal: internal}
}

// Constructors with a message (client errors): msg must be safe to show; an
// empty msg uses the default message. err is the cause, nil when there is none.

// Validation reports invalid input.
func Validation(msg string, err error) *SafeError { return New(CodeValidation, msg, err) }

// Unauthorized reports a missing or invalid authentication.
func Unauthorized(msg string, err error) *SafeError { return New(CodeUnauthorized, msg, err) }

// Forbidden reports that the caller lacks permission.
func Forbidden(msg string, err error) *SafeError { return New(CodeForbidden, msg, err) }

// NotFound reports a missing record, e.g. NotFound("article not found", nil).
func NotFound(msg string, err error) *SafeError { return New(CodeNotFound, msg, err) }

// Conflict reports a conflict with the current state, e.g. a business rule.
func Conflict(msg string, err error) *SafeError { return New(CodeConflict, msg, err) }

// VersionConflict reports an optimistic-lock (stale revision) conflict.
func VersionConflict(msg string, err error) *SafeError { return New(CodeVersionConflict, msg, err) }

// QuotaExceeded reports that the caller used up a quota.
func QuotaExceeded(msg string, err error) *SafeError { return New(CodeQuotaExceeded, msg, err) }

// Constructors without a message: the client always sees the default message,
// err goes to the log only.

// Canceled reports a request canceled by the client. A context.Canceled is
// best returned unchanged: Classify maps it to CANCELED by itself.
func Canceled(err error) *SafeError { return New(CodeCanceled, "", err) }

// Database hides a database failure.
func Database(err error) *SafeError { return New(CodeDatabase, "", err) }

// Internal hides an unexpected failure.
func Internal(err error) *SafeError { return New(CodeInternal, "", err) }

// External hides a failure of another service or downstream HTTP API.
func External(err error) *SafeError { return New(CodeExternal, "", err) }

// LLM hides an AI provider failure.
func LLM(err error) *SafeError { return New(CodeLLM, "", err) }

// Timeout reports an operation that ran out of time, e.g. a downstream call.
// A context.DeadlineExceeded is best returned unchanged: Classify maps it to
// TIMEOUT by itself.
func Timeout(err error) *SafeError { return New(CodeTimeout, "", err) }
