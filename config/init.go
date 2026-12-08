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
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"golang.org/x/sync/errgroup"

	"github.com/release-argus/Argus/internal/logx"
)

// Load reads and decodes the config file, then starts the save handler.
func (c *Config) Load(
	ctx context.Context,
	g *errgroup.Group,
	file string,
	flagset *map[string]bool,
) (ok bool) {
	// Initialise the Log if it hasn't been already.
	logx.Init("ERROR", false)

	// Load the .env file (if it exists).
	err := loadEnvFile(envFilePath(file))
	logx.Warn(err, logx.LogFrom{}, err != nil)

	c.File = file
	c.Settings.NilUndefinedFlags(flagset)

	//#nosec G304 -- Loading the file asked for by the user.
	data, err := os.ReadFile(file)
	if err != nil && !os.IsNotExist(err) {
		logx.Fatal(
			fmt.Sprintf("failed to read %q: %v", file, err),
			logx.LogFrom{},
		)
		return false
	}

	if err := c.Decode(data); err != nil {
		logx.Fatal(fmt.Errorf("failed to load %q: %w", file, err), logx.LogFrom{})
		return false
	}

	c.GetOrder(data)

	// SaveHandler that listens for calls to save config changes.
	g.Go(func() error {
		c.SaveHandler(ctx)
		return nil
	})

	return c.CheckValues()
}

// envFilePath returns the path of the .env file that accompanies the config file.
func envFilePath(configFile string) string {
	return filepath.Join(filepath.Dir(configFile), ".env")
}

// InitDefaults initialises configuration state by assigning hard defaults to the defaults.
// It also propagates selected configuration into dependent subsystems such
// as logging and service status channels.
//
// It returns an error describing every invalid ARGUS_* environment variable.
func (c *Config) InitDefaults() error {
	defaultsErr := c.HardDefaults.Default()
	c.Defaults.SetDefaults(&c.HardDefaults)

	// Settings.
	settingsErr := c.Settings.Default()

	// Save Channel.
	c.HardDefaults.Service.Status.SaveChannel = c.SaveChannel

	// Log.
	logx.SetTimestamps(*c.Settings.LogTimestamps())
	logx.SetLevel(c.Settings.LogLevel())

	if err := errors.Join(defaultsErr, settingsErr); err != nil {
		return fmt.Errorf("one or more 'ARGUS_' environment variables are invalid: %w", err)
	}
	return nil
}
