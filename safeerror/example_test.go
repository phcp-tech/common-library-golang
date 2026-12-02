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

// package safeerror_test demonstrates the public API from a caller's perspective.
package safeerror_test

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/phcp-tech/common-library-golang/safeerror"
)

// getArticle stands for a service method that wants a specific message. A
// dao returns the raw error; Classify alone would report "record not found".
func getArticle(id int64) error {
	err := sql.ErrNoRows // result of the dao call
	if errors.Is(err, sql.ErrNoRows) {
		return safeerror.NotFound("article not found", fmt.Errorf("get article %d: %w", id, err))
	}
	return err
}

// ExampleNotFound shows that Error() returns only the user message, while
// the internal cause stays for the log.
func ExampleNotFound() {
	err := getArticle(7)
	fmt.Println(err.Error())

	if se, ok := errors.AsType[*safeerror.SafeError](err); ok {
		fmt.Println(se.Code, se.Internal)
	}
	// Output:
	// article not found
	// NOT_FOUND get article 7: sql: no rows in result set
}

// ExampleDatabase shows that a database error never reaches the client: the
// message is generic, the driver error goes to the log line only.
func ExampleDatabase() {
	driverErr := errors.New(`pq: relation "secret_table" does not exist`)
	err := safeerror.Database(fmt.Errorf("get article 7: %w", driverErr))

	resp, logLine := safeerror.Classify(err)
	fmt.Println(resp.Code, resp.ErrorCode, resp.Message)
	fmt.Println(logLine)
	// Output:
	// 500 DATABASE database error, please retry later
	// code=DATABASE msg="database error, please retry later" internal=get article 7: pq: relation "secret_table" does not exist
}

// ExampleSafeError_Is shows how to branch on the error kind. errors.Is
// matches a SafeError by its Code, also through fmt.Errorf("%w") wrapping,
// but never reaches the internal cause.
func ExampleSafeError_Is() {
	err := fmt.Errorf("service: %w", getArticle(7))

	fmt.Println(errors.Is(err, safeerror.ErrNotFound))
	fmt.Println(errors.Is(err, safeerror.ErrDatabase))
	fmt.Println(errors.Is(err, sql.ErrNoRows)) // opaque: Internal is not reachable
	// Output:
	// true
	// false
	// false
}

// ExampleConflict shows a business error made by the service layer. Its
// message is written by the developer and is safe to show.
func ExampleConflict() {
	err := safeerror.Conflict("cannot delete product: it still has active features", nil)

	resp, _ := safeerror.Classify(err)
	fmt.Println(resp.Code, resp.ErrorCode, resp.Message)
	// Output:
	// 409 CONFLICT cannot delete product: it still has active features
}

// ExampleClassify shows the fallback for errors that nobody translated:
// known kinds get a matching code, anything else becomes INTERNAL. The
// message is always the default one, never the raw error text.
func ExampleClassify() {
	for _, err := range []error{
		fmt.Errorf("query: %w", context.Canceled),
		context.DeadlineExceeded,
		sql.ErrNoRows,
		errors.New("panic: runtime error: index out of range [3] with length 2"),
	} {
		resp, _ := safeerror.Classify(err)
		fmt.Println(resp.Code, resp.ErrorCode, resp.Message)
	}
	// Output:
	// 499 CANCELED request canceled
	// 504 TIMEOUT request timed out, please retry later
	// 404 NOT_FOUND record not found
	// 500 INTERNAL internal server error
}

// ExampleCode_HTTPStatus shows the fixed mapping from Code to HTTP status.
func ExampleCode_HTTPStatus() {
	for _, c := range []safeerror.Code{
		safeerror.CodeValidation,
		safeerror.CodeQuotaExceeded,
		safeerror.CodeExternal,
	} {
		fmt.Println(c, c.HTTPStatus(), c.DefaultMessage())
	}
	// Output:
	// VALIDATION 400 invalid request
	// QUOTA_EXCEEDED 429 quota exceeded, please retry later
	// EXTERNAL 502 dependent service unavailable, please retry later
}

// errUploadQuota is a module's own business error, built from a shared Code.
// It lives in the module, not in this package.
var errUploadQuota = safeerror.QuotaExceeded("too many upload URLs in 24 hours", nil)

// ExampleQuotaExceeded shows a module-specific error built from a shared Code.
func ExampleQuotaExceeded() {
	resp, _ := safeerror.Classify(fmt.Errorf("upload: %w", errUploadQuota))
	fmt.Println(resp.Code, resp.ErrorCode, resp.Message)
	fmt.Println(errors.Is(errUploadQuota, safeerror.ErrQuotaExceeded))
	// Output:
	// 429 QUOTA_EXCEEDED too many upload URLs in 24 hours
	// true
}
