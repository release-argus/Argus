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

package file

// Defaults are the file-specific default values for a Lookup.
type Defaults struct {
	Regex         string `json:"regex,omitzero" yaml:"regex,omitzero"`                   // Regex to extract the version.
	RegexTemplate string `json:"regex_template,omitzero" yaml:"regex_template,omitzero"` // Template to apply to the RegEx match.
}

// IsZero implements the yaml.IsZeroer interface.
func (d Defaults) IsZero() bool {
	return d.Regex == "" &&
		d.RegexTemplate == ""
}

// CheckValues validates the fields of the receiver.
func (d *Defaults) CheckValues() error {
	if d.Regex != "" {
		return checkRegex(d.Regex)
	}

	return nil
}
