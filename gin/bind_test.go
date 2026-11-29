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
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

type bindReq struct {
	Id   int64  `json:"id" binding:"required"`
	Name string `json:"name" validate:"max=3"`
}

func TestBind(t *testing.T) {
	tests := []struct {
		name   string
		body   string
		wantOK bool
	}{
		{"valid", `{"id":1,"name":"abc"}`, true},
		{"bad json", `{"id":`, false},
		{"binding tag", `{"name":"abc"}`, false},
		{"validate tag", `{"id":1,"name":"abcd"}`, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			captureLog(t)
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Request = httptest.NewRequest(http.MethodPost, "/x", strings.NewReader(tt.body))
			c.Request.Header.Set("Content-Type", "application/json")

			var req bindReq
			ok := Bind(c, &req)
			if ok != tt.wantOK {
				t.Fatalf("Bind = %v, want %v", ok, tt.wantOK)
			}
			if !ok && (w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), `"errorCode":"VALIDATION"`)) {
				t.Fatalf("got %d %s, want 400 VALIDATION", w.Code, w.Body.String())
			}
			if ok && w.Body.Len() != 0 {
				t.Fatalf("Bind wrote a response on success: %s", w.Body.String())
			}
		})
	}
}
