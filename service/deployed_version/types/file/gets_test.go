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

func TestLookup_Path(t *testing.T) {
	tests := []struct {
		name string
		env  map[string]string
		path string
		want string
	}{
		{
			name: "plain",
			path: "/data/VERSION",
			want: "/data/VERSION",
		},
		{
			name: "from env",
			env:  map[string]string{"TEST_LOOKUP__DV_FILE_PATH_ONE": "/data/VERSION"},
			path: "${TEST_LOOKUP__DV_FILE_PATH_ONE}",
			want: "/data/VERSION",
		},
		{
			name: "with env partial",
			env:  map[string]string{"TEST_LOOKUP__DV_FILE_PATH_TWO": "data"},
			path: "/${TEST_LOOKUP__DV_FILE_PATH_TWO}/VERSION",
			want: "/data/VERSION",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// Serial: sets env vars.

			test.IsolateEnv(t, tc.env)

			lookup := &Lookup{Path: tc.path}

			if got := lookup.path(); got != tc.want {
				t.Errorf("mismatch\ngot:  %q\nwant: %q", got, tc.want)
			}
		})
	}
}

func TestLookup_GetType(t *testing.T) {
	tests := []struct {
		name  string
		lType string
	}{
		{name: "empty", lType: ""},
		{name: "test", lType: "test"},
		{name: "x", lType: "x"},
		{name: "y", lType: "y"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			l := &Lookup{}
			l.Type = tc.lType

			got := l.GetType()

			wantType := "file"

			if got != wantType {
				t.Errorf("mismatch\ngot:  %q\nwant: %q", got, wantType)
			}
		})
	}
}

func TestLookup_effectiveRegex(t *testing.T) {
	tests := []struct {
		name                         string
		regex, regexTemplate         string
		defaults, hardDefaults       *Defaults
		wantRegex, wantRegexTemplate string
	}{
		{
			name:         "nothing set",
			defaults:     &Defaults{},
			hardDefaults: &Defaults{},
		},
		{
			name:              "nil type defaults/hard defaults apply",
			hardDefaults:      &Defaults{Regex: "hard", RegexTemplate: "hard-tmpl"},
			wantRegex:         "hard",
			wantRegexTemplate: "hard-tmpl",
		},
		{
			name:              "nil type defaults/service values apply",
			regex:             "svc",
			regexTemplate:     "$1",
			wantRegex:         "svc",
			wantRegexTemplate: "$1",
		},
		{
			name:              "service values win",
			regex:             "svc",
			regexTemplate:     "$1",
			defaults:          &Defaults{Regex: "soft", RegexTemplate: "soft-tmpl"},
			hardDefaults:      &Defaults{Regex: "hard", RegexTemplate: "hard-tmpl"},
			wantRegex:         "svc",
			wantRegexTemplate: "$1",
		},
		{
			name:              "service regex with the default template",
			regex:             "svc",
			defaults:          &Defaults{Regex: "soft", RegexTemplate: "soft-tmpl"},
			wantRegex:         "svc",
			wantRegexTemplate: "soft-tmpl",
		},
		{
			name:              "service template with the default regex",
			regexTemplate:     "$1",
			defaults:          &Defaults{Regex: "soft", RegexTemplate: "soft-tmpl"},
			wantRegex:         "soft",
			wantRegexTemplate: "$1",
		},
		{
			name:              "soft defaults win over hard defaults",
			defaults:          &Defaults{Regex: "soft", RegexTemplate: "soft-tmpl"},
			hardDefaults:      &Defaults{Regex: "hard", RegexTemplate: "hard-tmpl"},
			wantRegex:         "soft",
			wantRegexTemplate: "soft-tmpl",
		},
		{
			name:              "each falls back on its own",
			defaults:          &Defaults{Regex: "soft"},
			hardDefaults:      &Defaults{Regex: "hard", RegexTemplate: "hard-tmpl"},
			wantRegex:         "soft",
			wantRegexTemplate: "hard-tmpl",
		},
		{
			name:              "template default alone",
			defaults:          &Defaults{RegexTemplate: "soft-tmpl"},
			wantRegexTemplate: "soft-tmpl",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			lookup := &Lookup{Regex: tc.regex, RegexTemplate: tc.regexTemplate}
			lookup.SetTypeDefaults(tc.defaults, tc.hardDefaults)

			gotRegex, gotRegexTemplate := lookup.effectiveRegex()

			if gotRegex != tc.wantRegex {
				t.Errorf("regex mismatch\ngot:  %q\nwant: %q", gotRegex, tc.wantRegex)
			}
			if gotRegexTemplate != tc.wantRegexTemplate {
				t.Errorf(
					"regexTemplate mismatch\ngot:  %q\nwant: %q",
					gotRegexTemplate, tc.wantRegexTemplate,
				)
			}
		})
	}
}
