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
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/release-argus/Argus/internal/test"
	"github.com/release-argus/Argus/util"
	"github.com/release-argus/Argus/util/errfmt"
)

// setAllowedPaths configures the allowed paths for the test and clears them afterwards.
func setAllowedPaths(t *testing.T, paths ...string) {
	t.Helper()
	if err := SetAllowedPaths(paths); err != nil {
		t.Fatalf("SetAllowedPaths(%q) failed: %v", paths, err)
	}
	t.Cleanup(func() {
		if err := SetAllowedPaths(nil); err != nil {
			t.Errorf("SetAllowedPaths(nil) failed: %v", err)
		}
	})
}

// writeFile writes content to path, creating parent directories.
func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatalf("os.MkdirAll(%q) failed: %v", filepath.Dir(path), err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("os.WriteFile(%q) failed: %v", path, err)
	}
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
		t.Fatalf("creating named pipe failed: %v", err)
	}
}

// retarget atomically repoints link to target, as kubelet and release tools do.
func retarget(t *testing.T, link, target string) {
	t.Helper()
	tmp := link + ".tmp"
	if err := os.Symlink(target, tmp); err != nil {
		t.Fatalf("os.Symlink(%q) failed: %v", target, err)
	}
	if err := os.Rename(tmp, link); err != nil {
		t.Fatalf("os.Rename(%q) failed: %v", tmp, err)
	}
}

func TestSetAllowedPaths__invalidPaths(t *testing.T) {
	tests := []struct {
		name string
		// paths returns the invalid configuration to attempt.
		paths    func(t *testing.T, root string) []string
		errRegex string
	}{
		{
			name:  "missing path",
			paths: func(t *testing.T, root string) []string { return []string{filepath.Join(root, "missing")} },
			errRegex: test.TrimYAML(`
				^resolve "[^"]+":
					lstat .*
						(no such file|cannot find).*$`),
		},
		{
			name:     "empty path",
			paths:    func(t *testing.T, root string) []string { return []string{root, ""} },
			errRegex: `must not contain an empty path`,
		},
		{
			name:     "blank path",
			paths:    func(t *testing.T, root string) []string { return []string{"  "} },
			errRegex: `must not contain an empty path`,
		},
		{
			name: "named pipe",
			paths: func(t *testing.T, root string) []string {
				path := filepath.Join(root, "pipe")
				makeFIFO(t, path)
				return []string{path}
			},
			errRegex: `neither a directory nor a regular file`,
		},
		{
			name: "file in an execute-only directory",
			paths: func(t *testing.T, root string) []string {
				if runtime.GOOS == "windows" || os.Getuid() == 0 {
					t.Skip("directory permissions are not enforced")
				}
				dir := filepath.Join(root, "execute-only")
				path := filepath.Join(dir, "VERSION")
				writeFile(t, path, "version")
				if err := os.Chmod(dir, 0o111); err != nil {
					t.Fatalf("os.Chmod() failed: %v", err)
				}
				t.Cleanup(func() { _ = os.Chmod(dir, 0o750) })
				return []string{path}
			},
			errRegex: `(?s)open file access directory:.*permission denied`,
		},
		{
			// Read opens the target's directory, so that is the one checked.
			name: "file symlink to a file in an execute-only directory",
			paths: func(t *testing.T, root string) []string {
				if runtime.GOOS == "windows" || os.Getuid() == 0 {
					t.Skip("directory permissions are not enforced")
				}
				dir := filepath.Join(root, "execute-only")
				target := filepath.Join(dir, "VERSION")
				writeFile(t, target, "version")
				link := filepath.Join(root, "public", "VERSION")
				if err := os.MkdirAll(filepath.Dir(link), 0o750); err != nil {
					t.Fatalf("os.MkdirAll() failed: %v", err)
				}
				if err := os.Symlink(target, link); err != nil {
					t.Fatalf("os.Symlink() failed: %v", err)
				}
				if err := os.Chmod(dir, 0o111); err != nil {
					t.Fatalf("os.Chmod() failed: %v", err)
				}
				t.Cleanup(func() { _ = os.Chmod(dir, 0o750) })
				return []string{link}
			},
			errRegex: `(?s)open file access directory:.*permission denied`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// Serial: the allowed paths are process-wide.
			root := t.TempDir()
			path := filepath.Join(root, "VERSION")
			writeFile(t, path, "version")
			setAllowedPaths(t, root)

			invalid := tc.paths(t, root)

			err := ValidateAllowedPaths(invalid)
			e := errfmt.FormatError(err)
			if !util.RegexCheck(tc.errRegex, e) {
				t.Errorf("ValidateAllowedPaths() error mismatch\ngot:  %q\nwant: %q", e, tc.errRegex)
			}
			err = SetAllowedPaths(invalid)
			e = errfmt.FormatError(err)
			if !util.RegexCheck(tc.errRegex, e) {
				t.Errorf("SetAllowedPaths() error mismatch\ngot:  %q\nwant: %q", e, tc.errRegex)
			}

			// The previous configuration is kept.
			got, err := Read(path)
			if err != nil {
				t.Fatalf("Read() after invalid configuration failed: %v", err)
			}
			if string(got) != "version" {
				t.Errorf("Read() mismatch\ngot:  %q\nwant: %q", got, "version")
			}
		})
	}
}

func TestValidateAllowedPaths__doesNotApply(t *testing.T) {
	root := t.TempDir()
	active := filepath.Join(root, "active")
	activeFile := filepath.Join(active, "VERSION")
	writeFile(t, activeFile, "active")
	other := filepath.Join(root, "other")
	otherFile := filepath.Join(other, "VERSION")
	writeFile(t, otherFile, "other")
	setAllowedPaths(t, active)

	if err := ValidateAllowedPaths([]string{other}); err != nil {
		t.Fatalf("ValidateAllowedPaths() failed: %v", err)
	}

	// The active configuration is unchanged by validation.
	if got, err := Read(activeFile); err != nil || string(got) != "active" {
		t.Errorf("Read(active) mismatch\ngot:  %q, %v\nwant: %q, <nil>", got, err, "active")
	}
	_, err := Read(otherFile)
	e := errfmt.FormatError(err)
	if errRegex := `^file path is outside configured settings\.data\.file_read_paths$`; !util.RegexCheck(errRegex, e) {
		t.Errorf("Read(other) error mismatch\ngot:  %q\nwant: %q", e, errRegex)
	}
}

func TestResolveAllowedPaths(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlink creation may require elevated privileges")
	}

	// root/
	// ├── dir/
	// │   ├── VERSION
	// │   └── escaping -> ../outside/VERSION
	// ├── outside/VERSION
	// └── alias -> dir
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatalf("filepath.EvalSymlinks(root) failed: %v", err)
	}
	dir := filepath.Join(root, "dir")
	version := filepath.Join(dir, "VERSION")
	outside := filepath.Join(root, "outside", "VERSION")
	writeFile(t, version, "version")
	writeFile(t, outside, "outside")
	for link, target := range map[string]string{
		filepath.Join(dir, "escaping"): filepath.Join("..", "outside", "VERSION"),
		filepath.Join(root, "alias"):   "dir",
	} {
		if err := os.Symlink(target, link); err != nil {
			t.Fatalf("os.Symlink(%q) failed: %v", link, err)
		}
	}

	tests := []struct {
		name  string
		paths []string
		want  []allowedPath
	}{
		{
			name:  "directory",
			paths: []string{dir},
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
		{
			name:  "a repeated path is one entry",
			paths: []string{dir, version, dir},
			want: []allowedPath{
				{matchPaths: []string{dir}},
				{matchPaths: []string{version}, isFile: true},
			},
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

func TestResolveAllowedPaths__operationErrors(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "VERSION")
	writeFile(t, path, "1.2.3")

	absErr := errors.New("absolute path failed")
	statErr := errors.New("stat failed")
	tests := []struct {
		name string
		// configure makes one filesystem call fail.
		configure func()
		wantErr   error
	}{
		{
			name: "absolute path error",
			configure: func() {
				absPath = func(string) (string, error) {
					return "", absErr
				}
			},
			wantErr: absErr,
		},
		{
			name: "stat error after symlink resolution",
			configure: func() {
				statPath = func(string) (os.FileInfo, error) {
					return nil, statErr
				}
			},
			wantErr: statErr,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// Serial: the filesystem calls are package-wide.
			originalAbs, originalStat := absPath, statPath
			t.Cleanup(func() { absPath, statPath = originalAbs, originalStat })
			tc.configure()

			_, err := resolveAllowedPaths([]string{path})
			if !errors.Is(err, tc.wantErr) {
				t.Errorf("error mismatch\ngot:  %v\nwant: %v", err, tc.wantErr)
			}
		})
	}
}

func TestFindTargets(t *testing.T) {
	// dropRanks drops the rank which order the targets.
	dropRanks := func(targets []readTarget) []readTarget {
		pairs := make([]readTarget, len(targets))
		for i, target := range targets {
			pairs[i] = readTarget{baseDir: target.baseDir, relative: target.relative}
		}
		return pairs
	}

	// None of these paths exist, so a file entry read through its configured path does not
	// resolve, and is opened there. [TestRead__absoluteFileSymlinkEntry] covers the paths that do.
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
			want:    []readTarget{},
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
			want:    []readTarget{},
		},
		{
			name:    "parent of a directory entry",
			entries: []allowedPath{{matchPaths: []string{dataApp}}},
			path:    data,
			want:    []readTarget{},
		},
		{
			name:    "sibling sharing a prefix",
			entries: []allowedPath{{matchPaths: []string{data}}},
			path:    filepath.FromSlash("/database/VERSION"),
			want:    []readTarget{},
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
			// e.g. a `/data/link` symlink to `/data`.
			entries: []allowedPath{{matchPaths: []string{filepath.Join(data, "link"), data}}},
			path:    filepath.Join(data, "link", "VERSION"),
			want:    []readTarget{{baseDir: filepath.Join(data, "link"), relative: "VERSION"}},
		},
		{
			name: "nested directories - deepest first",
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
				{matchPaths: []string{data}},
				fileEntry,
				{matchPaths: []string{dataApp}},
			},
			path: filepath.Join(dataApp, "VERSION"),
			want: []readTarget{
				{baseDir: dataApp, relative: "VERSION"},
				{baseDir: dataApp, relative: "VERSION"},
				{baseDir: data, relative: filepath.Join("app", "VERSION")},
			},
		},
		{
			name:    "file entry read at its resolved path",
			entries: []allowedPath{fileEntry},
			path:    filepath.FromSlash("/real/v1/VERSION"),
			want:    []readTarget{{baseDir: filepath.FromSlash("/real/v1"), relative: "VERSION"}},
		},
		{
			name:    "file entry read at its configured path",
			entries: []allowedPath{fileEntry},
			path:    filepath.Join(dataApp, "VERSION"),
			want:    []readTarget{{baseDir: dataApp, relative: "VERSION"}},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := dropRanks(findTargets(tc.entries, tc.path))

			if !slices.Equal(got, tc.want) {
				t.Errorf("findTargets() mismatch\ngot:  %+v\nwant: %+v", got, tc.want)
			}
		})
	}
}

// fakeInfo is a [fs.FileInfo] with a fixed mode and size.
type fakeInfo struct {
	fs.FileInfo
	mode fs.FileMode
	size int64
}

func (f fakeInfo) Mode() fs.FileMode { return f.mode }
func (f fakeInfo) Size() int64       { return f.size }

func TestCheckFileInfo(t *testing.T) {
	tests := []struct {
		name string
		info fakeInfo
		want error
	}{
		{name: "empty regular file", info: fakeInfo{}, want: nil},
		{name: "regular file at the limit", info: fakeInfo{size: maxFileSize}, want: nil},
		{name: "regular file over the limit", info: fakeInfo{size: maxFileSize + 1}, want: errTooLarge},
		{name: "directory", info: fakeInfo{mode: fs.ModeDir}, want: errNotRegular},
		{name: "named pipe", info: fakeInfo{mode: fs.ModeNamedPipe}, want: errNotRegular},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := checkFileInfo(tc.info); !errors.Is(got, tc.want) {
				t.Errorf("checkFileInfo() mismatch\ngot:  %v\nwant: %v", got, tc.want)
			}
		})
	}
}

func TestAllowedTargets(t *testing.T) {
	// Resolve the temp directory, as it may itself be behind a symlink (e.g. /var on macOS).
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatalf("filepath.EvalSymlinks(root) failed: %v", err)
	}
	app := filepath.Join(root, "app")
	writeFile(t, filepath.Join(app, "VERSION"), "version")
	sep := string(filepath.Separator)

	tests := []struct {
		name     string
		allowed  []string
		path     string
		want     []readTarget
		errRegex string
	}{
		{
			name:    "every matching entry, most specific first",
			allowed: []string{root, app},
			path:    filepath.Join(app, "VERSION"),
			want: []readTarget{
				{baseDir: app, relative: "VERSION"},
				{baseDir: root, relative: filepath.Join("app", "VERSION")},
			},
			errRegex: `^$`,
		},
		{
			name:    "path cleaned before matching a file entry",
			allowed: []string{filepath.Join(app, "VERSION")},
			// Concatenated, as filepath.Join would clean it first.
			path:     app + sep + "sub" + sep + ".." + sep + "VERSION",
			want:     []readTarget{{baseDir: app, relative: "VERSION"}},
			errRegex: `^$`,
		},
		{
			name:     "error from the lookup",
			allowed:  []string{app},
			path:     filepath.Join(root, "VERSION"),
			errRegex: `outside configured settings\.data\.file_read_paths`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// Serial: the allowed paths are process-wide.
			setAllowedPaths(t, tc.allowed...)

			got, err := allowedTargets(tc.path)

			e := errfmt.FormatError(err)
			if !util.RegexCheck(tc.errRegex, e) {
				t.Errorf("error mismatch\ngot:  %q\nwant: %q", e, tc.errRegex)
			}
			if testErr := test.AssertSlicesEqualFunc(
				t,
				got,
				tc.want,
				func(g, w readTarget) bool { return g.baseDir == w.baseDir && g.relative == w.relative },
				"",
			); testErr != nil {
				t.Fatal(testErr)
			}
		})
	}
}

func TestAllowed(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "allowed", "VERSION"), "version")

	tests := []struct {
		name     string
		allowed  []string
		path     string
		errRegex string
	}{
		{
			name:     "file in a configured directory",
			allowed:  []string{filepath.Join(root, "allowed")},
			path:     filepath.Join(root, "allowed", "VERSION"),
			errRegex: `^$`,
		},
		{
			name:     "missing file in a configured directory",
			allowed:  []string{filepath.Join(root, "allowed")},
			path:     filepath.Join(root, "allowed", "missing"),
			errRegex: `^$`,
		},
		{
			name:     "file outside the configured directory",
			allowed:  []string{filepath.Join(root, "allowed")},
			path:     filepath.Join(root, "other", "VERSION"),
			errRegex: `outside configured settings\.data\.file_read_paths`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// Serial: the allowed paths are process-wide.
			setAllowedPaths(t, tc.allowed...)

			err := Allowed(tc.path)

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
			name: "file in a configured directory",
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
			name: "configured file",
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
			name: "sibling of a configured file is refused",
			setup: func(t *testing.T, root string) string {
				path := filepath.Join(root, "VERSION")
				writeFile(t, path, "version")
				other := filepath.Join(root, "other")
				writeFile(t, other, "other")
				setAllowedPaths(t, path)
				return other
			},
			errRegex: `outside configured`,
		},
		{
			name: "file outside the configured directory",
			setup: func(t *testing.T, root string) string {
				path := filepath.Join(root, "allowed")
				writeFile(t, filepath.Join(path, "VERSION"), "version")
				outside := filepath.Join(root, "outside")
				writeFile(t, outside, "secret")
				setAllowedPaths(t, filepath.Join(root, "allowed"))
				return outside
			},
			errRegex: `outside configured`,
		},
		{
			name: "relative path",
			setup: func(t *testing.T, root string) string {
				setAllowedPaths(t, root)
				return "VERSION"
			},
			errRegex: `must be absolute`,
		},
		{
			name: "no paths configured",
			setup: func(t *testing.T, root string) string {
				path := filepath.Join(root, "VERSION")
				writeFile(t, path, "version")
				setAllowedPaths(t)
				return path
			},
			errRegex: `local file access is disabled`,
		},
		{
			name: "the configured directory itself",
			setup: func(t *testing.T, root string) string {
				setAllowedPaths(t, root)
				return root
			},
			errRegex: `outside configured`,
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
			errRegex: `must refer to a regular file`,
		},
		{
			name: "file over the size limit",
			setup: func(t *testing.T, root string) string {
				path := filepath.Join(root, "large")
				writeFile(t, path, strings.Repeat("x", maxFileSize+1))
				setAllowedPaths(t, root)
				return path
			},
			errRegex: `exceeds the \d+-byte limit`,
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
			// No path in the error, as it may hold expanded environment variables.
			errRegex: test.TrimYAML(`
				^open file under allowed path:
					(no such file or directory|The system cannot find the file specified\.)$`),
		},
		{
			name: "traversal out of a configured directory is refused",
			setup: func(t *testing.T, root string) string {
				allowed := filepath.Join(root, "allowed")
				writeFile(t, filepath.Join(allowed, "VERSION"), "version")
				writeFile(t, filepath.Join(root, "outside"), "secret")
				setAllowedPaths(t, allowed)
				// Concatenated, as filepath.Join would clean it first.
				sep := string(filepath.Separator)
				return allowed + sep + ".." + sep + "outside"
			},
			errRegex: `^file path is outside configured settings\.data\.file_read_paths$`,
		},
		{
			name: "symlink to file outside configured directory is refused",
			setup: func(t *testing.T, root string) string {
				if runtime.GOOS == "windows" {
					t.Skip("symlink creation may require elevated privileges")
				}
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
				if err := os.Symlink(outside, link); err != nil {
					t.Fatalf("os.Symlink() failed: %v", err)
				}
				setAllowedPaths(t, allowed)
				return link
			},
			errRegex: `escapes from parent`,
		},
		{
			name: "directory symlink outside configured directory is refused",
			setup: func(t *testing.T, root string) string {
				if runtime.GOOS == "windows" {
					t.Skip("symlink creation may require elevated privileges")
				}
				// root/
				// ├── dir/                 # allowed directory
				// │   ├── VERSION
				// │   └── current -> ../ext
				// └── ext/
				//     └── VERSION
				dir := filepath.Join(root, "dir")
				writeFile(t, filepath.Join(dir, "VERSION"), "internal")
				writeFile(t, filepath.Join(root, "ext", "VERSION"), "external")
				if err := os.Symlink(filepath.Join("..", "ext"), filepath.Join(dir, "current")); err != nil {
					t.Fatalf("os.Symlink() failed: %v", err)
				}
				setAllowedPaths(t, dir)
				return filepath.Join(dir, "current", "VERSION")
			},
			errRegex: `escapes from parent`,
		},
		{
			name: "configured directory removed after configuration",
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
			// No path in the error, as it may hold expanded environment variables.
			errRegex: test.TrimYAML(`
				^open file access directory:
					(no such file or directory|The system cannot find the (file|path) specified\.)$`),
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
			errRegex: `permission denied`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// Serial: the allowed paths are process-wide.
			path := tc.setup(t, t.TempDir())

			got, err := Read(path)

			e := errfmt.FormatError(err)
			if !util.RegexCheck(tc.errRegex, e) {
				t.Errorf("Read() error mismatch\ngot:  %q\nwant: %q", e, tc.errRegex)
			}
			if string(got) != tc.want {
				t.Errorf("Read() mismatch\ngot:  %.20q\nwant: %.20q", got, tc.want)
			}
		})
	}
}

func TestRead__namedPipe(t *testing.T) {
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
		if errRegex := `regular file`; !util.RegexCheck(errRegex, e) {
			t.Errorf("Read() error mismatch\ngot:  %q\nwant: %q", e, errRegex)
		}
	case <-time.After(time.Second):
		t.Fatal("Read(named pipe) blocked")
	}
}

func TestRead__symlinkedAllowedPaths(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlink creation may require elevated privileges")
	}

	root := t.TempDir()
	path := filepath.Join(root, "VERSION")
	if err := os.WriteFile(path, []byte("version"), 0o600); err != nil {
		t.Fatalf("os.WriteFile(path) failed: %v", err)
	}
	alias := filepath.Join(t.TempDir(), "alias")
	if err := os.Symlink(root, alias); err != nil {
		t.Fatalf("os.Symlink(directory) failed: %v", err)
	}
	// The path the symlinks resolve to (the temp directory may itself be behind a symlink).
	resolvedPath, err := filepath.EvalSymlinks(path)
	if err != nil {
		t.Fatalf("filepath.EvalSymlinks(path) failed: %v", err)
	}
	fileAlias := filepath.Join(t.TempDir(), "VERSION")
	if err := os.Symlink(path, fileAlias); err != nil {
		t.Fatalf("os.Symlink(file) failed: %v", err)
	}

	tests := []struct {
		name         string
		allowedPaths []string
		readPaths    []string
		wantEntries  int
	}{
		{
			name:         "directory symlink",
			allowedPaths: []string{alias},
			readPaths:    []string{filepath.Join(alias, "VERSION"), resolvedPath},
			wantEntries:  1,
		},
		{
			name:         "file symlink",
			allowedPaths: []string{fileAlias},
			readPaths:    []string{fileAlias, resolvedPath},
			wantEntries:  1,
		},
		{
			name:         "a repeated path is one entry, and a symlink to it another",
			allowedPaths: []string{root, alias, root},
			readPaths:    []string{path, filepath.Join(alias, "VERSION")},
			wantEntries:  2,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// Serial: the allowed paths are process-wide.

			setAllowedPaths(t, tc.allowedPaths...)

			if got := len(configuredPaths.Load().paths); got != tc.wantEntries {
				t.Errorf("configured entry count mismatch\ngot:  %d\nwant: %d", got, tc.wantEntries)
			}
			for _, readPath := range tc.readPaths {
				got, err := Read(readPath)
				if err != nil {
					t.Fatalf("Read(%q) failed: %v", readPath, err)
				}
				if got, want := string(got), "version"; got != want {
					t.Errorf("Read(%q) mismatch\ngot:  %q\nwant: %q", readPath, got, want)
				}
			}
		})
	}
}

func TestRead__retargetedSymlinks(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlink creation may require elevated privileges")
	}

	versions := []string{"1.0.0", "2.0.0"}
	tests := []struct {
		name string
		// setup builds the initial layout and returns the allowed path, the path read,
		// and a func that retargets the symlink and prunes the old target.
		setup func(t *testing.T, root string) (allowed, read string, swap func())
	}{
		{
			name: "file entry in a Kubernetes ConfigMap mount",
			setup: func(t *testing.T, root string) (string, string, func()) {
				// root/
				// ├── ..ts1/VERSION ("1.0.0")
				// ├── ..ts2/VERSION ("2.0.0")
				// ├── ..data -> ..ts1
				// └── VERSION -> ..data/VERSION
				writeFile(t, filepath.Join(root, "..ts1", "VERSION"), versions[0])
				writeFile(t, filepath.Join(root, "..ts2", "VERSION"), versions[1])
				link := filepath.Join(root, "..data")
				retarget(t, link, "..ts1")
				if err := os.Symlink(filepath.Join("..data", "VERSION"), filepath.Join(root, "VERSION")); err != nil {
					t.Fatalf("os.Symlink(VERSION) failed: %v", err)
				}

				path := filepath.Join(root, "VERSION")
				return path, path, func() {
					retarget(t, link, "..ts2")
					if err := os.RemoveAll(filepath.Join(root, "..ts1")); err != nil {
						t.Fatalf("os.RemoveAll(..ts1) failed: %v", err)
					}
				}
			},
		},
		{
			name: "directory entry that is a release symlink",
			setup: func(t *testing.T, root string) (string, string, func()) {
				// root/
				// ├── releases/
				// │   ├── v1/VERSION ("1.0.0")
				// │   └── v2/VERSION ("2.0.0")
				// └── current -> releases/v1
				writeFile(t, filepath.Join(root, "releases", "v1", "VERSION"), versions[0])
				writeFile(t, filepath.Join(root, "releases", "v2", "VERSION"), versions[1])
				current := filepath.Join(root, "current")
				retarget(t, current, filepath.Join("releases", "v1"))

				return current, filepath.Join(current, "VERSION"), func() {
					retarget(t, current, filepath.Join("releases", "v2"))
					if err := os.RemoveAll(filepath.Join(root, "releases", "v1")); err != nil {
						t.Fatalf("os.RemoveAll(v1) failed: %v", err)
					}
				}
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// Serial: the allowed paths are process-wide.
			allowed, read, swap := tc.setup(t, t.TempDir())
			setAllowedPaths(t, allowed)

			for i, want := range versions {
				if i == 1 {
					swap()
				}
				got, err := Read(read)
				if err != nil {
					t.Fatalf("Read(%q) wanting %q failed: %v", read, want, err)
				}
				if string(got) != want {
					t.Errorf("Read(%q) mismatch\ngot:  %q\nwant: %q", read, got, want)
				}
			}
		})
	}
}

func TestRead__retargetedSymlinkReadsCurrentContent(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlink creation may require elevated privileges")
	}

	// Read(path) returns what is at path now - never another path's content - whatever
	// the order the symlink and its original target are configured in.
	//
	// root/
	// ├── v1/VERSION ("1.0.0")
	// ├── v2/VERSION ("2.0.0")
	// ├── current -> v1                (retargeted to v2)
	// └── VERSION -> v1/VERSION        (retargeted to v2/VERSION)
	tests := []struct {
		name string
		// allowed returns the paths to configure.
		allowed func(root string) []string
		// readable are the paths, relative to root, that the configuration allows.
		readable []string
	}{
		{
			name:     "file symlink",
			allowed:  func(root string) []string { return []string{filepath.Join(root, "VERSION")} },
			readable: []string{"VERSION", filepath.Join("v1", "VERSION")},
		},
		{
			name: "file target, then file symlink",
			allowed: func(root string) []string {
				return []string{filepath.Join(root, "v1", "VERSION"), filepath.Join(root, "VERSION")}
			},
			readable: []string{"VERSION", filepath.Join("v1", "VERSION")},
		},
		{
			name: "file symlink, then file target",
			allowed: func(root string) []string {
				return []string{filepath.Join(root, "VERSION"), filepath.Join(root, "v1", "VERSION")}
			},
			readable: []string{"VERSION", filepath.Join("v1", "VERSION")},
		},
		{
			name:     "directory symlink",
			allowed:  func(root string) []string { return []string{filepath.Join(root, "current")} },
			readable: []string{filepath.Join("current", "VERSION"), filepath.Join("v1", "VERSION")},
		},
		{
			name: "directory target, then directory symlink",
			allowed: func(root string) []string {
				return []string{filepath.Join(root, "v1"), filepath.Join(root, "current")}
			},
			readable: []string{filepath.Join("current", "VERSION"), filepath.Join("v1", "VERSION")},
		},
		{
			name: "directory symlink, then directory target",
			allowed: func(root string) []string {
				return []string{filepath.Join(root, "current"), filepath.Join(root, "v1")}
			},
			readable: []string{filepath.Join("current", "VERSION"), filepath.Join("v1", "VERSION")},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// Serial: the allowed paths are process-wide.
			// Resolve the temp directory, as it may itself be behind a symlink (e.g. /var on macOS).
			root, err := filepath.EvalSymlinks(t.TempDir())
			if err != nil {
				t.Fatalf("filepath.EvalSymlinks(root) failed: %v", err)
			}
			writeFile(t, filepath.Join(root, "v1", "VERSION"), "1.0.0")
			writeFile(t, filepath.Join(root, "v2", "VERSION"), "2.0.0")
			retarget(t, filepath.Join(root, "current"), "v1")
			retarget(t, filepath.Join(root, "VERSION"), filepath.Join("v1", "VERSION"))
			setAllowedPaths(t, tc.allowed(root)...)

			retarget(t, filepath.Join(root, "current"), "v2")
			retarget(t, filepath.Join(root, "VERSION"), filepath.Join("v2", "VERSION"))

			// The symlink follows its new target, and the old target still reads as itself.
			for _, read := range []struct{ path, want string }{
				{path: "VERSION", want: "2.0.0"},
				{path: filepath.Join("current", "VERSION"), want: "2.0.0"},
				{path: filepath.Join("v1", "VERSION"), want: "1.0.0"},
			} {
				got, err := Read(filepath.Join(root, read.path))
				if !slices.Contains(tc.readable, read.path) {
					if err == nil || !strings.Contains(err.Error(), "outside configured") {
						t.Errorf("Read(%q) want refused as outside the configuration, got %q, %v",
							read.path, got, err)
					}
					continue
				}
				if err != nil {
					t.Errorf("Read(%q) failed: %v", read.path, err)
					continue
				}
				if string(got) != read.want {
					t.Errorf("Read(%q) mismatch\ngot:  %q\nwant: %q", read.path, got, read.want)
				}
			}
		})
	}
}

func TestRead__fileEntrySwappedForSymlink(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlink creation may require elevated privileges")
	}

	tests := []struct {
		name string
		// target returns the symlink target that replaces the allowed file.
		target   func(root string) string
		want     string
		errRegex string
	}{
		{
			name:     "target within the file's directory is followed",
			target:   func(root string) string { return "VERSION.new" },
			want:     "2.0.0",
			errRegex: `^$`,
		},
		{
			name:     "target outside the file's directory is refused",
			target:   func(root string) string { return filepath.Join(root, "secret", "VERSION") },
			errRegex: `escapes from parent`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// Serial: the allowed paths are process-wide.
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "allowed", "VERSION"), "1.0.0")
			writeFile(t, filepath.Join(root, "secret", "VERSION"), "SECRET")
			if err := os.WriteFile(filepath.Join(root, "allowed", "VERSION.new"), []byte("2.0.0"), 0o600); err != nil {
				t.Fatalf("os.WriteFile(VERSION.new) failed: %v", err)
			}
			path := filepath.Join(root, "allowed", "VERSION")
			setAllowedPaths(t, path)

			if err := os.Remove(path); err != nil {
				t.Fatalf("os.Remove(%q) failed: %v", path, err)
			}
			if err := os.Symlink(tc.target(root), path); err != nil {
				t.Fatalf("os.Symlink(%q) failed: %v", path, err)
			}

			got, err := Read(path)

			e := errfmt.FormatError(err)
			if !util.RegexCheck(tc.errRegex, e) {
				t.Errorf("Read() error mismatch\ngot:  %q\nwant: %q", e, tc.errRegex)
			}
			if string(got) != tc.want {
				t.Errorf("Read() mismatch\ngot:  %q\nwant: %q", got, tc.want)
			}
		})
	}
}

func TestRead__overlappingAllowedPaths(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlink creation may require elevated privileges")
	}

	// root/
	// ├── outside/VERSION ("outside")
	// └── app/
	//     ├── VERSION -> ../outside/VERSION
	//     ├── sub -> ../outside
	//     └── LOCAL ("local")
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatalf("filepath.EvalSymlinks(root) failed: %v", err)
	}
	app := filepath.Join(root, "app")
	writeFile(t, filepath.Join(root, "outside", "VERSION"), "outside")
	writeFile(t, filepath.Join(app, "LOCAL"), "local")
	if err := os.Symlink(filepath.Join("..", "outside", "VERSION"), filepath.Join(app, "VERSION")); err != nil {
		t.Fatalf("os.Symlink(VERSION) failed: %v", err)
	}
	if err := os.Symlink(filepath.Join("..", "outside"), filepath.Join(app, "sub")); err != nil {
		t.Fatalf("os.Symlink(sub) failed: %v", err)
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
			name:     "every entry fails - the most specific error",
			specific: filepath.Join(app, "sub"),
			read:     filepath.Join(app, "sub", "missing"),
			errRegex: `^open file under allowed path:\n  (no such file or directory|The system cannot find the (file|path) specified\.)$`,
		},
	}

	for _, tc := range tests {
		for _, order := range [][]string{{app, tc.specific}, {tc.specific, app}} {
			t.Run(fmt.Sprintf("%s/%s first", tc.name, filepath.Base(order[0])), func(t *testing.T) {
				// Serial: the allowed paths are process-wide.
				setAllowedPaths(t, order...)

				got, err := Read(tc.read)

				e := errfmt.FormatError(err)
				if !util.RegexCheck(tc.errRegex, e) {
					t.Errorf("Read() error mismatch\ngot:  %q\nwant: %q", e, tc.errRegex)
				}
				if string(got) != tc.want {
					t.Errorf("Read() mismatch\ngot:  %q\nwant: %q", got, tc.want)
				}
			})
		}
	}
}

func TestRead__absoluteFileSymlinkEntry(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlink creation may require elevated privileges")
	}

	// root/
	// ├── outside/
	// │   ├── VERSION ("outside")
	// │   └── OTHER ("other")
	// └── app/
	//     ├── v1 ("1.0.0")
	//     ├── v2 ("2.0.0")
	//     ├── sub/v3 ("3.0.0")
	//     └── current -> <startup>  (the allowed entry, then retargeted)
	tests := []struct {
		name string
		// Symlink target of `current` relative to root.
		// Empty makes `current` a regular file ("0.0.0").
		startup            string
		startupRelative    bool   // Whether startup is linked to relative to `current`.
		retargetTo         string // Target `current` is repointed to after, if any.
		alsoAllowedPath    string // Relative to root.
		absoluteRetargetTo bool
		want               string
		errRegex           string
	}{
		{
			name:     "startup target within its directory",
			startup:  filepath.Join("app", "v1"),
			want:     "1.0.0",
			errRegex: `^$`,
		},
		{
			name:               "retargeted within its directory",
			startup:            filepath.Join("app", "v1"),
			retargetTo:         filepath.Join("app", "v2"),
			absoluteRetargetTo: true,
			want:               "2.0.0",
			errRegex:           `^$`,
		},
		{
			name:               "relative symlink retargeted absolutely within its directory",
			startup:            "v1",
			startupRelative:    true,
			retargetTo:         filepath.Join("app", "v2"),
			absoluteRetargetTo: true,
			want:               "2.0.0",
			errRegex:           `^$`,
		},
		{
			name:               "regular file swapped for an absolute symlink within its directory",
			retargetTo:         filepath.Join("app", "v2"),
			absoluteRetargetTo: true,
			want:               "2.0.0",
			errRegex:           `^$`,
		},
		{
			name:               "retargeted into a subdirectory",
			startup:            filepath.Join("app", "v1"),
			retargetTo:         filepath.Join("app", "sub", "v3"),
			absoluteRetargetTo: true,
			want:               "3.0.0",
			errRegex:           `^$`,
		},
		{
			name:       "retargeted to a relative target",
			startup:    filepath.Join("app", "v1"),
			retargetTo: "v2",
			want:       "2.0.0",
			errRegex:   `^$`,
		},
		{
			name:               "retargeted to a missing file",
			startup:            filepath.Join("app", "v1"),
			retargetTo:         filepath.Join("app", "missing"),
			absoluteRetargetTo: true,
			errRegex:           `^open file under allowed path:\n  (no such file or directory|The system cannot find the (file|path) specified\.)$`,
		},
		{
			name:               "retargeted outside its directory",
			startup:            filepath.Join("app", "v1"),
			retargetTo:         filepath.Join("outside", "VERSION"),
			absoluteRetargetTo: true,
			errRegex:           `escapes from parent`,
		},
		{
			name:               "retargeted outside its directory, to an allowed file",
			startup:            filepath.Join("app", "v1"),
			retargetTo:         filepath.Join("outside", "VERSION"),
			absoluteRetargetTo: true,
			alsoAllowedPath:    filepath.Join("outside", "VERSION"),
			want:               "outside",
			errRegex:           `^$`,
		},
		{
			name:     "startup target outside its directory",
			startup:  filepath.Join("outside", "VERSION"),
			want:     "outside",
			errRegex: `^$`,
		},
		{
			name:               "startup target outside its directory, retargeted elsewhere outside",
			startup:            filepath.Join("outside", "VERSION"),
			retargetTo:         filepath.Join("outside", "OTHER"),
			absoluteRetargetTo: true,
			errRegex:           `escapes from parent`,
		},
		{
			name:               "startup target outside its directory, retargeted into it",
			startup:            filepath.Join("outside", "VERSION"),
			retargetTo:         filepath.Join("app", "v2"),
			absoluteRetargetTo: true,
			want:               "2.0.0",
			errRegex:           `^$`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// Serial: the allowed paths are process-wide.
			root, err := filepath.EvalSymlinks(t.TempDir())
			if err != nil {
				t.Fatalf("filepath.EvalSymlinks(root) failed: %v", err)
			}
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
			switch {
			case tc.startup == "":
				writeFile(t, link, "0.0.0")
			case tc.startupRelative:
				if err := os.Symlink(tc.startup, link); err != nil {
					t.Fatalf("os.Symlink(%q) failed: %v", link, err)
				}
			default:
				if err := os.Symlink(filepath.Join(root, tc.startup), link); err != nil {
					t.Fatalf("os.Symlink(%q) failed: %v", link, err)
				}
			}
			paths := []string{link}
			if tc.alsoAllowedPath != "" {
				paths = append(paths, filepath.Join(root, tc.alsoAllowedPath))
			}
			setAllowedPaths(t, paths...)

			if tc.retargetTo != "" {
				target := tc.retargetTo
				if tc.absoluteRetargetTo {
					target = filepath.Join(root, target)
				}
				retarget(t, link, target)
			}

			got, err := Read(link)

			e := errfmt.FormatError(err)
			if !util.RegexCheck(tc.errRegex, e) {
				t.Errorf("Read() error mismatch\ngot:  %q\nwant: %q", e, tc.errRegex)
			}
			if string(got) != tc.want {
				t.Errorf("Read() mismatch\ngot:  %q\nwant: %q", got, tc.want)
			}
		})
	}
}

func TestRead__absoluteSymlinkInDirectoryEntry(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlink creation may require elevated privileges")
	}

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
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatalf("filepath.EvalSymlinks(root) failed: %v", err)
	}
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
		if err := os.Symlink(target, link); err != nil {
			t.Fatalf("os.Symlink(%q) failed: %v", link, err)
		}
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
			errRegex: `escapes from parent`,
		},
		{
			name:     "symlink to an allowed file reports that file's error",
			path:     filepath.Join(app, "oversized"),
			errRegex: `^file exceeds the 1048576-byte limit$`,
		},
		{
			// Not "not found", else it would tell whether a file outside exists.
			name:     "missing file through a directory symlink leaving every entry",
			path:     filepath.Join(app, "outsideDir", "missing"),
			errRegex: `^open file under allowed path:\n  path escapes from parent$`,
		},
		{
			name:     "missing file below a missing directory through a symlink leaving every entry",
			path:     filepath.Join(app, "outsideDir", "missing", "VERSION"),
			errRegex: `^open file under allowed path:\n  path escapes from parent$`,
		},
		{
			// The operator's link names its target, so this reveals nothing a caller chose.
			name:     "dangling symlink to outside every entry",
			path:     filepath.Join(app, "danglingOutside"),
			errRegex: `^open file under allowed path:\n  (no such file or directory|The system cannot find the (file|path) specified\.)$`,
		},
		{
			name:     "file below a directory symlink to a removed release",
			path:     filepath.Join(app, "stale", "VERSION"),
			errRegex: `^open file under allowed path:\n  (no such file or directory|The system cannot find the (file|path) specified\.)$`,
		},
		{
			name:     "symlink to a missing file",
			path:     filepath.Join(app, "dangling"),
			errRegex: `^open file under allowed path:\n  (no such file or directory|The system cannot find the (file|path) specified\.)$`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// Serial: the allowed paths are process-wide.
			setAllowedPaths(t, app)

			got, err := Read(tc.path)

			e := errfmt.FormatError(err)
			if !util.RegexCheck(tc.errRegex, e) {
				t.Errorf("Read() error mismatch\ngot:  %q\nwant: %q", e, tc.errRegex)
			}
			if string(got) != tc.want {
				t.Errorf("Read() mismatch\ngot:  %q\nwant: %q", got, tc.want)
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
			errRegex: `^open file access directory:`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, err := readFirst(tc.targets)

			e := errfmt.FormatError(err)
			if !util.RegexCheck(tc.errRegex, e) {
				t.Errorf("readFirst() error mismatch\ngot:  %q\nwant: %q", e, tc.errRegex)
			}
			if string(got) != tc.want {
				t.Errorf("readFirst() mismatch\ngot:  %q\nwant: %q", got, tc.want)
			}
		})
	}
}

func TestReadUnder(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "VERSION"), "1.0.0")
	writeFile(t, filepath.Join(root, "LARGE"), strings.Repeat("x", maxFileSize+1))
	if err := os.Mkdir(filepath.Join(root, "dir"), 0o750); err != nil {
		t.Fatalf("os.Mkdir() failed: %v", err)
	}

	tests := []struct {
		name     string
		baseDir  string
		relative string
		want     string
		errRegex string
	}{
		{
			name:     "regular file",
			baseDir:  root,
			relative: "VERSION",
			want:     "1.0.0",
			errRegex: `^$`,
		},
		{
			name:     "missing base directory",
			baseDir:  filepath.Join(root, "missing"),
			relative: "VERSION",
			errRegex: `^open file access directory:`,
		},
		{
			name:     "missing file",
			baseDir:  root,
			relative: "missing",
			errRegex: `^open file under allowed path:`,
		},
		{
			name:     "directory",
			baseDir:  root,
			relative: "dir",
			errRegex: `^file path must refer to a regular file$`,
		},
		{
			name:     "over the size limit",
			baseDir:  root,
			relative: "LARGE",
			errRegex: `^file exceeds the [0-9]+-byte limit$`,
		},
		{
			name:     "leaving the base directory",
			baseDir:  filepath.Join(root, "dir"),
			relative: filepath.Join("..", "VERSION"),
			errRegex: `escapes from parent`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, err := readUnder(tc.baseDir, tc.relative)

			e := errfmt.FormatError(err)
			if !util.RegexCheck(tc.errRegex, e) {
				t.Errorf("readUnder() error mismatch\ngot:  %q\nwant: %q", e, tc.errRegex)
			}
			if string(got) != tc.want {
				t.Errorf("readUnder() mismatch\ngot:  %.20q\nwant: %.20q", got, tc.want)
			}
		})
	}
}

type fakeOpenedFile struct {
	reader  io.Reader
	info    fs.FileInfo
	statErr error
}

func (f fakeOpenedFile) Read(p []byte) (int, error) {
	return f.reader.Read(p)
}

func (f fakeOpenedFile) Stat() (fs.FileInfo, error) {
	return f.info, f.statErr
}

type failingReader struct {
	err error
}

func (r failingReader) Read([]byte) (int, error) {
	return 0, r.err
}

func TestReadOpenedFile(t *testing.T) {
	statErr := errors.New("stat failed")
	readErr := errors.New("read failed")
	tests := []struct {
		name string
		file fakeOpenedFile
		want string
		err  error
	}{
		{
			name: "stat error",
			file: fakeOpenedFile{
				statErr: statErr,
			},
			err: statErr,
		},
		{
			name: "file changed to non-regular",
			file: fakeOpenedFile{
				info: fakeInfo{mode: fs.ModeDir},
			},
			err: errNotRegular,
		},
		{
			name: "file changed to over the size limit",
			file: fakeOpenedFile{
				info: fakeInfo{size: maxFileSize + 1},
			},
			err: errTooLarge,
		},
		{
			name: "read error",
			file: fakeOpenedFile{
				info:   fakeInfo{size: 1},
				reader: failingReader{err: readErr},
			},
			err: readErr,
		},
		{
			name: "file grows over the size limit after stat",
			file: fakeOpenedFile{
				info:   fakeInfo{size: maxFileSize},
				reader: strings.NewReader(strings.Repeat("x", maxFileSize+1)),
			},
			err: errTooLarge,
		},
		{
			name: "file read",
			file: fakeOpenedFile{
				info:   fakeInfo{size: 3},
				reader: strings.NewReader("1.2"),
			},
			want: "1.2",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := readOpenedFile(tc.file)
			if !errors.Is(err, tc.err) {
				t.Errorf("readOpenedFile() error mismatch\ngot:  %v\nwant: %v", err, tc.err)
			}
			if string(got) != tc.want {
				t.Errorf("readOpenedFile() mismatch\ngot:  %q\nwant: %q", got, tc.want)
			}
		})
	}
}

func TestRead__uncleanPathsCannotProbe(t *testing.T) {
	// root/
	// ├── outside/present
	// └── app/                 # allowed directory
	//     ├── VERSION
	//     └── sub/
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatalf("filepath.EvalSymlinks(root) failed: %v", err)
	}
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
			// Serial: the allowed paths are process-wide.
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
				t.Errorf("Read() errors differ by what exists outside\npresent: %q\nmissing: %q",
					present, missing)
			}
		})
	}
}

func TestRead__fileEntryUnderSymlinkedDirectoryWithMissingTarget(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlink creation may require elevated privileges")
	}

	// root/
	// ├── target/VERSION
	// ├── real/VERSION -> <root>/target/VERSION
	// └── link -> <root>/real
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatalf("filepath.EvalSymlinks(root) failed: %v", err)
	}
	target := filepath.Join(root, "target", "VERSION")
	writeFile(t, target, "1.2.3")
	if err := os.MkdirAll(filepath.Join(root, "real"), 0o750); err != nil {
		t.Fatalf("os.MkdirAll() failed: %v", err)
	}
	if err := os.Symlink(target, filepath.Join(root, "real", "VERSION")); err != nil {
		t.Fatalf("os.Symlink(VERSION) failed: %v", err)
	}
	if err := os.Symlink(filepath.Join(root, "real"), filepath.Join(root, "link")); err != nil {
		t.Fatalf("os.Symlink(link) failed: %v", err)
	}
	entry := filepath.Join(root, "link", "VERSION")
	setAllowedPaths(t, entry)
	if got, err := Read(entry); err != nil || string(got) != "1.2.3" {
		t.Fatalf("Read() before removal mismatch\ngot:  %q, %v\nwant: %q, <nil>", got, err, "1.2.3")
	}
	if err := os.Remove(target); err != nil {
		t.Fatalf("os.Remove() failed: %v", err)
	}

	_, err = Read(entry)

	// The configured entry names its own target, so it can say it is missing.
	e := errfmt.FormatError(err)
	errRegex := `^open file under allowed path:\n  (no such file or directory|The system cannot find the (file|path) specified\.)$`
	if !util.RegexCheck(errRegex, e) {
		t.Errorf("Read() error mismatch\ngot:  %q\nwant: %q", e, errRegex)
	}
}
