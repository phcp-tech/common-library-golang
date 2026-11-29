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
	"github.com/gin-gonic/gin"
	"github.com/phcp-tech/common-library-golang/dto"
	"github.com/phcp-tech/common-library-golang/safeerror"
	slogGin "github.com/samber/slog-gin"
)

// Respond writes err as a safe JSON error response and logs the full detail.
// Every error response of the adapter goes through Respond: errors returned
// by the service layer (passed unchanged) and the adapter's own errors such
// as bind or validation failures (built with safeerror.Validation). It is the
// one place these errors are logged, so dao and service code must not log the
// errors they return.
//
// The client sees only the status, the safe message and errorCode; the log
// line also has the internal cause, the request id (the same as the
// X-Request-Id response header set by the slog-gin middleware) and the user
// id when the request is authenticated. Log levels follow safeerror.Report.
func Respond(c *gin.Context, err error) {
	attrs := []any{
		"request_id", slogGin.GetRequestID(c),
		"method", c.Request.Method,
		"path", c.Request.URL.Path,
	}
	if user, ok := c.Get("userInfo"); ok {
		if u, ok := user.(dto.LoginUser); ok {
			attrs = append(attrs, "user_id", u.UserId)
		}
	}
	if resp := safeerror.Report(c.Request.Context(), err, attrs...); resp != nil {
		c.AbortWithStatusJSON(resp.Code, resp)
	}
}
