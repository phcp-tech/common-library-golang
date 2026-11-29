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
	"github.com/gin-gonic/gin/binding"
	"github.com/phcp-tech/common-library-golang/safeerror"
	"github.com/phcp-tech/common-library-golang/validator"
)

// Bind reads the JSON body into obj (a struct pointer) and checks its
// "binding" and "validate" tags. On failure it writes a VALIDATION response
// through Respond and returns false, so a handler only needs:
//
//	if !libgin.Bind(c, &req) {
//		return
//	}
//
// The body is cached, so a later c.ShouldBindBodyWith can read it again.
func Bind(c *gin.Context, obj any) bool {
	if err := c.ShouldBindBodyWith(obj, binding.JSON); err != nil {
		Respond(c, safeerror.Validation(err.Error(), err))
		return false
	}
	return Validate(c, obj)
}

// Validate checks the "validate" tags of obj, e.g. query parameters the
// handler filled in itself. On failure it writes a VALIDATION response
// through Respond and returns false.
func Validate(c *gin.Context, obj any) bool {
	if err := validator.Validator().Struct(obj); err != nil {
		Respond(c, safeerror.Validation(err.Error(), err))
		return false
	}
	return true
}
