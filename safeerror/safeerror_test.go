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
	"fmt"
	"net/url"
	"strings"
	"testing"
)

var errSecret = errors.New(`pq: duplicate key value violates unique constraint "users_pkey"`)

func TestError_HidesInternal(t *testing.T) {
	err := Database(errSecret)
	if strings.Contains(err.Error(), "pq:") {
		t.Fatalf("Error() leaked internal: %q", err.Error())
	}
	if err.Error() != CodeDatabase.DefaultMessage() {
		t.Fatalf("Error() = %q, want default message", err.Error())
	}
}

func TestOpaque_NoUnwrapToInternal(t *testing.T) {
	err := fmt.Errorf("wrapped: %w", Database(errSecret))
	if errors.Is(err, errSecret) {
		t.Fatal("errors.Is reached Internal through SafeError")
	}
}

func TestIs_MatchesByCode(t *testing.T) {
	err := fmt.Errorf("service: %w", NotFound("article not found", sql.ErrNoRows))
	if !errors.Is(err, ErrNotFound) {
		t.Fatal("errors.Is(err, ErrNotFound) = false")
	}
	if errors.Is(err, ErrDatabase) {
		t.Fatal("errors.Is(err, ErrDatabase) = true")
	}
	var se *SafeError
	if !errors.As(err, &se) || !errors.Is(se.Internal, sql.ErrNoRows) {
		t.Fatalf("errors.As failed or internal missing: %+v", se)
	}
}

func TestClassify(t *testing.T) {
	tests := []struct {
		name       string
		err        error
		wantCode   Code
		wantStatus int
		wantMsg    string
	}{
		{"safe not found", NotFound("article not found", sql.ErrNoRows), CodeNotFound, 404, "article not found"},
		{"safe wrapped", fmt.Errorf("x: %w", Conflict("has children", nil)), CodeConflict, 409, "has children"},
		{"safe database", Database(errSecret), CodeDatabase, 500, CodeDatabase.DefaultMessage()},
		{"safe wrapping canceled", Database(context.Canceled), CodeCanceled, 499, CodeCanceled.DefaultMessage()},
		{"safe wrapping deadline", Internal(context.DeadlineExceeded), CodeTimeout, 504, CodeTimeout.DefaultMessage()},
		{"raw canceled", fmt.Errorf("q: %w", context.Canceled), CodeCanceled, 499, CodeCanceled.DefaultMessage()},
		{"raw no rows", sql.ErrNoRows, CodeNotFound, 404, CodeNotFound.DefaultMessage()},
		{"raw sqlstate", sqlStateErr{"42P01"}, CodeDatabase, 500, CodeDatabase.DefaultMessage()},
		{"raw unique violation", fmt.Errorf("insert: %w", sqlStateErr{"23505"}), CodeConflict, 409, CodeConflict.DefaultMessage()},
		{"raw lock timeout", sqlStateErr{"55P03"}, CodeConflict, 409, CodeConflict.DefaultMessage()},
		{"raw url", &url.Error{Op: "Get", URL: "http://10.0.0.1", Err: errSecret}, CodeExternal, 502, CodeExternal.DefaultMessage()},
		{"raw unknown", errSecret, CodeInternal, 500, CodeInternal.DefaultMessage()},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp, logLine := Classify(tt.err)
			if resp.ErrorCode != string(tt.wantCode) || resp.Code != tt.wantStatus || resp.Message != tt.wantMsg {
				t.Fatalf("Classify = %+v, want code=%s status=%d msg=%q", resp, tt.wantCode, tt.wantStatus, tt.wantMsg)
			}
			if strings.Contains(resp.Message, "pq:") || strings.Contains(resp.Message, "10.0.0.1") {
				t.Fatalf("response leaked internal: %q", resp.Message)
			}
			if logLine == "" {
				t.Fatal("empty log line")
			}
		})
	}
}

func TestClassify_LogKeepsInternal(t *testing.T) {
	_, logLine := Classify(Database(fmt.Errorf("get article 7: %w", errSecret)))
	if !strings.Contains(logLine, "pq:") || !strings.Contains(logLine, "article 7") {
		t.Fatalf("log line lost detail: %q", logLine)
	}
}

func TestConstructors_CoverEveryCode(t *testing.T) {
	built := map[Code]*SafeError{
		CodeValidation:      Validation("bad", nil),
		CodeUnauthorized:    Unauthorized("", nil),
		CodeForbidden:       Forbidden("", nil),
		CodeNotFound:        NotFound("article not found", nil),
		CodeConflict:        Conflict("busy", nil),
		CodeVersionConflict: VersionConflict("", nil),
		CodeQuotaExceeded:   QuotaExceeded("", nil),
		CodeCanceled:        Canceled(nil),
		CodeDatabase:        Database(nil),
		CodeInternal:        Internal(nil),
		CodeExternal:        External(nil),
		CodeLLM:             LLM(nil),
		CodeTimeout:         Timeout(nil),
	}
	if len(built) != len(httpStatus) {
		t.Fatalf("%d constructors for %d codes", len(built), len(httpStatus))
	}
	for code, se := range built {
		resp, _ := Classify(se)
		if resp.ErrorCode != string(code) || resp.Code != code.HTTPStatus() {
			t.Errorf("%s: Classify = %+v", code, resp)
		}
	}
}

func TestClassify_UnknownCode(t *testing.T) {
	err := New(Code("MY_CODE"), "module message", errSecret)
	resp, logLine := Classify(err)
	if resp.ErrorCode != string(CodeInternal) || resp.Code != 500 || resp.Message != CodeInternal.DefaultMessage() {
		t.Fatalf("Classify = %+v, want INTERNAL", resp)
	}
	if !strings.Contains(logLine, "code=MY_CODE") {
		t.Fatalf("log line lost the original code: %q", logLine)
	}
}

func TestClassify_FreshValue(t *testing.T) {
	a, _ := Classify(sql.ErrNoRows)
	a.Message = "changed"
	b, _ := Classify(sql.ErrNoRows)
	if b.Message == "changed" {
		t.Fatal("Classify returned a shared value")
	}
}

func TestClassify_Nil(t *testing.T) {
	if resp, _ := Classify(nil); resp != nil {
		t.Fatalf("Classify(nil) = %+v", resp)
	}
}

type sqlStateErr struct{ state string }

func (e sqlStateErr) Error() string    { return "ERROR: secret_table (SQLSTATE " + e.state + ")" }
func (e sqlStateErr) SQLState() string { return e.state }
