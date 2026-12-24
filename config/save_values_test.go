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

package config

import (
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/release-argus/Argus/internal/logx"
	"github.com/release-argus/Argus/internal/test"
	dvweb "github.com/release-argus/Argus/service/deployed_version/types/web"
	lvweb "github.com/release-argus/Argus/service/latest_version/types/web"
	"github.com/release-argus/Argus/util"
)

func TestConfig_Save__valueRoundTrip(t *testing.T) {
	tests := []struct {
		name  string
		value string
	}{
		{name: "plain", value: "plain"},
		{name: "number", value: "1.10"},
		{name: "bool", value: "true"},
		{name: "null", value: "null"},
		{name: "multi-line", value: "a\nb"},
		{name: "multi-line/line ending in a colon", value: "Changes:\na"},
		{name: "multi-line/line like an empty map", value: "a\nb: {}\nc"},
		{name: "multi-line/blank lines", value: "a\n\n\nb\n"},
		{name: "multi-line/trailing blank lines", value: "a\n\n\n"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// Serial: captures stdout.

			releaseStdout := test.CaptureLog(t, logx.Default())
			t.Cleanup(func() { releaseStdout() })

			file := filepath.Join(t.TempDir(), "config.yml")
			test.WriteFile(t, file, strings.ReplaceAll(test.TrimYAML(`
				defaults:
					notify:
						gotify:
							params:
								title: VALUE
					service:
						latest_version:
							github:
								access_token: VALUE
						dashboard:
							icon: VALUE
				notify:
					root:
						type: gotify
						params:
							title: VALUE
				webhook:
					root:
						type: github
						url: VALUE
						headers:
							- key: X-Test
								value: VALUE
				service:
					first:
						comment: VALUE
						latest_version:
							type: url
							url: https://example.com
							url_commands:
								- type: split
									text: VALUE
							require:
								command: [VALUE, VALUE]
						deployed_version:
							type: url
							url: https://example.com
							basic_auth:
								username: VALUE
						command:
							- [VALUE, last]
						notify:
							svc:
								type: gotify
								url_fields:
									host: example.com
									token: Aod9Cb0zXCeOrnD
								params:
									title: VALUE
						webhook:
							svc:
								type: github
								url: https://example.com
								secret: VALUE
						dashboard:
							tags: [VALUE]
					second:
						comment: VALUE
						latest_version:
							type: github
							url: release-argus/Argus
			`), "VALUE", strconv.Quote(tc.value)))

			cfg := testLoadBasic(t, file)
			assertConfigValues(t, "loaded", cfg, tc.value)

			order := []string{"second", "first"}
			cfg.OrderMu.Lock()
			cfg.Order = order
			cfg.OrderMu.Unlock()
			if saveAndCheckExit(cfg, false) {
				t.Fatal("logx.ExitCodeChannel() message mismatch\ngot:  present\nwant: absent")
			}

			reloaded := testLoadBasic(t, file)
			assertConfigValues(t, "reloaded", reloaded, tc.value)
			if testErr := test.AssertSlicesEqual(t, reloaded.Order, order, "Config.Order"); testErr != nil {
				t.Error(testErr)
			}
		})
	}
}

// assertConfigValues asserts that every string under test in cfg is want.
func assertConfigValues(t *testing.T, step string, cfg *Config, want string) {
	t.Helper()

	first, second := cfg.Service["first"], cfg.Service["second"]
	if first == nil || second == nil {
		t.Fatalf(
			"%s: Config.Service mismatch\ngot:  %q\nwant: [\"first\" \"second\"]",
			step, util.SortedKeys(cfg.Service),
		)
	}
	lv := first.LatestVersion.(*lvweb.Lookup)
	for field, got := range map[string]string{
		"Defaults.Notify.Params":                 cfg.Defaults.Notify["gotify"].Params["title"],
		"Defaults.LatestVersion.GitHub":          cfg.Defaults.Service.LatestVersion.GitHub.AccessToken,
		"Defaults.Dashboard.Icon":                cfg.Defaults.Service.Dashboard.Icon,
		"Notify.Params":                          cfg.Notify["root"].Params["title"],
		"Webhook.URL":                            cfg.Webhook["root"].URL,
		"Webhook.Headers":                        cfg.Webhook["root"].Headers[0].Value,
		"Service.Comment":                        first.Comment,
		"Service.LatestVersion.URLCommands.Text": lv.URLCommands[0].Text,
		"Service.LatestVersion.Require[0]":       lv.Require.Command[0],
		"Service.LatestVersion.Require[1]":       lv.Require.Command[1],
		"Service.DeployedVersionLookup":          first.DeployedVersionLookup.(*dvweb.Lookup).BasicAuth.Username,
		"Service.Command":                        first.Command[0][0],
		"Service.Notify.Params":                  first.Notify["svc"].Params["title"],
		"Service.Webhook.Secret":                 first.Webhook["svc"].Secret,
		"Service.Dashboard.Tags":                 first.Dashboard.Tags[0],
		"Service(second).Comment":                second.Comment,
	} {
		if got != want {
			t.Errorf("%s: Config.%s mismatch\ngot:  %q\nwant: %q", step, field, got, want)
		}
	}
}
