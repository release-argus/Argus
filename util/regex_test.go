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

package util

import (
	"errors"
	"regexp"
	"strings"
	"testing"

	"github.com/release-argus/Argus/util/errfmt"
)

func TestRegexCheck(t *testing.T) {
	str := `testing\n"beta-release": "0.1.2-beta"\n"stable-release": "0.1.1"`
	tests := []struct {
		name  string
		regex string
		match bool
	}{
		{
			name:  "regex match",
			regex: `release": "[0-9.]+"`,
			match: true,
		},
		{
			name:  "no regex match",
			regex: `release": "[0-9.]+-alpha"`,
			match: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := RegexCheck(tc.regex, str)

			if got != tc.match {
				t.Errorf("mismatch\ngot:  %t\nwant: %t", got, tc.match)
			}
		})
	}
}

func TestMustCompileRegexWithVersion(t *testing.T) {
	str := `testing\n"beta-release": "0.1.2-beta"\n"stable-release": "0.1.1"`
	tests := []struct {
		name    string
		regex   string
		version string
		match   bool
	}{
		{
			name:    "regex match",
			regex:   `release": "{{ version }}"`,
			version: "0.1.1",
			match:   true,
		},
		{
			name:    "no regex match",
			regex:   `release": "{{ version }}"`,
			version: "0.1.2",
			match:   false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := MustCompileRegexWithVersion(tc.regex, tc.version).MatchString(str)

			if got != tc.match {
				t.Errorf("mismatch\ngot:  %t\nwant: %t", got, tc.match)
			}
		})
	}
}

func TestRegexTemplateWithLimit(t *testing.T) {
	tests := []struct {
		name         string
		regexMatches []string
		template     string
		limit        int
		want         string
		wantErr      error
	}{
		{
			name:         "within the limit",
			regexMatches: []string{"v1-2-3", "1", "2", "3"},
			template:     "$1.$2.$3",
			limit:        8,
			want:         "1.2.3",
		},
		{
			name:         "no limit",
			regexMatches: []string{"abc", "abc"},
			template:     "$1$1$1",
			want:         "abcabcabc",
		},
		{
			name:         "result over the limit",
			regexMatches: []string{"abc", "abc"},
			template:     "$1$1$1",
			limit:        8,
			wantErr:      errTemplateTooLong,
		},
		{
			name:         "template over the limit",
			regexMatches: []string{"a", "a"},
			template:     "x$1xxxxxxxx",
			limit:        8,
			wantErr:      errTemplateTooLong,
		},
		{
			name:         "result at the limit, built through a longer one",
			regexMatches: []string{"abcdefgh", "", "abcdefgh"},
			template:     "$1$2", // $2 first gives "$1abcdefgh", over the limit until $1 empties.
			limit:        8,
			want:         "abcdefgh",
		},
		{
			name:         "template over the limit, its placeholders replaced by an empty group",
			regexMatches: []string{"a", ""},
			template:     "$1$1$1$1$1",
			limit:        8,
			want:         "",
		},
		{
			name:         "no template, last group at the limit",
			regexMatches: []string{"abcdefgh", "abcdefgh"},
			limit:        8,
			want:         "abcdefgh",
		},
		{
			name:         "no template, last group over the limit",
			regexMatches: []string{"abcdefgh", "abcdefghi"},
			limit:        8,
			wantErr:      errTemplateTooLong,
		},
		{
			name:         "group of placeholders, expanding to exactly the limit plus the template",
			regexMatches: []string{"", "", "$1$1$1$1$1"},
			template:     "$2",
			limit:        8,
			want:         "",
		},
		{
			name:         "group of placeholders, expanding past the limit plus the template",
			regexMatches: []string{"", "", "$1$1$1$1$1"},
			// $2$2 expands to 20 bytes of $1s before $1 empties them, over 8 plus the template's 4.
			template: "$2$2",
			limit:    8,
			wantErr:  errTemplateTooLong,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, err := RegexTemplateWithLimit(tc.regexMatches, tc.template, tc.limit)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("error type mismatch\ngot:  %v\nwant: %v", err, tc.wantErr)
			}
			if got != tc.want {
				t.Errorf("result mismatch\ngot:  %q\nwant: %q", got, tc.want)
			}
		})
	}
}

func TestRegexTemplate(t *testing.T) {
	tests := []struct {
		name            string
		text            string
		regex, template string
		want            string
	}{
		{
			name:     "datetime template",
			text:     "2024-01-01T16-36-33Z",
			regex:    `([\d-]+)T(\d+)-(\d+)-(\d+)Z`,
			template: "$1T$2:$3:$4Z",
			want:     "2024-01-01T16:36:33Z",
		},
		{
			name:     "template with 10+ matches",
			text:     "abcdefghijklmnopqrstuvwxyz",
			regex:    `([a-z])([a-z])([a-z])([a-z])([a-z]{2})([a-z])([a-z])([a-z])([a-z])([a-z])([a-z])`,
			template: "$1_$2_$3_$4_$5_$6_$7_$8_$9_$10_$11",
			want:     "a_b_c_d_ef_g_h_i_j_k_l",
		},
		{
			name:     "template with placeholder out of range",
			text:     "abc123-def456-ghi789",
			regex:    `([a-z]+)(\d+)`,
			template: "$1$4-$10",
			want:     "abc$4-abc0", // $10 is not a group, so its $1 is replaced.
		},
		{
			name:     "template with all placeholders out of range",
			text:     "abc123-def456-ghi789",
			regex:    `([a-z]+)(\d+)`,
			template: "$4$5",
			want:     "$4$5",
		},
		{
			name:  "no template",
			text:  "abc123-def456-ghi789",
			regex: `([a-z]+)(\d+)`,
			want:  "123", // No template gives the last group.
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			regexMatches := regexp.MustCompile(tc.regex).FindStringSubmatch(tc.text)

			got := RegexTemplate(regexMatches, tc.template)

			if got != tc.want {
				t.Fatalf("mismatch\ngot:  %q\nwant: %q", got, tc.want)
			}
		})
	}
}

func TestRegexSize(t *testing.T) {
	tests := []struct {
		name     string
		regex    string
		want     int
		errRegex string
	}{
		{
			name:     "simple",
			regex:    `v([0-9.]+)`,
			want:     7,
			errRegex: `^$`,
		},
		{
			name:     "repeat expands",
			regex:    `(.){1000}X`,
			want:     3003,
			errRegex: `^$`,
		},
		{
			name:     "invalid",
			regex:    `[0-`,
			errRegex: `^error parsing regexp: missing closing \]: .*$`,
		},
		{
			name:     "repeat too large",
			regex:    `(?:a{1000}){20}`, // regexp rejects nested repeats that multiply past 1000.
			errRegex: `^error parsing regexp: invalid repeat count: .*$`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, err := RegexSize(tc.regex)
			e := errfmt.FormatError(err)
			if !RegexCheck(tc.errRegex, e) {
				t.Fatalf("error mismatch\ngot:  %q\nwant: %q", e, tc.errRegex)
			}
			if got != tc.want {
				t.Errorf("size mismatch\ngot:  %d\nwant: %d", got, tc.want)
			}
		})
	}
}

func TestRegexErrorReason(t *testing.T) {
	_, syntaxErr := regexp.Compile("[" + strings.Repeat("0", 120))
	if syntaxErr == nil {
		t.Fatal("regexp.Compile() error mismatch\ngot:  nil\nwant: non-nil")
	}
	tests := []struct {
		name string
		err  error
		want string
	}{
		{
			name: "syntax error gives its reason without the regex",
			err:  syntaxErr,
			want: "missing closing ]",
		},
		{
			name: "other error gives its text",
			err:  errors.New("other"),
			want: "other",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if got := RegexErrorReason(tc.err); got != tc.want {
				t.Errorf("mismatch\ngot:  %q\nwant: %q", got, tc.want)
			}
		})
	}
}
