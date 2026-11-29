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
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"testing"
)

func TestReport(t *testing.T) {
	tests := []struct {
		name      string
		err       error
		wantLevel string
	}{
		{"4xx warn", NotFound("article not found", nil), "WARN"},
		{"499 warn", context.Canceled, "WARN"},
		{"5xx error", Database(errSecret), "ERROR"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			old := slog.Default()
			slog.SetDefault(slog.New(slog.NewJSONHandler(&buf, nil)))
			t.Cleanup(func() { slog.SetDefault(old) })

			resp := Report(context.Background(), tt.err, "request_id", "req-1")
			var rec map[string]any
			if err := json.Unmarshal(buf.Bytes(), &rec); err != nil {
				t.Fatalf("log is not one JSON record: %q", buf.String())
			}
			if rec["level"] != tt.wantLevel || rec["request_id"] != "req-1" ||
				rec["code"] != resp.ErrorCode || rec["status"] != float64(resp.Code) || rec["detail"] == "" {
				t.Fatalf("log record = %v, resp = %+v", rec, resp)
			}
		})
	}
}

func TestReport_Nil(t *testing.T) {
	var buf bytes.Buffer
	old := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&buf, nil)))
	t.Cleanup(func() { slog.SetDefault(old) })

	if resp := Report(context.Background(), nil); resp != nil || buf.Len() != 0 {
		t.Fatalf("Report(nil) = %+v, log %q", resp, buf.String())
	}
}
