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

package web

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/release-argus/Argus/internal/test"
	"github.com/release-argus/Argus/service/shared"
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
			name: "non-empty/AllowInvalidCerts",
			opt:  Defaults{AllowInvalidCerts: new(false)},
			want: false,
		},
		{
			name: "non-empty/Method",
			opt:  Defaults{Method: http.MethodPost},
			want: false,
		},
		{
			name: "non-empty/Headers",
			opt:  Defaults{Headers: shared.Headers{{Key: "X-Foo", Value: "bar"}}},
			want: false,
		},
		{
			name: "non-empty/all",
			opt: Defaults{
				AllowInvalidCerts: new(true),
				Method:            http.MethodPost,
				Headers:           shared.Headers{{Key: "X-Foo", Value: "bar"}},
			},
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

func TestDefaults_Default(t *testing.T) {
	defaults := Defaults{}

	defaults.Default()

	if got := test.StringifyPtr(defaults.AllowInvalidCerts); got != "false" {
		t.Errorf("Defaults.AllowInvalidCerts mismatch\ngot:  %s\nwant: false", got)
	}
	if defaults.Method != http.MethodGet {
		t.Errorf("Defaults.Method mismatch\ngot:  %q\nwant: %q", defaults.Method, http.MethodGet)
	}
}

func TestDefaults_CheckValues(t *testing.T) {
	tests := []struct {
		name       string
		method     string
		errRegex   string
		wantMethod string
	}{
		{
			name:       "empty method - no error",
			method:     "",
			errRegex:   `^$`,
			wantMethod: "",
		},
		{
			name:       "valid lowercase method - uppercased and ok",
			method:     "post",
			errRegex:   `^$`,
			wantMethod: http.MethodPost,
		},
		{
			name:       "valid uppercase method - unchanged and ok",
			method:     "GET",
			errRegex:   `^$`,
			wantMethod: http.MethodGet,
		},
		{
			name:   "unsupported method",
			method: http.MethodDelete,
			errRegex: fmt.Sprintf(
				`^method: "%s" <invalid> .*%s.*$`,
				http.MethodDelete, http.MethodGet,
			),
			wantMethod: http.MethodDelete,
		},
		{
			name:       "invalid method",
			method:     "foo",
			errRegex:   fmt.Sprintf(`^method: "FOO" <invalid> .*%s.*$`, http.MethodPost),
			wantMethod: "FOO",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			input := Defaults{Method: tc.method}

			_ = test.AssertCheckValuesWithError(
				t,
				tc.errRegex,
				input.CheckValues,
			)

			if input.Method != tc.wantMethod {
				t.Errorf(
					"Defaults.Method mismatch\ngot:  %q\nwant: %q",
					input.Method, tc.wantMethod,
				)
			}
		})
	}
}
