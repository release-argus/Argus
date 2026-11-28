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
	"io"
	"io/fs"
	"math"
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

var (
	// errNotRegular is returned when a path refers to anything other than a regular file.
	errNotRegular = errors.New("file path must refer to a regular file")
	// errTooLarge is returned when a file exceeds [maxFileSize].
	errTooLarge = fmt.Errorf("file exceeds the %d-byte limit", maxFileSize)
)

// allowedPaths is the set of entries that [Read] may serve files from.
type allowedPaths struct {
	paths []allowedPath
}

// allowedPath is a single configured directory or file entry.
type allowedPath struct {
	// matchPaths are the configured path first, followed by any path it resolved to.
	matchPaths []string
	isFile     bool
}

// fileTarget returns where the receiver (a file entry matching path) serves it from.
func (e allowedPath) fileTarget(path string) readTarget {
	configured := e.matchPaths[0]
	if path == configured {
		dir := filepath.Dir(configured)
		realDir, dirErr := filepath.EvalSymlinks(dir)
		current, err := filepath.EvalSymlinks(configured)
		if dirErr == nil && err == nil {
			if relative, ok := relativeWithin(realDir, current); ok {
				return readTarget{baseDir: dir, relative: relative, rank: math.MaxInt, fileEntry: true}
			}
		}
	}
	return readTarget{
		baseDir:   filepath.Dir(path),
		relative:  filepath.Base(path),
		rank:      math.MaxInt,
		fileEntry: true,
	}
}

// readTarget is a location that [Read] may read a path from.
type readTarget struct {
	baseDir, relative string
	// rank orders the targets of a path, most specific (highest) first.
	rank int
	// fileEntry is whether a configured file entry, which names the path exactly, gave this target.
	fileEntry bool
}

// configuredPaths holds the active configuration, or nil until one is set.
var configuredPaths atomic.Pointer[allowedPaths]

// ValidateAllowedPaths checks that every path is an existing directory or regular file.
func ValidateAllowedPaths(paths []string) error {
	_, err := resolveAllowedPaths(paths)
	return err
}

// SetAllowedPaths sets the paths that lookups may read.
func SetAllowedPaths(paths []string) error {
	allowed, err := resolveAllowedPaths(paths)
	if err != nil {
		return err
	}
	configuredPaths.Store(&allowedPaths{paths: allowed})
	return nil
}

// absPath returns an absolute representation of a path (overridable for tests).
// see [filepath.Abs].
var absPath = filepath.Abs

// statPath returns the FileInfo describing a path (overridable for tests).
// see [os.Stat].
var statPath = os.Stat

// resolveAllowedPaths validates paths and returns an entry for each distinct path.
func resolveAllowedPaths(paths []string) ([]allowedPath, error) {
	allowed := make([]allowedPath, 0, len(paths))
	seen := make(map[string]struct{}, len(paths))
	for _, path := range paths {
		if strings.TrimSpace(path) == "" {
			return nil, errors.New("must not contain an empty path")
		}

		configured, err := absPath(path)
		if err != nil {
			return nil, fmt.Errorf("resolve %q: %w", path, err)
		}
		if _, exists := seen[configured]; exists {
			continue
		}
		seen[configured] = struct{}{}
		resolved, err := filepath.EvalSymlinks(configured)
		if err != nil {
			return nil, fmt.Errorf("resolve %q: %w", path, err)
		}

		info, err := statPath(resolved)
		if err != nil {
			return nil, fmt.Errorf("stat %q: %w", path, err)
		}
		if !info.IsDir() && !info.Mode().IsRegular() {
			return nil, fmt.Errorf("%q is neither a directory nor a regular file", path)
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
			return nil, fmt.Errorf("%q: open file access directory: %w", path, err)
		}
		_ = root.Close()
		allowed = append(allowed, entry)
	}

	return allowed, nil
}

// findTargets returns the root directory, and the path relative to it, that each entry
// matching path serves it from - most specific first: file entries, then directory entries
// by descending path length.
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
				targets = append(targets, readTarget{baseDir: matchPath, relative: relative, rank: len(matchPath)})
				break
			}
		}
	}
	slices.SortStableFunc(targets, func(a, b readTarget) int { return cmp.Compare(b.rank, a.rank) })
	return targets
}

// relativeWithin returns path relative to dir, and whether path lies below dir.
func relativeWithin(dir, path string) (string, bool) {
	relative, err := filepath.Rel(dir, path)
	if err != nil || relative == "." || relative == ".." ||
		strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
		return "", false
	}
	return relative, true
}

// checkFileInfo returns an error unless info describes a regular file within the [maxFileSize]
// limit.
func checkFileInfo(info fs.FileInfo) error {
	if !info.Mode().IsRegular() {
		return errNotRegular
	}
	if info.Size() > maxFileSize {
		return errTooLarge
	}
	return nil
}

// allowedTargets returns the targets that path may be read from, or why it may not be read.
func allowedTargets(path string) ([]readTarget, error) {
	if !filepath.IsAbs(path) {
		return nil, errors.New("file path must be absolute")
	}
	path = filepath.Clean(path)

	allowed := configuredPaths.Load()
	if allowed == nil || len(allowed.paths) == 0 {
		return nil, errors.New("local file access is disabled; configure settings.data.file_read_paths")
	}

	targets := findTargets(allowed.paths, path)
	if len(targets) == 0 {
		return nil, errors.New("file path is outside configured settings.data.file_read_paths")
	}
	return targets, nil
}

// Allowed returns an error unless path is absolute and within the configured paths.
// It neither opens nor checks the file itself, but may resolve the symlinks of a configured
// file entry that path names.
func Allowed(path string) error {
	_, err := allowedTargets(path)
	return err
}

// Read reads the file at path when allowed by the configured paths.
// A symlink that [os.Root] refuses (absolute, or leaving its directory) is followed, and its
// target read when that is itself allowed.
func Read(path string) ([]byte, error) {
	targets, err := allowedTargets(path)
	if err != nil {
		return nil, err
	}
	// Match what was allowed, so '..' can't walk the symlink resolution below outside it.
	path = filepath.Clean(path)

	data, err := readFirst(targets)
	if err == nil {
		return data, nil
	}
	resolved, evalErr := filepath.EvalSymlinks(path)
	if errors.Is(evalErr, fs.ErrNotExist) && !errors.Is(err, fs.ErrNotExist) {
		// Missing, rather than the error [os.Root] gives for an absolute symlink to it - but only
		// where the caller can't use that to probe for files outside the configured paths.
		if isFileEntry(targets) || resolvesWithinAllowed(path) {
			return nil, fmt.Errorf("open file under allowed path: %w", withoutPath(evalErr))
		}
		return nil, err
	}
	if evalErr == nil && resolved != path {
		if resolvedTargets, targetErr := allowedTargets(resolved); targetErr == nil {
			return readFirst(resolvedTargets)
		}
	}
	return nil, err
}

// isFileEntry reports whether targets include a configured file entry, which names the path
// exactly, so the caller can't vary it.
func isFileEntry(targets []readTarget) bool {
	return slices.ContainsFunc(targets, func(target readTarget) bool { return target.fileEntry })
}

// resolvesWithinAllowed reports whether path, which does not fully resolve, lies within the
// configured paths once its deepest existing ancestor is resolved.
func resolvesWithinAllowed(path string) bool {
	rest := ""
	for dir := path; ; {
		if resolved, err := filepath.EvalSymlinks(dir); err == nil {
			return Allowed(filepath.Join(resolved, rest)) == nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return false
		}
		rest = filepath.Join(filepath.Base(dir), rest)
		dir = parent
	}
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
		return nil, fmt.Errorf("open file access directory: %w", withoutPath(err))
	}
	defer root.Close()

	file, err := root.OpenFile(relative, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil, fmt.Errorf("open file under allowed path: %w", withoutPath(err))
	}
	defer file.Close()

	return readOpenedFile(file)
}

// openedFile is the part of an [os.File] used by [readOpenedFile].
type openedFile interface {
	io.Reader
	Stat() (fs.FileInfo, error)
}

// readOpenedFile reads file, refusing anything that is not a regular file within
// [maxFileSize], including a file that grows past it while being read.
func readOpenedFile(file openedFile) ([]byte, error) {
	info, err := file.Stat()
	if err != nil {
		return nil, fmt.Errorf("stat file: %w", withoutPath(err))
	}
	if err := checkFileInfo(info); err != nil {
		return nil, err
	}

	data, err := readlimit.ReadAll(file, maxFileSize)
	if err != nil {
		if errors.Is(err, readlimit.ErrTooLarge) {
			return nil, errTooLarge
		}
		return nil, fmt.Errorf("read file: %w", withoutPath(err))
	}
	return data, nil
}

// withoutPath returns the error a [fs.PathError] wraps, so [Read] never echoes the path read,
// which may hold expanded environment variables, back to its caller.
func withoutPath(err error) error {
	var pathErr *fs.PathError
	if errors.As(err, &pathErr) {
		return pathErr.Err
	}
	return err
}
