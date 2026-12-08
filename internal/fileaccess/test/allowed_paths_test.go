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
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/release-argus/Argus/internal/fileaccess"
	"github.com/release-argus/Argus/util"
)

// fatalTB records Fatalf calls, then stops the caller as testing.T does.
type fatalTB struct {
	testing.TB
	fatals []string
}

func (f *fatalTB) Helper() {}

func (f *fatalTB) Cleanup(func()) {}

func (f *fatalTB) Fatalf(format string, args ...any) {
	f.fatals = append(f.fatals, fmt.Sprintf(format, args...))
	runtime.Goexit()
}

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

func TestSetAllowedPaths__invalidPaths(t *testing.T) {
	t.Parallel()

	tb := &fatalTB{}
	done := make(chan struct{})
	go func() {
		defer close(done)
		SetAllowedPaths(tb, "relative")
	}()
	<-done

	want := `^fileaccess\.SetAllowedPaths\(\["relative"\]\) failed: path 0: path must be absolute$`
	if len(tb.fatals) != 1 || !util.RegexCheck(want, tb.fatals[0]) {
		t.Errorf("Fatalf calls mismatch\ngot:  %q\nwant: %q", tb.fatals, want)
	}
}

func TestSetProtectedPaths(t *testing.T) {
	// Serial: sets the process-wide allowed and protected paths.

	file := filepath.Join(t.TempDir(), "config.yml")
	if err := os.WriteFile(file, []byte("secret"), 0o600); err != nil {
		t.Fatalf("os.WriteFile() failed: %v", err)
	}
	SetAllowedPaths(t, filepath.Dir(file))

	t.Run("set", func(t *testing.T) {
		// Serial: sets the process-wide protected paths.

		SetProtectedPaths(t, file)

		_, err := fileaccess.Read(file)
		if !errors.Is(err, fileaccess.ErrProtected) {
			t.Errorf(
				"set: fileaccess.Read() error type mismatch\ngot:  %v\nwant: %v",
				err, fileaccess.ErrProtected,
			)
		}
	})

	// The subtest's cleanup has run by now.
	if _, err := fileaccess.Read(file); err != nil {
		t.Errorf("after cleanup: fileaccess.Read() error mismatch\ngot:  %v\nwant: nil", err)
	}
}
