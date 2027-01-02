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

// Package web provides a web-based lookup type.
package web

import (
	"errors"
	"fmt"
	"net/http"
	"sort"
	"strings"

	"github.com/Masterminds/semver/v3"

	"github.com/release-argus/Argus/internal/httpx"
	"github.com/release-argus/Argus/internal/logx"
	"github.com/release-argus/Argus/util"
)

// Query fetches the URL, recording the result (metrics, DB, announces, logs) only if metrics,
// and returns whether a new version was found.
func (l *Lookup) Query(metrics bool, logFrom logx.LogFrom) (bool, error) {
	isNewVersion, err := l.query(metrics, logFrom)

	if metrics {
		l.QueryMetrics(l, err)
	}

	return isNewVersion, err
}

// query fetches the URL and returns whether a new version was found, updating LatestVersion if so.
func (l *Lookup) query(writeToDB bool, logFrom logx.LogFrom) (bool, error) {
	body, err := l.httpRequest(logFrom)
	if err != nil {
		return false, err
	}

	version, err := l.getVersion(string(body), logFrom)
	if err != nil {
		return false, err
	}

	l.Status.SetLastQueried("")

	// If this version differs (new?).
	if previousVersion := l.Status.LatestVersion(); version != previousVersion {
		return l.HandleNewVersion(version, "", writeToDB, logFrom) //nolint:wrapcheck
	}

	l.HandleNoVersionChange(0, version, writeToDB, logFrom)
	// No version change.
	return false, nil
}

// httpRequest makes a HTTP GET request to the URL and returns the body.
func (l *Lookup) httpRequest(logFrom logx.LogFrom) ([]byte, error) {
	client := httpx.Client
	if l.allowInvalidCerts() {
		client = httpx.InsecureClient
	}

	// Create the request.
	req, err := http.NewRequest(http.MethodGet, l.URL, nil)
	if err != nil {
		err = fmt.Errorf(
			"failed creating http request for %q: %w",
			l.URL, err,
		)
		logx.Error(err, logFrom, true)
		return nil, err
	}

	// Set headers.
	for _, header := range l.Headers {
		req.Header.Set(
			util.EvalEnvVars(header.Key),
			util.EvalEnvVars(header.Value),
		)
	}

	// Send the request.
	resp, err := client.Do(req)
	if err != nil {
		// Don't crash on invalid certs.
		if strings.Contains(err.Error(), "x509") {
			err = errors.New("x509 (certificate invalid)")
			logx.Warn(err, logFrom, true)
			return nil, err
		}
		logx.Error(err, logFrom, true)
		return nil, err
	}

	// Read the response body.
	defer resp.Body.Close()
	body, err := httpx.ReadBody(resp.Body)
	logx.Error(err, logFrom, err != nil)
	return body, err //nolint:wrapcheck
}

// getVersion returns the latest version from `body` that matches the URLCommands, and Regex
// requirements.
func (l *Lookup) getVersion(body string, logFrom logx.LogFrom) (string, error) {
	filteredVersions, err := l.URLCommands.GetVersions(body, logFrom)
	if err != nil {
		err := fmt.Errorf("no releases were found matching the url_commands %w", err)
		logx.Error(err, logFrom, true)
		return "", err
	}
	if len(filteredVersions) == 0 {
		err := errors.New("no releases were found matching the url_commands")
		logx.Error(err, logFrom, true)
		return "", err
	}

	// Sort versions, dropping any that are not semantic, if Semantic Versioning enabled.
	if l.Options.GetSemanticVersioning() {
		semanticVersions := sortVersions(filteredVersions)
		if _, err := l.Options.VerifySemanticVersioning(filteredVersions[0], logFrom); err != nil {
			return "", err //nolint:wrapcheck
		}
		filteredVersions = semanticVersions
	}

	// Check all releases for the one meeting the requirements.
	var firstErr error
	for _, version := range filteredVersions {
		if err := l.versionMeetsRequirements(version, body, logFrom); err == nil {
			return version, nil
		} else if firstErr == nil {
			firstErr = err
		}
	}

	err = fmt.Errorf("no releases were found matching the require fields %w", firstErr)
	logx.Error(err, logFrom, true)
	return "", err
}

// sortVersions sorts versions in place, newest semantic version first, and returns the semantic
// ones. Versions that are not semantic sort last, in lexical order.
func sortVersions(versions []string) []string {
	parsed := make(map[string]*semver.Version, len(versions))
	semanticCount := 0
	for _, v := range versions {
		if _, ok := parsed[v]; !ok {
			parsed[v], _ = semver.NewVersion(v)
		}
		if parsed[v] != nil {
			semanticCount++
		}
	}

	sort.Slice(versions, func(i, j int) bool {
		a, b := versions[i], versions[j]
		return versionSortsBefore(a, b, parsed[a], parsed[b])
	})

	return versions[:semanticCount]
}

// versionSortsBefore orders semantic versions newest first, followed by
// unparseable versions in lexical order.
func versionSortsBefore(a, b string, semverA, semverB *semver.Version) bool {
	switch {
	case semverA == nil && semverB == nil:
		return a < b
	case semverA == nil:
		return false
	case semverB == nil:
		return true
	default:
		return semverA.GreaterThan(semverB)
	}
}

// versionMeetsRequirements returns an error if version does not satisfy all Require filters.
func (l *Lookup) versionMeetsRequirements(version, body string, logFrom logx.LogFrom) error {
	// No `Require` filters.
	if l.Require == nil {
		return nil
	}

	// Check all `Require` filters for this version.
	// ---

	// Version RegEx.
	if err := l.Require.RegexCheckVersion(version, logFrom); err != nil {
		return err //nolint:wrapcheck
	}

	// Content RegEx (on response body).
	if err := l.Require.RegexCheckContent(version, body, logFrom); err != nil {
		return err //nolint:wrapcheck
	}

	// If the Command didn't return successfully.
	if err := l.Require.ExecCommand(version, logFrom); err != nil {
		return err //nolint:wrapcheck
	}

	// If the Docker tag doesn't exist.
	if err := l.Require.DockerTagCheck(version); err != nil {
		logx.Warn(err, logFrom, true)
		return err //nolint:wrapcheck
		// Docker image:tag does exist.
	} else if l.Require.Docker != nil {
		logx.Info(
			fmt.Sprintf(
				`found %s container "%s:%s"`,
				l.Require.Docker.GetType(), l.Require.Docker.GetImage(), l.Require.Docker.GetTagForVersion(version),
			),
			logFrom,
			true,
		)
	}

	return nil
}
