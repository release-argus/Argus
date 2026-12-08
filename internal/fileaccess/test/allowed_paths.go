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

//go:build unit || integration

// Package test provides test helpers for the fileaccess package.
package test

import (
	"testing"

	"github.com/release-argus/Argus/internal/fileaccess"
)

// SetAllowedPaths sets the process-wide allowed paths, and clears them after the test.
func SetAllowedPaths(t testing.TB, paths ...string) {
	t.Helper()

	if err := fileaccess.SetAllowedPaths(paths); err != nil {
		t.Fatalf("fileaccess.SetAllowedPaths(%q) failed: %v", paths, err)
	}
	t.Cleanup(func() { _ = fileaccess.SetAllowedPaths(nil) })
}

// SetProtectedPaths sets the process-wide protected paths, and clears them after the test.
func SetProtectedPaths(t testing.TB, paths ...string) {
	fileaccess.SetProtectedPaths(paths)
	t.Cleanup(func() { fileaccess.SetProtectedPaths(nil) })
}
