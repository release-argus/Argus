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

package fileaccess

import (
	"errors"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"testing/iotest"
	"time"

	"github.com/release-argus/Argus/internal/test"
	"github.com/release-argus/Argus/util"
	"github.com/release-argus/Argus/util/errfmt"
)

const (
	notFoundCause    = `(no such file or directory|The system cannot find the (file|path) specified\.)$`
	notFoundRegex    = `^failed to open file under allowed path:\n  ` + notFoundCause
	dirNotFoundRegex = `^failed to open directory:\n  ` + notFoundCause
	dirDeniedRegex   = `^failed to open directory:\n  permission denied$`
	escapesRegex     = `^failed to open file under allowed path:\n  path escapes from parent$`
	outsideRegex     = `^file path is outside the configured settings\.data\.file_read_paths$`
	notRegularRegex  = `^file path must refer to a regular file$`
	tooLargeRegex    = `^file exceeds the 1 MiB limit$`
	disabledRegex    = `^local file access is disabled; configure settings\.data\.file_read_paths$`
	protectedRegex   = `^file path refers to one of Argus's own files$`
)

// setAllowedPaths configures the allowed paths for the test and clears them afterwards.
func setAllowedPaths(t *testing.T, paths ...string) {
	t.Helper()
	if err := SetAllowedPaths(paths); err != nil {
		t.Fatalf("SetAllowedPaths(%q) failed: %v", paths, err)
	}
	t.Cleanup(func() { _ = SetAllowedPaths(nil) })
}

// setProtectedPaths configures the protected paths for the test and clears them afterwards.
func setProtectedPaths(t *testing.T, paths ...string) {
	SetProtectedPaths(paths)
	t.Cleanup(func() { SetProtectedPaths(nil) })
}

// writeFile writes content to path, creating parent directories.
func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatalf("os.MkdirAll(%q) failed: %v", filepath.Dir(path), err)
	}
	test.WriteFile(t, path, content)
}

// makeFIFO creates a named pipe at path, skipping the test where that is unsupported.
func makeFIFO(t *testing.T, path string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("named pipes require platform-specific setup")
	}
	mkfifo, err := exec.LookPath("mkfifo")
	if err != nil {
		t.Skipf("mkfifo unavailable: %v", err)
	}
	if err := exec.Command(mkfifo, path).Run(); err != nil {
		t.Fatalf("mkfifo(%q) failed: %v", path, err)
	}
}

// resolvedTempDir returns t.TempDir() with symlinks resolved, as it may itself be behind one.
func resolvedTempDir(t *testing.T) string {
	t.Helper()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatalf("filepath.EvalSymlinks() failed: %v", err)
	}
	return dir
}

// executeOnlyFile writes root/execute-only/VERSION and makes its directory execute-only.
func executeOnlyFile(t *testing.T, root string) string {
	t.Helper()
	if runtime.GOOS == "windows" || os.Getuid() == 0 {
		t.Skip("directory permissions are not enforced")
	}

	dir := filepath.Join(root, "execute-only")
	path := filepath.Join(dir, "VERSION")
	writeFile(t, path, "version")
	if err := os.Chmod(dir, 0o111); err != nil {
		t.Fatalf("os.Chmod(%q) failed: %v", dir, err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o750) })
	return path
}

// symlink creates link pointing at target, creating link's parent directories.
func symlink(t *testing.T, target, link string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("symlink creation may require elevated privileges")
	}
	if err := os.MkdirAll(filepath.Dir(link), 0o750); err != nil {
		t.Fatalf("os.MkdirAll(%q) failed: %v", filepath.Dir(link), err)
	}
	if err := os.Symlink(target, link); err != nil {
		t.Fatalf("os.Symlink(%q) failed: %v", link, err)
	}
}

// retarget atomically repoints link to target, as kubelet and release tools do.
func retarget(t *testing.T, link, target string) {
	t.Helper()
	tmp := link + ".tmp"
	symlink(t, target, tmp)
	if err := os.Rename(tmp, link); err != nil {
		t.Fatalf("os.Rename(%q) failed: %v", tmp, err)
	}
}

func TestSetAllowedPaths__invalidPaths(t *testing.T) {
	tests := []struct {
		name string
		// path returns the invalid entry to attempt.
		path     func(t *testing.T, root string) string
		errRegex string
	}{
		{
			name:     "missing path",
			path:     func(t *testing.T, root string) string { return filepath.Join(root, "missing") },
			errRegex: `^failed to resolve path:\n  ` + notFoundCause,
		},
		{
			name:     "empty path",
			path:     func(t *testing.T, root string) string { return "" },
			errRegex: `^path must not be empty$`,
		},
		{
			name:     "blank path",
			path:     func(t *testing.T, root string) string { return "  " },
			errRegex: `^path must not be empty$`,
		},
		{
			name:     "relative path",
			path:     func(t *testing.T, root string) string { return "VERSION" },
			errRegex: `^path must be absolute$`,
		},
		{
			name: "named pipe",
			path: func(t *testing.T, root string) string {
				path := filepath.Join(root, "pipe")
				makeFIFO(t, path)
				return path
			},
			errRegex: `^path must be a directory or a regular file$`,
		},
		{
			name: "execute-only directory",
			path: func(t *testing.T, root string) string {
				return filepath.Dir(executeOnlyFile(t, root))
			},
			errRegex: dirDeniedRegex,
		},
		{
			name:     "file in an execute-only directory",
			path:     executeOnlyFile,
			errRegex: dirDeniedRegex,
		},
		{
			name: "file symlink to a file in an execute-only directory",
			path: func(t *testing.T, root string) string {
				link := filepath.Join(root, "public", "VERSION")
				symlink(t, executeOnlyFile(t, root), link)
				return link
			},
			// Read opens the target's directory, so that is the one checked.
			errRegex: dirDeniedRegex,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// Serial: sets the process-wide allowed paths.

			root := t.TempDir()
			path := filepath.Join(root, "VERSION")
			writeFile(t, path, "version")
			setAllowedPaths(t, root)

			invalid := tc.path(t, root)

			err := ValidateAllowedPath(invalid)
			e := errfmt.FormatError(err)
			if !util.RegexCheck(tc.errRegex, e) {
				t.Errorf("ValidateAllowedPath() error mismatch\ngot:  %q\nwant: %q", e, tc.errRegex)
			}
			// The entry's index, as the error never names its path.
			err = SetAllowedPaths([]string{root, invalid})
			if prefix := "path 1: "; err == nil || !strings.HasPrefix(err.Error(), prefix) {
				t.Errorf("SetAllowedPaths() error mismatch\ngot:  %v\nwant: %q", err, prefix)
			}
			e = errfmt.FormatError(errors.Unwrap(err))
			if !util.RegexCheck(tc.errRegex, e) {
				t.Errorf("SetAllowedPaths() cause mismatch\ngot:  %q\nwant: %q", e, tc.errRegex)
			}

			got, err := Read(path)
			if err != nil {
				t.Fatalf("Read() failed: %v", err)
			}
			if string(got) != "version" {
				t.Errorf("Read() mismatch\ngot:  %q\nwant: %q (unchanged)", got, "version")
			}
		})
	}
}

func TestValidateAllowedPath__doesNotApply(t *testing.T) {
	// Serial: sets the process-wide allowed paths.

	root := t.TempDir()
	active := filepath.Join(root, "active")
	activeFile := filepath.Join(active, "VERSION")
	writeFile(t, activeFile, "active")
	other := filepath.Join(root, "other")
	otherFile := filepath.Join(other, "VERSION")
	writeFile(t, otherFile, "other")
	setAllowedPaths(t, active)

	if err := ValidateAllowedPath(other); err != nil {
		t.Fatalf("ValidateAllowedPath() failed: %v", err)
	}

	if got, err := Read(activeFile); err != nil || string(got) != "active" {
		t.Errorf(
			"Read(active) mismatch\ngot:  %q, %v\nwant: %q, nil (unchanged)",
			got, err, "active",
		)
	}
	_, err := Read(otherFile)
	e := errfmt.FormatError(err)
	if !util.RegexCheck(outsideRegex, e) {
		t.Errorf("Read(other) error mismatch\ngot:  %q\nwant: %q", e, outsideRegex)
	}
}

func TestResolveAllowedPaths(t *testing.T) {
	// root/
	// ├── dir/
	// │   ├── VERSION
	// │   └── escaping -> ../outside/VERSION
	// ├── outside/VERSION
	// └── alias -> dir
	root := resolvedTempDir(t)
	dir := filepath.Join(root, "dir")
	version := filepath.Join(dir, "VERSION")
	outside := filepath.Join(root, "outside", "VERSION")
	writeFile(t, version, "version")
	writeFile(t, outside, "outside")
	for link, target := range map[string]string{
		filepath.Join(dir, "escaping"): filepath.Join("..", "outside", "VERSION"),
		filepath.Join(root, "alias"):   "dir",
	} {
		symlink(t, target, link)
	}

	tests := []struct {
		name  string
		paths []string
		want  []allowedPath
	}{
		{
			name:  "directory with a trailing separator",
			paths: []string{dir + string(filepath.Separator)},
			want:  []allowedPath{{matchPaths: []string{dir}}},
		},
		{
			name:  "directory symlink matches as itself and its target",
			paths: []string{filepath.Join(root, "alias")},
			want: []allowedPath{{
				matchPaths: []string{
					filepath.Join(root, "alias"),
					dir,
				},
			}},
		},
		{
			name:  "file",
			paths: []string{version},
			want: []allowedPath{
				{
					matchPaths: []string{version},
					isFile:     true,
				},
			},
		},
		{
			name:  "file symlink escaping its directory matches as itself and its target",
			paths: []string{filepath.Join(dir, "escaping")},
			want: []allowedPath{{
				matchPaths: []string{filepath.Join(dir, "escaping"), outside},
				isFile:     true,
			}},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, err := resolveAllowedPaths(tc.paths)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if testErr := test.AssertSlicesEqualFunc(
				t,
				got,
				tc.want,
				func(g, w allowedPath) bool {
					return slices.Equal(g.matchPaths, w.matchPaths) && g.isFile == w.isFile
				},
				"",
			); testErr != nil {
				t.Fatal(testErr)
			}
		})
	}
}

func TestResolveAllowedPaths__statError(t *testing.T) {
	// Serial: swaps statPath.

	path := filepath.Join(t.TempDir(), "VERSION")
	writeFile(t, path, "1.2.3")
	originalStat := statPath
	t.Cleanup(func() { statPath = originalStat })
	statPath = func(path string) (os.FileInfo, error) {
		return nil, &fs.PathError{Op: "stat", Path: path, Err: errors.New("stat failed")}
	}

	_, err := resolveAllowedPaths([]string{path})
	e := errfmt.FormatError(err)
	errRegex := test.TrimYAML(`
		^path 0:
		  failed to stat path:
				stat failed$`)
	if !util.RegexCheck(errRegex, e) {
		t.Errorf("error mismatch\ngot:  %q\nwant: %q", e, errRegex)
	}
}

func TestFindTargets(t *testing.T) {
	// None of these paths exist, so a file entry opens unresolved at its configured path.
	data := filepath.FromSlash("/data")
	dataApp := filepath.FromSlash("/data/app")
	realApp := filepath.FromSlash("/real/app")
	// File entry whose configured path resolved elsewhere.
	fileEntry := allowedPath{
		matchPaths: []string{
			filepath.Join(dataApp, "VERSION"),      // Configured.
			filepath.FromSlash("/real/v1/VERSION"), // Resolved.
		},
		isFile: true,
	}

	tests := []struct {
		name    string
		entries []allowedPath
		path    string
		want    []readTarget
	}{
		{
			name:    "no entries",
			entries: []allowedPath{},
			path:    filepath.Join(data, "VERSION"),
		},
		{
			name:    "file in a directory entry",
			entries: []allowedPath{{matchPaths: []string{data}}},
			path:    filepath.Join(data, "sub", "VERSION"),
			want:    []readTarget{{baseDir: data, relative: filepath.Join("sub", "VERSION")}},
		},
		{
			name:    "the directory itself",
			entries: []allowedPath{{matchPaths: []string{data}}},
			path:    data,
		},
		{
			name:    "parent of a directory entry",
			entries: []allowedPath{{matchPaths: []string{dataApp}}},
			path:    data,
		},
		{
			name:    "sibling sharing a prefix",
			entries: []allowedPath{{matchPaths: []string{data}}},
			path:    filepath.FromSlash("/database/VERSION"),
		},
		{
			name:    "unclean path matches where it cleans to",
			entries: []allowedPath{{matchPaths: []string{data}}},
			path:    filepath.FromSlash("/data/../outside/../data/VERSION"),
			want:    []readTarget{{baseDir: data, relative: "VERSION"}},
		},
		{
			name:    "resolved form of a directory entry",
			entries: []allowedPath{{matchPaths: []string{dataApp, realApp}}},
			path:    filepath.Join(realApp, "VERSION"),
			want:    []readTarget{{baseDir: realApp, relative: "VERSION"}},
		},
		{
			name: "entry matching through both its paths gives one target",
			entries: []allowedPath{{matchPaths: []string{
				filepath.Join(data, "link"),
				data,
			}}},
			path: filepath.Join(data, "link", "VERSION"),
			want: []readTarget{{baseDir: filepath.Join(data, "link"), relative: "VERSION"}},
		},
		{
			name: "nested directories/deepest first",
			entries: []allowedPath{
				{matchPaths: []string{data}},
				{matchPaths: []string{dataApp}},
			},
			path: filepath.Join(dataApp, "sub", "VERSION"),
			want: []readTarget{
				{baseDir: dataApp, relative: filepath.Join("sub", "VERSION")},
				{baseDir: data, relative: filepath.Join("app", "sub", "VERSION")},
			},
		},
		{
			name: "file entry before directories",
			entries: []allowedPath{
				{matchPaths: []string{dataApp}},
				fileEntry,
				{matchPaths: []string{data}},
			},
			path: filepath.Join(dataApp, "VERSION"),
			want: []readTarget{
				{baseDir: dataApp, relative: "VERSION", fileEntry: true},
				{baseDir: dataApp, relative: "VERSION"},
				{baseDir: data, relative: filepath.Join("app", "VERSION")},
			},
		},
		{
			name:    "file entry read at its resolved path",
			entries: []allowedPath{fileEntry},
			path:    filepath.FromSlash("/real/v1/VERSION"),
			want: []readTarget{
				{baseDir: filepath.FromSlash("/real/v1"), relative: "VERSION", fileEntry: true},
			},
		},
		{
			name:    "file entry read at its configured path",
			entries: []allowedPath{fileEntry},
			path:    filepath.Join(dataApp, "VERSION"),
			want:    []readTarget{{baseDir: dataApp, relative: "VERSION", fileEntry: true}},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := findTargets(tc.entries, tc.path)

			if testErr := test.AssertSlicesEqual(
				t,
				got,
				tc.want,
				"",
			); testErr != nil {
				t.Fatal(testErr)
			}
		})
	}
}

func TestCheckPath(t *testing.T) {
	root := t.TempDir()
	sep := string(filepath.Separator)
	writeFile(t, filepath.Join(root, "allowed", "VERSION"), "version")

	tests := []struct {
		name     string
		allowed  []string
		path     string
		errRegex string
	}{
		{
			name:     "file in an allowed directory",
			allowed:  []string{filepath.Join(root, "allowed")},
			path:     filepath.Join(root, "allowed", "VERSION"),
			errRegex: `^$`,
		},
		{
			name:     "missing file in an allowed directory",
			allowed:  []string{filepath.Join(root, "allowed")},
			path:     filepath.Join(root, "allowed", "missing"),
			errRegex: `^$`,
		},
		{
			name:     "file outside the allowed directory",
			allowed:  []string{filepath.Join(root, "allowed")},
			path:     filepath.Join(root, "other", "VERSION"),
			errRegex: outsideRegex,
		},
		{
			name:     "path cleaned before matching a file entry",
			allowed:  []string{filepath.Join(root, "allowed", "VERSION")},
			path:     root + sep + "allowed" + sep + "sub" + sep + ".." + sep + "VERSION",
			errRegex: `^$`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// Serial: sets the process-wide allowed paths.

			setAllowedPaths(t, tc.allowed...)

			err := CheckPath(tc.path)
			e := errfmt.FormatError(err)
			if !util.RegexCheck(tc.errRegex, e) {
				t.Errorf("error mismatch\ngot:  %q\nwant: %q", e, tc.errRegex)
			}
		})
	}
}

func TestRead(t *testing.T) {
	tests := []struct {
		name string
		// setup builds the layout, configures the allowed paths and returns the path to read.
		setup    func(t *testing.T, root string) string
		want     string
		errRegex string
	}{
		{
			name: "file in an allowed directory",
			setup: func(t *testing.T, root string) string {
				path := filepath.Join(root, "nested", "VERSION")
				writeFile(t, path, "1.2.3")
				setAllowedPaths(t, root)
				return path
			},
			want:     "1.2.3",
			errRegex: `^$`,
		},
		{
			name: "allowed file",
			setup: func(t *testing.T, root string) string {
				path := filepath.Join(root, "VERSION")
				writeFile(t, path, "version")
				setAllowedPaths(t, path)
				return path
			},
			want:     "version",
			errRegex: `^$`,
		},
		{
			name: "sibling of an allowed file is refused",
			setup: func(t *testing.T, root string) string {
				path := filepath.Join(root, "VERSION")
				writeFile(t, path, "version")
				other := filepath.Join(root, "other")
				writeFile(t, other, "other")
				setAllowedPaths(t, path)
				return other
			},
			errRegex: outsideRegex,
		},
		{
			name: "file outside the allowed directory",
			setup: func(t *testing.T, root string) string {
				path := filepath.Join(root, "allowed")
				writeFile(t, filepath.Join(path, "VERSION"), "version")
				outside := filepath.Join(root, "outside")
				writeFile(t, outside, "secret")
				setAllowedPaths(t, filepath.Join(root, "allowed"))
				return outside
			},
			errRegex: outsideRegex,
		},
		{
			name: "relative path",
			setup: func(t *testing.T, root string) string {
				setAllowedPaths(t, root)
				return "VERSION"
			},
			errRegex: `^file path must be absolute$`,
		},
		{
			name: "no paths configured",
			setup: func(t *testing.T, root string) string {
				path := filepath.Join(root, "VERSION")
				writeFile(t, path, "version")
				setAllowedPaths(t)
				return path
			},
			errRegex: disabledRegex,
		},
		{
			name: "paths never set",
			setup: func(t *testing.T, root string) string {
				path := filepath.Join(root, "VERSION")
				writeFile(t, path, "version")
				allowedPaths.Store(nil)
				return path
			},
			errRegex: disabledRegex,
		},
		{
			name: "the allowed directory itself",
			setup: func(t *testing.T, root string) string {
				setAllowedPaths(t, root)
				return root
			},
			errRegex: outsideRegex,
		},
		{
			name: "sub-directory",
			setup: func(t *testing.T, root string) string {
				if err := os.Mkdir(filepath.Join(root, "nested"), 0o750); err != nil {
					t.Fatalf("os.Mkdir() failed: %v", err)
				}
				setAllowedPaths(t, root)
				return filepath.Join(root, "nested")
			},
			errRegex: notRegularRegex,
		},
		{
			name: "file over the size limit",
			setup: func(t *testing.T, root string) string {
				path := filepath.Join(root, "large")
				writeFile(t, path, strings.Repeat("x", maxFileSize+1))
				setAllowedPaths(t, root)
				return path
			},
			errRegex: tooLargeRegex,
		},
		{
			name: "file at the size limit",
			setup: func(t *testing.T, root string) string {
				path := filepath.Join(root, "limit")
				writeFile(t, path, strings.Repeat("x", maxFileSize))
				setAllowedPaths(t, root)
				return path
			},
			want:     strings.Repeat("x", maxFileSize),
			errRegex: `^$`,
		},
		{
			name: "missing file",
			setup: func(t *testing.T, root string) string {
				setAllowedPaths(t, root)
				return filepath.Join(root, "missing")
			},
			errRegex: notFoundRegex,
		},
		{
			name: "traversal out of an allowed directory is refused",
			setup: func(t *testing.T, root string) string {
				allowed := filepath.Join(root, "allowed")
				writeFile(t, filepath.Join(allowed, "VERSION"), "version")
				writeFile(t, filepath.Join(root, "outside"), "secret")
				setAllowedPaths(t, allowed)
				// Concatenated, as filepath.Join would clean it first.
				sep := string(filepath.Separator)
				return allowed + sep + ".." + sep + "outside"
			},
			errRegex: outsideRegex,
		},
		{
			name: "symlink to file outside allowed directory is refused",
			setup: func(t *testing.T, root string) string {
				// root/
				// ├── allowed/             # allowed directory
				// │   ├── VERSION
				// │   └── escape -> ../outside
				// └── outside              # file
				outside := filepath.Join(root, "outside")
				writeFile(t, outside, "secret")
				allowed := filepath.Join(root, "allowed")
				link := filepath.Join(allowed, "escape")
				writeFile(t, filepath.Join(allowed, "VERSION"), "version")
				symlink(t, filepath.Join("..", "outside"), link)
				setAllowedPaths(t, allowed)
				return link
			},
			errRegex: escapesRegex,
		},
		{
			name: "directory symlink outside allowed directory is refused",
			setup: func(t *testing.T, root string) string {
				// root/
				// ├── dir/                 # allowed directory
				// │   ├── VERSION
				// │   └── current -> ../ext
				// └── ext/
				//     └── VERSION
				dir := filepath.Join(root, "dir")
				writeFile(t, filepath.Join(dir, "VERSION"), "internal")
				writeFile(t, filepath.Join(root, "ext", "VERSION"), "external")
				current := filepath.Join(dir, "current")
				symlink(t, filepath.Join("..", "ext"), current)
				setAllowedPaths(t, dir)
				return filepath.Join(current, "VERSION")
			},
			errRegex: escapesRegex,
		},
		{
			name: "allowed directory removed after it was set",
			setup: func(t *testing.T, root string) string {
				dir := filepath.Join(root, "gone")
				path := filepath.Join(dir, "VERSION")
				writeFile(t, path, "version")
				setAllowedPaths(t, dir)
				if err := os.RemoveAll(dir); err != nil {
					t.Fatalf("os.RemoveAll() failed: %v", err)
				}
				return path
			},
			errRegex: dirNotFoundRegex,
		},
		{
			name: "allowed file's directory removed after it was set",
			setup: func(t *testing.T, root string) string {
				dir := filepath.Join(root, "gone")
				path := filepath.Join(dir, "VERSION")
				writeFile(t, path, "version")
				setAllowedPaths(t, path)
				if err := os.RemoveAll(dir); err != nil {
					t.Fatalf("os.RemoveAll() failed: %v", err)
				}
				return path
			},
			errRegex: dirNotFoundRegex,
		},
		{
			name: "allowed file through an unclean path",
			setup: func(t *testing.T, root string) string {
				path := filepath.Join(root, "VERSION")
				writeFile(t, path, "version")
				setAllowedPaths(t, path)
				sep := string(filepath.Separator)
				return root + sep + "sub" + sep + ".." + sep + "VERSION"
			},
			want:     "version",
			errRegex: `^$`,
		},
		{
			name: "unreadable file",
			setup: func(t *testing.T, root string) string {
				if runtime.GOOS == "windows" || os.Getuid() == 0 {
					t.Skip("file permissions are not enforced")
				}
				path := filepath.Join(root, "VERSION")
				writeFile(t, path, "version")
				if err := os.Chmod(path, 0o000); err != nil {
					t.Fatalf("os.Chmod() failed: %v", err)
				}
				setAllowedPaths(t, root)
				return path
			},
			errRegex: test.TrimYAML(`
				^failed to open file under allowed path:
				  permission denied$`),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// Serial: sets the process-wide allowed paths.

			path := tc.setup(t, t.TempDir())

			got, err := Read(path)
			e := errfmt.FormatError(err)
			if !util.RegexCheck(tc.errRegex, e) {
				t.Errorf("error mismatch\ngot:  %q\nwant: %q", e, tc.errRegex)
			}
			if string(got) != tc.want {
				t.Errorf("content mismatch\ngot:  %.20q\nwant: %.20q", got, tc.want)
			}
		})
	}
}

func TestRead__namedPipe(t *testing.T) {
	// Serial: sets the process-wide allowed paths.

	root := t.TempDir()
	path := filepath.Join(root, "pipe")
	makeFIFO(t, path)
	setAllowedPaths(t, root)

	result := make(chan error, 1)
	go func() {
		_, err := Read(path)
		result <- err
	}()

	select {
	case err := <-result:
		e := errfmt.FormatError(err)
		if !util.RegexCheck(notRegularRegex, e) {
			t.Errorf("error mismatch\ngot:  %q\nwant: %q", e, notRegularRegex)
		}
	case <-time.After(time.Second):
		t.Fatalf("error mismatch\ngot:  timeout after 1s\nwant: %q", notRegularRegex)
	}
}

func TestRead__retargetedSymlinkReadsCurrentContent(t *testing.T) {
	tests := []struct {
		name string
		// allowed are the paths, relative to root, to configure.
		allowed []string
		// readable are the paths, relative to root, that the configuration allows.
		readable []string
	}{
		{
			name:     "file symlink",
			allowed:  []string{"VERSION"},
			readable: []string{"VERSION", filepath.Join("v1", "VERSION")},
		},
		{
			name:     "directory symlink",
			allowed:  []string{"current"},
			readable: []string{filepath.Join("current", "VERSION"), filepath.Join("v1", "VERSION")},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// Serial: sets the process-wide allowed paths.

			root := resolvedTempDir(t)
			// root/
			// ├── v1/VERSION ("1.0.0")
			// ├── v2/VERSION ("2.0.0")
			// ├── current -> v1                (retargeted to v2)
			// └── VERSION -> v1/VERSION        (retargeted to v2/VERSION)
			writeFile(t, filepath.Join(root, "v1", "VERSION"), "1.0.0")
			writeFile(t, filepath.Join(root, "v2", "VERSION"), "2.0.0")
			retarget(t, filepath.Join(root, "current"), "v1")
			retarget(t, filepath.Join(root, "VERSION"), filepath.Join("v1", "VERSION"))
			allowed := make([]string, len(tc.allowed))
			for i, path := range tc.allowed {
				allowed[i] = filepath.Join(root, path)
			}
			setAllowedPaths(t, allowed...)

			retarget(t, filepath.Join(root, "current"), "v2")
			retarget(t, filepath.Join(root, "VERSION"), filepath.Join("v2", "VERSION"))

			for _, read := range []struct{ path, want string }{
				{path: "VERSION", want: "2.0.0"},
				{path: filepath.Join("current", "VERSION"), want: "2.0.0"},
				{path: filepath.Join("v1", "VERSION"), want: "1.0.0"},
			} {
				t.Run(read.path, func(t *testing.T) {
					t.Parallel()

					want, errRegex := read.want, `^$`
					if !slices.Contains(tc.readable, read.path) {
						want = ""
						errRegex = outsideRegex
					}

					got, err := Read(filepath.Join(root, read.path))
					e := errfmt.FormatError(err)
					if !util.RegexCheck(errRegex, e) {
						t.Errorf("error mismatch\ngot:  %q\nwant: %q", e, errRegex)
					}
					if string(got) != want {
						t.Errorf("content mismatch\ngot:  %q\nwant: %q", got, want)
					}
				})
			}
		})
	}
}

func TestRead__retargetedDirectoryEntry(t *testing.T) {
	// Serial: sets the process-wide allowed paths.

	// root/
	// ├── v1/VERSION ("1.0.0")
	// ├── v2/
	// │   ├── VERSION ("2.0.0")
	// │   ├── relative -> VERSION
	// │   └── absolute -> <root>/v2/VERSION
	// └── current -> <root>/v1          (the allowed entry, retargeted to <root>/v2)
	root := resolvedTempDir(t)
	v1, v2 := filepath.Join(root, "v1"), filepath.Join(root, "v2")
	writeFile(t, filepath.Join(v1, "VERSION"), "1.0.0")
	writeFile(t, filepath.Join(v2, "VERSION"), "2.0.0")
	symlink(t, "VERSION", filepath.Join(v2, "relative"))
	symlink(t, filepath.Join(v2, "VERSION"), filepath.Join(v2, "absolute"))
	current := filepath.Join(root, "current")
	symlink(t, v1, current)
	setAllowedPaths(t, current)

	retarget(t, current, v2)

	tests := []struct {
		name     string
		path     string
		want     string
		errRegex string
	}{
		{
			name:     "file through the entry",
			path:     filepath.Join(current, "VERSION"),
			want:     "2.0.0",
			errRegex: `^$`,
		},
		{
			name:     "relative symlink through the entry",
			path:     filepath.Join(current, "relative"),
			want:     "2.0.0",
			errRegex: `^$`,
		},
		{
			name:     "absolute symlink through the entry",
			path:     filepath.Join(current, "absolute"),
			errRegex: escapesRegex, // v2 is not what the entry resolved to when it was set.
		},
		{
			name:     "old target by its own path",
			path:     filepath.Join(v1, "VERSION"),
			want:     "1.0.0", // Still matched by what the entry resolved to when it was set.
			errRegex: `^$`,
		},
		{
			name:     "new target by its own path",
			path:     filepath.Join(v2, "VERSION"),
			errRegex: outsideRegex, // Not what the entry resolved to when it was set.
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, err := Read(tc.path)
			e := errfmt.FormatError(err)
			if !util.RegexCheck(tc.errRegex, e) {
				t.Errorf("error mismatch\ngot:  %q\nwant: %q", e, tc.errRegex)
			}
			if string(got) != tc.want {
				t.Errorf("content mismatch\ngot:  %q\nwant: %q", got, tc.want)
			}
		})
	}
}

func TestRead__overlappingAllowedPaths(t *testing.T) {
	// root/
	// ├── outside/VERSION ("outside")
	// └── app/
	//     ├── VERSION -> ../outside/VERSION
	//     ├── sub -> ../outside
	//     └── LOCAL ("local")
	root := resolvedTempDir(t)
	app := filepath.Join(root, "app")
	writeFile(t, filepath.Join(root, "outside", "VERSION"), "outside")
	writeFile(t, filepath.Join(app, "LOCAL"), "local")
	for link, target := range map[string]string{
		filepath.Join(app, "VERSION"): filepath.Join("..", "outside", "VERSION"),
		filepath.Join(app, "sub"):     filepath.Join("..", "outside"),
	} {
		symlink(t, target, link)
	}

	tests := []struct {
		name string
		// specific is the entry more specific than app.
		specific string
		read     string
		want     string
		errRegex string
	}{
		{
			name:     "file entry escaping a directory entry",
			specific: filepath.Join(app, "VERSION"),
			read:     filepath.Join(app, "VERSION"),
			want:     "outside",
			errRegex: `^$`,
		},
		{
			name:     "directory entry escaping a directory entry",
			specific: filepath.Join(app, "sub"),
			read:     filepath.Join(app, "sub", "VERSION"),
			want:     "outside",
			errRegex: `^$`,
		},
		{
			name:     "file only the broader entry serves",
			specific: filepath.Join(app, "sub"),
			read:     filepath.Join(app, "LOCAL"),
			want:     "local",
			errRegex: `^$`,
		},
		{
			name:     "every entry fails/gives most specific error",
			specific: filepath.Join(app, "sub"),
			read:     filepath.Join(app, "sub", "missing"),
			errRegex: notFoundRegex,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// Serial: runs subtests that set the process-wide allowed paths.

			for _, order := range [][]string{{app, tc.specific}, {tc.specific, app}} {
				t.Run(filepath.Base(order[0]), func(t *testing.T) {
					// Serial: sets the process-wide allowed paths.

					setAllowedPaths(t, order...)

					got, err := Read(tc.read)
					e := errfmt.FormatError(err)
					if !util.RegexCheck(tc.errRegex, e) {
						t.Errorf("error mismatch\ngot:  %q\nwant: %q", e, tc.errRegex)
					}
					if string(got) != tc.want {
						t.Errorf("content mismatch\ngot:  %q\nwant: %q", got, tc.want)
					}
				})
			}
		})
	}
}

func TestRead__absoluteFileSymlinkEntry(t *testing.T) {
	tests := []struct {
		name string
		// Symlink target of current, relative to root.
		// Empty makes current a regular file ("0.0.0").
		startup         string
		retargetTo      string // New symlink target, relative to root.
		alsoAllowedPath string // Additional allowed path, relative to root.
		want            string
		errRegex        string
	}{
		{
			name:     "startup target within its directory",
			startup:  filepath.Join("app", "v1"),
			want:     "1.0.0",
			errRegex: `^$`,
		},
		{
			name:       "retargeted within its directory",
			startup:    filepath.Join("app", "v1"),
			retargetTo: filepath.Join("app", "v2"),
			want:       "2.0.0",
			errRegex:   `^$`,
		},
		{
			name:       "regular file swapped for an absolute symlink within its directory",
			retargetTo: filepath.Join("app", "v2"),
			want:       "2.0.0",
			errRegex:   `^$`,
		},
		{
			name:       "retargeted into a subdirectory",
			startup:    filepath.Join("app", "v1"),
			retargetTo: filepath.Join("app", "sub", "v3"),
			want:       "3.0.0",
			errRegex:   `^$`,
		},
		{
			name:       "retargeted to a missing file",
			startup:    filepath.Join("app", "v1"),
			retargetTo: filepath.Join("app", "missing"),
			errRegex:   notFoundRegex,
		},
		{
			name:       "retargeted outside its directory",
			startup:    filepath.Join("app", "v1"),
			retargetTo: filepath.Join("outside", "VERSION"),
			errRegex:   escapesRegex,
		},
		{
			name:            "retargeted outside its directory, to an allowed file",
			startup:         filepath.Join("app", "v1"),
			retargetTo:      filepath.Join("outside", "VERSION"),
			alsoAllowedPath: filepath.Join("outside", "VERSION"),
			want:            "outside",
			errRegex:        `^$`,
		},
		{
			name:     "startup target outside its directory",
			startup:  filepath.Join("outside", "VERSION"),
			want:     "outside",
			errRegex: `^$`,
		},
		{
			name:       "startup target outside its directory, retargeted into it",
			startup:    filepath.Join("outside", "VERSION"),
			retargetTo: filepath.Join("app", "v2"),
			want:       "2.0.0",
			errRegex:   `^$`,
		},
		{
			name:       "startup target outside its directory, retargeted elsewhere outside",
			startup:    filepath.Join("outside", "VERSION"),
			retargetTo: filepath.Join("outside", "OTHER"),
			errRegex:   escapesRegex,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// Serial: sets the process-wide allowed paths.

			root := resolvedTempDir(t)
			// root/
			// ├── outside/
			// │   ├── VERSION ("outside")
			// │   └── OTHER ("other")
			// └── app/
			//     ├── v1 ("1.0.0")
			//     ├── v2 ("2.0.0")
			//     ├── sub/v3 ("3.0.0")
			//     └── current -> <startup>  (the allowed entry, then retargeted)
			for path, content := range map[string]string{
				filepath.Join("outside", "VERSION"): "outside",
				filepath.Join("outside", "OTHER"):   "other",
				filepath.Join("app", "v1"):          "1.0.0",
				filepath.Join("app", "v2"):          "2.0.0",
				filepath.Join("app", "sub", "v3"):   "3.0.0",
			} {
				writeFile(t, filepath.Join(root, path), content)
			}
			link := filepath.Join(root, "app", "current")
			if tc.startup == "" {
				writeFile(t, link, "0.0.0")
			} else {
				symlink(t, filepath.Join(root, tc.startup), link)
			}
			paths := []string{link}
			if tc.alsoAllowedPath != "" {
				paths = append(paths, filepath.Join(root, tc.alsoAllowedPath))
			}
			setAllowedPaths(t, paths...)

			if tc.retargetTo != "" {
				retarget(t, link, filepath.Join(root, tc.retargetTo))
			}

			got, err := Read(link)
			e := errfmt.FormatError(err)
			if !util.RegexCheck(tc.errRegex, e) {
				t.Errorf("error mismatch\ngot:  %q\nwant: %q", e, tc.errRegex)
			}
			if string(got) != tc.want {
				t.Errorf("content mismatch\ngot:  %q\nwant: %q", got, tc.want)
			}
		})
	}
}

func TestRead__absoluteSymlinkInDirectoryEntry(t *testing.T) {
	// root/
	// ├── outside/VERSION ("outside")
	// └── app/
	//     ├── releases/1.2/VERSION ("1.2.3")
	//     ├── releases/big         (over maxFileSize)
	//     ├── VERSION -> <root>/app/releases/1.2/VERSION
	//     ├── oversized -> <root>/app/releases/big
	//     ├── current -> <root>/app/releases/1.2
	//     ├── escaping -> <root>/outside/VERSION
	//     ├── outsideDir -> <root>/outside
	//     ├── danglingOutside -> <root>/outside/missing
	//     ├── stale -> <root>/app/releases/gone
	//     └── dangling -> <root>/app/missing
	root := resolvedTempDir(t)
	app := filepath.Join(root, "app")
	release := filepath.Join(app, "releases", "1.2")
	writeFile(t, filepath.Join(release, "VERSION"), "1.2.3")
	writeFile(t, filepath.Join(root, "outside", "VERSION"), "outside")
	writeFile(t, filepath.Join(app, "releases", "big"), strings.Repeat("x", maxFileSize+1))
	for link, target := range map[string]string{
		filepath.Join(app, "VERSION"):         filepath.Join(release, "VERSION"),
		filepath.Join(app, "oversized"):       filepath.Join(app, "releases", "big"),
		filepath.Join(app, "current"):         release,
		filepath.Join(app, "escaping"):        filepath.Join(root, "outside", "VERSION"),
		filepath.Join(app, "outsideDir"):      filepath.Join(root, "outside"),
		filepath.Join(app, "danglingOutside"): filepath.Join(root, "outside", "missing"),
		filepath.Join(app, "stale"):           filepath.Join(app, "releases", "gone"),
		filepath.Join(app, "dangling"):        filepath.Join(app, "missing"),
	} {
		symlink(t, target, link)
	}

	tests := []struct {
		name     string
		path     string
		want     string
		errRegex string
	}{
		{
			name:     "file symlink within the entry",
			path:     filepath.Join(app, "VERSION"),
			want:     "1.2.3",
			errRegex: `^$`,
		},
		{
			name:     "directory symlink within the entry",
			path:     filepath.Join(app, "current", "VERSION"),
			want:     "1.2.3",
			errRegex: `^$`,
		},
		{
			name:     "symlink leaving every entry",
			path:     filepath.Join(app, "escaping"),
			errRegex: escapesRegex,
		},
		{
			name:     "symlink to an allowed file reports that file's error",
			path:     filepath.Join(app, "oversized"),
			errRegex: tooLargeRegex,
		},
		{
			name:     "missing file through a directory symlink doesn't reveal external existence",
			path:     filepath.Join(app, "outsideDir", "missing"),
			errRegex: escapesRegex, // Rather than "not found".
		},
		{
			name:     "missing file below a missing directory through a symlink doesn't reveal external existence",
			path:     filepath.Join(app, "outsideDir", "missing", "VERSION"),
			errRegex: escapesRegex,
		},
		{
			name:     "dangling symlink to outside entry",
			path:     filepath.Join(app, "danglingOutside"),
			errRegex: escapesRegex,
		},
		{
			name:     "file below a directory symlink to a removed release",
			path:     filepath.Join(app, "stale", "VERSION"),
			errRegex: escapesRegex,
		},
		{
			name:     "dangling symlink within the entry",
			path:     filepath.Join(app, "dangling"),
			errRegex: escapesRegex, // The same error as for an outside target.
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// Serial: sets the process-wide allowed paths.

			setAllowedPaths(t, app)

			got, err := Read(tc.path)
			e := errfmt.FormatError(err)
			if !util.RegexCheck(tc.errRegex, e) {
				t.Errorf("error mismatch\ngot:  %q\nwant: %q", e, tc.errRegex)
			}
			if string(got) != tc.want {
				t.Errorf("content mismatch\ngot:  %q\nwant: %q", got, tc.want)
			}
		})
	}
}

func TestIsProtected(t *testing.T) {
	tests := []struct {
		name string
		// setup sets the protected paths and returns the path to check.
		setup func(t *testing.T, root string) string
		want  bool
	}{
		{
			name: "not protected/never set",
			setup: func(t *testing.T, root string) string {
				protectedPaths.Store(nil)
				return filepath.Join(root, "config.yml")
			},
			want: false,
		},
		{
			name: "not protected/cleared with nil",
			setup: func(t *testing.T, root string) string {
				config := filepath.Join(root, "config.yml")
				SetProtectedPaths([]string{config})
				SetProtectedPaths(nil)
				return config
			},
			want: false,
		},
		{
			name: "not protected/different file",
			setup: func(t *testing.T, root string) string {
				other := filepath.Join(root, "VERSION")
				writeFile(t, other, "1.2.3")
				SetProtectedPaths([]string{filepath.Join(root, "config.yml")})
				return other
			},
			want: false,
		},
		{
			name: "not protected/protected path missing",
			setup: func(t *testing.T, root string) string {
				SetProtectedPaths([]string{filepath.Join(root, "argus.db")})
				return filepath.Join(root, "config.yml")
			},
			want: false,
		},
		{
			name: "protected/same file",
			setup: func(t *testing.T, root string) string {
				config := filepath.Join(root, "config.yml")
				SetProtectedPaths([]string{config})
				return config
			},
			want: true,
		},
		{
			name: "protected/after a missing protected path",
			setup: func(t *testing.T, root string) string {
				config := filepath.Join(root, "config.yml")
				SetProtectedPaths([]string{filepath.Join(root, "argus.db"), config})
				return config
			},
			want: true,
		},
		{
			name: "protected/protected path is a symlink to it",
			setup: func(t *testing.T, root string) string {
				// root/
				// ├── config.yml              # checked
				// └── link.yml -> config.yml  # protected
				config := filepath.Join(root, "config.yml")
				link := filepath.Join(root, "link.yml")
				symlink(t, config, link)
				SetProtectedPaths([]string{link})
				return config
			},
			want: true,
		},
		{
			name: "protected/hard link to it",
			setup: func(t *testing.T, root string) string {
				// root/
				// ├── config.yml  # protected
				// └── VERSION     # checked, hard link to config.yml
				config := filepath.Join(root, "config.yml")
				link := filepath.Join(root, "VERSION")
				if err := os.Link(config, link); err != nil {
					t.Fatalf("os.Link(%q) failed: %v", link, err)
				}
				SetProtectedPaths([]string{config})
				return link
			},
			want: true,
		},
		{
			name: "protected/new target of a repointed symlink",
			setup: func(t *testing.T, root string) string {
				// root/
				// ├── config.yml
				// ├── renewed.yml              # checked
				// └── live.yml -> renewed.yml  # protected, was -> config.yml
				link := filepath.Join(root, "live.yml")
				symlink(t, filepath.Join(root, "config.yml"), link)
				SetProtectedPaths([]string{link})
				renewed := filepath.Join(root, "renewed.yml")
				writeFile(t, renewed, "renewed")
				retarget(t, link, renewed)
				return renewed
			},
			want: true,
		},
		{
			name: "protected/caller's slice changed after set",
			setup: func(t *testing.T, root string) string {
				config := filepath.Join(root, "config.yml")
				paths := []string{config}
				SetProtectedPaths(paths)
				paths[0] = filepath.Join(root, "other")
				return config
			},
			want: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// Serial: sets the process-wide protected paths.

			root := t.TempDir()
			writeFile(t, filepath.Join(root, "config.yml"), "secret")
			t.Cleanup(func() { SetProtectedPaths(nil) })
			checked := tc.setup(t, root)
			info, err := os.Stat(checked)
			if err != nil {
				t.Fatalf("os.Stat() failed: %v", err)
			}

			if got := isProtected(info); got != tc.want {
				t.Errorf("mismatch\ngot:  %t\nwant: %t", got, tc.want)
			}
		})
	}
}

func TestRead__protectedPaths(t *testing.T) {
	tests := []struct {
		name string
		// setup configures the allowed paths around the protected file and returns the path to read.
		setup    func(t *testing.T, root, protected string) string
		want     string
		errRegex string
	}{
		{
			name: "refused/file entry naming it",
			setup: func(t *testing.T, root, protected string) string {
				setAllowedPaths(t, protected)
				return protected
			},
			errRegex: protectedRegex,
		},
		{
			name: "refused/in an allowed directory",
			setup: func(t *testing.T, root, protected string) string {
				setAllowedPaths(t, root)
				return protected
			},
			errRegex: protectedRegex,
		},
		{
			name: "refused/relative symlink to it",
			setup: func(t *testing.T, root, protected string) string {
				// root/                 # allowed directory
				// ├── argus/config.yml  # protected
				// └── public/VERSION -> ../argus/config.yml
				link := filepath.Join(root, "public", "VERSION")
				symlink(t, filepath.Join("..", "argus", "config.yml"), link)
				setAllowedPaths(t, root)
				return link
			},
			errRegex: protectedRegex,
		},
		{
			name: "refused/absolute symlink to it",
			setup: func(t *testing.T, root, protected string) string {
				// root/                 # allowed directory
				// ├── argus/config.yml  # protected
				// └── public/VERSION -> root/argus/config.yml
				link := filepath.Join(root, "public", "VERSION")
				symlink(t, protected, link)
				setAllowedPaths(t, root)
				return link
			},
			errRegex: protectedRegex,
		},
		{
			name: "refused/hard link to it",
			setup: func(t *testing.T, root, protected string) string {
				// root/
				// ├── argus/config.yml  # protected
				// └── public/           # allowed directory
				//     └── VERSION       # hard link to argus/config.yml
				dir := filepath.Join(root, "public")
				if err := os.Mkdir(dir, 0o750); err != nil {
					t.Fatalf("os.Mkdir(%q) failed: %v", dir, err)
				}
				link := filepath.Join(dir, "VERSION")
				if err := os.Link(protected, link); err != nil {
					t.Fatalf("os.Link(%q) failed: %v", link, err)
				}
				setAllowedPaths(t, dir)
				return link
			},
			errRegex: protectedRegex,
		},
		{
			name: "refused/replaced after protecting",
			setup: func(t *testing.T, root, protected string) string {
				// root/               # allowed directory
				// └── argus/
				//     └── config.yml  # protected, renamed over from config.yml.new
				replacement := filepath.Join(root, "argus", "config.yml.new")
				writeFile(t, replacement, "secret")
				if err := os.Rename(replacement, protected); err != nil {
					t.Fatalf("os.Rename(%q) failed: %v", replacement, err)
				}
				setAllowedPaths(t, root)
				return protected
			},
			errRegex: protectedRegex,
		},
		{
			name: "refused/created after protecting",
			setup: func(t *testing.T, root, protected string) string {
				// root/               # allowed directory
				// └── argus/
				//     ├── config.yml  # protected
				//     └── argus.db    # protected, created after protecting
				database := filepath.Join(filepath.Dir(protected), "argus.db")
				writeFile(t, database, "secret")
				setAllowedPaths(t, root)
				return database
			},
			errRegex: protectedRegex,
		},
		{
			name: "read/unprotected sibling",
			setup: func(t *testing.T, root, protected string) string {
				sibling := filepath.Join(filepath.Dir(protected), "VERSION")
				writeFile(t, sibling, "1.2.3")
				setAllowedPaths(t, root)
				return sibling
			},
			want:     "1.2.3",
			errRegex: `^$`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// Serial: sets the process-wide allowed and protected paths.

			root := t.TempDir()
			protected := filepath.Join(root, "argus", "config.yml")
			writeFile(t, protected, "secret")
			// argus.db is protected before it exists, as the database is on first run.
			setProtectedPaths(t, protected, filepath.Join(root, "argus", "argus.db"))

			path := tc.setup(t, root, protected)

			got, err := Read(path)
			e := errfmt.FormatError(err)
			if !util.RegexCheck(tc.errRegex, e) {
				t.Errorf("error mismatch\ngot:  %q\nwant: %q", e, tc.errRegex)
			}
			if string(got) != tc.want {
				t.Errorf("content mismatch\ngot:  %.20q\nwant: %.20q", got, tc.want)
			}
		})
	}
}

func TestReadFirst(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "VERSION"), "1.2.3")

	tests := []struct {
		name     string
		targets  []readTarget
		want     string
		errRegex string
	}{
		{
			name: "first that succeeds",
			targets: []readTarget{
				{baseDir: root, relative: "missing"},
				{baseDir: root, relative: "VERSION"},
			},
			want:     "1.2.3",
			errRegex: `^$`,
		},
		{
			name: "first error when every target fails",
			targets: []readTarget{
				{baseDir: filepath.Join(root, "missing-dir"), relative: "VERSION"},
				{baseDir: root, relative: "missing"},
			},
			errRegex: dirNotFoundRegex,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, err := readFirst(tc.targets)
			e := errfmt.FormatError(err)
			if !util.RegexCheck(tc.errRegex, e) {
				t.Errorf("error mismatch\ngot:  %q\nwant: %q", e, tc.errRegex)
			}
			if string(got) != tc.want {
				t.Errorf("content mismatch\ngot:  %q\nwant: %q", got, tc.want)
			}
		})
	}
}

// fakeInfo is a [fs.FileInfo] for a regular file.
type fakeInfo struct {
	fs.FileInfo
}

func (f fakeInfo) Mode() fs.FileMode { return 0 }

type fakeOpenedFile struct {
	reader  io.Reader
	statErr error
}

func (f fakeOpenedFile) Read(p []byte) (int, error) {
	return f.reader.Read(p)
}

func (f fakeOpenedFile) Stat() (fs.FileInfo, error) {
	return fakeInfo{}, f.statErr
}

func (f fakeOpenedFile) Close() error {
	return nil
}

func TestReadOpenedFile(t *testing.T) {
	statErr := &fs.PathError{Op: "stat", Path: "/data/VERSION", Err: errors.New("stat failed")}
	readErr := &fs.PathError{Op: "read", Path: "/data/VERSION", Err: errors.New("read failed")}
	tests := []struct {
		name     string
		file     fakeOpenedFile
		errRegex string
	}{
		{
			name: "stat error",
			file: fakeOpenedFile{
				statErr: statErr,
			},
			errRegex: test.TrimYAML(`
				^failed to stat file:
				  stat failed$`),
		},
		{
			name: "read error",
			file: fakeOpenedFile{
				reader: iotest.ErrReader(readErr),
			},
			errRegex: test.TrimYAML(`
				^failed to read file:
					read failed$`),
		},
		{
			name: "read error without a path",
			file: fakeOpenedFile{
				reader: iotest.ErrReader(errors.New("read failed")),
			},
			errRegex: test.TrimYAML(`
				^failed to read file:
				  read failed$`),
		},
		{
			name: "over the size limit",
			file: fakeOpenedFile{
				reader: strings.NewReader(strings.Repeat("x", maxFileSize+1)),
			},
			errRegex: tooLargeRegex,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, err := readOpenedFile(tc.file)
			e := errfmt.FormatError(err)
			if !util.RegexCheck(tc.errRegex, e) {
				t.Errorf("error mismatch\ngot:  %q\nwant: %q", e, tc.errRegex)
			}
			if got != nil {
				t.Errorf("content mismatch\ngot:  %.20q\nwant: nil", got)
			}
		})
	}
}

func TestReadOpenedFile__protected(t *testing.T) {
	// Serial: sets the process-wide protected paths.

	path := filepath.Join(t.TempDir(), "config.yml")
	writeFile(t, path, "secret")
	setProtectedPaths(t, path)
	file, err := os.Open(path)
	if err != nil {
		t.Fatalf("os.Open() failed: %v", err)
	}
	defer file.Close()

	got, err := readOpenedFile(file)
	e := errfmt.FormatError(err)
	if !util.RegexCheck(protectedRegex, e) {
		t.Errorf("error mismatch\ngot:  %q\nwant: %q", e, protectedRegex)
	}
	if got != nil {
		t.Errorf("content mismatch\ngot:  %.20q\nwant: nil", got)
	}
}

func TestRead__uncleanPathsCannotProbe(t *testing.T) {
	// Serial: sets the process-wide allowed paths.

	// root/
	// ├── outside/present
	// └── app/                 # allowed directory
	//     ├── VERSION
	//     └── sub/
	root := resolvedTempDir(t)
	app := filepath.Join(root, "app")
	writeFile(t, filepath.Join(app, "VERSION"), "version")
	writeFile(t, filepath.Join(app, "sub", "VERSION"), "version")
	writeFile(t, filepath.Join(root, "outside", "present"), "secret")
	setAllowedPaths(t, app)
	sep := string(filepath.Separator)

	tests := []struct {
		name string
		// pivot is where, below app, the path ends once cleaned.
		pivot string
	}{
		{name: "pivot through a file", pivot: "VERSION" + sep + "x"},
		{name: "pivot to a directory", pivot: "sub"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Concatenated, as filepath.Join would clean it first.
			probe := func(target string) string {
				return app + sep + ".." + sep + "outside" + sep + target +
					sep + ".." + sep + ".." + sep + "app" + sep + tc.pivot
			}

			_, presentErr := Read(probe("present"))
			_, missingErr := Read(probe("missing"))

			// Whether a file outside exists must not change the error.
			present, missing := errfmt.FormatError(presentErr), errfmt.FormatError(missingErr)
			if present == "" || present != missing {
				t.Errorf(
					"error mismatch\ngot:  present=%q, missing=%q\nwant: equal, non-empty",
					present, missing,
				)
			}
		})
	}
}

func TestRead__fileEntryUnderSymlinkedDirectoryWithMissingTarget(t *testing.T) {
	// Serial: sets the process-wide allowed paths.

	// root/
	// ├── target/VERSION
	// ├── real/VERSION -> <root>/target/VERSION
	// └── link -> <root>/real
	root := resolvedTempDir(t)
	target := filepath.Join(root, "target", "VERSION")
	writeFile(t, target, "1.2.3")
	symlink(t, target, filepath.Join(root, "real", "VERSION"))
	symlink(t, filepath.Join(root, "real"), filepath.Join(root, "link"))
	entry := filepath.Join(root, "link", "VERSION")
	setAllowedPaths(t, entry)
	if got, err := Read(entry); err != nil || string(got) != "1.2.3" {
		t.Fatalf("before removal: content mismatch\ngot:  %q, %v\nwant: %q, nil", got, err, "1.2.3")
	}
	if err := os.Remove(target); err != nil {
		t.Fatalf("os.Remove() failed: %v", err)
	}

	// The file entry names its own target, so it can say it is missing.
	_, err := Read(entry)
	e := errfmt.FormatError(err)
	if !util.RegexCheck(notFoundRegex, e) {
		t.Errorf("after removal: error mismatch\ngot:  %q\nwant: %q", e, notFoundRegex)
	}
}

func TestRead__fileEntryUnderSymlinkedDirectoryRetargeted(t *testing.T) {
	// Serial: sets the process-wide allowed paths.

	// root/
	// ├── real/
	// │   ├── v1 ("1.0.0")
	// │   ├── v2 ("2.0.0")
	// │   └── VERSION -> <root>/real/v1    (retargeted to <root>/real/v2)
	// └── link -> <root>/real
	root := resolvedTempDir(t)
	realDir := filepath.Join(root, "real")
	writeFile(t, filepath.Join(realDir, "v1"), "1.0.0")
	writeFile(t, filepath.Join(realDir, "v2"), "2.0.0")
	symlink(t, filepath.Join(realDir, "v1"), filepath.Join(realDir, "VERSION"))
	symlink(t, realDir, filepath.Join(root, "link"))
	entry := filepath.Join(root, "link", "VERSION")
	setAllowedPaths(t, entry)

	retarget(t, filepath.Join(realDir, "VERSION"), filepath.Join(realDir, "v2"))

	// v2 lies within the entry's directory only once the link to that directory is resolved.
	if got, err := Read(entry); err != nil || string(got) != "2.0.0" {
		t.Errorf("content mismatch\ngot:  %q, %v\nwant: %q, nil", got, err, "2.0.0")
	}
}
