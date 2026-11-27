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

//go:build unit

package file

import (
	"testing"

	"github.com/release-argus/Argus/internal/test"
)

func TestDefaults_IsZero(t *testing.T) {
	tests := []struct {
		name string
		opt  Defaults
		want bool
	}{
		{
			name: "empty",
			opt:  Defaults{},
			want: true,
		},
		{
			name: "non-empty/Regex",
			opt:  Defaults{Regex: `v(\d+)`},
			want: false,
		},
		{
			name: "non-empty/RegexTemplate",
			opt:  Defaults{RegexTemplate: "$1"},
			want: false,
		},
		{
			name: "non-empty/all",
			opt:  Defaults{Regex: `v(\d+)`, RegexTemplate: "$1"},
			want: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := tc.opt.IsZero()

			if got != tc.want {
				t.Errorf("mismatch\ngot:  %t\nwant: %t", got, tc.want)
			}
		})
	}
}

func TestDefaults_CheckValues(t *testing.T) {
	tests := []struct {
		name     string
		defaults Defaults
		errRegex string
	}{
		{
			name:     "empty - no error",
			defaults: Defaults{},
			errRegex: `^$`,
		},
		{
			name:     "valid regex - no error",
			defaults: Defaults{Regex: `v(\d+)`},
			errRegex: `^$`,
		},
		{
			name:     "valid regex and template - no error",
			defaults: Defaults{Regex: `v(\d+)`, RegexTemplate: "$1"},
			errRegex: `^$`,
		},
		{
			name:     "invalid regex",
			defaults: Defaults{Regex: `v(\d+`},
			errRegex: `^regex: "v\(\\\\d\+" <invalid> \(missing closing \)\)$`,
		},
		{
			name:     "regex over the size limit",
			defaults: Defaults{Regex: `(.){1000}X`},
			errRegex: `^regex: "\(\.\)\{1000\}X" <invalid> \(too complex: compiles to 3003 instructions, limit 128\)$`,
		},
		{
			name:     "template without regex",
			defaults: Defaults{RegexTemplate: "$1"},
			errRegex: `^$`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			_ = test.AssertCheckValuesWithError(
				t,
				tc.errRegex,
				tc.defaults.CheckValues,
			)
		})
	}
}
