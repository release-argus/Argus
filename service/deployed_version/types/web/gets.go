// Copyright [2026] [Argus]
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
// http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

// Package web provides a web-based lookup type.
package web

import (
	"io"
	"strings"

	"github.com/release-argus/Argus/service/shared"
	"github.com/release-argus/Argus/util"
)

// GetType returns the type of the receiver.
func (l *Lookup) GetType() string {
	return Type
}

// allowInvalidCerts resolves whether invalid TLS certificates are permitted.
func (l *Lookup) allowInvalidCerts() bool {
	defaults, hardDefaults := util.DerefOrZero(l.typeDefaults), util.DerefOrZero(l.typeHardDefaults)
	return util.DerefOr(
		util.FirstNonNilPtr(
			l.AllowInvalidCerts,
			defaults.AllowInvalidCerts,
			hardDefaults.AllowInvalidCerts,
		),
		false,
	)
}

// body returns the stored query response Body.
func (l *Lookup) body() io.Reader {
	if l.Body == "" {
		return nil
	}
	return strings.NewReader(l.Body)
}

// headers resolves the request headers - the receiver's own, otherwise those of the defaults.
func (l *Lookup) headers() shared.Headers {
	defaults, hardDefaults := util.DerefOrZero(l.typeDefaults), util.DerefOrZero(l.typeHardDefaults)
	return util.FirstNonEmptySlice(
		l.Headers,
		defaults.Headers,
		hardDefaults.Headers,
	)
}

// method resolves the HTTP method to use for requests.
func (l *Lookup) method() string {
	defaults, hardDefaults := util.DerefOrZero(l.typeDefaults), util.DerefOrZero(l.typeHardDefaults)
	return util.FirstNonDefault(
		l.Method,
		defaults.Method,
		hardDefaults.Method,
	)
}

// url returns the URL to use for requests.
func (l *Lookup) url() string {
	return util.EvalEnvVars(l.URL)
}
