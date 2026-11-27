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

// Package file provides a local-file deployed-version lookup.
package file

import (
	"github.com/release-argus/Argus/util"
)

// GetType returns the type of the receiver.
func (l *Lookup) GetType() string {
	return Type
}

// path returns the file path to read, with any environment variables evaluated.
func (l *Lookup) path() string {
	return util.EvalEnvVars(l.Path)
}

// effectiveRegex resolves the regex and regex_template to apply, each falling back on its
// own to the soft then hard default.
func (l *Lookup) effectiveRegex() (regex, regexTemplate string) {
	defaults, hardDefaults := util.DerefOrZero(l.typeDefaults), util.DerefOrZero(l.typeHardDefaults)
	return util.FirstNonDefault(l.Regex, defaults.Regex, hardDefaults.Regex),
		util.FirstNonDefault(l.RegexTemplate, defaults.RegexTemplate, hardDefaults.RegexTemplate)
}
