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

// Package util provides utility functions for the Argus project.
package util

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// fileStat returns file metadata for an open file (overridable for tests).
// see [os.File.Stat].
var fileStat = func(f *os.File) (os.FileInfo, error) {
	return f.Stat() //nolint:wrapcheck
}

// CheckFileReadable checks if the file at the given path is readable.
//
// It returns an error if the file cannot be opened/read.
// If the file path is empty, it returns nil.
func CheckFileReadable(path string) error {
	if path == "" {
		return nil
	}

	//#nosec G304 -- Checking a file the user configured.
	f, err := os.Open(path)
	// Failed to open.
	if err != nil {
		if !filepath.IsAbs(path) {
			execPath, _ := os.Executable()
			err = errors.New(
				strings.Replace(
					err.Error(),
					fmt.Sprintf(" %s:", path),
					fmt.Sprintf(" %s/%s:", execPath, path),
					1,
				),
			)
		}
		return err
	}
	defer f.Close()

	if info, e := fileStat(f); e != nil {
		return e
	} else if info.IsDir() {
		return fmt.Errorf("path %q is a directory, not a file", path)
	}

	return nil
}
