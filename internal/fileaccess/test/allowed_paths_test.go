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

package test

import (
	"path/filepath"
	"testing"

	"github.com/release-argus/Argus/internal/fileaccess"
)

func TestSetAllowedPaths(t *testing.T) {
	// Serial: sets the process-wide allowed paths.

	file := filepath.Join(t.TempDir(), "VERSION")

	t.Run("set", func(t *testing.T) {
		SetAllowedPaths(t, filepath.Dir(file))

		if err := fileaccess.CheckPath(file); err != nil {
			t.Errorf("fileaccess.CheckPath() mismatch\ngot:  %v\nwant: nil", err)
		}
	})

	// The subtest's cleanup has run by now.
	if err := fileaccess.CheckPath(file); err == nil {
		t.Error("after cleanup: fileaccess.CheckPath() mismatch\ngot:  nil\nwant: non-nil")
	}
}
