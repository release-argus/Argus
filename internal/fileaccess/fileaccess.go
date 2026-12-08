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

// Package fileaccess reads files from operator-configured paths.
package fileaccess

import (
	"cmp"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"syscall"

	"github.com/release-argus/Argus/internal/readlimit"
)

// maxFileSize is the largest file, in bytes, that [Read] returns.
const maxFileSize = 1 << 20 // 1MiB.

// errTooLarge is returned when a file exceeds [maxFileSize].
var errTooLarge = fmt.Errorf("file exceeds the %d MiB limit", maxFileSize>>20)

// ErrProtected is returned for a protected file, without saying which.
var ErrProtected = errors.New("file path refers to one of Argus's own files")

// allowedPath is a single directory or file entry of file_read_paths.
type allowedPath struct {
	// matchPaths are the configured path first, followed by any path it resolved to.
	matchPaths []string
	isFile     bool
}

// readTarget is a location that [Read] may read a path from.
type readTarget struct {
	baseDir, relative string
	// fileEntry reports that the target came from a file entry.
	fileEntry bool
}

// fileTarget returns the target for path within its parent directory. A configured path that
// currently resolves within that directory is named by what it resolves to, as [os.Root]
// refuses an absolute symlink.
func (e allowedPath) fileTarget(path string) readTarget {
	dir, relative := filepath.Dir(path), filepath.Base(path)
	if path == e.matchPaths[0] {
		realDir, dirErr := filepath.EvalSymlinks(dir)
		current, err := filepath.EvalSymlinks(path)
		if dirErr == nil && err == nil {
			if within, ok := relativeWithin(realDir, current); ok {
				relative = within
			}
		}
	}
	return readTarget{
		baseDir:   dir,
		relative:  relative,
		fileEntry: true,
	}
}

// allowedPaths holds the entries that [Read] may serve files from, or nil until set.
var allowedPaths atomic.Pointer[[]allowedPath]

// ValidateAllowedPath checks that path is absolute and an existing directory or regular file.
func ValidateAllowedPath(path string) error {
	_, err := resolveAllowedPath(path)
	return err
}

// SetAllowedPaths sets the paths that lookups may read.
func SetAllowedPaths(paths []string) error {
	allowed, err := resolveAllowedPaths(paths)
	if err != nil {
		return err
	}
	allowedPaths.Store(&allowed)
	return nil
}

// protectedPaths holds the paths of the files that [Read] refuses.
var protectedPaths atomic.Pointer[[]string]

// SetProtectedPaths sets the files that [Read] refuses whichever path reaches them, such as
// Argus's own config and database. Each is looked up on every read, so it need not exist yet.
func SetProtectedPaths(paths []string) {
	paths = slices.Clone(paths)
	protectedPaths.Store(&paths)
}

// isProtected reports whether info describes the same file as a protected path.
func isProtected(info fs.FileInfo) bool {
	paths := protectedPaths.Load()
	if paths == nil {
		return false
	}
	for _, path := range *paths {
		if protected, err := os.Stat(path); err == nil && os.SameFile(info, protected) {
			return true
		}
	}
	return false
}

// statPath returns the FileInfo describing a path (overridable for tests).
// see [os.Stat].
var statPath = os.Stat

// resolveAllowedPaths validates paths and returns an entry for each.
func resolveAllowedPaths(paths []string) ([]allowedPath, error) {
	allowed := make([]allowedPath, 0, len(paths))
	for i, path := range paths {
		entry, err := resolveAllowedPath(path)
		if err != nil {
			return nil, fmt.Errorf("path %d: %w", i, err)
		}
		allowed = append(allowed, entry)
	}

	return allowed, nil
}

// resolveAllowedPath validates path and returns its entry.
func resolveAllowedPath(path string) (allowedPath, error) {
	if strings.TrimSpace(path) == "" {
		return allowedPath{}, errors.New("path must not be empty")
	}

	if !filepath.IsAbs(path) {
		return allowedPath{}, errors.New("path must be absolute")
	}

	configured := filepath.Clean(path)
	resolved, err := filepath.EvalSymlinks(configured)
	if err != nil {
		return allowedPath{}, fmt.Errorf("failed to resolve path: %w", withoutPath(err))
	}

	info, err := statPath(resolved)
	if err != nil {
		return allowedPath{}, fmt.Errorf("failed to stat path: %w", withoutPath(err))
	}
	if !info.IsDir() && !info.Mode().IsRegular() {
		return allowedPath{}, errors.New("path must be a directory or a regular file")
	}

	matchPaths := []string{configured}
	if resolved != configured {
		matchPaths = append(matchPaths, resolved)
	}
	entry := allowedPath{
		matchPaths: matchPaths,
		isFile:     !info.IsDir(),
	}
	// Open the entry's directory to validate permissions.
	dir := configured
	if entry.isFile {
		dir = filepath.Dir(resolved)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return allowedPath{}, fmt.Errorf("failed to open directory: %w", withoutPath(err))
	}
	_ = root.Close()
	return entry, nil
}

// findTargets returns a target for each entry matching path, most specific first: file entries,
// then directory entries by descending path length.
func findTargets(entries []allowedPath, path string) []readTarget {
	var targets []readTarget
	for _, entry := range entries {
		if entry.isFile {
			if slices.Contains(entry.matchPaths, path) {
				targets = append(targets, entry.fileTarget(path))
			}
			continue
		}

		for _, matchPath := range entry.matchPaths {
			if relative, ok := relativeWithin(matchPath, path); ok {
				targets = append(targets, readTarget{baseDir: matchPath, relative: relative})
				break
			}
		}
	}
	slices.SortStableFunc(targets, func(a, b readTarget) int {
		if a.fileEntry != b.fileEntry {
			if a.fileEntry {
				return -1
			}
			return 1
		}
		return cmp.Compare(len(b.baseDir), len(a.baseDir))
	})
	return targets
}

// relativeWithin returns path relative to dir, and whether path lies below dir.
func relativeWithin(dir, path string) (string, bool) {
	relative, err := filepath.Rel(dir, path)
	if err != nil || relative == "." || !filepath.IsLocal(relative) {
		return "", false
	}
	return relative, true
}

// allowedTargets returns the targets that path (which must be clean) may be read from, or an
// error saying why it may not.
func allowedTargets(path string) ([]readTarget, error) {
	if !filepath.IsAbs(path) {
		return nil, errors.New("file path must be absolute")
	}

	allowed := allowedPaths.Load()
	if allowed == nil || len(*allowed) == 0 {
		return nil, errors.New("local file access is disabled; configure settings.data.file_read_paths")
	}

	targets := findTargets(*allowed, path)
	if len(targets) == 0 {
		return nil, errors.New("file path is outside the configured settings.data.file_read_paths")
	}
	return targets, nil
}

// CheckPath returns an error unless path is absolute and within the allowed paths.
// It neither opens nor checks the file itself, but may resolve the symlinks of a configured
// file entry that path names.
func CheckPath(path string) error {
	_, err := allowedTargets(filepath.Clean(path))
	return err
}

// Read reads the file at path when the allowed paths permit it.
// A symlink that [os.Root] refuses (absolute, or leaving its directory) is followed, and its
// target read when that is itself allowed.
func Read(path string) ([]byte, error) {
	path = filepath.Clean(path)
	targets, err := allowedTargets(path)
	if err != nil {
		return nil, err
	}

	data, err := readFirst(targets)
	if err == nil {
		return data, nil
	}
	resolved, evalErr := filepath.EvalSymlinks(path)
	// Report dangling symlinks only when the operator explicitly named the symlink as a file entry.
	if errors.Is(evalErr, fs.ErrNotExist) && !errors.Is(err, fs.ErrNotExist) &&
		targets[0].fileEntry {
		return nil, fmt.Errorf("failed to open file under allowed path: %w", withoutPath(evalErr))
	}
	if evalErr == nil && resolved != path {
		if resolvedTargets, targetErr := allowedTargets(resolved); targetErr == nil {
			return readFirst(resolvedTargets)
		}
	}
	return nil, err
}

// readFirst reads from the first of targets that succeeds, or returns the first error.
func readFirst(targets []readTarget) ([]byte, error) {
	var firstErr error
	for _, target := range targets {
		data, err := readUnder(target.baseDir, target.relative)
		if err == nil {
			return data, nil
		}
		if firstErr == nil {
			firstErr = err
		}
	}
	return nil, firstErr
}

// readUnder reads relative from within baseDir, refusing anything that is not a
// regular file or that leaves baseDir.
func readUnder(baseDir, relative string) ([]byte, error) {
	root, err := os.OpenRoot(baseDir)
	if err != nil {
		return nil, fmt.Errorf("failed to open directory: %w", withoutPath(err))
	}
	defer root.Close()

	// O_NONBLOCK stops a FIFO from blocking the open before it is refused as not regular.
	file, err := root.OpenFile(relative, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil, fmt.Errorf("failed to open file under allowed path: %w", withoutPath(err))
	}
	defer file.Close()

	return readOpenedFile(file)
}

// readOpenedFile reads file, refusing anything that is not a regular file within [maxFileSize],
// or that is protected.
func readOpenedFile(file fs.File) ([]byte, error) {
	info, err := file.Stat()
	if err != nil {
		return nil, fmt.Errorf("failed to stat file: %w", withoutPath(err))
	}
	if !info.Mode().IsRegular() {
		return nil, errors.New("file path must refer to a regular file")
	}
	if isProtected(info) {
		return nil, ErrProtected
	}

	data, err := readlimit.ReadAll(file, maxFileSize)
	if err != nil {
		if errors.Is(err, readlimit.ErrTooLarge) {
			return nil, errTooLarge
		}
		return nil, fmt.Errorf("failed to read file: %w", withoutPath(err))
	}
	return data, nil
}

// withoutPath returns the error a [fs.PathError] wraps, so an error never echoes the path,
// which may hold expanded environment variables, back to its caller.
func withoutPath(err error) error {
	var pathErr *fs.PathError
	if errors.As(err, &pathErr) {
		return pathErr.Err
	}
	return err
}
