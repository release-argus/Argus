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
	"strings"
	"testing"

	"github.com/release-argus/Argus/internal/test"
	opttest "github.com/release-argus/Argus/service/option/test"
	"github.com/release-argus/Argus/service/status"
)

func TestLookup_CheckValues(t *testing.T) {
	tests := []struct {
		name         string
		data         string
		env          map[string]string
		softDefaults Defaults
		errRegex     string
	}{
		{
			name: "valid lookup",
			data: test.TrimYAML(`
				path: {ALLOWED}/VERSION
				regex: 'v([0-9.]+)'
			`),
			errRegex: `^$`,
		},
		{
			name: "path/empty string",
			data: test.TrimYAML(`
				path: ''
			`),
			errRegex: `^path: <required>`,
		},
		{
			name: "path/relative",
			data: test.TrimYAML(`
				path: relative/VERSION
			`),
			errRegex: `^path: "relative/VERSION" <invalid>.*file path must be absolute`,
		},
		{
			name: "path/outside file_read_paths",
			data: test.TrimYAML(`
				path: /VERSION
			`),
			errRegex: `^path: "/VERSION" <invalid> \(file path is outside the configured settings\.data\.file_read_paths\)$`,
		},
		{
			name: "regex/invalid",
			data: test.TrimYAML(`
				path: {ALLOWED}/VERSION
				regex: '[0-'
			`),
			errRegex: `^regex: "\[0-" <invalid> \(missing closing \]\)$`,
		},
		{
			name: "regex/invalid, long value is truncated",
			data: test.TrimYAML(`
				path: {ALLOWED}/VERSION
				regex: '[` + strings.Repeat("0", 120) + `'
			`),
			errRegex: `^regex: "\[0{99}\.\.\." <invalid> \(missing closing \]\)$`,
		},
		{
			name: "regex/at the size limit",
			data: test.TrimYAML(`
				path: {ALLOWED}/VERSION
				regex: '[a-z]{125}X'
			`),
			errRegex: `^$`,
		},
		{
			name: "regex/one over the size limit",
			data: test.TrimYAML(`
				path: {ALLOWED}/VERSION
				regex: '[a-z]{126}X'
			`),
			errRegex: `^regex: .* <invalid> \(too complex: compiles to 129 instructions, limit 128\)$`,
		},
		{
			name: "regex/over the size limit",
			data: test.TrimYAML(`
				path: {ALLOWED}/VERSION
				regex: '(.){1000}X'
			`),
			errRegex: `^regex: "\(\.\)\{1000\}X" <invalid> \(too complex: compiles to 3003 instructions, limit 128\)$`,
		},
		{
			name:     "regex/long value is truncated",
			data:     "path: {ALLOWED}/VERSION\nregex: '" + strings.Repeat("(.)", 100) + "'\n",
			errRegex: `^regex: "(\(\.\)){33}\(\.\.\." <invalid> \(too complex: `,
		},
		{
			name: "regex_template/with regex",
			data: test.TrimYAML(`
				path: {ALLOWED}/VERSION
				regex: 'v([0-9]+)-([0-9]+)'
				regex_template: "$1.$2"
			`),
			errRegex: `^$`,
		},
		{
			name: "regex_template/without regex",
			data: test.TrimYAML(`
				path: {ALLOWED}/VERSION
				regex_template: "$1.$2.$3"
			`),
			errRegex: `^regex: <required> \(regex_template needs a regex\)$`,
		},
		{
			name: "regex_template/without regex, with a default regex",
			data: test.TrimYAML(`
				path: {ALLOWED}/VERSION
				regex_template: "$1.$2.$3"
			`),
			softDefaults: Defaults{Regex: `v([0-9]+)-([0-9]+)-([0-9]+)`},
			errRegex:     `^$`,
		},
		{
			name: "regex_template/default without any regex",
			data: test.TrimYAML(`
				path: {ALLOWED}/VERSION
			`),
			softDefaults: Defaults{RegexTemplate: "$1.$2.$3"},
			errRegex:     `^$`,
		},
		{
			name: "path/env var expands to absolute",
			data: test.TrimYAML(`
				path: ${ARGUS_TEST_DV_FILE_DIR}/VERSION
			`),
			env:      map[string]string{"ARGUS_TEST_DV_FILE_DIR": "{ALLOWED}"},
			errRegex: `^$`,
		},
		{
			name: "path/env var value is not echoed",
			data: test.TrimYAML(`
				path: ${ARGUS_TEST_DV_FILE_SECRET}
			`),
			env:      map[string]string{"ARGUS_TEST_DV_FILE_SECRET": "secret-value"},
			errRegex: `^path: "\$\{ARGUS_TEST_DV_FILE_SECRET\}" <invalid> \(file path must be absolute\)$`,
		},
		{
			name: "path/env var unset gives relative",
			data: test.TrimYAML(`
				path: ${ARGUS_TEST_DV_FILE_DIR_UNSET}/VERSION
			`),
			errRegex: `^path: ".*VERSION" <invalid> .*file path must be absolute\)$`,
		},
		{
			name: "path/env var empty gives empty path",
			data: test.TrimYAML(`
				path: ${ARGUS_TEST_DV_FILE_PATH_EMPTY}
			`),
			env:      map[string]string{"ARGUS_TEST_DV_FILE_PATH_EMPTY": ""},
			errRegex: `^path: <required>`,
		},
		{
			name: "all decode",
			data: test.TrimYAML(`
				type: file
				path: relative
				regex: '[0-'
				regex_template: $1.$2.$3
			`),
			errRegex: test.TrimYAML(`
				^path: "[^"]+" <invalid>.*
				regex: "[^"]+" <invalid>.*$`,
			),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// Serial: sets env vars.

			// {ALLOWED} stands in for the directory file_read_paths allows.
			env := make(map[string]string, len(tc.env))
			for k, v := range tc.env {
				env[k] = strings.ReplaceAll(v, "{ALLOWED}", allowedDir)
			}
			test.IsolateEnv(t, env)
			data := strings.ReplaceAll(tc.data, "{ALLOWED}", allowedDir)

			input, err := Decode(
				"yaml", []byte(data),
				opttest.PlainOptions(opttest.PlainDefaultsConfig()),
				&status.Status{},
			)
			if err != nil {
				t.Fatalf("Decode() failed: %v", err)
			}
			input.SetTypeDefaults(&tc.softDefaults, &Defaults{})

			_ = test.AssertCheckValuesWithError(
				t,
				tc.errRegex,
				input.CheckValues,
			)
		})
	}
}
