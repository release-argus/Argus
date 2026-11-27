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

// Package file provides a local-file deployed-version lookup.
package file

import (
	"fmt"
	"strings"

	"github.com/release-argus/Argus/internal/fileaccess"
	"github.com/release-argus/Argus/internal/logx"
	"github.com/release-argus/Argus/service/deployed_version/types/base"
)

// Track polls the file and updates the deployed version.
func (l *Lookup) Track() {
	base.Track(l)
}

// Query reads the file, recording the result (metrics, DB, announces, logs) only if metrics, and
// returns any error.
func (l *Lookup) Query(metrics bool, logFrom logx.LogFrom) error {
	err := l.query(metrics, logFrom)

	if metrics {
		l.QueryMetrics(l, err)
	}

	return err
}

// query reads the file and updates DeployedVersion if changed.
func (l *Lookup) query(writeToDB bool, logFrom logx.LogFrom) error {
	expandedPath := l.path()
	content, err := fileaccess.Read(expandedPath)
	if err != nil {
		err = fmt.Errorf("failed to read deployed version from %q: %w", l.Path, err)
		logx.Error(err, logFrom, true)
		return err
	}

	regex, regexTemplate := l.effectiveRegex()
	version := string(content)
	if regex == "" {
		version = strings.TrimSpace(version)
		if len(version) > base.MaxVersionLength {
			err = fmt.Errorf(
				"version in %q is over the %d-byte limit",
				l.Path, base.MaxVersionLength,
			)
			logx.Warn(err, logFrom, true)
			return err
		}
	}
	version, err = l.ParseVersion(version, l.Path, regex, regexTemplate, logFrom)
	if err != nil {
		return err //nolint:wrapcheck
	}

	l.HandleNewVersion(version, "", writeToDB, writeToDB, logFrom)
	return nil
}
