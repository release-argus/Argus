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

// Package filter provides filtering for latest_version queries.
package filter

import (
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/release-argus/Argus/internal/logx"
	forgetypes "github.com/release-argus/Argus/service/latest_version/types/forge/api_type"
	serviceinfo "github.com/release-argus/Argus/service/status/info"
	"github.com/release-argus/Argus/util"
)

// RegexCheckVersion returns an error if version does not match the RegexVersion requirement.
func (r *Require) RegexCheckVersion(
	version string,
	logFrom logx.LogFrom,
) error {
	if r == nil {
		return nil
	}

	// Check the version grabbed satisfies the specified regex (if there is any).
	if r.RegexVersion == "" {
		return nil
	}
	regexMatch := util.RegexCheck(r.RegexVersion, version)
	if !regexMatch {
		err := fmt.Errorf(
			"regex %q not matched on version %q",
			r.RegexVersion, version,
		)
		r.Status.RegexMissVersion()
		logx.Info(err, logFrom, r.Status.RegexMissesVersion() == 1)
		return err
	}

	return nil
}

// regexCheckString reports whether re matches any of the searchArea strings.
func (r *Require) regexCheckString(
	re *regexp.Regexp,
	logFrom logx.LogFrom,
	searchArea ...string,
) bool {
	for _, text := range searchArea {
		regexMatch := re.MatchString(text)
		if logx.IsLevel("DEBUG") {
			logx.Debug(
				fmt.Sprintf(
					"%q RegexContent on %q, match=%t",
					r.RegexContent, text, regexMatch,
				),
				logFrom,
				true,
			)
		}
		if regexMatch {
			return true
		}
	}
	return false
}

// regexCheckContentFail simply returns an error for the RegexCheckContent* functions.
func (r *Require) regexCheckContentFail(version string, logFrom logx.LogFrom) error {
	// Escape all dots in the version.
	regexStr := util.TemplateString(
		r.RegexContent,
		serviceinfo.ServiceInfo{
			LatestVersion: strings.ReplaceAll(version, ".", `\.`),
		},
	)
	r.Status.RegexMissContent()
	err := fmt.Errorf(
		"regex %q not matched on content for version %q",
		regexStr, version,
	)
	logx.Info(err, logFrom, r.Status.RegexMissesContent() == 1)
	return err
}

// RegexCheckContent returns an error if body does not contain a match for RegexContent
// with version templated.
func (r *Require) RegexCheckContent(
	version string,
	body string,
	logFrom logx.LogFrom,
) error {
	if r == nil || r.RegexContent == "" {
		return nil
	}

	re := util.MustCompileRegexWithVersion(r.RegexContent, version)
	if r.regexCheckString(re, logFrom, body) {
		return nil
	}

	return r.regexCheckContentFail(version, logFrom)
}

// RegexCheckContentForge returns the release date from the first forge asset matching RegexContent
// with version templated, or an error if none match.
func (r *Require) RegexCheckContentForge(
	version string,
	assets []forgetypes.Asset,
	logFrom logx.LogFrom,
) (string, error) {
	if r == nil || r.RegexContent == "" {
		return "", nil
	}

	if len(assets) == 0 {
		return "", r.regexCheckContentFail(version, logFrom)
	}

	re := util.MustCompileRegexWithVersion(r.RegexContent, version)
	for _, asset := range assets {
		match := r.regexCheckString(
			re, logFrom,
			asset.Name, asset.BrowserDownloadURL,
		)
		if match {
			releaseDate := asset.CreatedAt
			if _, err := time.Parse(time.RFC3339, releaseDate); err != nil && releaseDate != "" {
				logx.Warn(
					fmt.Errorf(
						"ignoring release date of %q for version %q on %q as it's not in RFC3339 format: %w",
						releaseDate, version, r.Status.ServiceInfo.ID, err,
					),
					logFrom,
					true,
				)
				return "", nil
			}
			// Copy asset date as release date.
			return asset.CreatedAt, nil
		}
	}

	return "", r.regexCheckContentFail(version, logFrom)
}
