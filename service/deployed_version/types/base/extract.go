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

// Package base provides the base struct for deployed_version lookups.
package base

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/release-argus/Argus/internal/logx"
	"github.com/release-argus/Argus/util"
)

// ParseVersion returns the version from text, extracted with regex and template when regex
// is set (see [extractVersion]), and checked as a semantic version when the receiver's
// options require it. Each failure is logged before it is returned.
func (l *Lookup) ParseVersion(text, regex, template string, logFrom logx.LogFrom) (string, error) {
	version := text
	if regex != "" {
		var err error
		if version, err = extractVersion(text, regex, template); err != nil {
			logx.Warn(err, logFrom, true)
			return "", err
		}
	}

	if !utf8.ValidString(version) {
		err := errors.New("version is not valid UTF-8")
		logx.Warn(err, logFrom, true)
		return "", err
	}

	if l.Options.GetSemanticVersioning() {
		if _, err := l.Options.VerifySemanticVersioning(version, logFrom); err != nil {
			return "", err //nolint:wrapcheck
		}
	}

	return version, nil
}

// extractVersion returns the version from text using regex and template.
//
// The first match of regex is formatted with template (see [util.RegexTemplate]).
// An error is returned if regex doesn't match, or gives a blank version or one over
// [MaxVersionLength].
func extractVersion(text, regex, template string) (string, error) {
	matches := regexp.MustCompile(regex).FindAllStringSubmatch(text, 1)
	if len(matches) == 0 {
		return "", fmt.Errorf(
			"regex %q didn't return any matches on %q",
			regex, util.TruncateMessage(text, util.MaxQuotedLength),
		)
	}

	version, err := util.RegexTemplateWithLimit(matches[0], template, MaxVersionLength)
	if err != nil {
		return "", fmt.Errorf(
			"regex %q returned a version over the %d-byte limit on %q",
			regex, MaxVersionLength, util.TruncateMessage(text, util.MaxQuotedLength),
		)
	}
	if strings.TrimSpace(version) == "" {
		return "", fmt.Errorf(
			"regex %q returned an empty version on %q",
			regex, util.TruncateMessage(text, util.MaxQuotedLength),
		)
	}
	return version, nil
}
