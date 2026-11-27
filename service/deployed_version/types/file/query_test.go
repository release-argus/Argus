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

//go:build unit

package file

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/prometheus/client_golang/prometheus/testutil"

	"github.com/release-argus/Argus/config/decode"
	"github.com/release-argus/Argus/internal/logx"
	"github.com/release-argus/Argus/internal/test"
	"github.com/release-argus/Argus/service/deployed_version/types/base"
	"github.com/release-argus/Argus/util"
	"github.com/release-argus/Argus/util/errfmt"
	"github.com/release-argus/Argus/web/metric"
)

func TestLookup_Track(t *testing.T) {
	tests := []struct {
		name                                      string
		content                                   string
		missingFile                               bool
		startDeployedVersion, wantDeployedVersion string
		wantAnnounces, wantDatabaseMessages       int
		deleting                                  bool
	}{
		{
			name:                 "get version from file",
			content:              "1.2.3\n",
			wantDeployedVersion:  "1.2.3",
			wantAnnounces:        1,
			wantDatabaseMessages: 1,
		},
		{
			name:                 "unchanged version",
			content:              "1.2.3\n",
			startDeployedVersion: "1.2.3",
			wantDeployedVersion:  "1.2.3",
			wantAnnounces:        0,
			wantDatabaseMessages: 0,
		},
		{
			name:        "missing file",
			missingFile: true,
		},
		{
			name:     "deleting service stops track",
			content:  "1.2.3\n",
			deleting: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// Serial: captures stdout.

			releaseStdout := test.CaptureLog(t, logx.Default())

			lookup := testLookup(t, tc.content)
			if tc.missingFile {
				lookup.Path = filepath.Join(filepath.Dir(lookup.Path), "missing")
			}
			if err := decode.Unmarshal("yaml", []byte("interval: 2s"), lookup.Options); err != nil {
				t.Fatalf("decode.Unmarshal() failed: %v", err)
			}
			lookup.Status.ServiceInfo.ID = t.Name()
			lookup.Status.SetDeployedVersion(tc.startDeployedVersion, "", false)
			if tc.deleting {
				lookup.Status.SetDeleting()
			}
			lookup.InitMetrics(lookup)
			t.Cleanup(func() {
				lookup.Status.SetDeleting()
				lookup.DeleteMetrics(lookup)
			})

			didFinish := make(chan bool, 1)
			go func() {
				lookup.Track()
				didFinish <- true
			}()

			if tc.deleting {
				select {
				case <-didFinish:
				case <-time.After(time.Second):
					t.Fatal("Lookup.Track() didn't return within 1s")
				}
				if got, want := len(lookup.Status.AnnounceChannel), 0; got != want {
					t.Errorf(
						"Status.AnnounceChannel message count mismatch\ngot:  %d\nwant: %d",
						got, want,
					)
				}
				if got, want := len(lookup.Status.DatabaseChannel), 0; got != want {
					t.Errorf(
						"Status.DatabaseChannel message count mismatch\ngot:  %d\nwant: %d",
						got, want,
					)
				}
				return
			}

			serviceID := lookup.GetServiceID()
			queries := func() float64 {
				return testutil.ToFloat64(
					metric.DeployedVersionQueryResultTotal.WithLabelValues(
						serviceID, lookup.GetType(), metric.ActionResultSuccess,
					),
				) + testutil.ToFloat64(
					metric.DeployedVersionQueryResultTotal.WithLabelValues(
						serviceID, lookup.GetType(), metric.ActionResultFail,
					),
				)
			}
			deadline := time.Now().Add(10 * time.Second)
			for queries() == 0 {
				if time.Now().After(deadline) {
					t.Fatal("Lookup.Track() didn't query within 10s")
				}
				time.Sleep(50 * time.Millisecond)
			}
			_ = releaseStdout()

			fails := testutil.ToFloat64(metric.DeployedVersionQueryResultTotal.WithLabelValues(
				serviceID, lookup.GetType(), metric.ActionResultFail,
			))
			if tc.missingFile && fails == 0 {
				t.Error("DeployedVersionQueryResultTotal fail count mismatch\ngot:  0\nwant: NOT 0")
			}
			if !tc.missingFile && fails != 0 {
				t.Errorf(
					"DeployedVersionQueryResultTotal fail count mismatch\ngot:  %v\nwant: 0",
					fails,
				)
			}

			if got := lookup.Status.DeployedVersion(); got != tc.wantDeployedVersion {
				t.Errorf(
					"Status.DeployedVersion() mismatch\ngot:  %q\nwant: %q",
					got, tc.wantDeployedVersion,
				)
			}

			if got := len(lookup.Status.AnnounceChannel); got != tc.wantAnnounces {
				t.Errorf(
					"Status.AnnounceChannel message count mismatch\ngot:  %d\nwant: %d",
					got, tc.wantAnnounces,
				)
				test.LogChannel(t, "Status.AnnounceChannel", lookup.Status.AnnounceChannel)
			}
			if got := len(lookup.Status.DatabaseChannel); got != tc.wantDatabaseMessages {
				t.Errorf(
					"Status.DatabaseChannel message count mismatch\ngot:  %d\nwant: %d",
					got, tc.wantDatabaseMessages,
				)
			}
		})
	}
}

func TestLookup_Query__envVarPath(t *testing.T) {
	tests := []struct {
		name        string
		file        string
		content     string
		wantVersion string
		errRegex    string
	}{
		{
			name:        "expanded to read the file",
			file:        "VERSION",
			content:     "1.2.3\n",
			wantVersion: "1.2.3",
			errRegex:    `^$`,
		},
		{
			name:     "read error gives the path as configured",
			file:     "missing",
			content:  "1.2.3\n",
			errRegex: `^failed to read deployed version from "\$\{ARGUS_TEST_DV_FILE_DIR\}/missing":`,
		},
		{
			name:     "blank file gives the path as configured",
			file:     "VERSION",
			content:  " \n",
			errRegex: `^no version found in "\$\{ARGUS_TEST_DV_FILE_DIR\}/VERSION"$`,
		},
		{
			name:     "over-length version gives the path as configured",
			file:     "VERSION",
			content:  strings.Repeat("1", base.MaxVersionLength+1),
			errRegex: `^version in "\$\{ARGUS_TEST_DV_FILE_DIR\}/VERSION" is over the 1024-byte limit$`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// Serial: sets env vars.

			lookup := testLookup(t, tc.content)
			test.IsolateEnv(t, map[string]string{
				"ARGUS_TEST_DV_FILE_DIR": filepath.Dir(lookup.Path),
			})

			lookup.Path = "${ARGUS_TEST_DV_FILE_DIR}/" + tc.file

			err := lookup.Query(true, logx.LogFrom{})
			e := errfmt.FormatError(err)
			if !util.RegexCheck(tc.errRegex, e) {
				t.Errorf("error mismatch\ngot:  %q\nwant: %q", e, tc.errRegex)
			}
			if got := lookup.Status.DeployedVersion(); got != tc.wantVersion {
				t.Errorf(
					"Status.DeployedVersion() mismatch\ngot:  %q\nwant: %q",
					got, tc.wantVersion,
				)
			}
		})
	}
}

func TestLookup_Query(t *testing.T) {
	outsidePath := filepath.Join(t.TempDir(), "VERSION")
	test.WriteFile(t, outsidePath, "1.2.3")

	tests := []struct {
		name                        string
		content                     string
		previousDeployedVersion     string
		overrides, optionsOverrides string
		softDefaults, hardDefaults  Defaults
		errRegex                    string
		wantVersion                 string
	}{
		{
			name:        "no version/empty",
			content:     "",
			wantVersion: "",
			errRegex:    `^no version found in "[^"]+"$`,
		},
		{
			name:        "no version/whitespace only",
			content:     " \r\n\t",
			wantVersion: "",
			errRegex:    `^no version found in "[^"]+"$`,
		},
		{
			name:                    "version/same",
			content:                 "3.2.1",
			previousDeployedVersion: "3.2.1",
			wantVersion:             "3.2.1",
			errRegex:                `^$`,
		},
		{
			name:                    "version/newer",
			content:                 "1.2.4",
			previousDeployedVersion: "1.2.3",
			wantVersion:             "1.2.4",
			errRegex:                `^$`,
		},
		{
			name:                    "version/older",
			content:                 "1.2.2",
			previousDeployedVersion: "1.2.3",
			wantVersion:             "1.2.2",
			errRegex:                `^$`,
		},
		{
			name:        "file contents trimmed without regex",
			content:     "  1.2.3\n",
			wantVersion: "1.2.3",
			errRegex:    `^$`,
		},
		{
			name:             "no regex/version at the length limit",
			content:          strings.Repeat("1", base.MaxVersionLength) + "\n",
			optionsOverrides: `semantic_versioning: false`,
			wantVersion:      strings.Repeat("1", base.MaxVersionLength),
			errRegex:         `^$`,
		},
		{
			name:             "no regex/version over the length limit",
			content:          strings.Repeat("1", base.MaxVersionLength+1),
			optionsOverrides: `semantic_versioning: false`,
			wantVersion:      "",
			errRegex:         `^version in "[^"]+" is over the 1024-byte limit$`,
		},
		{
			name:             "regex runs on the untrimmed contents",
			content:          "1.2.3\r\n",
			overrides:        `regex: '^(.+)'`,
			optionsOverrides: `semantic_versioning: false`,
			wantVersion:      "1.2.3\r",
			errRegex:         `^$`,
		},
		{
			name:             "semantic versioning/fail on non-semantic version",
			content:          "1_2_3",
			optionsOverrides: `semantic_versioning: true`,
			wantVersion:      "",
			errRegex:         `failed to convert "[^"]+" to a semantic version`,
		},
		{
			name:             "non-semantic versioning/accepted",
			content:          "1_2_3",
			optionsOverrides: `semantic_versioning: false`,
			wantVersion:      "1_2_3",
			errRegex:         `^$`,
		},
		{
			name:        "regex/with capture group",
			content:     `productversion="1.2.3-54321"` + "\n",
			overrides:   `regex: 'productversion="([^"]+)"'`,
			wantVersion: "1.2.3-54321",
			errRegex:    `^$`,
		},
		{
			name:        "regex/without capture group",
			content:     "release 1.2.3-54321",
			overrides:   `regex: '1\.2\.3-[0-9]+'`,
			wantVersion: "1.2.3-54321",
			errRegex:    `^$`,
		},
		{
			name:    "regex/with template",
			content: `productversion="v1-2-3"` + "\n",
			overrides: test.TrimYAML(`
				regex: 'productversion="v([0-9]+)-([0-9]+)-([0-9]+)"'
				regex_template: '$1.$2.$3'
			`),
			wantVersion: "1.2.3",
			errRegex:    `^$`,
		},
		{
			name:         "regex/default with template",
			content:      `productversion="v1-2-3"` + "\n",
			softDefaults: Defaults{Regex: `productversion="v([0-9]+)-([0-9]+)-([0-9]+)"`, RegexTemplate: "$1.$2.$3"},
			wantVersion:  "1.2.3",
			errRegex:     `^$`,
		},
		{
			name:         "regex/default template without any regex is ignored",
			content:      "1.2.3\n",
			softDefaults: Defaults{RegexTemplate: "v$1"},
			wantVersion:  "1.2.3",
			errRegex:     `^$`,
		},
		{
			name:         "regex/hard default used when soft default has no regex",
			content:      `productversion="1.2.3"` + "\n",
			hardDefaults: Defaults{Regex: `productversion="([^"]+)"`},
			wantVersion:  "1.2.3",
			errRegex:     `^$`,
		},
		{
			name:         "regex/service regex overrides the default regex and uses the default template",
			content:      "release 1-2-3\n",
			overrides:    `regex: 'release ([0-9]+)-([0-9]+)-([0-9]+)'`,
			softDefaults: Defaults{Regex: `v([0-9]+)`, RegexTemplate: "$1.$2.$3"},
			wantVersion:  "1.2.3",
			errRegex:     `^$`,
		},
		{
			name:         "regex/default regex that does not match",
			content:      "no version here\n",
			softDefaults: Defaults{Regex: `productversion="([^"]+)"`},
			wantVersion:  "",
			errRegex:     `^regex .* didn't return any matches on .*$`,
		},
		{
			name:        "regex/no match",
			content:     "no version here\n",
			overrides:   `regex: 'productversion="([^"]+)"'`,
			wantVersion: "",
			errRegex:    `^regex .* didn't return any matches on .*$`,
		},
		{
			name:        "regex/empty version",
			content:     `productversion=""` + "\n",
			overrides:   `regex: 'productversion="([^"]*)"'`,
			wantVersion: "",
			errRegex:    `^regex .* returned an empty version on .*$`,
		},
		{
			name:        "file/missing",
			overrides:   "path: " + filepath.Join(allowedDir, "missing", "VERSION"),
			wantVersion: "",
			errRegex: test.TrimYAML(`
				^failed to read deployed version from "[^"]+":
					failed to open file under allowed path:
						(no such file or directory|The system cannot find the (file|path) specified\.)$`,
			),
		},
		{
			name:        "file/outside file_read_paths",
			overrides:   "path: " + outsidePath,
			wantVersion: "",
			errRegex: test.TrimYAML(`
				^failed to read deployed version from "[^"]+":
					file path is outside the configured settings\.data\.file_read_paths$`,
			),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// Serial: captures stdout.

			releaseStdout := test.CaptureLog(t, logx.Default())
			lookup := testLookup(t, tc.content)
			lookup.SetTypeDefaults(&tc.softDefaults, &tc.hardDefaults)
			if err := lookup.ApplyOverrides("yaml", []byte(tc.overrides)); err != nil {
				t.Fatalf("Lookup.ApplyOverrides() failed: %v", err)
			}
			if len(tc.optionsOverrides) != 0 {
				if err := decode.Unmarshal(
					"yaml", []byte(tc.optionsOverrides),
					lookup.Options,
				); err != nil {
					t.Fatalf("decode.Unmarshal() failed: %v", err)
				}
			}
			lookup.Status.SetDeployedVersion(tc.previousDeployedVersion, "", false)

			err := lookup.Query(false, logx.LogFrom{})
			stdout := releaseStdout()
			e := errfmt.FormatError(err)
			if !util.RegexCheck(tc.errRegex, e) {
				t.Fatalf("error mismatch\ngot:  %q\nwant: %q", e, tc.errRegex)
			}
			if err != nil && !strings.Contains(stdout, e) {
				t.Errorf("stdout mismatch\ngot:  %q\nwant: %q", stdout, e)
			}

			if got := lookup.Status.DeployedVersion(); got != tc.wantVersion {
				t.Errorf(
					"Status.DeployedVersion() mismatch\ngot:  %q\nwant: %q",
					got, tc.wantVersion,
				)
			}

			if got, want := len(lookup.Status.AnnounceChannel), 0; got != want {
				t.Errorf(
					"Status.AnnounceChannel message count mismatch\ngot:  %d\nwant: %d",
					got, want,
				)
			}
			if got, want := len(lookup.Status.DatabaseChannel), 0; got != want {
				t.Errorf(
					"Status.DatabaseChannel message count mismatch\ngot:  %d\nwant: %d",
					got, want,
				)
			}
		})
	}
}
