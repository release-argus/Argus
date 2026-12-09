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

// Package github provides a github-based lookup type.
package github

import (
	"fmt"
	"strings"

	"github.com/release-argus/Argus/service/latest_version/types/forge"
	"github.com/release-argus/Argus/util"
)

// apiPageSize is the most releases/tags GitHub returns per page; a page costs one request at any size.
const apiPageSize = 100

// GetType returns the type of the receiver.
func (l *Lookup) GetType() string {
	return Type
}

// accessToken resolves the GitHub API access token.
func (l *Lookup) accessToken() string {
	defaults, hardDefaults := util.DerefOrZero(l.typeDefaults), util.DerefOrZero(l.typeHardDefaults)
	return util.FirstNonDefaultWithEnv(
		l.AccessToken,
		defaults.AccessToken,
		hardDefaults.AccessToken,
	)
}

// apiRootOrDefault returns the API root this Lookup queries.
func (l *Lookup) apiRootOrDefault() string {
	return util.ValueOr(l.apiRoot, defaultAPIRoot)
}

// url returns a GitHub API URL for the repository.
func (l *Lookup) url(page int) string {
	rawURL := util.EvalEnvVars(l.URL)
	if strings.Count(rawURL, "/") != 1 {
		return rawURL
	}

	apiTarget := "releases"
	if l.data.TagFallback() {
		apiTarget = "tags"
	}
	base := fmt.Sprintf(
		"%s/repos/%s/%s",
		l.apiRootOrDefault(), forge.EscapedOwnerRepo(rawURL), apiTarget,
	)

	if page > 1 {
		return fmt.Sprintf("%s?page=%d&per_page=%d", base, page, apiPageSize)
	}
	return fmt.Sprintf("%s?per_page=%d", base, apiPageSize)
}

// usePreRelease resolves whether to consider GitHub PreReleases for new versions.
func (l *Lookup) usePreRelease() bool {
	defaults, hardDefaults := util.DerefOrZero(l.typeDefaults), util.DerefOrZero(l.typeHardDefaults)
	return util.DerefOr(
		util.FirstNonDefault(
			l.UsePreRelease,
			defaults.UsePreRelease,
			hardDefaults.UsePreRelease,
		),
		false,
	)
}

// useTagsAPI returns whether the /tags API may be used as a fallback.
//
// Cannot use /tags when filtering on regex_content - tags have no release assets to
// match against.
//
// TODO: Replace the inferred /tags fallback with an explicit releases/tags/any target.
func (l *Lookup) useTagsAPI() bool {
	return l.Require == nil || l.Require.RegexContent == ""
}

// ServiceURL translates possible `owner/repo` URLs, adding the github.com/ prefix.
func (l *Lookup) ServiceURL() string {
	serviceURL := l.URL
	// GitHub service. Get the non-API URL.
	// If "owner/repo" rather than a full path.
	if strings.Count(serviceURL, "/") == 1 {
		serviceURL = "https://github.com/" + serviceURL
	}

	return serviceURL
}

// GetGitHubData returns the GitHub data (For tests).
func (l *Lookup) GetGitHubData() *Data {
	return &l.data
}
