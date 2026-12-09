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

package deployedver

import (
	"net/http"
	"testing"

	"github.com/release-argus/Argus/config/decode"
	"github.com/release-argus/Argus/internal/test"
	"github.com/release-argus/Argus/service/deployed_version/types/file"
	"github.com/release-argus/Argus/service/deployed_version/types/manual"
	"github.com/release-argus/Argus/service/deployed_version/types/web"
)

func TestDecodeDefaults(t *testing.T) {
	tests := []struct {
		name         string
		format, data string
		want         string
		errRegex     string
	}{
		{
			name:   "JSON/empty",
			format: "json",
			data:   "",
			errRegex: test.TrimYAML(`
				^deployed_version:
					jsontext:
						unexpected EOF$`,
			),
		},
		{
			name:     "JSON/empty object",
			format:   "json",
			data:     "{}",
			want:     "{}\n",
			errRegex: `^$`,
		},
		{
			name:     "YAML/empty",
			format:   "yaml",
			data:     "",
			want:     "{}\n",
			errRegex: `^$`,
		},
		{
			name:   "JSON/filled",
			format: "json",
			data: test.TrimJSON(`{
				"type": "url",
				"url": {
					"allow_invalid_certs": true,
					"method": "GET",
					"headers": [{"key": "X-Foo", "value": "bar"}]
				},
				"file": {
					"regex": "v([0-9.]+)",
					"regex_template": "$1"
				}
			}`),
			want: test.TrimYAML(`
				type: url
				url:
					allow_invalid_certs: true
					method: GET
					headers:
						- key: X-Foo
							value: bar
				file:
					regex: v([0-9.]+)
					regex_template: $1
			`),
			errRegex: `^$`,
		},
		{
			name:   "YAML/filled",
			format: "yaml",
			data: test.TrimYAML(`
				type: file
				url:
					allow_invalid_certs: true
					method: GET
					headers:
						- key: X-Foo
							value: bar
				file:
					regex: v([0-9.]+)
					regex_template: $1
			`),
			want: test.TrimYAML(`
				type: file
				url:
					allow_invalid_certs: true
					method: GET
					headers:
						- key: X-Foo
							value: bar
				file:
					regex: v([0-9.]+)
					regex_template: $1
			`),
			errRegex: `^$`,
		},
		{
			name:   "YAML/deprecated keys are decoded for migration",
			format: "yaml",
			data: test.TrimYAML(`
				allow_invalid_certs: true
				method: POST
			`),
			want: test.TrimYAML(`
				allow_invalid_certs: true
				method: POST
			`),
			errRegex: `^$`,
		},
		{
			name:   "JSON/invalid format",
			format: "json",
			data:   `{"url": {"allow_invalid_certs": "true"}}`,
			errRegex: test.TrimYAML(`
				^deployed_version:
					json: .*unmarshal.*$`,
			),
		},
		{
			name:   "YAML/invalid data types",
			format: "yaml",
			data:   `type: ['url']`,
			errRegex: test.TrimYAML(`
				^deployed_version:
					[^\s]+.*`,
			),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if _, _, testErr := test.AssertDecode(
				t,
				DecodeDefaults,
				tc.format, tc.data,
				func(v *Defaults) string { return decode.ToYAMLString(v, "") },
				tc.want,
				tc.errRegex,
				"DecodeDefaults",
			); testErr != nil {
				t.Fatal(testErr)
			}
		})
	}
}

func TestDefaults_IsZero(t *testing.T) {
	tests := []struct {
		name string
		data Defaults
		want bool
	}{
		{
			name: "empty",
			data: Defaults{},
			want: true,
		},
		{
			name: "non-empty/Type",
			data: Defaults{Type: "url"},
			want: false,
		},
		{
			name: "non-empty/URL",
			data: Defaults{URL: web.Defaults{Method: http.MethodPost}},
			want: false,
		},
		{
			name: "non-empty/File",
			data: Defaults{File: file.Defaults{Regex: "v([0-9.]+)"}},
			want: false,
		},
		{
			name: "non-empty/AllowInvalidCertsDeprecated",
			data: Defaults{AllowInvalidCertsDeprecated: new(true)},
			want: false,
		},
		{
			name: "non-empty/MethodDeprecated",
			data: Defaults{MethodDeprecated: http.MethodPost},
			want: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := tc.data.IsZero()

			if got != tc.want {
				t.Errorf("mismatch\ngot:  %t\nwant: %t", got, tc.want)
			}
		})
	}
}

func TestDefaults_Default(t *testing.T) {
	defaults := Defaults{}

	defaults.Default()

	if defaults.Type != "url" {
		t.Errorf("Defaults.Type mismatch\ngot:  %q\nwant: %q", defaults.Type, "url")
	}
	if got := test.StringifyPtr(defaults.URL.AllowInvalidCerts); got != "false" {
		t.Errorf("Defaults.URL.AllowInvalidCerts mismatch\ngot:  %s\nwant: false", got)
	}
	if defaults.URL.Method != http.MethodGet {
		t.Errorf(
			"Defaults.URL.Method mismatch\ngot:  %q\nwant: %q",
			defaults.URL.Method, http.MethodGet,
		)
	}
	if !defaults.File.IsZero() {
		t.Errorf("Defaults.File mismatch\ngot:  %+v\nwant: zero value", defaults.File)
	}
}

func TestDefaults_MigrateDeprecated(t *testing.T) {
	tests := []struct {
		name                  string
		input                 Defaults
		wantAllowInvalidCerts *bool
		wantMethod            string
	}{
		{
			name:  "nothing to migrate",
			input: Defaults{},
		},
		{
			name: "nothing to migrate leaves url defaults alone",
			input: Defaults{
				URL: web.Defaults{AllowInvalidCerts: new(true), Method: http.MethodPost},
			},
			wantAllowInvalidCerts: new(true),
			wantMethod:            http.MethodPost,
		},
		{
			name:                  "allow_invalid_certs migrated to url.allow_invalid_certs",
			input:                 Defaults{AllowInvalidCertsDeprecated: new(true)},
			wantAllowInvalidCerts: new(true),
		},
		{
			name:                  "allow_invalid_certs false migrated to url.allow_invalid_certs",
			input:                 Defaults{AllowInvalidCertsDeprecated: new(false)},
			wantAllowInvalidCerts: new(false),
		},
		{
			name: "allow_invalid_certs does not override an explicit url.allow_invalid_certs",
			input: Defaults{
				AllowInvalidCertsDeprecated: new(true),
				URL:                         web.Defaults{AllowInvalidCerts: new(false)},
			},
			wantAllowInvalidCerts: new(false),
		},
		{
			name:       "method migrated to url.method",
			input:      Defaults{MethodDeprecated: http.MethodPost},
			wantMethod: http.MethodPost,
		},
		{
			name: "method does not override an explicit url.method",
			input: Defaults{
				MethodDeprecated: http.MethodPost,
				URL:              web.Defaults{Method: http.MethodGet},
			},
			wantMethod: http.MethodGet,
		},
		{
			name: "both migrated",
			input: Defaults{
				AllowInvalidCertsDeprecated: new(true),
				MethodDeprecated:            http.MethodPut,
			},
			wantAllowInvalidCerts: new(true),
			wantMethod:            http.MethodPut,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			tc.input.MigrateDeprecated()

			fieldTests := []test.FieldAssertion{
				{Name: "URL.AllowInvalidCerts", Got: test.StringifyPtr(tc.input.URL.AllowInvalidCerts), Want: test.StringifyPtr(tc.wantAllowInvalidCerts), Mode: test.CompareEqual},
				{Name: "URL.Method", Got: tc.input.URL.Method, Want: tc.wantMethod, Mode: test.CompareEqual},
				{Name: "AllowInvalidCertsDeprecated", Got: tc.input.AllowInvalidCertsDeprecated == nil, Want: true, Mode: test.CompareEqual},
				{Name: "MethodDeprecated", Got: tc.input.MethodDeprecated, Want: "", Mode: test.CompareEqual},
			}
			if testErr := test.AssertFields(t, fieldTests, "Defaults"); testErr != nil {
				t.Fatal(testErr)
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
			name:     "empty",
			defaults: Defaults{},
			errRegex: `^$`,
		},
		{
			name: "valid",
			defaults: Defaults{
				Type: "file",
				URL:  web.Defaults{Method: http.MethodPost},
				File: file.Defaults{Regex: `v([0-9.]+)`, RegexTemplate: "$1"},
			},
			errRegex: `^$`,
		},
		{
			name:     "web alias type",
			defaults: Defaults{Type: "web"},
			errRegex: `^$`,
		},
		{
			name:     "invalid type",
			defaults: Defaults{Type: "foo"},
			errRegex: `^type: "foo" <invalid> \(supported values = \['file', 'manual', 'url'\]\)$`,
		},
		{
			name: "invalid url method",
			defaults: Defaults{
				URL: web.Defaults{Method: "FOO"},
			},
			errRegex: test.TrimYAML(`
				^url:
					method: "FOO" <invalid> .*$`),
		},
		{
			name: "invalid file regex",
			defaults: Defaults{
				File: file.Defaults{Regex: `v(`},
			},
			errRegex: test.TrimYAML(`
				^file:
					regex: .* <invalid> .*$`),
		},
		{
			name: "file regex_template without regex",
			defaults: Defaults{
				File: file.Defaults{RegexTemplate: "$1"},
			},
			errRegex: `^$`,
		},
		{
			name: "errors from every field",
			defaults: Defaults{
				Type: "foo",
				URL:  web.Defaults{Method: "FOO"},
				File: file.Defaults{Regex: `v(`},
			},
			errRegex: test.TrimYAML(`
				^type: .*
				url:
					method: .*
				file:
					regex: .*$`),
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

func TestApplyTypeDefaults(t *testing.T) {
	cfg := DefaultsConfig{
		Soft: &Defaults{
			URL:  web.Defaults{Method: http.MethodPost},
			File: file.Defaults{Regex: "soft"},
		},
		Hard: &Defaults{
			URL:  web.Defaults{Method: http.MethodGet},
			File: file.Defaults{Regex: "hard"},
		},
	}

	t.Run("web.Lookup gets the URL-specific defaults", func(t *testing.T) {
		t.Parallel()

		lookup := &web.Lookup{}

		applyTypeDefaults(lookup, cfg)

		gotSoft, gotHard := lookup.GetTypeDefaults()
		fieldTests := []test.FieldAssertion{
			{Name: "GetTypeDefaults() defaults", Got: gotSoft, Want: &cfg.Soft.URL, Mode: test.CompareSamePointer},
			{Name: "GetTypeDefaults() hardDefaults", Got: gotHard, Want: &cfg.Hard.URL, Mode: test.CompareSamePointer},
		}
		if testErr := test.AssertFields(t, fieldTests, "Lookup"); testErr != nil {
			t.Fatal(testErr)
		}
	})

	t.Run("file.Lookup gets the file-specific defaults", func(t *testing.T) {
		t.Parallel()

		lookup := &file.Lookup{}

		applyTypeDefaults(lookup, cfg)

		gotSoft, gotHard := lookup.GetTypeDefaults()
		fieldTests := []test.FieldAssertion{
			{Name: "GetTypeDefaults() defaults", Got: gotSoft, Want: &cfg.Soft.File, Mode: test.CompareSamePointer},
			{Name: "GetTypeDefaults() hardDefaults", Got: gotHard, Want: &cfg.Hard.File, Mode: test.CompareSamePointer},
		}
		if testErr := test.AssertFields(t, fieldTests, "Lookup"); testErr != nil {
			t.Fatal(testErr)
		}
	})

	t.Run("manual.Lookup is a no-op", func(t *testing.T) {
		t.Parallel()

		lookup := &manual.Lookup{}

		applyTypeDefaults(lookup, cfg)
	})
}
