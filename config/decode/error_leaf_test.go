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

package decode

import "testing"

func TestErrField_Error(t *testing.T) {
	tests := []struct {
		name     string
		err      ErrField
		expected string
	}{
		{
			name: "key",
			err: ErrField{
				Key: "testKey",
			},
			expected: `testKey: <required>`,
		},
		{
			name: "key + description",
			err: ErrField{
				Key:         "testKey",
				Description: "must be set",
			},
			expected: `testKey: <required> (must be set)`,
		},
		{
			name: "key-value",
			err: ErrField{
				Key:   "testKey",
				Value: "foo",
			},
			expected: `testKey: "foo" <invalid>`,
		},
		{
			name: "key-value + description",
			err: ErrField{
				Key:         "type",
				Value:       "foo",
				Description: "should be X",
			},
			expected: `type: "foo" <invalid> (should be X)`,
		},
		{
			name: "value + description, no key",
			err: ErrField{
				Value:       "foo",
				Description: "should be X",
			},
			expected: `"foo" <invalid> (should be X)`,
		},
		{
			name: "empty value, no key",
			err: ErrField{
				Description: "must not be empty",
			},
			expected: `"" <invalid> (must not be empty)`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := tc.err.Error()

			if got != tc.expected {
				t.Fatalf("ErrField.Error() mismatch\ngot:  %q\nwant: %q", got, tc.expected)
			}
		})
	}
}

func TestErrKey_Error(t *testing.T) {
	tests := []struct {
		name     string
		err      ErrKey
		expected string
	}{
		{
			name: "key",
			err: ErrKey{
				Key: "testKey",
			},
			expected: `testKey: <invalid>`,
		},
		{
			name: "key + description",
			err: ErrKey{
				Key:         "testKey",
				Description: "not a valid URL",
			},
			expected: `testKey: <invalid> (not a valid URL)`,
		},
		{
			name: "key that is a URL + description",
			err: ErrKey{
				Key:         "https://codeberg.org/",
				Description: "trailing '/'",
			},
			expected: `https://codeberg.org/: <invalid> (trailing '/')`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := tc.err.Error()

			if got != tc.expected {
				t.Fatalf("ErrKey.Error() mismatch\ngot:  %q\nwant: %q", got, tc.expected)
			}
		})
	}
}
