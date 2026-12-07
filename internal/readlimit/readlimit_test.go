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

package readlimit

import (
	"errors"
	"io"
	"strings"
	"testing"
	"testing/iotest"
)

func TestReadAll(t *testing.T) {
	readErr := errors.New("connection reset")

	tests := []struct {
		name    string
		reader  io.Reader
		limit   int64
		want    string
		wantErr error
	}{
		{
			name:   "empty",
			reader: strings.NewReader(""),
			limit:  4,
		},
		{
			name:   "under the limit",
			reader: strings.NewReader("abc"),
			limit:  4,
			want:   "abc",
		},
		{
			name:   "exactly at the limit",
			reader: strings.NewReader("abcd"),
			limit:  4,
			want:   "abcd",
		},
		{
			name:    "one byte over the limit",
			reader:  strings.NewReader("abcde"),
			limit:   4,
			wantErr: ErrTooLarge, // Reported, not truncated.
		},
		{
			name:    "read error",
			reader:  iotest.ErrReader(readErr),
			limit:   4,
			wantErr: readErr,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, err := ReadAll(tc.reader, tc.limit)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("error type mismatch\ngot:  %v\nwant: %v", err, tc.wantErr)
			}
			if string(got) != tc.want {
				t.Errorf("data mismatch\ngot:  %q\nwant: %q", got, tc.want)
			}
			if err != nil && got != nil {
				t.Errorf("data mismatch\ngot:  %d bytes\nwant: nil", len(got))
			}
		})
	}
}
