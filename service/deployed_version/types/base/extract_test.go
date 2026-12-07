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

package base

import (
	"strings"
	"testing"

	"github.com/release-argus/Argus/internal/logx"
	"github.com/release-argus/Argus/internal/test"
	opt "github.com/release-argus/Argus/service/option"
	"github.com/release-argus/Argus/util"
	"github.com/release-argus/Argus/util/errfmt"
)

func TestExtractVersion(t *testing.T) {
	tests := []struct {
		name     string
		text     string
		regex    string
		template string
		want     string
		errRegex string
	}{
		{
			name:     "no template returns last group",
			text:     "version=1.2.3",
			regex:    `version=([0-9.]+)`,
			want:     "1.2.3",
			errRegex: `^$`,
		},
		{
			name:     "no group returns whole match",
			text:     "v1.2.3",
			regex:    `[0-9.]+`,
			want:     "1.2.3",
			errRegex: `^$`,
		},
		{
			name:     "template combines groups",
			text:     "v1-2-3",
			regex:    `v([0-9]+)-([0-9]+)-([0-9]+)`,
			template: "$1.$2.$3",
			want:     "1.2.3",
			errRegex: `^$`,
		},
		{
			name:     "no match",
			text:     "nothing here",
			regex:    `v([0-9]+)`,
			errRegex: `^regex "v\(\[0-9\]\+\)" didn't return any matches on "nothing here"$`,
		},
		{
			name:     "long regex is truncated",
			text:     "nothing here",
			regex:    "x" + strings.Repeat("a", util.MaxQuotedLength),
			errRegex: `^regex "xa{99}\.\.\." didn't return any matches on "nothing here"$`,
		},
		{
			name:     "empty result",
			text:     "version=",
			regex:    `version=(.*)`,
			errRegex: `^regex "version=\(\.\*\)" returned an empty version on "version="$`,
		},
		{
			name:     "whitespace result",
			text:     "version= ",
			regex:    `version=(.*)`,
			errRegex: `^regex "version=\(\.\*\)" returned an empty version on "version= "$`,
		},
		{
			name:     "template giving whitespace",
			text:     "v1",
			regex:    `v([0-9])`,
			template: " ",
			errRegex: `^regex .* returned an empty version on "v1"$`,
		},
		{
			name:     "match at the limit",
			text:     strings.Repeat("1", MaxVersionLength),
			regex:    `(?s).+`,
			want:     strings.Repeat("1", MaxVersionLength),
			errRegex: `^$`,
		},
		{
			name:     "match over the limit",
			text:     strings.Repeat("1", MaxVersionLength+1),
			regex:    `(?s).+`,
			errRegex: `^regex "\(\?s\)\.\+" returned a version over the 1024-byte limit on "1{100}\.\.\."$`,
		},
		{
			name:     "template over the limit",
			text:     strings.Repeat("1", 64),
			regex:    `(?s).+`,
			template: strings.Repeat("$0", 20),
			errRegex: `^regex .* returned a version over the 1024-byte limit on .*$`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, err := extractVersion(tc.text, tc.regex, tc.template)
			e := errfmt.FormatError(err)
			if !util.RegexCheck(tc.errRegex, e) {
				t.Fatalf("error mismatch\ngot:  %q\nwant: %q", e, tc.errRegex)
			}
			if got != tc.want {
				t.Errorf("version mismatch\ngot:  %q\nwant: %q", got, tc.want)
			}
		})
	}
}

func TestLookup_ParseVersion(t *testing.T) {
	tests := []struct {
		name               string
		text               string
		regex, template    string
		semanticVersioning bool
		want               string
		errRegex           string
	}{
		{
			name:     "blank text",
			text:     " \n",
			errRegex: `^no version found in "src"$`,
		},
		{
			name:     "no regex returns the text",
			text:     "1.2.3",
			want:     "1.2.3",
			errRegex: `^$`,
		},
		{
			name:     "regex extracts the version",
			text:     "version=1.2.3",
			regex:    `version=([0-9.]+)`,
			want:     "1.2.3",
			errRegex: `^$`,
		},
		{
			name:     "regex with template",
			text:     "v1-2-3",
			regex:    `v([0-9]+)-([0-9]+)-([0-9]+)`,
			template: "$1.$2.$3",
			want:     "1.2.3",
			errRegex: `^$`,
		},
		{
			name:     "regex without a match",
			text:     "nothing here",
			regex:    `v([0-9]+)`,
			errRegex: `^regex .* didn't return any matches on "nothing here"$`,
		},
		{
			name:               "semantic version accepted",
			text:               "version=1.2.3",
			regex:              `version=([0-9.]+)`,
			semanticVersioning: true,
			want:               "1.2.3",
			errRegex:           `^$`,
		},
		{
			name:               "non-semantic version refused when required",
			text:               "1_2_3",
			semanticVersioning: true,
			errRegex:           `^failed to convert "1_2_3" to a semantic version`,
		},
		{
			name:     "non-semantic version allowed when not required",
			text:     "1_2_3",
			want:     "1_2_3",
			errRegex: `^$`,
		},
		{
			name:     "invalid UTF-8",
			text:     "1.2.\xff",
			errRegex: `^version is not valid UTF-8$`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// Serial: captures stdout.

			releaseStdout := test.CaptureLog(t, logx.Default())
			options := &opt.Options{Base: opt.Base{SemanticVersioning: &tc.semanticVersioning}}
			options.SetDefaults(&opt.Defaults{}, &opt.Defaults{})
			l := &Lookup{Options: options}

			got, err := l.ParseVersion(tc.text, "src", tc.regex, tc.template, logx.LogFrom{})
			stdout := releaseStdout()
			e := errfmt.FormatError(err)
			if !util.RegexCheck(tc.errRegex, e) {
				t.Fatalf("error mismatch\ngot:  %q\nwant: %q", e, tc.errRegex)
			}
			if err != nil && !strings.Contains(stdout, e) {
				t.Errorf("stdout mismatch\ngot:  %q\nwant: %q", stdout, e)
			}
			if got != tc.want {
				t.Errorf("version mismatch\ngot:  %q\nwant: %q", got, tc.want)
			}
		})
	}
}
