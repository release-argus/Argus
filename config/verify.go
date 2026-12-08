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

// Package config provides the configuration for Argus.
package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"github.com/release-argus/Argus/config/decode"
	"github.com/release-argus/Argus/internal/fileaccess"
	"github.com/release-argus/Argus/internal/logx"
	"github.com/release-argus/Argus/util"
	"github.com/release-argus/Argus/util/errfmt"
)

// exitAfterPrint terminates the process after printing config
// (overridable for tests).
// see [os.Exit].
var exitAfterPrint = os.Exit

// protectedPaths returns the files that local-file lookups must not read: the database with its
// SQLite sidecars, the config file and its .env, and the TLS certificate and key.
func (c *Config) protectedPaths() []string {
	database := c.Settings.DataDatabaseFile()
	var paths []string
	// SQLite names its sidecars after the resolved path on Unix, and after the configured one on
	// Windows.
	for _, base := range slices.Compact([]string{database, sidecarBase(database)}) {
		paths = append(paths, base, base+"-journal", base+"-wal", base+"-shm")
	}
	if c.File != "" {
		paths = append(paths, c.File, envFilePath(c.File))
	}
	for _, path := range []string{c.Settings.WebCertFile(), c.Settings.WebKeyFile()} {
		if path != "" {
			paths = append(paths, path)
		}
	}
	return paths
}

// sidecarBase returns path with the symlinks at its final component followed, even to a file not
// yet created, as SQLite names the database's sidecars after that path.
func sidecarBase(path string) string {
	for range 200 { // SQLITE_MAX_SYMLINK.
		target, err := os.Readlink(path)
		if err != nil {
			return path
		}
		if !filepath.IsAbs(target) {
			linkDir, _ := filepath.Split(path)
			target = linkDir + target
		}
		// SQLite follows a symlinked directory before applying "..", so resolve the directory
		// where it exists rather than cleaning the text.
		path = filepath.Clean(target)
		if dir, file := filepath.Split(target); dir != "" {
			if resolved, err := filepath.EvalSymlinks(dir); err == nil {
				path = filepath.Join(resolved, file)
			}
		}
	}
	return path
}

// CheckValues validates the fields of the receiver.
func (c *Config) CheckValues() bool {
	var errs []error

	// settings.
	if err := c.Settings.CheckValues(); err != nil {
		errs = append(
			errs,
			&decode.ErrKeyField{
				Key: "settings",
				Err: err,
			},
		)
	}
	// Set before the services are checked against them. Any invalid path is already reported.
	_ = fileaccess.SetAllowedPaths(c.Settings.DataFileReadPaths())
	fileaccess.SetProtectedPaths(c.protectedPaths())
	// defaults.
	defaultsErr, defaultsChanged := c.Defaults.CheckValues()
	if defaultsErr != nil {
		errs = append(
			errs,
			&decode.ErrKeyField{
				Key: "defaults",
				Err: defaultsErr,
			},
		)
	}
	// notify.
	notifyErr, notifyChanged := c.Notify.CheckValues()
	if notifyErr != nil {
		errs = append(
			errs,
			&decode.ErrKeyField{
				Key: "notify",
				Err: notifyErr,
			},
		)
	}
	// webhook.
	webhookErr, webhookChanged := c.Webhook.CheckValues()
	if webhookErr != nil {
		errs = append(
			errs,
			&decode.ErrKeyField{
				Key: "webhook",
				Err: webhookErr,
			},
		)
	}
	// service.
	serviceErr, serviceChanged := c.Service.CheckValues()
	if serviceErr != nil {
		errs = append(
			errs,
			&decode.ErrKeyField{
				Key: "service",
				Err: serviceErr,
			},
		)
	}

	// Combine all errors if any are present.
	if len(errs) > 0 {
		combinedErr := errors.Join(errs...)
		fmt.Println(errfmt.FormatError(combinedErr))
		logx.Fatal("Config could not be parsed successfully.", logx.LogFrom{})
		return false
	}

	for _, id := range util.SortedKeys(c.Service) {
		c.Service[id].Notify.LogWarnings(id)
	}

	// All files valid, queue save if changed.
	if defaultsChanged || notifyChanged || webhookChanged || serviceChanged {
		c.SaveChannel <- true
	}
	return true
}

// Print writes the parsed configuration to stdout when flag is true, then exits.
func (c *Config) Print(flag *bool) {
	if !*flag {
		return
	}

	c.Defaults.Print("")
	if len(c.Notify) > 0 {
		c.Notify.Print("")
		fmt.Println()
	}
	if len(c.Webhook) > 0 {
		c.Webhook.Print("")
		fmt.Println()
	}
	if len(c.Order) > 0 {
		c.Service.Print("", c.Order)
		fmt.Println()
	}

	exitAfterPrint(0)
}
