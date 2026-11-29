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

package gin

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/phcp-tech/common-library-golang/dto"
	"github.com/phcp-tech/common-library-golang/safeerror"
	slogGin "github.com/samber/slog-gin"
)

// captureLog routes the default slog logger to a buffer for one test.
func captureLog(t *testing.T) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	old := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug})))
	t.Cleanup(func() { slog.SetDefault(old) })
	return &buf
}

func TestRespond(t *testing.T) {
	tests := []struct {
		name       string
		err        error
		user       bool
		wantStatus int
		wantBody   string
		wantLevel  string
	}{
		{"safe 404", safeerror.NotFound("article not found", errors.New("sql: no rows")), true, 404,
			`{"code":404,"message":"article not found","errorCode":"NOT_FOUND"}`, "WARN"},
		{"raw 500", errors.New("pq: secret_table"), false, 500,
			`{"code":500,"message":"internal server error","errorCode":"INTERNAL"}`, "ERROR"},
		{"canceled 499", context.Canceled, false, 499,
			`{"code":499,"message":"request canceled","errorCode":"CANCELED"}`, "WARN"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			buf := captureLog(t)
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Request = httptest.NewRequest(http.MethodGet, "/x", nil)
			c.Set(slogGin.RequestIDContextKey, "req-1")
			if tt.user {
				c.Set("userInfo", dto.LoginUser{UserId: 42})
			}
			Respond(c, tt.err)

			if w.Code != tt.wantStatus || strings.TrimSpace(w.Body.String()) != tt.wantBody {
				t.Fatalf("got %d %s, want %d %s", w.Code, w.Body.String(), tt.wantStatus, tt.wantBody)
			}
			var rec map[string]any
			if err := json.Unmarshal(buf.Bytes(), &rec); err != nil {
				t.Fatalf("log is not one JSON record: %q", buf.String())
			}
			if rec["level"] != tt.wantLevel || rec["request_id"] != "req-1" || rec["code"] == "" {
				t.Fatalf("log record = %v", rec)
			}
			if _, has := rec["user_id"]; has != tt.user {
				t.Fatalf("user_id present = %v, want %v: %v", has, tt.user, rec)
			}
			if detail, _ := rec["detail"].(string); detail == "" {
				t.Fatalf("detail missing: %v", rec)
			}
		})
	}
}

func TestRespond_LogKeepsInternalBodyDoesNot(t *testing.T) {
	buf := captureLog(t)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/x", nil)
	Respond(c, safeerror.Database(errors.New(`pq: relation "secret_table"`)))

	if strings.Contains(w.Body.String(), "secret_table") {
		t.Fatalf("body leaked internal: %s", w.Body.String())
	}
	if !strings.Contains(buf.String(), "secret_table") {
		t.Fatalf("log lost internal: %s", buf.String())
	}
}
