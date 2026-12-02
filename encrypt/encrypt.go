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

package encrypt

import (
	"crypto/pbkdf2"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
)

// EncryptPassword encrypt password, pbkdf2, salt = uuid, with 4096 iterations, keyLen= 32, sha256
// It returns an error when the standard library rejects the parameters (only possible in FIPS 140
// enforcement mode); never use the returned string when err is not nil.
func EncryptPassword(password string, salt string) (string, error) {
	key, err := pbkdf2.Key(sha256.New, password, []byte(salt), 4096, 32)
	if err != nil {
		return "", fmt.Errorf("encrypt: pbkdf2: %w", err)
	}
	return base64.StdEncoding.EncodeToString(key), nil
}
