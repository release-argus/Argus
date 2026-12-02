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

// ParseVersion returns the version in text, extracted with regex and template when regex is set
// and verified as semantic when the options require it, logging any failure. source identifies
// text in the error when text is blank.
func (l *Lookup) ParseVersion(
	text, source, regex, template string,
	logFrom logx.LogFrom,
) (string, error) {
	if strings.TrimSpace(text) == "" {
		err := fmt.Errorf("no version found in %q", source)
		logx.Warn(err, logFrom, true)
		return "", err
	}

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

// extractVersion returns the first match of regex in text, formatted with template.
func extractVersion(text, regex, template string) (string, error) {
	match := regexp.MustCompile(regex).FindStringSubmatch(text)
	quotedRegex := util.TruncateMessage(regex, util.MaxQuotedLength)
	quotedText := util.TruncateMessage(text, util.MaxQuotedLength)
	if match == nil {
		return "", fmt.Errorf("regex %q didn't return any matches on %q", quotedRegex, quotedText)
	}

	version, err := util.RegexTemplateWithLimit(match, template, MaxVersionLength)
	if err != nil {
		return "", fmt.Errorf(
			"regex %q returned a version over the %d-byte limit on %q",
			quotedRegex, MaxVersionLength, quotedText,
		)
	}
	if strings.TrimSpace(version) == "" {
		return "", fmt.Errorf("regex %q returned an empty version on %q", quotedRegex, quotedText)
	}
	return version, nil
}
