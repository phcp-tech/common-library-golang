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
	"log/slog"

	"github.com/phcp-tech/common-library-golang/dto"
)

// Report classifies err, logs the full detail and returns the safe response.
// It holds the framework-independent part of an HTTP error response: a web
// framework adapter (such as gin.Respond) adds its request attrs and writes
// the returned response. A 5xx is logged at error level, any other status
// (4xx, including 499 for a canceled request) at warn level. Report returns
// nil and logs nothing when err is nil.
func Report(ctx context.Context, err error, attrs ...any) *dto.ResponseMessage {
	resp, logLine := Classify(err)
	if resp == nil {
		return nil
	}
	level := slog.LevelWarn
	if resp.Code >= 500 {
		level = slog.LevelError
	}
	attrs = append(attrs, "status", resp.Code, "code", resp.ErrorCode, "detail", logLine)
	slog.Log(ctx, level, "request failed", attrs...)
	return resp
}
