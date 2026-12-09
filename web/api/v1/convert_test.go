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

package v1

import (
	"net/http"
	"testing"
	"time"

	"github.com/release-argus/Argus/command"
	"github.com/release-argus/Argus/config"
	"github.com/release-argus/Argus/config/decode"
	"github.com/release-argus/Argus/internal/test"
	"github.com/release-argus/Argus/notify/shoutrrr"
	shoutrrrtest "github.com/release-argus/Argus/notify/shoutrrr/test"
	shoutrrrtypes "github.com/release-argus/Argus/notify/shoutrrr/types"
	"github.com/release-argus/Argus/service"
	"github.com/release-argus/Argus/service/dashboard"
	deployedver "github.com/release-argus/Argus/service/deployed_version"
	dvtest "github.com/release-argus/Argus/service/deployed_version/test"
	dvbase "github.com/release-argus/Argus/service/deployed_version/types/base"
	dvfile "github.com/release-argus/Argus/service/deployed_version/types/file"
	dvmanual "github.com/release-argus/Argus/service/deployed_version/types/manual"
	dvweb "github.com/release-argus/Argus/service/deployed_version/types/web"
	latestver "github.com/release-argus/Argus/service/latest_version"
	"github.com/release-argus/Argus/service/latest_version/filter"
	"github.com/release-argus/Argus/service/latest_version/filter/docker"
	dockertest "github.com/release-argus/Argus/service/latest_version/filter/docker/test"
	lvtest "github.com/release-argus/Argus/service/latest_version/test"
	lvbase "github.com/release-argus/Argus/service/latest_version/types/base"
	lvforgejo "github.com/release-argus/Argus/service/latest_version/types/forgejo"
	lvgithub "github.com/release-argus/Argus/service/latest_version/types/github"
	lvweb "github.com/release-argus/Argus/service/latest_version/types/web"
	opt "github.com/release-argus/Argus/service/option"
	opttest "github.com/release-argus/Argus/service/option/test"
	"github.com/release-argus/Argus/service/shared"
	"github.com/release-argus/Argus/service/status"
	statustest "github.com/release-argus/Argus/service/status/test"
	svctest "github.com/release-argus/Argus/service/test"
	"github.com/release-argus/Argus/util"
	apitype "github.com/release-argus/Argus/web/api/types"
	"github.com/release-argus/Argus/webhook"
	whtest "github.com/release-argus/Argus/webhook/test"
)

//
// Defaults.
//

func TestConvertAndCensorDefaults(t *testing.T) {
	tests := []struct {
		name  string
		input *config.Defaults
		want  apitype.Defaults
	}{
		{
			name:  "nil",
			input: nil,
			want:  apitype.Defaults{},
		},
		{
			name: "bare",
			input: &config.Defaults{
				Service: service.Defaults{
					Options:               opt.Defaults{},
					LatestVersion:         latestver.Defaults{},
					DeployedVersionLookup: deployedver.Defaults{},
					Dashboard:             dashboard.Defaults{},
				},
			},
			want: apitype.Defaults{
				Service: apitype.ServiceDefaults{
					Options: apitype.ServiceOptions{},
					LatestVersion: apitype.LatestVersionDefaults{
						Common: apitype.LatestVersionCommonDefaults{
							Require: &apitype.LatestVersionRequireDefaults{},
						},
					},
					Command:               apitype.Commands{},
					DeployedVersionLookup: apitype.DeployedVersionLookupDefaults{},
					Dashboard:             apitype.DashboardOptions{},
				},
			},
		},
		{
			name: "service.deployed_version",
			input: &config.Defaults{
				Service: service.Defaults{
					DeployedVersionLookup: deployedver.Defaults{
						Type: "url",
						URL: dvweb.Defaults{
							AllowInvalidCerts: new(true),
							Method:            "GET",
						},
						File: dvfile.Defaults{
							Regex:         "v([0-9.]+)",
							RegexTemplate: "$1",
						},
					},
				},
			},
			want: apitype.Defaults{
				Service: apitype.ServiceDefaults{
					DeployedVersionLookup: apitype.DeployedVersionLookupDefaults{
						Type: "url",
						URL: apitype.DeployedVersionLookupURLDefaults{
							AllowInvalidCerts: new(true),
							Method:            "GET",
						},
						File: apitype.DeployedVersionLookupFileDefaults{
							Regex:         "v([0-9.]+)",
							RegexTemplate: "$1",
						},
					},
				},
			},
		},
		{
			name: "service.dashboard",
			input: &config.Defaults{
				Service: service.Defaults{
					Dashboard: dashboard.Defaults{
						AutoApprove: new(true),
						Icon:        "https://example.com/icon.png",
						IconLinkTo:  "https://example.com",
						WebURL:      "https://example.com/other",
					},
				},
			},
			want: apitype.Defaults{
				Service: apitype.ServiceDefaults{
					Dashboard: apitype.DashboardOptions{
						AutoApprove: new(true),
					},
				},
			},
		},
		{
			name: "service.command",
			input: &config.Defaults{
				Service: service.Defaults{
					Command: command.Commands{
						{"echo", "hello"},
					},
				},
			},
			want: apitype.Defaults{
				Service: apitype.ServiceDefaults{
					Command: apitype.Commands{
						{"echo", "hello"},
					},
				},
			},
		},
		{
			name: "service.notify",
			input: &config.Defaults{
				Service: service.Defaults{
					Notify: map[string]struct{}{
						"foo": {},
						"bar": {},
					},
				},
			},
			want: apitype.Defaults{
				Service: apitype.ServiceDefaults{
					Notify: []string{"bar", "foo"},
				},
			},
		},
		{
			name: "censor notify",
			input: &config.Defaults{
				Notify: shoutrrr.ShoutrrrsDefaults{
					"other": shoutrrr.NewDefaults(
						"join",
						map[string]string{
							"message": "release {{ version }} is available",
						},
						map[string]string{
							"apikey": "censor?",
						},
						map[string]string{
							"devices": "censor this too",
							"icon":    "https://example.com",
						},
					),
				},
			},
			want: apitype.Defaults{
				Notify: apitype.Notifiers{
					"other": {
						Type: "join",
						Options: map[string]string{
							"message": "release {{ version }} is available",
						},
						URLFields: map[string]string{
							"apikey": util.SecretValue,
						},
						Params: map[string]string{
							"devices": util.SecretValue,
							"icon":    "https://example.com",
						},
					},
				},
			},
		},
		{
			name: "censor webhook",
			input: &config.Defaults{
				Webhook: *test.Must(t, func() (*webhook.Defaults, error) {
					return webhook.DecodeDefaults(
						"yaml", []byte(test.TrimYAML(`
							type: github
							url: https://example.com
							secret: censor
						`)),
					)
				}),
			},
			want: apitype.Defaults{
				Webhook: apitype.Webhook{
					Type:   "github",
					URL:    "https://example.com",
					Secret: util.SecretValue,
				},
			},
		},
		{
			name: "censor service.latest_version",
			input: &config.Defaults{
				Service: service.Defaults{
					LatestVersion: latestver.Defaults{
						Type: "github",
						GitHub: lvgithub.Defaults{
							AccessToken: "censor",
						},
						Common: lvbase.Defaults{
							Require: *test.Must(t, func() (*filter.RequireDefaults, error) {
								return filter.DecodeDefaults(
									"yaml", []byte(test.TrimYAML(`
										docker:
											type: hub
											tag: t
											registry:
												ghcr:
													auth:
														username: something
														token: ghp_X
												hub:
													auth:
														username: something
														token: hub_X
												quay:
													auth:
														username: something
														token: quay_X
									`)),
								)
							}),
						},
					},
				},
			},
			want: apitype.Defaults{
				Service: apitype.ServiceDefaults{
					LatestVersion: apitype.LatestVersionDefaults{
						Type: "github",
						GitHub: apitype.LatestVersionGitHubDefaults{
							AccessToken: util.SecretValue,
						},
						Common: apitype.LatestVersionCommonDefaults{
							Require: &apitype.LatestVersionRequireDefaults{
								Docker: apitype.RequireDockerDefaults{
									Type: "hub",
									Tag:  "t",
									Registry: apitype.RequireDockerRegistriesDefaults{
										GHCR: &apitype.RequireDockerRegistryDefaultsToken{
											Token: util.SecretValue,
										},
										Hub: &apitype.RequireDockerCheckRegistryDefaultsTokenWithUsername{
											Username: "something",
											Token:    util.SecretValue,
										},
										Quay: &apitype.RequireDockerRegistryDefaultsToken{
											Token: util.SecretValue,
										},
									},
								},
							},
						},
					},
				},
			},
		},
		{
			name: "censor service.latest_version.forgejo",
			input: &config.Defaults{
				Service: service.Defaults{
					LatestVersion: latestver.Defaults{
						Forgejo: lvforgejo.Defaults{
							Common: lvforgejo.CommonDefaults{UsePreRelease: new(true)},
							Host: map[string]lvforgejo.HostDefaults{
								"codeberg.org": {
									AccessToken: "dummy-codeberg-token",
								},
								"https://git.example.com/forge": {
									AccessToken:       "dummy-internal-token",
									AllowInvalidCerts: new(true),
								},
								"https://forge.example.com": {
									AllowInvalidCerts: new(false),
								},
							},
						},
					},
				},
			},
			want: apitype.Defaults{
				Service: apitype.ServiceDefaults{
					LatestVersion: apitype.LatestVersionDefaults{
						Common: apitype.LatestVersionCommonDefaults{
							Require: &apitype.LatestVersionRequireDefaults{},
						},
						Forgejo: apitype.LatestVersionForgejoDefaults{
							Common: apitype.LatestVersionForgejoCommonDefaults{UsePreRelease: new(true)},
							Host: map[string]apitype.LatestVersionForgejoHostDefaults{
								"codeberg.org": {
									AccessToken: util.SecretValue,
								},
								"https://git.example.com/forge": {
									AccessToken:       util.SecretValue,
									AllowInvalidCerts: new(true),
								},
								"https://forge.example.com": {
									AllowInvalidCerts: new(false),
								},
							},
						},
					},
					Command: apitype.Commands{},
				},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			had := tc.input.String("")

			result := convertAndCensorDefaults(tc.input)

			got := decode.ToYAMLString(result, "")
			want := decode.ToYAMLString(tc.want, "")
			if got != want {
				t.Errorf("Defaults mismatch\ngot:  %q\nwant: %q", got, want)
			}

			if gotInput := tc.input.String(""); gotInput != had {
				t.Errorf("input: Defaults.String() mismatch\ngot:  %q\nwant: %q", gotInput, had)
			}
		})
	}
}

func TestConvertAndCensorDefaults__Default(t *testing.T) {
	defaults := &config.Defaults{}
	if err := defaults.Default(); err != nil {
		t.Fatalf("Defaults.Default() failed: %v", err)
	}
	had := defaults.String("")

	result := convertAndCensorDefaults(defaults)

	got := result.String()
	if got != stringifiedConvertedDefaults {
		t.Fatalf(
			"Defaults.String() mismatch\ngot:  %q\nwant: %q",
			got, stringifiedConvertedDefaults,
		)
	}

	if gotInput := defaults.String(""); gotInput != had {
		t.Fatalf("input: Defaults.String() mismatch\ngot:  %q\nwant: %q", gotInput, had)
	}
}

//
// Service.
//

func TestConvertAndCensorService(t *testing.T) {
	svcCfg := svctest.PlainDefaultsConfig()
	notifyCfg := shoutrrrtest.PlainConfig()
	whCfg := whtest.PlainConfig()

	tests := []struct {
		name  string
		input *service.Service
		want  *apitype.Service
	}{
		{
			name:  "nil",
			input: nil,
			want:  nil,
		},
		{
			name:  "bare",
			input: &service.Service{},
			want: &apitype.Service{
				Options:       apitype.ServiceOptions{},
				LatestVersion: nil,
				Command:       apitype.Commands{},
				Notify:        apitype.Notifiers{},
				Webhook:       apitype.Webhooks{},
				Dashboard:     apitype.DashboardOptions{},
			},
		},
		{
			name: "filled",
			input: test.Must(t, func() (*service.Service, error) {
				svc, err := service.DecodeService(
					"yaml", []byte(test.TrimYAML(`
						name: Something
						comment: Comment on the Service
						options:
							active: false
						latest_version:
							type: github
							access_token: lv_accessToken
							url: `+test.ArgusGitHubRepo+`
						deployed_version:
							type: url
							url: https://example.com
							allow_invalid_certs: true
						notify:
							gotify:
								url_fields:
									host: https://gotify.example.com
									token: AAAAAAAAAAAAAAA
						command:
							- ["echo", "foo"]
						webhook:
							test_wh:
								url: https://example.com
								allow_invalid_certs: true
								secret: foo
						dashboard:
							icon: https://example.com/icon.png
					`)),
					"test",
					svcCfg, notifyCfg, whCfg,
				)
				if err != nil {
					return nil, err
				}
				svcStatus, err := statustest.New(
					"yaml", []byte(test.TrimYAML(`
						approved_version: 2.0.0
						deployed_version: 1.0.0
						deployed_version_timestamp: 2020-01-01T00:00:00Z
						latest_version: 3.0.0
						latest_version_timestamp: 2020-01-02T00:00:00Z
					`)),
				)
				if err != nil {
					return nil, err
				}
				svc.Status = *svcStatus.Copy(true)
				if err, _ := svc.CheckValues(); err != nil {
					return nil, err
				}
				return svc, nil
			}),
			want: &apitype.Service{
				Name:    "Something",
				Comment: "Comment on the Service",
				Options: apitype.ServiceOptions{
					Active: new(false),
				},
				LatestVersion: &apitype.LatestVersion{
					Type:        "github",
					URL:         test.ArgusGitHubRepo,
					AccessToken: util.SecretValue,
				},
				Command: apitype.Commands{
					{"echo", "foo"},
				},
				Notify: apitype.Notifiers{
					"gotify": &apitype.Notify{
						URLFields: map[string]string{
							"host":  "gotify.example.com",
							"token": util.SecretValue,
						},
					},
				},
				Webhook: apitype.Webhooks{
					"test_wh": apitype.Webhook{
						URL:               "https://example.com",
						AllowInvalidCerts: new(true),
						Secret:            util.SecretValue,
					},
				},
				DeployedVersionLookup: &apitype.DeployedVersionLookup{
					Type:              "url",
					URL:               "https://example.com",
					AllowInvalidCerts: new(true),
				},
				Dashboard: apitype.DashboardOptions{
					Icon: "https://example.com/icon.png",
				},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var had string
			if tc.input != nil {
				had = tc.input.String("")
			}

			result := convertAndCensorService(tc.input)

			if got, want := result.String(), tc.want.String(); got != want {
				t.Errorf("Service.String() mismatch\ngot:  %q\nwant: %q", got, want)
			}

			if got := tc.input.String(""); got != had {
				t.Errorf("input: Service.String() mismatch\ngot:  %q\nwant: %q", got, had)
			}
		})
	}
}

//
// Latest Version.
//

func TestConvertAndCensorLatestVersionForgejoHosts(t *testing.T) {
	tests := []struct {
		name  string
		input map[string]lvforgejo.HostDefaults
		want  map[string]apitype.LatestVersionForgejoHostDefaults
	}{
		{
			name:  "empty/nil",
			input: nil,
			want:  nil,
		},
		{
			name:  "empty/no entries",
			input: map[string]lvforgejo.HostDefaults{},
			want:  nil,
		},
		{
			name: "empty/an entry holding nothing",
			input: map[string]lvforgejo.HostDefaults{
				"codeberg.org": {},
			},
			want: map[string]apitype.LatestVersionForgejoHostDefaults{
				"codeberg.org": {},
			},
		},
		{
			name: "url/passed through alongside a censored token",
			input: map[string]lvforgejo.HostDefaults{
				"Codeberg": {
					URL:         "https://codeberg.org",
					AccessToken: "dummy-codeberg-token",
				},
			},
			want: map[string]apitype.LatestVersionForgejoHostDefaults{
				"Codeberg": {
					URL:         "https://codeberg.org",
					AccessToken: util.SecretValue,
				},
			},
		},
		{
			name: "url/passed through on an entry with no token",
			input: map[string]lvforgejo.HostDefaults{
				"Codeberg": {
					URL: "https://codeberg.org",
				},
			},
			want: map[string]apitype.LatestVersionForgejoHostDefaults{
				"Codeberg": {
					URL: "https://codeberg.org",
				},
			},
		},
		{
			name: "censor/an access token is censored",
			input: map[string]lvforgejo.HostDefaults{
				"codeberg.org": {
					AccessToken: "dummy-codeberg-token",
				},
			},
			want: map[string]apitype.LatestVersionForgejoHostDefaults{
				"codeberg.org": {
					AccessToken: util.SecretValue,
				},
			},
		},
		{
			name: "censor/an entry with no token gets no placeholder",
			input: map[string]lvforgejo.HostDefaults{
				"codeberg.org": {
					AllowInvalidCerts: new(true),
				},
			},
			want: map[string]apitype.LatestVersionForgejoHostDefaults{
				"codeberg.org": {
					AllowInvalidCerts: new(true),
				},
			},
		},
		{
			name: "censor/every entry is censored, not just the first",
			input: map[string]lvforgejo.HostDefaults{
				"codeberg.org": {
					AccessToken: "dummy-codeberg-token",
				},
				"https://git.internal.corp": {
					AccessToken: "dummy-internal-token",
				},
				"https://forge.example.com": {
					AccessToken: "dummy-forge-token",
				},
			},
			want: map[string]apitype.LatestVersionForgejoHostDefaults{
				"codeberg.org": {
					AccessToken: util.SecretValue,
				},
				"https://git.internal.corp": {
					AccessToken: util.SecretValue,
				},
				"https://forge.example.com": {
					AccessToken: util.SecretValue,
				},
			},
		},
		{
			name: "certificate trust/allow_invalid_certs=true is passed through",
			input: map[string]lvforgejo.HostDefaults{
				"https://git.internal.corp": {AllowInvalidCerts: new(true)},
			},
			want: map[string]apitype.LatestVersionForgejoHostDefaults{
				"https://git.internal.corp": {
					AllowInvalidCerts: new(true),
				},
			},
		},
		{
			name: "certificate trust/allow_invalid_certs=false is passed through, not dropped",
			input: map[string]lvforgejo.HostDefaults{
				"https://git.internal.corp": {
					AllowInvalidCerts: new(false),
				},
			},
			want: map[string]apitype.LatestVersionForgejoHostDefaults{
				"https://git.internal.corp": {
					// Distinct from unset, which resolves to the next layer.
					AllowInvalidCerts: new(false),
				},
			},
		},
		{
			name: "filled",
			input: map[string]lvforgejo.HostDefaults{
				"https://git.internal.corp/forge": {
					AccessToken:       "dummy-internal-token",
					AllowInvalidCerts: new(true),
				},
			},
			want: map[string]apitype.LatestVersionForgejoHostDefaults{
				"https://git.internal.corp/forge": {
					AccessToken:       util.SecretValue,
					AllowInvalidCerts: new(true),
				},
			},
		},
		{
			name: "host keys/passed through verbatim, not canonicalised",
			input: map[string]lvforgejo.HostDefaults{
				"CODEBERG.org:443/": {
					AccessToken: "dummy-one",
				},
				"http://forge.example.com:8080/Git": {
					AccessToken: "dummy-two",
				},
			},
			want: map[string]apitype.LatestVersionForgejoHostDefaults{
				"CODEBERG.org:443/": {
					AccessToken: util.SecretValue,
				},
				"http://forge.example.com:8080/Git": {
					AccessToken: util.SecretValue,
				},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			had := decode.ToYAMLString(tc.input, "")

			result := convertAndCensorLatestVersionForgejoHosts(tc.input)

			got := decode.ToYAMLString(result, "")
			want := decode.ToYAMLString(tc.want, "")
			if got != want {
				t.Errorf("hosts mismatch\ngot:  %q\nwant: %q", got, want)
			}

			if gotInput := decode.ToYAMLString(tc.input, ""); gotInput != had {
				t.Errorf(
					"input: map[string]HostDefaults mismatch\ngot:  %q\nwant: %q",
					gotInput, had,
				)
			}
		})
	}
}

func TestConvertAndCensorLatestVersionDefaults(t *testing.T) {
	tests := []struct {
		name  string
		input *latestver.Defaults
		want  apitype.LatestVersionDefaults
	}{
		{
			name:  "bare",
			input: &latestver.Defaults{},
			want: apitype.LatestVersionDefaults{
				Common: apitype.LatestVersionCommonDefaults{
					Require: &apitype.LatestVersionRequireDefaults{},
				},
			},
		},
		{
			name: "type/passed through",
			input: &latestver.Defaults{
				Type: "forgejo",
			},
			want: apitype.LatestVersionDefaults{
				Type: "forgejo",
				Common: apitype.LatestVersionCommonDefaults{
					Require: &apitype.LatestVersionRequireDefaults{},
				},
			},
		},
		{
			name: "common/require is carried through",
			input: &latestver.Defaults{
				Common: lvbase.Defaults{
					Require: *test.Must(t, func() (*filter.RequireDefaults, error) {
						return filter.DecodeDefaults(
							"yaml", []byte(test.TrimYAML(`
								docker:
									type: hub
									tag: t
							`)),
						)
					}),
				},
			},
			want: apitype.LatestVersionDefaults{
				Common: apitype.LatestVersionCommonDefaults{
					Require: &apitype.LatestVersionRequireDefaults{
						Docker: apitype.RequireDockerDefaults{
							Type: "hub",
							Tag:  "t",
						},
					},
				},
			},
		},
		{
			name: "forgejo/common is carried through",
			input: &latestver.Defaults{
				Forgejo: lvforgejo.Defaults{
					Common: lvforgejo.CommonDefaults{
						UsePreRelease: new(true),
					},
				},
			},
			want: apitype.LatestVersionDefaults{
				Common: apitype.LatestVersionCommonDefaults{
					Require: &apitype.LatestVersionRequireDefaults{},
				},
				Forgejo: apitype.LatestVersionForgejoDefaults{
					Common: apitype.LatestVersionForgejoCommonDefaults{
						UsePreRelease: new(true),
					},
				},
			},
		},
		{
			name: "forgejo/an instance token is censored, its url is not",
			input: &latestver.Defaults{
				Forgejo: lvforgejo.Defaults{
					Host: map[string]lvforgejo.HostDefaults{
						"Codeberg": {
							URL:               "https://codeberg.org",
							AccessToken:       "dummy-codeberg-token",
							AllowInvalidCerts: new(true),
						},
					},
				},
			},
			want: apitype.LatestVersionDefaults{
				Common: apitype.LatestVersionCommonDefaults{
					Require: &apitype.LatestVersionRequireDefaults{},
				},
				Forgejo: apitype.LatestVersionForgejoDefaults{
					Host: map[string]apitype.LatestVersionForgejoHostDefaults{
						"Codeberg": {
							URL:               "https://codeberg.org",
							AccessToken:       util.SecretValue,
							AllowInvalidCerts: new(true),
						},
					},
				},
			},
		},
		{
			name: "github/an access token is censored",
			input: &latestver.Defaults{
				GitHub: lvgithub.Defaults{
					AccessToken:   "dummy-github-token",
					UsePreRelease: new(false),
				},
			},
			want: apitype.LatestVersionDefaults{
				Common: apitype.LatestVersionCommonDefaults{
					Require: &apitype.LatestVersionRequireDefaults{},
				},
				GitHub: apitype.LatestVersionGitHubDefaults{
					AccessToken:   util.SecretValue,
					UsePreRelease: new(false),
				},
			},
		},
		{
			name: "github/no access token gets no placeholder",
			input: &latestver.Defaults{
				GitHub: lvgithub.Defaults{
					UsePreRelease: new(true),
				},
			},
			want: apitype.LatestVersionDefaults{
				Common: apitype.LatestVersionCommonDefaults{
					Require: &apitype.LatestVersionRequireDefaults{},
				},
				GitHub: apitype.LatestVersionGitHubDefaults{
					UsePreRelease: new(true),
				},
			},
		},
		{
			name: "url/allow_invalid_certs is carried through",
			input: &latestver.Defaults{
				URL: lvweb.Defaults{
					AllowInvalidCerts: new(true),
				},
			},
			want: apitype.LatestVersionDefaults{
				Common: apitype.LatestVersionCommonDefaults{
					Require: &apitype.LatestVersionRequireDefaults{},
				},
				URL: apitype.LatestVersionURLDefaults{
					AllowInvalidCerts: new(true),
				},
			},
		},
		{
			name: "every type at once",
			input: &latestver.Defaults{
				Type: "forgejo",
				Forgejo: lvforgejo.Defaults{
					Common: lvforgejo.CommonDefaults{
						UsePreRelease: new(true),
					},
					Host: map[string]lvforgejo.HostDefaults{
						"Codeberg": {
							URL:         "https://codeberg.org",
							AccessToken: "dummy-codeberg-token",
						},
					},
				},
				GitHub: lvgithub.Defaults{
					AccessToken: "dummy-github-token",
				},
				URL: lvweb.Defaults{
					AllowInvalidCerts: new(false),
				},
			},
			want: apitype.LatestVersionDefaults{
				Type: "forgejo",
				Common: apitype.LatestVersionCommonDefaults{
					Require: &apitype.LatestVersionRequireDefaults{},
				},
				Forgejo: apitype.LatestVersionForgejoDefaults{
					Common: apitype.LatestVersionForgejoCommonDefaults{
						UsePreRelease: new(true),
					},
					Host: map[string]apitype.LatestVersionForgejoHostDefaults{
						"Codeberg": {
							URL:         "https://codeberg.org",
							AccessToken: util.SecretValue,
						},
					},
				},
				GitHub: apitype.LatestVersionGitHubDefaults{
					AccessToken: util.SecretValue,
				},
				URL: apitype.LatestVersionURLDefaults{
					AllowInvalidCerts: new(false),
				},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			had := decode.ToYAMLString(tc.input, "")

			result := convertAndCensorLatestVersionDefaults(tc.input)

			got := decode.ToYAMLString(result, "")
			want := decode.ToYAMLString(tc.want, "")
			if got != want {
				t.Errorf("LatestVersionDefaults mismatch\ngot:  %q\nwant: %q", got, want)
			}

			if gotInput := decode.ToYAMLString(tc.input, ""); gotInput != had {
				t.Errorf("input: Defaults mismatch\ngot:  %q\nwant: %q", gotInput, had)
			}
		})
	}
}

func TestConvertAndCensorLatestVersion(t *testing.T) {
	lvCfg := lvtest.PlainDefaultsConfig()

	tests := []struct {
		name  string
		input latestver.Lookup
		want  *apitype.LatestVersion
	}{
		{
			name:  "nil",
			input: nil,
			want:  nil,
		},
		{
			name:  "forgejo/bare",
			input: &lvforgejo.Lookup{},
			want:  &apitype.LatestVersion{},
		},
		{
			name: "forgejo/filled",
			input: test.Must(t, func() (latestver.Lookup, error) {
				return latestver.Decode(
					"yaml", []byte(test.TrimYAML(`
						type: forgejo
						host: HTTPS://CodeBerg.org
						url: owner/repo
						access_token: dummy-token
						allow_invalid_certs: true
						use_prerelease: true
						url_commands:
							- type: regex
								regex: ([0-9.]+)
						require:
							regex_content: .*
					`)),
					nil,
					nil,
					lvCfg,
				)
			}),
			want: &apitype.LatestVersion{
				Type:              "forgejo",
				Host:              "HTTPS://CodeBerg.org",
				URL:               "owner/repo",
				AccessToken:       util.SecretValue,
				AllowInvalidCerts: new(true),
				UsePreRelease:     new(true),
				URLCommands: apitype.URLCommands{
					{Type: "regex", Regex: `([0-9.]+)`},
				},
				Require: &apitype.LatestVersionRequire{
					RegexContent: ".*",
				},
			},
		},
		{
			name:  "github/bare",
			input: &lvgithub.Lookup{},
			want:  &apitype.LatestVersion{},
		},
		{
			name: "github/filled",
			input: test.Must(t, func() (latestver.Lookup, error) {
				return latestver.Decode(
					"yaml", []byte(test.TrimYAML(`
						type: github
						url: owner/repo
						access_token: not_telling_you
						use_prerelease: false
						url_commands:
							- type: replace
								old: this
								new: withThis
							- type: split
								text: splitThis
								index: 8
							- type: regex
								regex: ([0-9.]+)
						require:
							regex_content: .*
					`)),
					nil,
					nil,
					lvCfg,
				)
			}),
			want: &apitype.LatestVersion{
				Type:          "github",
				URL:           "owner/repo",
				AccessToken:   util.SecretValue,
				UsePreRelease: new(false),
				URLCommands: apitype.URLCommands{
					{Type: "replace", Old: "this", New: "withThis"},
					{Type: "split", Text: "splitThis", Index: new(8)},
					{Type: "regex", Regex: `([0-9.]+)`},
				},
				Require: &apitype.LatestVersionRequire{
					RegexContent: ".*",
				},
			},
		},
		{
			name:  "url/bare",
			input: &lvweb.Lookup{},
			want:  &apitype.LatestVersion{},
		},
		{
			name: "url/filled",
			input: test.Must(t, func() (latestver.Lookup, error) {
				return latestver.Decode(
					"yaml", []byte(test.TrimYAML(`
						type: url
						allow_invalid_certs: true
						url: https://example.com
						headers:
							- key: X-Foo
								value: not_telling_you
						url_commands:
							- type: replace
								old: this
								new: withThis
							- type: split
								text: splitThis
								index: 8
							- type: regex
								regex: ([0-9.]+)
						require:
							docker:
								type: ghcr
								image: test/app
								tag: '{{ version }}'
								auth:
									token: not_telling_you
					`)),
					nil,
					nil,
					lvCfg,
				)
			}),
			want: &apitype.LatestVersion{
				Type:              "url",
				URL:               "https://example.com",
				AllowInvalidCerts: new(true),
				Headers: []apitype.Header{
					{Key: "X-Foo", Value: util.SecretValue},
				},
				URLCommands: apitype.URLCommands{
					{Type: "replace", Old: "this", New: "withThis"},
					{Type: "split", Text: "splitThis", Index: new(8)},
					{Type: "regex", Regex: `([0-9.]+)`},
				},
				Require: &apitype.LatestVersionRequire{
					Docker: &apitype.RequireDocker{
						Type:  "ghcr",
						Image: "test/app",
						Tag:   "{{ version }}",
						Token: util.SecretValue,
					},
				},
			},
		},
		{
			name:  "unknown",
			input: &lvtest.MockLookup{},
			want:  nil,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var had string
			if tc.input != nil {
				had = tc.input.String("")
			}

			result := convertAndCensorLatestVersion(tc.input)

			if got, want := result.String(), tc.want.String(); got != want {
				t.Errorf("LatestVersion.String() mismatch\ngot:  %q\nwant: %q", got, want)
			}

			if tc.input != nil {
				if got := tc.input.String(""); got != had {
					t.Errorf("input: Lookup.String() mismatch\ngot:  %q\nwant: %q", got, had)
				}
			}
		})
	}
}

func TestConvertAndCensorDeployedVersionLookup__envVarType(t *testing.T) {
	// Serial: sets env vars.
	test.IsolateEnv(t, map[string]string{"ARGUS_TEST_DV_TYPE": "url"})
	lookup, err := deployedver.Decode(
		"yaml", []byte("type: ${ARGUS_TEST_DV_TYPE}\nurl: https://example.com"),
		nil, nil,
		dvtest.PlainDefaultsConfig(),
	)
	if err != nil {
		t.Fatalf("deployedver.Decode() failed: %v", err)
	}

	got := convertAndCensorDeployedVersionLookup(lookup)

	if got.Type != "url" {
		t.Errorf("Type mismatch\ngot:  %q\nwant: %q", got.Type, "url")
	}
}

func TestConvertAndCensorDeployedVersionDefaults(t *testing.T) {
	tests := []struct {
		name  string
		input *deployedver.Defaults
		want  apitype.DeployedVersionLookupDefaults
	}{
		{
			name:  "bare",
			input: &deployedver.Defaults{},
			want:  apitype.DeployedVersionLookupDefaults{},
		},
		{
			name:  "type/passed through",
			input: &deployedver.Defaults{Type: "file"},
			want:  apitype.DeployedVersionLookupDefaults{Type: "file"},
		},
		{
			name: "url/carried through",
			input: &deployedver.Defaults{
				URL: dvweb.Defaults{AllowInvalidCerts: new(true), Method: "POST"},
			},
			want: apitype.DeployedVersionLookupDefaults{
				URL: apitype.DeployedVersionLookupURLDefaults{AllowInvalidCerts: new(true), Method: "POST"},
			},
		},
		{
			name: "url/headers censored",
			input: &deployedver.Defaults{
				URL: dvweb.Defaults{Headers: shared.Headers{
					{Key: "X-Token", Value: "secret-token"},
					{Key: "X-Other", Value: "other"},
				}},
			},
			want: apitype.DeployedVersionLookupDefaults{
				URL: apitype.DeployedVersionLookupURLDefaults{Headers: []apitype.Header{
					{Key: "X-Token", Value: util.SecretValue},
					{Key: "X-Other", Value: util.SecretValue},
				}},
			},
		},
		{
			name: "file/carried through",
			input: &deployedver.Defaults{
				File: dvfile.Defaults{Regex: `v([0-9.]+)`, RegexTemplate: "$1"},
			},
			want: apitype.DeployedVersionLookupDefaults{
				File: apitype.DeployedVersionLookupFileDefaults{Regex: `v([0-9.]+)`, RegexTemplate: "$1"},
			},
		},
		{
			name: "deprecated fields are not sent",
			input: &deployedver.Defaults{
				AllowInvalidCertsDeprecated: new(true),
				MethodDeprecated:            "POST",
			},
			want: apitype.DeployedVersionLookupDefaults{},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			had := decode.ToYAMLString(tc.input, "")

			result := convertAndCensorDeployedVersionDefaults(tc.input)

			got := decode.ToYAMLString(result, "")
			want := decode.ToYAMLString(tc.want, "")
			if got != want {
				t.Errorf("DeployedVersionLookupDefaults mismatch\ngot:  %q\nwant: %q", got, want)
			}

			if gotInput := decode.ToYAMLString(tc.input, ""); gotInput != had {
				t.Errorf("input: Defaults mismatch\ngot:  %q\nwant: %q", gotInput, had)
			}
		})
	}
}

func TestConvertAndCensorLatestVersionRequireDefaults(t *testing.T) {
	tests := []struct {
		name  string
		input *filter.RequireDefaults
		want  *apitype.LatestVersionRequireDefaults
	}{
		{
			name:  "nil",
			input: nil,
			want:  nil,
		},
		{
			name:  "bare",
			input: &filter.RequireDefaults{},
			want:  &apitype.LatestVersionRequireDefaults{},
		},
		{
			name: "docker/bare",
			input: &filter.RequireDefaults{
				Docker: docker.Defaults{},
			},
			want: &apitype.LatestVersionRequireDefaults{
				Docker: apitype.RequireDockerDefaults{},
			},
		},
		{
			name: "docker/globals",
			input: test.Must(t, func() (*filter.RequireDefaults, error) {
				return filter.DecodeDefaults(
					"yaml", []byte(test.TrimYAML(`
						docker:
							type: hub
							tag: t
					`)),
				)
			}),
			want: &apitype.LatestVersionRequireDefaults{
				Docker: apitype.RequireDockerDefaults{
					Type: "hub",
					Tag:  "t",
				},
			},
		},
		{
			name: "docker/ghcr",
			input: test.Must(t, func() (*filter.RequireDefaults, error) {
				return filter.DecodeDefaults(
					"yaml", []byte(test.TrimYAML(`
						docker:
							registry:
								ghcr:
									auth:
										username: something
										token: ghp_X
					`)),
				)
			}),
			want: &apitype.LatestVersionRequireDefaults{
				Docker: apitype.RequireDockerDefaults{
					Registry: apitype.RequireDockerRegistriesDefaults{
						GHCR: &apitype.RequireDockerRegistryDefaultsToken{
							Token: util.SecretValue,
						},
					},
				},
			},
		},
		{
			name: "docker/hub",
			input: test.Must(t, func() (*filter.RequireDefaults, error) {
				return filter.DecodeDefaults(
					"yaml", []byte(test.TrimYAML(`
						docker:
							registry:
								hub:
									auth:
										username: something
										token: hub_X
					`)),
				)
			}),
			want: &apitype.LatestVersionRequireDefaults{
				Docker: apitype.RequireDockerDefaults{
					Registry: apitype.RequireDockerRegistriesDefaults{
						Hub: &apitype.RequireDockerCheckRegistryDefaultsTokenWithUsername{
							Username: "something",
							Token:    util.SecretValue,
						},
					},
				},
			},
		},
		{
			name: "docker/quay",
			input: test.Must(t, func() (*filter.RequireDefaults, error) {
				return filter.DecodeDefaults(
					"yaml", []byte(test.TrimYAML(`
						docker:
							registry:
								quay:
									auth:
										username: something
										token: ghp_X
					`)),
				)
			}),
			want: &apitype.LatestVersionRequireDefaults{
				Docker: apitype.RequireDockerDefaults{
					Registry: apitype.RequireDockerRegistriesDefaults{
						Quay: &apitype.RequireDockerRegistryDefaultsToken{
							Token: util.SecretValue,
						},
					},
				},
			},
		},
		{
			name: "filled",
			input: test.Must(t, func() (*filter.RequireDefaults, error) {
				return filter.DecodeDefaults(
					"yaml", []byte(test.TrimYAML(`
						docker:
							type: hub
							tag: t
							registry:
								ghcr:
									auth:
										username: something
										token: ghp_X
								hub:
									auth:
										username: something
										token: hub_X
								quay:
									auth:
										username: something
										token: quay_X
					`)),
				)
			}),
			want: &apitype.LatestVersionRequireDefaults{
				Docker: apitype.RequireDockerDefaults{
					Type: "hub",
					Tag:  "t",
					Registry: apitype.RequireDockerRegistriesDefaults{
						GHCR: &apitype.RequireDockerRegistryDefaultsToken{
							Token: util.SecretValue,
						},
						Hub: &apitype.RequireDockerCheckRegistryDefaultsTokenWithUsername{
							Username: "something",
							Token:    util.SecretValue,
						},
						Quay: &apitype.RequireDockerRegistryDefaultsToken{
							Token: util.SecretValue,
						},
					},
				},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			had := decode.ToYAMLString(tc.input, "")

			result := convertAndCensorLatestVersionRequireDefaults(tc.input)

			if got, want := result.String(), tc.want.String(); got != want {
				t.Errorf(
					"LatestVersionRequireDefaults.String() mismatch\ngot:  %q\nwant: %q",
					got, want,
				)
			}

			if got := decode.ToYAMLString(tc.input, ""); got != had {
				t.Errorf("input: RequireDefaults mismatch\ngot:  %q\nwant: %q", got, had)
			}
		})
	}
}

func TestConvertAndCensorRequireDockerRegistryDefaults(t *testing.T) {
	tests := []struct {
		name  string
		input docker.RegistryDefaults
		want  apitype.RequireDockerRegistryDefaults
	}{
		{
			name:  "docker/ghcr/IsZero",
			input: &docker.GHCRRegistryDefaults{},
			want:  nil,
		},
		{
			name: "docker/ghcr/converted",
			input: &docker.GHCRRegistryDefaults{
				Auth: &docker.GHCRAuthDefaults{
					Token: "ghcr_X",
				},
			},
			want: &apitype.RequireDockerRegistryDefaultsToken{
				Token: util.SecretValue,
			},
		},
		{
			name:  "docker/hub/IsZero",
			input: &docker.HubRegistryDefaults{},
			want:  nil,
		},
		{
			name: "docker/hub/converted",
			input: &docker.HubRegistryDefaults{
				Auth: &docker.HubAuthDefaults{
					Username: "something",
					Token:    "ghcr_X",
				},
			},
			want: &apitype.RequireDockerCheckRegistryDefaultsTokenWithUsername{
				Username: "something",
				Token:    util.SecretValue,
			},
		},
		{
			name:  "docker/quay/IsZero",
			input: &docker.QuayRegistryDefaults{},
			want:  nil,
		},
		{
			name: "docker/quay/converted",
			input: &docker.QuayRegistryDefaults{
				Auth: &docker.QuayAuthDefaults{
					Token: "quay_X",
				},
			},
			want: &apitype.RequireDockerRegistryDefaultsToken{
				Token: util.SecretValue,
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			had := tc.input.String("")

			result := convertAndCensorRequireDockerRegistryDefaults(tc.input)

			got := decode.ToYAMLString(result, "")
			want := decode.ToYAMLString(tc.want, "")
			if got != want {
				t.Errorf("RequireDockerRegistryDefaults mismatch\ngot:  %q\nwant: %q", got, want)
			}

			if gotInput := tc.input.String(""); gotInput != had {
				t.Errorf(
					"input: RegistryDefaults.String() mismatch\ngot:  %q\nwant: %q",
					gotInput, had,
				)
			}
		})
	}
}

func TestConvertAndCensorRequireDockerRegistryDefaults__unknownType(t *testing.T) {
	// Non-zero, so it passes the IsZero guard, but matches no type-switch case.
	input := &dockertest.MockRegistryDefaults{}

	result := convertAndCensorRequireDockerRegistryDefaults(input)

	if result != nil {
		t.Errorf("mismatch\ngot:  %q\nwant: nil", decode.ToYAMLString(result, ""))
	}
}

func TestConvertAndCensorLatestVersionRequire(t *testing.T) {
	configDefaults, _ := plainDefaults()
	defaults := configDefaults.Service.LatestVersion.Common.Require

	tests := []struct {
		name  string
		input *filter.Require
		want  *apitype.LatestVersionRequire
	}{
		{
			name:  "nil",
			input: nil,
			want:  nil,
		},
		{
			name:  "bare",
			input: &filter.Require{},
			want:  &apitype.LatestVersionRequire{},
		},
		{
			name: "docker/bare",
			input: &filter.Require{
				Docker: docker.RegistryMap["hub"](),
			},
			want: &apitype.LatestVersionRequire{
				Docker: &apitype.RequireDocker{},
			},
		},
		{
			name: "docker/ghcr",
			input: test.Must(t, func() (*filter.Require, error) {
				svcStatus, _ := statustest.New("yaml", nil)
				return filter.Decode(
					"yaml", []byte(test.TrimYAML(`
						docker:
							type: ghcr
							image: test/app
							tag: '{{ version }}'
							auth:
								username: something
								token: ghp_X
					`)),
					svcStatus,
					&defaults,
				)
			}),
			want: &apitype.LatestVersionRequire{
				Docker: &apitype.RequireDocker{
					Type:  "ghcr",
					Image: "test/app",
					Tag:   "{{ version }}",
					Token: util.SecretValue,
				},
			},
		},
		{
			name: "docker/hub",
			input: test.Must(t, func() (*filter.Require, error) {
				svcStatus, _ := statustest.New("yaml", nil)
				return filter.Decode(
					"yaml", []byte(test.TrimYAML(`
						docker:
							type: hub
							image: test/app
							tag: '{{ version }}'
							auth:
								username: user
								token: hub_X
					`)),
					svcStatus,
					&defaults,
				)
			}),
			want: &apitype.LatestVersionRequire{
				Docker: &apitype.RequireDocker{
					Type:     "hub",
					Image:    "test/app",
					Tag:      "{{ version }}",
					Username: "user",
					Token:    util.SecretValue,
				},
			},
		},
		{
			name: "docker/quay",
			input: test.Must(t, func() (*filter.Require, error) {
				svcStatus, _ := statustest.New("yaml", nil)
				return filter.Decode(
					"yaml", []byte(test.TrimYAML(`
						docker:
							type: quay
							image: test/app
							tag: '{{ version }}'
							auth:
								username: something
								token: quay_X
					`)),
					svcStatus,
					&defaults,
				)
			}),
			want: &apitype.LatestVersionRequire{
				Docker: &apitype.RequireDocker{
					Type:  "quay",
					Image: "test/app",
					Tag:   "{{ version }}",
					Token: util.SecretValue,
				},
			},
		},
		{
			name: "filled",
			input: &filter.Require{
				Status: status.New(
					nil, nil, nil,
					"2.0.0",
					"1.0.0", time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC).Format(time.RFC3339),
					"3.0.0", time.Date(2020, 1, 2, 0, 0, 0, 0, time.UTC).Format(time.RFC3339),
					time.Date(2020, 1, 3, 0, 0, 0, 0, time.UTC).Format(time.RFC3339),
					&dashboard.Options{},
				),
				RegexContent: ".*",
				RegexVersion: `([0-9.]+)`,
				Command:      command.Command{"echo", "hello"},
				Docker: test.Must(t, func() (docker.Registry, error) {
					req, err := filter.Decode(
						"yaml", []byte(test.TrimYAML(`
							docker:
								type: hub
								image: test/app
								tag: '{{ version }}'
								auth:
									username: something
									token: hub_X
						`)),
						test.Must(t, func() (*status.Status, error) {
							return statustest.New("yaml", nil)
						}),
						&defaults,
					)
					if err != nil {
						return nil, err
					}
					return req.Docker, nil
				}),
			},
			want: &apitype.LatestVersionRequire{
				Command: []string{"echo", "hello"},
				Docker: &apitype.RequireDocker{
					Type:     "hub",
					Image:    "test/app",
					Tag:      "{{ version }}",
					Username: "something",
					Token:    util.SecretValue,
				},
				RegexContent: ".*",
				RegexVersion: `([0-9.]+)`,
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			had := tc.input.String("")

			result := convertAndCensorLatestVersionRequire(tc.input)

			if got, want := result.String(), tc.want.String(); got != want {
				t.Errorf("LatestVersionRequire.String() mismatch\ngot:  %q\nwant: %q", got, want)
			}

			if got := tc.input.String(""); got != had {
				t.Errorf("input: Require.String() mismatch\ngot:  %q\nwant: %q", got, had)
			}
		})
	}
}

func TestConvertURLCommands(t *testing.T) {
	tests := []struct {
		name  string
		input filter.URLCommands
		want  apitype.URLCommands
	}{
		{
			name:  "nil",
			input: nil,
			want:  nil,
		},
		{
			name:  "empty",
			input: filter.URLCommands{},
			want:  nil,
		},
		{
			name: "regex",
			input: filter.URLCommands{
				{Type: "regex", Regex: "[0-9.]+"},
			},
			want: apitype.URLCommands{
				{Type: "regex", Regex: "[0-9.]+"},
			},
		},
		{
			name: "replace",
			input: filter.URLCommands{
				{Type: "replace", Old: "foo", New: "bar"},
			},
			want: apitype.URLCommands{
				{Type: "replace", Old: "foo", New: "bar"},
			},
		},
		{
			name: "split",
			input: filter.URLCommands{
				{Type: "split", Index: new(7)},
			},
			want: apitype.URLCommands{
				{Type: "split", Index: new(7)},
			},
		},
		{
			name: "one of each",
			input: filter.URLCommands{
				{Type: "regex", Regex: "[0-9.]+"},
				{Type: "replace", Old: "foo", New: "bar"},
				{Type: "split", Index: new(7)},
			},
			want: apitype.URLCommands{
				{Type: "regex", Regex: "[0-9.]+"},
				{Type: "replace", Old: "foo", New: "bar"},
				{Type: "split", Index: new(7)},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			had := tc.input.String()

			result := convertURLCommands(tc.input)

			if got, want := result.String(), tc.want.String(); got != want {
				t.Errorf("URLCommands.String() mismatch\ngot:  %q\nwant: %q", got, want)
			}

			if got := tc.input.String(); got != had {
				t.Errorf("input: URLCommands.String() mismatch\ngot:  %q\nwant: %q", got, had)
			}
		})
	}
}

//
// Deployed Version.
//

func TestConvertAndCensorDeployedVersionLookup(t *testing.T) {
	optCfg := opttest.PlainDefaultsConfig()
	dvCfg := dvtest.PlainDefaultsConfig()

	tests := []struct {
		name  string
		input deployedver.Lookup

		want *apitype.DeployedVersionLookup
	}{
		{
			name:  "nil",
			input: nil,
			want:  nil,
		},
		{
			name:  "url/bare",
			input: &dvweb.Lookup{},
			want:  &apitype.DeployedVersionLookup{},
		},
		{
			name:  "file/inherited type stays empty",
			input: &dvfile.Lookup{Path: "/VERSION"},
			want:  &apitype.DeployedVersionLookup{Path: "/VERSION"},
		},
		{
			name: "manual/inherited type stays empty",
			input: &dvmanual.Lookup{
				Lookup: dvbase.Lookup{Status: &status.Status{}},
			},
			want: &apitype.DeployedVersionLookup{},
		},
		{
			name: "url/inherited type stays empty",
			input: test.Must(t, func() (deployedver.Lookup, error) {
				return deployedver.Decode(
					"yaml", []byte(`url: https://example.com`),
					nil,
					nil,
					dvCfg,
				)
			}),
			want: &apitype.DeployedVersionLookup{
				URL: "https://example.com",
			},
		},
		{
			name: "file/lookup",
			input: &dvfile.Lookup{
				Lookup:        dvbase.Lookup{Type: "file"},
				Path:          "/path/to/allowed/files/VERSION",
				Regex:         `productversion="([^"]+)"`,
				RegexTemplate: "v$1",
			},
			want: &apitype.DeployedVersionLookup{
				Type:          "file",
				Path:          "/path/to/allowed/files/VERSION",
				Regex:         `productversion="([^"]+)"`,
				RegexTemplate: "v$1",
			},
		},
		{
			name: "url/minimal",
			input: test.Must(t, func() (deployedver.Lookup, error) {
				return deployedver.Decode(
					"yaml", []byte(test.TrimYAML(`
						type: url
						url: https://example.com
						json: version
					`)),
					nil,
					nil,
					dvCfg,
				)
			}),
			want: &apitype.DeployedVersionLookup{
				Type: "url",
				URL:  "https://example.com",
				JSON: "version",
			},
		},
		{
			name: "url/censor basic_auth.password",
			input: test.Must(t, func() (deployedver.Lookup, error) {
				return deployedver.Decode(
					"yaml", []byte(test.TrimYAML(`
						type: url
						url: https://example.com
						basic_auth:
							username: alan
							password: pass123
					`)),
					nil,
					nil,
					dvCfg,
				)
			}),
			want: &apitype.DeployedVersionLookup{
				Type: "url",
				URL:  "https://example.com",
				BasicAuth: &apitype.BasicAuth{
					Username: "alan",
					Password: util.SecretValue,
				},
			},
		},
		{
			name: "url/censor headers",
			input: test.Must(t, func() (deployedver.Lookup, error) {
				return deployedver.Decode(
					"yaml", []byte(test.TrimYAML(`
						type: url
						url: https://example.com
						headers:
							- key: X-Test-0
								value: `+util.SecretValue+`
							- key: X-Test-1
								value: `+util.SecretValue+`
					`)),
					nil,
					nil,
					dvCfg,
				)
			}),
			want: &apitype.DeployedVersionLookup{
				Type: "url",
				URL:  "https://example.com",
				Headers: []apitype.Header{
					{Key: "X-Test-0", Value: util.SecretValue},
					{Key: "X-Test-1", Value: util.SecretValue},
				},
			},
		},
		{
			name: "url/filled",
			input: test.Must(t, func() (deployedver.Lookup, error) {
				options, err := opt.Decode(
					"yaml", []byte(test.TrimYAML(`
						interval: 10m
						semantic_versioning: true
					`)),
					optCfg,
				)
				if err != nil {
					t.Fatalf("opt.Decode() failed: %v", err)
				}

				return deployedver.Decode(
					"yaml", []byte(test.TrimYAML(`
						type: url
						method: POST
						url: https://release-argus.io
						allow_invalid_certs: true
						target_header: X-Version
						basic_auth:
							username: jim
							password: whoops
						body: body_here
						headers:
							- key: X-Test-0
								value: foo
							- key: X-Test-1
								value: bar
						json: version
						regex: ([0-9]+\.[0-9]+\.[0-9]+)
						regex_template: $1.$2.$3
					`)),
					options,
					&status.Status{},
					dvCfg,
				)
			}),
			want: &apitype.DeployedVersionLookup{
				Type:              "url",
				Method:            http.MethodPost,
				URL:               "https://release-argus.io",
				AllowInvalidCerts: new(true),
				TargetHeader:      "X-Version",
				BasicAuth: &apitype.BasicAuth{
					Username: "jim",
					Password: util.SecretValue,
				},
				Headers: []apitype.Header{
					{Key: "X-Test-0", Value: util.SecretValue},
					{Key: "X-Test-1", Value: util.SecretValue},
				},
				Body:          "body_here",
				JSON:          "version",
				Regex:         `([0-9]+\.[0-9]+\.[0-9]+)`,
				RegexTemplate: "$1.$2.$3",
			},
		},
		{
			name: "manual/filled",
			input: test.Must(t, func() (deployedver.Lookup, error) {
				dvStatus := status.New(
					nil, nil, nil,
					"1.0.0",
					"1.1.0", time.Now().UTC().Format(time.RFC3339),
					"1.2.3", time.Now().Add(time.Minute).UTC().Format(time.RFC3339),
					time.Now().UTC().Add(-time.Minute).Format(time.RFC3339),
					&dashboard.Options{},
				)
				// Status and Options together trigger a Query, which needs the ServiceID.
				dvStatus.ServiceInfo.ID = "manual"
				options, err := opt.Decode("yaml", []byte("semantic_versioning: true"), optCfg)
				if err != nil {
					t.Fatalf("opt.Decode() failed: %v", err)
				}

				return deployedver.Decode(
					"yaml", []byte(`type: manual`),
					options,
					dvStatus,
					dvCfg,
				)
			}),
			want: &apitype.DeployedVersionLookup{
				Type:    "manual",
				Version: "1.1.0",
			},
		},
		{
			name:  "unknown type",
			input: &dvtest.MockLookup{},
			want:  nil,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var had string
			if tc.input != nil {
				had = tc.input.String("")
			}

			result := convertAndCensorDeployedVersionLookup(tc.input)

			if got, want := result.String(), tc.want.String(); got != want {
				t.Errorf("DeployedVersionLookup.String() mismatch\ngot:  %q\nwant: %q", got, want)
			}

			if tc.input != nil {
				if got := tc.input.String(""); got != had {
					t.Errorf("input: Lookup.String() mismatch\ngot:  %q\nwant: %q", got, had)
				}
			}
		})
	}
}

//
// Notify.
//

func TestConvertAndCensorNotifierDefaults(t *testing.T) {
	tests := []struct {
		name  string
		input shoutrrr.ShoutrrrsDefaults
		want  apitype.Notifiers
	}{
		{
			name:  "nil",
			input: nil,
			want:  nil,
		},
		{
			name:  "empty",
			input: shoutrrr.ShoutrrrsDefaults{},
			want:  apitype.Notifiers{},
		},
		{
			name: "one",
			input: shoutrrr.ShoutrrrsDefaults{
				"test": shoutrrr.NewDefaults(
					"discord",
					map[string]string{
						"test": "1",
					},
					map[string]string{
						"test": "2",
					},
					map[string]string{
						"test": "3",
					},
				),
			},
			want: apitype.Notifiers{
				"test": {
					Type: "discord",
					Options: map[string]string{
						"test": "1",
					},
					URLFields: map[string]string{
						"test": util.SecretValue,
					},
					Params: map[string]string{
						"test": util.SecretValue,
					},
				},
			},
		},
		{
			name: "multiple",
			input: shoutrrr.ShoutrrrsDefaults{
				"test": shoutrrr.NewDefaults(
					"discord",
					map[string]string{
						"test": "1",
					},
					map[string]string{
						"test": "2",
					},
					map[string]string{
						"test": "3",
					},
				),
				"other": shoutrrr.NewDefaults(
					"join",
					map[string]string{
						"message": "release {{ version }} is available",
					},
					map[string]string{
						"apikey": "censor?",
					},
					map[string]string{
						"devices": "censor this too",
						"icon":    "https://example.com",
					},
				),
			},
			want: apitype.Notifiers{
				"test": {
					Type: "discord",
					Options: map[string]string{
						"test": "1",
					},
					URLFields: map[string]string{
						"test": util.SecretValue,
					},
					Params: map[string]string{
						"test": util.SecretValue,
					},
				},
				"other": {
					Type: "join",
					Options: map[string]string{
						"message": "release {{ version }} is available",
					},
					URLFields: map[string]string{
						"apikey": util.SecretValue,
					},
					Params: map[string]string{
						"devices": util.SecretValue,
						"icon":    "https://example.com",
					},
				},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			had := tc.input.String("")

			result := convertAndCensorNotifiersDefaults(tc.input)

			if got, want := result.String(), tc.want.String(); got != want {
				t.Errorf("Notifiers.String() mismatch\ngot:  %q\nwant: %q", got, want)
			}

			if got := tc.input.String(""); got != had {
				t.Errorf("input: ShoutrrrsDefaults.String() mismatch\ngot:  %q\nwant: %q", got, had)
			}
		})
	}
}

func TestConvertAndCensorNotifiers(t *testing.T) {
	tests := []struct {
		name  string
		input shoutrrr.Shoutrrrs
		want  apitype.Notifiers
	}{
		{
			name:  "nil",
			input: nil,
			want:  nil,
		},
		{
			name:  "empty",
			input: shoutrrr.Shoutrrrs{},
			want:  nil,
		},
		{
			name: "one",
			input: shoutrrr.Shoutrrrs{
				"test": shoutrrr.New(
					nil,
					"", "discord",
					map[string]string{
						"test": "1",
					},
					map[string]string{
						"altid":    "VALUE",
						"apikey":   "VALUE",
						"botkey":   "VALUE",
						"password": "VALUE",
						"token":    "VALUE",
						"tokena":   "VALUE",
						"tokenb":   "VALUE",
					},
					map[string]string{
						"devices": "VALUE",
					},
					nil, nil, nil,
				),
			},
			want: apitype.Notifiers{
				"test": {
					Type: "discord",
					Options: map[string]string{
						"test": "1",
					},
					URLFields: map[string]string{
						"altid":    util.SecretValue,
						"apikey":   util.SecretValue,
						"botkey":   util.SecretValue,
						"password": util.SecretValue,
						"token":    util.SecretValue,
						"tokena":   util.SecretValue,
						"tokenb":   util.SecretValue,
					},
					Params: map[string]string{
						"devices": util.SecretValue,
					},
				},
			},
		},
		{
			name: "multiple",
			input: shoutrrr.Shoutrrrs{
				"test": shoutrrr.New(
					nil,
					"", "discord",
					map[string]string{
						"test": "1",
					},
					map[string]string{
						"altid":    "VALUE",
						"apikey":   "VALUE",
						"botkey":   "VALUE",
						"password": "VALUE",
						"token":    "VALUE",
						"tokena":   "VALUE",
						"tokenb":   "VALUE",
					},
					map[string]string{
						"devices": "VALUE",
					},
					nil, nil, nil,
				),
				"other": shoutrrr.New(
					nil,
					"", "join",
					map[string]string{
						"message": "release {{ version }} is available",
					},
					map[string]string{
						"apikey": "censor?",
					},
					map[string]string{
						"devices": "censor this too",
						"icon":    "https://example.com",
					},
					nil, nil, nil,
				),
			},
			want: apitype.Notifiers{
				"test": {
					Type: "discord",
					Options: map[string]string{
						"test": "1",
					},
					URLFields: map[string]string{
						"altid":    util.SecretValue,
						"apikey":   util.SecretValue,
						"botkey":   util.SecretValue,
						"password": util.SecretValue,
						"token":    util.SecretValue,
						"tokena":   util.SecretValue,
						"tokenb":   util.SecretValue,
					},
					Params: map[string]string{
						"devices": util.SecretValue,
					},
				},
				"other": {
					Type: "join",
					Options: map[string]string{
						"message": "release {{ version }} is available",
					},
					URLFields: map[string]string{
						"apikey": util.SecretValue,
					},
					Params: map[string]string{
						"devices": util.SecretValue,
						"icon":    "https://example.com",
					},
				},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			had := tc.input.String("")

			result := convertAndCensorNotifiers(tc.input)

			if got, want := result.String(), tc.want.String(); got != want {
				t.Errorf("Notifiers.String() mismatch\ngot:  %q\nwant: %q", got, want)
			}

			if got := tc.input.String(""); got != had {
				t.Errorf("input: Shoutrrrs.String() mismatch\ngot:  %q\nwant: %q", got, had)
			}
		})
	}
}

func TestConvertAndCensorNotifiers__EveryType(t *testing.T) {
	// Every type's safe keys are set, so a key safe only for another type is censored.
	var allURLFields, allParams []string
	for _, safe := range shoutrrrtypes.SafeFieldsByType {
		allURLFields = append(allURLFields, safe.URLFields...)
		allURLFields = append(allURLFields, safe.URLFieldMaps...)
		allParams = append(allParams, safe.Params...)
		allParams = append(allParams, safe.ParamMaps...)
		allParams = append(allParams, util.SortedKeys(safe.ParamJSON)...)
	}
	for _, sType := range util.SortedKeys(shoutrrrtypes.SafeFieldsByType) {
		safe := shoutrrrtypes.SafeFieldsByType[sType]
		t.Run(sType, func(t *testing.T) {
			t.Parallel()

			urlFields, params := map[string]string{}, map[string]string{}
			wantURLFields, wantParams := map[string]string{}, map[string]string{}
			for _, field := range allURLFields {
				urlFields[field] = `{"A":"alpha"}`
				wantURLFields[field] = util.SecretValue
			}
			for _, param := range allParams {
				params[param] = `{"A":"alpha"}`
				wantParams[param] = util.SecretValue
			}
			for _, field := range safe.URLFields {
				wantURLFields[field] = urlFields[field]
			}
			for _, field := range safe.URLFieldMaps {
				wantURLFields[field] = `{"A":"` + util.SecretValue + `"}`
			}
			for _, param := range safe.Params {
				wantParams[param] = params[param]
			}
			for _, param := range safe.ParamMaps {
				wantParams[param] = `{"A":"` + util.SecretValue + `"}`
			}
			for param := range safe.ParamJSON {
				wantParams[param] = `{"A":"` + util.SecretValue + `"}`
			}
			input := shoutrrr.Shoutrrrs{
				"test": shoutrrr.New(nil, "", sType, nil, urlFields, params, nil, nil, nil),
			}

			got := convertAndCensorNotifiers(input)["test"]

			if testErr := test.AssertMapEqual(
				t,
				got.URLFields,
				wantURLFields,
				"Notify.URLFields",
			); testErr != nil {
				t.Error(testErr)
			}
			if testErr := test.AssertMapEqual(
				t,
				got.Params,
				wantParams,
				"Notify.Params",
			); testErr != nil {
				t.Error(testErr)
			}
		})
	}
}

//
// Command.
//

func TestConvertCommands(t *testing.T) {
	tests := []struct {
		name  string
		input command.Commands
		want  apitype.Commands
	}{
		{
			name:  "nil",
			input: nil,
			want:  nil,
		},
		{
			name:  "empty",
			input: command.Commands{},
			want:  nil,
		},
		{
			name: "one",
			input: command.Commands{
				{"ls", "-lah"},
			},
			want: apitype.Commands{
				{"ls", "-lah"},
			},
		},
		{
			name: "two",
			input: command.Commands{
				{"ls", "-lah"},
				{"/bin/bash", "something.sh"},
			},
			want: apitype.Commands{
				{"ls", "-lah"},
				{"/bin/bash", "something.sh"},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			had := decode.ToYAMLString(tc.input, "")

			got := convertCommands(tc.input)

			if testErr := test.AssertSlicesEqualFunc(
				t,
				got,
				tc.want,
				func(a, b apitype.Command) bool { return util.AreSlicesEqual(a, b) },
				"",
			); testErr != nil {
				t.Error(testErr)
			}

			if gotInput := decode.ToYAMLString(tc.input, ""); gotInput != had {
				t.Errorf("input: Commands mismatch\ngot:  %q\nwant: %q", gotInput, had)
			}
		})
	}
}

//
// Webhook.
//

func TestConvertAndCensorWebhooksDefaults(t *testing.T) {
	tests := []struct {
		name  string
		input webhook.WebhooksDefaults
		want  apitype.Webhooks
	}{
		{
			name:  "nil",
			input: nil,
			want:  nil,
		},
		{
			name:  "empty",
			input: webhook.WebhooksDefaults{},
			want:  apitype.Webhooks{},
		},
		{
			name: "one",
			input: webhook.WebhooksDefaults{
				"test": test.Must(t, func() (*webhook.Defaults, error) {
					return webhook.DecodeDefaults(
						"yaml", []byte(test.TrimYAML(`
							headers:
								- key: X-Test
								  value: foo
							secret: censor
							type: github
							url: https://example.com
						`)),
					)
				}),
			},
			want: apitype.Webhooks{
				"test": {
					Type:   "github",
					URL:    "https://example.com",
					Secret: util.SecretValue,
					Headers: []apitype.Header{
						{Key: "X-Test", Value: util.SecretValue},
					},
				},
			},
		},
		{
			name: "multiple",
			input: webhook.WebhooksDefaults{
				"test": test.Must(t, func() (*webhook.Defaults, error) {
					return webhook.DecodeDefaults(
						"yaml", []byte(test.TrimYAML(`
							headers:
								- key: X-Test
								  value: foo
							secret: censor
							type: github
							url: https://example.com
						`)),
					)
				}),
				"other": test.Must(t, func() (*webhook.Defaults, error) {
					return webhook.DecodeDefaults(
						"yaml", []byte(test.TrimYAML(`
							type: gitlab
							url: https://release-argus.io
						`)),
					)
				}),
			},
			want: apitype.Webhooks{
				"test": {
					Type:   "github",
					URL:    "https://example.com",
					Secret: util.SecretValue,
					Headers: []apitype.Header{
						{Key: "X-Test", Value: util.SecretValue},
					},
				},
				"other": {
					Type: "gitlab",
					URL:  "https://release-argus.io",
				},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			had := tc.input.String("")

			result := convertAndCensorWebhooksDefaults(tc.input)

			if got, want := result.String(), tc.want.String(); got != want {
				t.Errorf("Webhooks.String() mismatch\ngot:  %q\nwant: %q", got, want)
			}

			if got := tc.input.String(""); got != had {
				t.Errorf("input: WebhooksDefaults.String() mismatch\ngot:  %q\nwant: %q", got, had)
			}
		})
	}
}

func TestConvertAndCensorWebhookDefaults(t *testing.T) {
	tests := []struct {
		name  string
		input webhook.Defaults
		want  apitype.Webhook
	}{
		{
			name:  "empty",
			input: webhook.Defaults{},
			want:  apitype.Webhook{},
		},
		{
			name: "filled",
			input: *test.Must(t, func() (*webhook.Defaults, error) {
				return webhook.DecodeDefaults(
					"yaml", []byte(test.TrimYAML(`
						allow_invalid_certs: true
						delay: 1s
						desired_status_code: 200
						headers:
							- key: X-Test
								value: foo
						max_tries: 3
						secret: censor
						silent_fails: true
						type: github
						url: https://example.com
					`)),
				)
			}),
			want: apitype.Webhook{
				Type:              "github",
				URL:               "https://example.com",
				AllowInvalidCerts: new(true),
				Secret:            util.SecretValue,
				Headers: []apitype.Header{
					{Key: "X-Test", Value: util.SecretValue},
				},
				DesiredStatusCode: new(uint16(200)),
				Delay:             "1s",
				MaxTries:          new(uint8(3)),
				SilentFails:       new(true),
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			had := tc.input.String("")

			result := convertAndCensorWebhookDefaults(tc.input)

			if got, want := result.String(""), tc.want.String(""); got != want {
				t.Errorf("Webhook.String() mismatch\ngot:  %q\nwant: %q", got, want)
			}

			if got := tc.input.String(""); got != had {
				t.Errorf("input: Defaults.String() mismatch\ngot:  %q\nwant: %q", got, had)
			}
		})
	}
}

func TestConvertAndCensorWebhooks(t *testing.T) {
	tests := []struct {
		name  string
		input webhook.Webhooks
		want  apitype.Webhooks
	}{
		{
			name:  "nil",
			input: nil,
			want:  nil,
		},
		{
			name:  "empty",
			input: webhook.Webhooks{},
			want:  apitype.Webhooks{},
		},
		{
			name: "one",
			input: webhook.Webhooks{
				"test": webhook.New(
					nil,
					webhook.Headers{
						{Key: "X-Test", Value: "foo"},
					},
					"",
					nil, nil,
					"test",
					nil, webhook.Notifiers{}, nil,
					"censor",
					nil,
					"github", "https://example.com",
					nil, nil, nil,
				),
			},
			want: apitype.Webhooks{
				"test": {
					Type:   "github",
					URL:    "https://example.com",
					Secret: util.SecretValue,
					Headers: []apitype.Header{
						{Key: "X-Test", Value: util.SecretValue},
					},
				},
			},
		},
		{
			name: "multiple",
			input: webhook.Webhooks{
				"test": webhook.New(
					nil,
					webhook.Headers{
						{Key: "X-Test", Value: "foo"},
					},
					"", nil, nil,
					"test",
					nil, webhook.Notifiers{}, nil,
					"censor",
					nil,
					"github", "https://example.com",
					nil, nil, nil,
				),
				"other": webhook.New(
					nil, nil, "", nil, nil,
					"other",
					nil, webhook.Notifiers{}, nil,
					"",
					nil,
					"gitlab", "https://release-argus.io",
					nil, nil, nil,
				),
			},
			want: apitype.Webhooks{
				"test": {
					Type:   "github",
					URL:    "https://example.com",
					Secret: util.SecretValue,
					Headers: []apitype.Header{
						{Key: "X-Test", Value: util.SecretValue},
					},
				},
				"other": {
					Type: "gitlab",
					URL:  "https://release-argus.io",
				},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			had := tc.input.String()

			result := convertAndCensorWebhooks(tc.input)

			if got, want := result.String(), tc.want.String(); got != want {
				t.Errorf("Webhooks.String() mismatch\ngot:  %q\nwant: %q", got, want)
			}

			if got := tc.input.String(); got != had {
				t.Errorf("input: Webhooks.String() mismatch\ngot:  %q\nwant: %q", got, had)
			}
		})
	}
}

func TestConvertAndCensorWebhook(t *testing.T) {
	tests := []struct {
		name  string
		input *webhook.Webhook
		want  apitype.Webhook
	}{
		{
			name:  "nil",
			input: nil,
			want:  apitype.Webhook{},
		},
		{
			name:  "empty",
			input: &webhook.Webhook{},
			want:  apitype.Webhook{},
		},
		{
			name: "censor secret",
			input: webhook.New(
				nil, nil,
				"",
				nil, nil,
				"wh",
				nil, webhook.Notifiers{}, nil,
				"shazam",
				nil,
				"", "",
				nil, nil, nil,
			),
			want: apitype.Webhook{
				Secret: util.SecretValue,
			},
		},
		{
			name: "copy and censor headers",
			input: webhook.New(
				nil,
				webhook.Headers{
					{Key: "X-Something", Value: "foo"},
					{Key: "X-Another", Value: "bar"},
				},
				"",
				nil, nil,
				"wh",
				nil, webhook.Notifiers{}, nil,
				"",
				nil,
				"", "",
				nil, nil, nil,
			),
			want: apitype.Webhook{
				Headers: []apitype.Header{
					{Key: "X-Something", Value: util.SecretValue},
					{Key: "X-Another", Value: util.SecretValue},
				},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			had := tc.input.String("")

			result := convertAndCensorWebhook(tc.input)

			if got, want := result.String(""), tc.want.String(""); got != want {
				t.Errorf("Webhook.String() mismatch\ngot:  %q\nwant: %q", got, want)
			}

			if got := tc.input.String(""); got != had {
				t.Errorf("input: Webhook.String() mismatch\ngot:  %q\nwant: %q", got, had)
			}
		})
	}
}

func TestConvertWebhookHeaders(t *testing.T) {
	tests := []struct {
		name  string
		input webhook.Headers
		want  []apitype.Header
	}{
		{
			name:  "nil",
			input: nil,
			want:  nil,
		},
		{
			name:  "empty",
			input: webhook.Headers{},
			want:  nil,
		},
		{
			name: "one header",
			input: webhook.Headers{
				{Key: "X-Test", Value: "foo"},
			},
			want: []apitype.Header{
				{Key: "X-Test", Value: "foo"},
			},
		},
		{
			name: "multiple headers",
			input: webhook.Headers{
				{Key: "X-Test-1", Value: "foo"},
				{Key: "X-Test-2", Value: "bar"},
			},
			want: []apitype.Header{
				{Key: "X-Test-1", Value: "foo"},
				{Key: "X-Test-2", Value: "bar"},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			had := decode.ToYAMLString(tc.input, "")

			got := convertWebhookHeaders(tc.input)

			// Values are copied uncensored.
			if testErr := test.AssertSlicesEqualFunc(
				t,
				got,
				tc.want,
				func(a, b apitype.Header) bool { return a == b },
				"",
			); testErr != nil {
				t.Error(testErr)
			}

			if gotInput := decode.ToYAMLString(tc.input, ""); gotInput != had {
				t.Errorf("input: Headers mismatch\ngot:  %q\nwant: %q", gotInput, had)
			}
		})
	}
}

var stringifiedConvertedDefaults = test.TrimJSON(`{
	"service": {
		"options": {
			"interval": "10m",
			"semantic_versioning": true
		},
		"latest_version": {
			"type": "github",
			"common": {
				"require": {
					"docker": {
						"type": "hub",
						"tag": "{{ version }}"
					}
				}
			},
			"forgejo": {
				"common": {
					"use_prerelease": false
				}
			},
			"github": {
				"use_prerelease": false
			},
			"url": {
				"allow_invalid_certs": false
			}
		},
		"deployed_version": {
			"type": "url",
			"url": {
				"allow_invalid_certs": false,
				"method": "GET"
			}
		},
		"dashboard": {
			"auto_approve": false
		}
	},
	"notify": {
		"bark": {
			"type": "bark",
			"options": {
				"delay": "0s",
				"max_tries": "3",
				"message": "{{ service_name | default:service_id }} - {{ version }} released"
			},
			"url_fields": {
				"port": "443"
			},
			"params": {
				"title": "Argus"
			}
		},
		"discord": {
			"type": "discord",
			"options": {
				"delay": "0s",
				"max_tries": "3",
				"message": "{{ service_name | default:service_id }} - {{ version }} released"
			},
			"params": {
				"splitlines": "yes",
				"username": "Argus"
			}
		},
		"generic": {
			"type": "generic",
			"options": {
				"delay": "0s",
				"max_tries": "3",
				"message": "{{ service_name | default:service_id }} - {{ version }} released"
			},
			"params": {
				"contenttype": "application/json",
				"disabletls": "no",
				"messagekey": "message",
				"method": "POST",
				"titlekey": "title"
			}
		},
		"googlechat": {
			"type": "googlechat",
			"options": {
				"delay": "0s",
				"max_tries": "3",
				"message": "{{ service_name | default:service_id }} - {{ version }} released"
			}
		},
		"gotify": {
			"type": "gotify",
			"options": {
				"delay": "0s",
				"max_tries": "3",
				"message": "{{ service_name | default:service_id }} - {{ version }} released"
			},
			"url_fields": {
				"port": "443"
			},
			"params": {
				"disabletls": "no",
				"priority": "0",
				"skiptlsverify": "no",
				"title": "Argus",
				"useheader": "yes"
			}
		},
		"homeassistant": {
			"type": "homeassistant",
			"options": {
				"delay": "0s",
				"max_tries": "3",
				"message": "{{ service_name | default:service_id }} - {{ version }} released"
			},
			"params": {
				"disabletls": "no",
				"skiptlsverify": "no",
				"title": "Argus"
			}
		},
		"ifttt": {
			"type": "ifttt",
			"options": {
				"delay": "0s",
				"max_tries": "3",
				"message": "{{ service_name | default:service_id }} - {{ version }} released"
			},
			"params": {
				"messagevalue": "2",
				"titlevalue": "0"
			}
		},
		"join": {
			"type": "join",
			"options": {
				"delay": "0s",
				"max_tries": "3",
				"message": "{{ service_name | default:service_id }} - {{ version }} released"
			}
		},
		"lark": {
			"type": "lark",
			"options": {
				"delay": "0s",
				"max_tries": "3",
				"message": "{{ service_name | default:service_id }} - {{ version }} released"
			},
			"url_fields": {
				"host": "open.larksuite.com"
			}
		},
		"matrix": {
			"type": "matrix",
			"options": {
				"delay": "0s",
				"max_tries": "3",
				"message": "{{ service_name | default:service_id }} - {{ version }} released"
			},
			"url_fields": {
				"port": "443"
			},
			"params": {
				"disabletls": "no"
			}
		},
		"mattermost": {
			"type": "mattermost",
			"options": {
				"delay": "0s",
				"max_tries": "3",
				"message": "<{{ service_url }}|{{ service_name | default:service_id }}> - {{ version }} released{% if web_url %} (<{{ web_url }}|changelog>){% endif %}"
			},
			"url_fields": {
				"port": "443",
				"username": "Argus"
			},
			"params": {
				"disabletls": "no"
			}
		},
		"mqtt": {
			"type": "mqtt",
			"options": {
				"delay": "0s",
				"max_tries": "3",
				"message": "{{ service_name | default:service_id }} - {{ version }} released"
			},
			"params": {
				"cleansession": "yes",
				"disabletls": "no"
			}
		},
		"notifiarr": {
			"type": "notifiarr",
			"options": {
				"delay": "0s",
				"max_tries": "3",
				"message": "{{ service_name | default:service_id }} - {{ version }} released"
			}
		},
		"ntfy": {
			"type": "ntfy",
			"options": {
				"delay": "0s",
				"max_tries": "3",
				"message": "{{ service_name | default:service_id }} - {{ version }} released"
			},
			"url_fields": {
				"host": "ntfy.sh"
			},
			"params": {
				"cache": "yes",
				"firebase": "yes",
				"skiptlsverify": "no",
				"title": "Argus"
			}
		},
		"opsgenie": {
			"type": "opsgenie",
			"options": {
				"delay": "0s",
				"max_tries": "3",
				"message": "{{ service_name | default:service_id }} - {{ version }} released"
			}
		},
		"pagerduty": {
			"type": "pagerduty",
			"options": {
				"delay": "0s",
				"max_tries": "3",
				"message": "{{ service_name | default:service_id }} - {{ version }} released"
			}
		},
		"pushbullet": {
			"type": "pushbullet",
			"options": {
				"delay": "0s",
				"max_tries": "3",
				"message": "{{ service_name | default:service_id }} - {{ version }} released"
			},
			"params": {
				"title": "Argus"
			}
		},
		"pushover": {
			"type": "pushover",
			"options": {
				"delay": "0s",
				"max_tries": "3",
				"message": "{{ service_name | default:service_id }} - {{ version }} released"
			}
		},
		"rocketchat": {
			"type": "rocketchat",
			"options": {
				"delay": "0s",
				"max_tries": "3",
				"message": "{{ service_name | default:service_id }} - {{ version }} released"
			},
			"url_fields": {
				"port": "443"
			}
		},
		"shoutrrr": {
			"type": "shoutrrr",
			"options": {
				"delay": "0s",
				"max_tries": "3",
				"message": "{{ service_name | default:service_id }} - {{ version }} released"
			}
		},
		"signal": {
			"type": "signal",
			"options": {
				"delay": "0s",
				"max_tries": "3",
				"message": "{{ service_name | default:service_id }} - {{ version }} released"
			},
			"params": {
				"notifyself": "yes"
			}
		},
		"signalgrid": {
			"type": "signalgrid",
			"options": {
				"delay": "0s",
				"max_tries": "3",
				"message": "{{ service_name | default:service_id }} - {{ version }} released"
			}
		},
		"slack": {
			"type": "slack",
			"options": {
				"delay": "0s",
				"max_tries": "3",
				"message": "{{ service_name | default:service_id }} - {{ version }} released"
			},
			"params": {
				"botname": "Argus"
			}
		},
		"smtp": {
			"type": "smtp",
			"options": {
				"delay": "0s",
				"max_tries": "3",
				"message": "{{ service_name | default:service_id }} - {{ version }} released"
			},
			"params": {
				"requirestarttls": "no",
				"skiptlsverify": "no",
				"usehtml": "no",
				"usestarttls": "yes"
			}
		},
		"teams": {
			"type": "teams",
			"options": {
				"delay": "0s",
				"max_tries": "3",
				"message": "{{ service_name | default:service_id }} - {{ version }} released"
			}
		},
		"telegram": {
			"type": "telegram",
			"options": {
				"delay": "0s",
				"max_tries": "3",
				"message": "{{ service_name | default:service_id }} - {{ version }} released"
			},
			"params": {
				"notification": "yes",
				"preview": "yes"
			}
		},
		"twilio": {
			"type": "twilio",
			"options": {
				"delay": "0s",
				"max_tries": "3",
				"message": "{{ service_name | default:service_id }} - {{ version }} released"
			}
		},
		"wecom": {
			"type": "wecom",
			"options": {
				"delay": "0s",
				"max_tries": "3",
				"message": "{{ service_name | default:service_id }} - {{ version }} released"
			}
		},
		"xmpp": {
			"type": "xmpp",
			"options": {
				"delay": "0s",
				"max_tries": "3",
				"message": "{{ service_name | default:service_id }} - {{ version }} released"
			}
		},
		"zulip": {
			"type": "zulip",
			"options": {
				"delay": "0s",
				"max_tries": "3",
				"message": "{{ service_name | default:service_id }} - {{ version }} released"
			}
		}
	},
	"webhook": {
		"type": "github",
		"allow_invalid_certs": false,
		"desired_status_code": 0,
		"delay": "0s",
		"max_tries": 3,
		"silent_fails": false
	}
}`)
