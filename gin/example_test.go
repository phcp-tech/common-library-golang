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

// package gin_test demonstrates the public API from a caller's perspective.
package gin_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	libgin "github.com/phcp-tech/common-library-golang/gin"
	"github.com/phcp-tech/common-library-golang/safeerror"
	slogGin "github.com/samber/slog-gin"
)

// ExampleInitGin shows how to create a Gin engine with no CORS.
// Pass nil or an empty slice when all cross-origin requests should be blocked.
func ExampleInitGin() {
	router := libgin.InitGin(nil)
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
	fmt.Println(router != nil)
	// Output:
	// true
}

// ExampleInitGin_cors shows how to enable CORS for a list of allowed origins.
// Exact origins and wildcard patterns (entries containing *) can be mixed.
// A wildcard * matches exactly one subdomain label (no dots).
func ExampleInitGin_cors() {
	router := libgin.InitGin([]string{
		"https://app.example.com", // exact origin
		"https://*.example.com",   // wildcard: root + any single subdomain
	})
	router.GET("/api/data", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	// Allowed origin receives its own origin in the response header.
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/data", nil)
	req.Header.Set("Origin", "https://app.example.com")
	router.ServeHTTP(w, req)
	fmt.Println(w.Header().Get("Access-Control-Allow-Origin"))

	// Blocked origin receives no CORS header.
	w2 := httptest.NewRecorder()
	req2 := httptest.NewRequest(http.MethodGet, "/api/data", nil)
	req2.Header.Set("Origin", "https://test.com")
	router.ServeHTTP(w2, req2)
	fmt.Println(w2.Header().Get("Access-Control-Allow-Origin"))
	// Output:
	// https://app.example.com
	//
}

// ExampleInitGin_filters shows how to silence request logging for specific
// endpoints - e.g. a noisy health-check hit repeatedly by a load balancer, or
// a metrics-scrape path. filters is a trailing variadic (InitGin(corsOrigins
// []string, filters ...slogGin.Filter)), so filtering several endpoints
// needs no new plumbing - either pass multiple slogGin.Filter values, or a
// single IgnorePath(...) call listing several paths (IgnorePath itself is
// variadic too); the two styles below are equivalent. A request is logged
// unless ANY filter returns false for it - filters combine with OR, not AND.
func ExampleInitGin_filters() {
	// Route logging to a buffer instead of stderr so this example can
	// assert on it. Real callers never do this - see log.InitLog(), which
	// InitGin's own doc comment mentions is what redirects slog.Default().
	var buf bytes.Buffer
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, nil)))

	router := libgin.InitGin(nil,
		slogGin.IgnorePath("/healthz", "/readyz"), // one call, multiple paths
		slogGin.IgnorePathPrefix("/metrics"),      // a second, distinct filter
	)
	for _, path := range []string{"/healthz", "/readyz", "/metrics/cpu", "/api/data"} {
		router.GET(path, func(c *gin.Context) { c.Status(http.StatusOK) })
	}

	for _, path := range []string{"/healthz", "/readyz", "/metrics/cpu", "/api/data"} {
		router.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, path, nil))
	}

	fmt.Println(strings.Contains(buf.String(), "/healthz"))
	fmt.Println(strings.Contains(buf.String(), "/readyz"))
	fmt.Println(strings.Contains(buf.String(), "/metrics/cpu"))
	fmt.Println(strings.Contains(buf.String(), "/api/data"))
	// Output:
	// false
	// false
	// false
	// true
}

// ExampleRespond shows the one exit for error responses in a handler. The
// client gets only the status, the safe message and errorCode; the log record
// also keeps the internal cause.
func ExampleRespond() {
	var buf bytes.Buffer
	slog.SetDefault(slog.New(slog.NewJSONHandler(&buf, nil)))

	router := gin.New()
	router.GET("/articles/:id", func(c *gin.Context) {
		// stands for a service call that failed on the database
		err := safeerror.Database(errors.New(`pq: relation "article" does not exist`))
		libgin.Respond(c, err)
	})
	router.DELETE("/articles/:id", func(c *gin.Context) {
		// stands for a business rule checked by the service
		libgin.Respond(c, safeerror.Conflict("article status does not equal PUBLISHED", nil))
	})

	for _, method := range []string{http.MethodGet, http.MethodDelete} {
		buf.Reset()
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest(method, "/articles/7", nil))
		fmt.Println(w.Code, w.Body.String())

		var rec map[string]any
		_ = json.Unmarshal(buf.Bytes(), &rec)
		fmt.Println(rec["level"], rec["code"], rec["detail"])
	}
	// Output:
	// 500 {"code":500,"message":"database error, please retry later","errorCode":"DATABASE"}
	// ERROR DATABASE code=DATABASE msg="database error, please retry later" internal=pq: relation "article" does not exist
	// 409 {"code":409,"message":"article status does not equal PUBLISHED","errorCode":"CONFLICT"}
	// WARN CONFLICT code=CONFLICT msg="article status does not equal PUBLISHED" internal=<nil>
}

// publishReq is a request body: "binding" tags are checked by gin, "validate"
// tags by the validator package.
type publishReq struct {
	Id    int64  `json:"id" binding:"required"`
	Title string `json:"title" validate:"max=10"`
}

// ExampleBind shows how a handler reads and checks a JSON body in one call.
// On failure Bind has already written a VALIDATION response.
func ExampleBind() {
	slog.SetDefault(slog.New(slog.NewTextHandler(io.Discard, nil)))

	router := gin.New()
	router.POST("/publish", func(c *gin.Context) {
		var req publishReq
		if !libgin.Bind(c, &req) {
			return
		}
		c.JSON(http.StatusOK, gin.H{"id": req.Id})
	})

	for _, body := range []string{
		`{"id":7,"title":"hello"}`,          // valid
		`{"title":"hello"}`,                 // binding tag: id is required
		`{"id":7,"title":"a long title!!"}`, // validate tag: title too long
	} {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/publish", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(w, req)

		var resp map[string]any
		_ = json.Unmarshal(w.Body.Bytes(), &resp)
		fmt.Println(w.Code, resp["errorCode"])
	}
	// Output:
	// 200 <nil>
	// 400 VALIDATION
	// 400 VALIDATION
}

// listParams holds query parameters the handler fills in itself.
type listParams struct {
	Page int    `validate:"min=1"`
	Sort string `validate:"omitempty,oneof=title createdAt"`
}

// ExampleValidate shows how to check values that do not come from a JSON
// body, e.g. query parameters.
func ExampleValidate() {
	slog.SetDefault(slog.New(slog.NewTextHandler(io.Discard, nil)))

	router := gin.New()
	router.GET("/articles", func(c *gin.Context) {
		var p listParams
		p.Page, _ = strconv.Atoi(c.DefaultQuery("page", "1"))
		p.Sort = c.Query("sort")
		if !libgin.Validate(c, &p) {
			return
		}
		c.JSON(http.StatusOK, gin.H{"page": p.Page})
	})

	for _, query := range []string{"?page=2&sort=title", "?page=0", "?sort=views"} {
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/articles"+query, nil))

		var resp map[string]any
		_ = json.Unmarshal(w.Body.Bytes(), &resp)
		fmt.Println(w.Code, resp["errorCode"])
	}
	// Output:
	// 200 <nil>
	// 400 VALIDATION
	// 400 VALIDATION
}
