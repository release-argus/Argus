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
	"errors"
	"fmt"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/release-argus/Argus/internal/fileaccess"
	fileaccesstest "github.com/release-argus/Argus/internal/fileaccess/test"
	"github.com/release-argus/Argus/internal/logx"
	"github.com/release-argus/Argus/internal/test"
	"github.com/release-argus/Argus/notify/shoutrrr"
	shoutrrrtest "github.com/release-argus/Argus/notify/shoutrrr/test"
	"github.com/release-argus/Argus/service"
	latestver "github.com/release-argus/Argus/service/latest_version"
	opt "github.com/release-argus/Argus/service/option"
	svctest "github.com/release-argus/Argus/service/test"
	"github.com/release-argus/Argus/util"
	"github.com/release-argus/Argus/webhook"
	whtest "github.com/release-argus/Argus/webhook/test"
)

func testVerify(t *testing.T) *Config {
	t.Helper()

	cfg := &Config{}
	cfg.SaveChannel = make(chan bool, 10)

	cfg.Order = []string{"test"}

	defaults, hardDefaults := plainDefaults()
	cfg.Defaults = *defaults
	if err := cfg.Defaults.Default(); err != nil {
		t.Fatalf("Defaults.Default() failed: %v", err)
	}
	cfg.HardDefaults = *hardDefaults

	cfg.Notify = shoutrrr.ShoutrrrsDefaults{
		"test": shoutrrr.NewDefaults(
			"discord",
			cfg.Defaults.Notify["discord"].Options,
			cfg.Defaults.Notify["discord"].URLFields,
			cfg.Defaults.Notify["discord"].Params,
		),
	}

	cfg.Webhook = webhook.WebhooksDefaults{
		"test": &cfg.Defaults.Webhook,
	}

	serviceID := "test"
	cfg.Service = service.Services{
		serviceID: &service.Service{
			ID: serviceID,
			LatestVersion: test.Must(t, func() (latestver.Lookup, error) {
				return latestver.Decode(
					"yaml", []byte(test.TrimYAML(`
						type: github
						url: owner/repo
					`)),
					nil,
					nil,
					latestver.DefaultsConfig{
						Soft: &cfg.Defaults.Service.LatestVersion,
						Hard: &cfg.HardDefaults.Service.LatestVersion,
					},
				)
			}),
		},
	}

	return cfg
}

func TestConfig_CheckValues(t *testing.T) {
	loadMu.Lock()
	nilUndefinedFlags(t, &Settings{})
	loadMu.Unlock()

	svcCfg := svctest.PlainDefaultsConfig()
	notifyCfg := shoutrrrtest.PlainConfig()
	whCfg := whtest.PlainConfig()
	fileReadPaths := []string{
		filepath.Join(t.TempDir(), "path1"),
		filepath.Join(t.TempDir(), "path2"),
		filepath.Join(t.TempDir(), "longer", "path3"),
	}
	allowedDir := t.TempDir()
	test.WriteFile(t, filepath.Join(allowedDir, "VERSION"), "1.2.3")
	// fileLookupConfig gives a Config with a file deployed_version at path, allowing allowedDir.
	fileLookupConfig := func(path string) *Config {
		cfg := testVerify(t)
		cfg.Settings.Data.FileReadPaths = []string{allowedDir}
		cfg.Service["fileService"] = test.Must(t, func() (*service.Service, error) {
			return service.DecodeService(
				"yaml", []byte(test.TrimYAML(`
					latest_version:
						type: github
						url: `+test.ArgusGitHubRepo+`
					deployed_version:
						type: file
						path: `+path+`
				`)),
				"fileService",
				svcCfg, notifyCfg, whCfg,
			)
		})
		return cfg
	}

	tests := []struct {
		name     string
		cfg      *Config
		errRegex string
		logRegex *string
		ok       bool
		wantSave bool
	}{
		{
			name:     "valid Config",
			cfg:      testVerify(t),
			ok:       true,
			errRegex: `^$`,
		},
		{
			name: "invalid Settings",
			cfg: &Config{
				Settings: Settings{
					Web: WebSettings{
						CertFile: "does_not_exist.pem",
					},
				},
			},
			errRegex: test.TrimYAML(`
				^settings:
					web:
						cert_file: .*does_not_exist.pem.* no such file.*`,
			),
		},
		{
			name: "invalid file_read_paths",
			cfg: &Config{
				Settings: Settings{
					Data: DataSettings{
						FileReadPaths: fileReadPaths,
					},
				},
			},
			errRegex: fmt.Sprintf(
				"^settings:\n  data:\n"+
					"    file_read_paths:\n"+
					"      %s <invalid> \\(failed to resolve path: .*\\)\n"+
					"      %s <invalid> \\(failed to resolve path: .*\\)\n"+
					"      %s <invalid> \\(failed to resolve path: .*\\)\n$",
				regexp.QuoteMeta(fmt.Sprintf("%q", fileReadPaths[0])),
				regexp.QuoteMeta(fmt.Sprintf("%q", fileReadPaths[1])),
				regexp.QuoteMeta(fmt.Sprintf("%q", fileReadPaths[2])),
			),
		},
		{
			name:     "file deployed_version within file_read_paths",
			cfg:      fileLookupConfig(filepath.Join(allowedDir, "VERSION")),
			ok:       true,
			errRegex: `^$`,
		},
		{
			name: "file deployed_version outside file_read_paths",
			cfg:  fileLookupConfig(filepath.Join(t.TempDir(), "VERSION")),
			errRegex: test.TrimYAML(`
				^service:
					fileService:
						deployed_version:
							path: .* \(file path is outside the configured settings\.data\.file_read_paths\)\s*$`,
			),
		},
		{
			name: "invalid data and web settings",
			cfg: &Config{
				Settings: Settings{
					Data: DataSettings{FileReadPaths: fileReadPaths},
					Web:  WebSettings{CertFile: "does_not_exist.pem"},
				},
			},
			errRegex: test.TrimYAML(`
				^settings:
					data:
						file_read_paths:
							".*/path1" .*
							".*/path2" .*
							".*/path3" .*
					web:
						cert_file: .*`,
			),
		},
		{
			name: "invalid Defaults",
			cfg: &Config{
				Defaults: Defaults{
					Service: service.Defaults{
						Options: *test.Must(t, func() (*opt.Defaults, error) {
							return opt.DecodeDefaults("yaml", []byte("interval: 1x"))
						}),
					},
				},
			},
			errRegex: test.TrimYAML(`
				^defaults:
					service:
						options:
							interval: "[^"]+" <invalid>`,
			),
		},
		{
			name: "invalid Notify",
			cfg: &Config{
				Notify: shoutrrr.ShoutrrrsDefaults{
					"test": shoutrrr.NewDefaults(
						"discord",
						map[string]string{
							"delay": "2x",
						},
						nil, nil,
					),
				},
			},
			errRegex: test.TrimYAML(`
				^notify:
					test:
						options:
							delay: "[^"]+" <invalid>`,
			),
		},
		{
			name: "invalid Webhook",
			cfg: &Config{
				Webhook: webhook.WebhooksDefaults{
					"test": test.Must(t, func() (*webhook.Defaults, error) {
						return webhook.DecodeDefaults(
							"yaml", []byte(test.TrimYAML(`
									delay: 10x
									type: github
								`)),
						)
					}),
				},
			},
			errRegex: test.TrimYAML(`
				^webhook:
					test:
						delay: "10x" <invalid>`,
			),
		},
		{
			name: "invalid Service",
			cfg: test.Must(t, func() (*Config, error) {
				var cfg Config
				err := cfg.Decode([]byte(test.TrimYAML(`
					service:
						test:
							options:
								interval: 4x
							latest_version:
								type: github
								url: ` + test.ArgusGitHubRepo + `
				`)))
				return &cfg, err
			}),
			errRegex: test.TrimYAML(`
				^service:
					test:
						options:
							interval: "4x" <invalid>.*`,
			),
		},
		{
			name: "changed/only Defaults is saved",
			cfg: &Config{
				Defaults: Defaults{
					Notify: shoutrrr.ShoutrrrsDefaults{
						"gotify": shoutrrr.NewDefaults(
							"gotify",
							nil,
							map[string]string{"port": ":8080"}, // CheckValues strips the colon.
							nil,
						),
					},
				},
				SaveChannel: make(chan bool, 1),
			},
			ok:       true,
			wantSave: true,
			errRegex: `^$`,
		},
		{
			name: "changed/only Notify is saved",
			cfg: &Config{
				Notify: shoutrrr.ShoutrrrsDefaults{
					"test": shoutrrr.NewDefaults(
						"gotify",
						nil,
						map[string]string{"port": ":8080"}, // CheckValues strips the colon.
						nil,
					),
				},
				SaveChannel: make(chan bool, 1),
			},
			ok:       true,
			wantSave: true,
			errRegex: `^$`,
		},
		{
			name: "changed/only Webhook is saved",
			cfg: &Config{
				Webhook: webhook.WebhooksDefaults{
					"test": test.Must(t, func() (*webhook.Defaults, error) {
						return webhook.DecodeDefaults(
							"yaml", []byte(test.TrimYAML(`
								type: github
								custom_headers:
									foo: bar
							`)),
						)
					}),
				},
				SaveChannel: make(chan bool, 1),
			},
			logRegex: new(`^DEPRECATED: .*webhook.custom_headers.*\s$`),
			ok:       true,
			wantSave: true,
			errRegex: `^$`,
		},
		{
			name: "valid Config that gets changed is saved",
			cfg: test.Must(t, func() (*Config, error) {
				cfg := testVerify(t)

				newService, err := service.DecodeService(
					"yaml", []byte(test.TrimYAML(`
						comment: foo_comment
						latest_version:
							type: github
							url: `+test.ArgusGitHubRepo+`
						webhook:
							"wh":
								type: "github"
								url: "example.com"
								secret: "Argus"
								custom_headers:
									foo: bar
					`)),
					"Test",
					svcCfg, notifyCfg, whCfg,
				)
				if err != nil {
					return nil, err
				}
				cfg.Service["added"] = newService

				return cfg, nil
			}),
			logRegex: new(`^DEPRECATED: .*\s$`),
			ok:       true,
			wantSave: true,
			errRegex: `^$`,
		},
		{
			name: "invalid Config that gets changed is not saved",
			cfg: test.Must(t, func() (*Config, error) {
				cfg := testVerify(t)

				newService := test.Must(t, func() (*service.Service, error) {
					return service.DecodeService(
						"yaml", []byte(test.TrimYAML(`
							comment: foo_comment
							latest_version:
								type: github
								url: `+test.ArgusGitHubRepo+`
							webhook:
								"wh":
									type: "github"
									url: "example.com"
									secret: "Argus"
									custom_headers:
										foo: bar
						`)),
						"Test",
						svcCfg, notifyCfg, whCfg,
					)
				})
				cfg.Service["added"] = newService

				badService := test.Must(t, func() (*service.Service, error) {
					return service.DecodeService(
						"yaml", []byte(test.TrimYAML(`
							comment: foo_comment
							options:
								interval: 10x
							latest_version:
								type: github
								url: `+test.ArgusGitHubRepo+`
							notify:
								"foo":
									type: "generic"
									url_fields:
										host: x
										secret: y
										custom_headers: '{"foo": "bar"}'
									headers:
										foo: bar
							webhook:
								"wh":
									type: "github"
									url: "example.com"
									secret: "Argus"
									custom_headers:
										foo: bar
						`)),
						"bad",
						svcCfg, notifyCfg, whCfg,
					)
				})
				cfg.Service["badService"] = badService

				return cfg, nil
			}),
			errRegex: test.TrimYAML(`
				^service:
					badService:
						options:
							interval: "10x" <invalid>.*\s$`,
			),
			logRegex: new(test.TrimYAML(`
				^DEPRECATED: .*webhook.custom_headers.*
				DEPRECATED: .*notify.generic.url_fields.custom_headers.*
				DEPRECATED: .*webhook.custom_headers.*
				FATAL: Config could not be parsed.*\s$`,
			)),
			ok:       false,
			wantSave: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// Serial: captures stdout and sets the process-wide allowed and protected paths.

			fileaccesstest.SetAllowedPaths(t)
			fileaccesstest.SetProtectedPaths(t)
			releaseLog := test.CaptureLog(t, logx.Default())
			releaseStdout := test.CaptureStdout(t)

			test.AssertCallLog(t, tc.ok, tc.cfg.CheckValues, logx.ExitCodeChannel(), nil, "")

			stdout := releaseStdout()
			lines := strings.Split(stdout, "\n")
			gotLines := len(lines)
			wantLines := strings.Count(tc.errRegex, "\n") + 1
			if gotLines < wantLines {
				t.Fatalf(
					"stdout line count mismatch\ngot:  %d (%q)\nwant: >= %d (%q)",
					gotLines, stdout,
					wantLines, tc.errRegex,
				)
			}

			if !util.RegexCheck(tc.errRegex, stdout) {
				t.Errorf("stdout mismatch\ngot:  %q\nwant: %q", stdout, tc.errRegex)
				return
			}

			logWant := `^FATAL: Config could not be parsed.*\s$`
			if tc.ok {
				logWant = `^$`
			}
			logWant = util.DerefOr(tc.logRegex, logWant)
			logOut := releaseLog()
			if !util.RegexCheck(logWant, logOut) {
				t.Errorf("log mismatch\ngot:  %q\nwant: %q", logOut, logWant)
			}

			saveQueued := len(tc.cfg.SaveChannel) > 0
			if saveQueued != tc.wantSave {
				t.Errorf("save queue mismatch\ngot:  %t\nwant: %t", saveQueued, tc.wantSave)
			}
		})
	}
}

func TestConfig_CheckValues__appliesFileReadPaths(t *testing.T) {
	allowedDir := t.TempDir()

	tests := []struct {
		name        string
		settings    Settings
		ok          bool
		wantAllowed bool
	}{
		{
			name: "from the config",
			settings: Settings{
				SettingsBase: SettingsBase{
					Data: DataSettings{
						FileReadPaths: []string{allowedDir},
					},
				},
			},
			ok:          true,
			wantAllowed: true,
		},
		{
			name: "from the hard defaults (env vars)",
			settings: Settings{
				HardDefaults: SettingsBase{
					Data: DataSettings{
						FileReadPaths: []string{allowedDir},
					},
				},
			},
			ok:          true,
			wantAllowed: true,
		},
		{
			name: "invalid hard defaults",
			settings: Settings{HardDefaults: SettingsBase{
				// MapEnvToStruct (not called here) reports these, so they are neither reported
				// again nor applied.
				Data: DataSettings{
					FileReadPaths: []string{allowedDir, filepath.Join(allowedDir, "missing")},
				}}},
			ok: true,
		},
		{
			name: "another setting invalid",
			settings: Settings{
				SettingsBase: SettingsBase{
					Data: DataSettings{
						FileReadPaths: []string{allowedDir},
					},
					Web: WebSettings{
						CertFile: "does_not_exist.pem",
					},
				},
			},
			ok:          false,
			wantAllowed: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// Serial: captures stdout and sets the process-wide allowed and protected paths.

			fileaccesstest.SetAllowedPaths(t)
			fileaccesstest.SetProtectedPaths(t)
			cfg := Config{Settings: tc.settings}
			releaseLog := test.CaptureLog(t, logx.Default())
			releaseStdout := test.CaptureStdout(t)

			test.AssertCallLog(t, tc.ok, cfg.CheckValues, logx.ExitCodeChannel(), nil, "")
			releaseStdout()
			releaseLog()

			err := fileaccess.CheckPath(filepath.Join(allowedDir, "VERSION"))
			if gotAllowed := err == nil; gotAllowed != tc.wantAllowed {
				t.Errorf(
					"fileaccess.CheckPath() mismatch\ngot:  %t (%v)\nwant: %t",
					gotAllowed, err, tc.wantAllowed,
				)
			}
		})
	}
}

func TestConfig_ProtectedPaths(t *testing.T) {
	root := t.TempDir()
	configFile := filepath.Join(root, "argus", "config.yml")
	envFile := filepath.Join(root, "argus", ".env")
	database := filepath.Join(root, "data", "argus.db")
	hardDefaultDatabase := filepath.Join(root, "data", "hard-default.db")
	certFile := filepath.Join(root, "tls", "cert.pem")
	keyFile := filepath.Join(root, "tls", "key.pem")
	tests := []struct {
		name     string
		file     string
		settings Settings
		want     []string
	}{
		{
			name: "config file and database",
			file: configFile,
			settings: Settings{
				SettingsBase: SettingsBase{Data: DataSettings{DatabaseFile: database}},
			},
			want: []string{
				database,
				database + "-journal",
				database + "-wal",
				database + "-shm",
				configFile,
				envFile,
			},
		},
		{
			name: "no config file",
			settings: Settings{
				SettingsBase: SettingsBase{Data: DataSettings{DatabaseFile: database}},
			},
			want: []string{
				database,
				database + "-journal",
				database + "-wal",
				database + "-shm",
			},
		},
		{
			name: "database from the hard defaults",
			file: configFile,
			settings: Settings{
				HardDefaults: SettingsBase{Data: DataSettings{DatabaseFile: hardDefaultDatabase}},
			},
			want: []string{
				hardDefaultDatabase,
				hardDefaultDatabase + "-journal",
				hardDefaultDatabase + "-wal",
				hardDefaultDatabase + "-shm",
				configFile,
				envFile,
			},
		},
		{
			name: "TLS certificate and key",
			file: configFile,
			settings: Settings{
				SettingsBase: SettingsBase{
					Data: DataSettings{DatabaseFile: database},
					Web:  WebSettings{CertFile: certFile, KeyFile: keyFile},
				},
			},
			want: []string{
				database,
				database + "-journal",
				database + "-wal",
				database + "-shm",
				configFile,
				envFile,
				certFile,
				keyFile,
			},
		},
		{
			name: "TLS key from the flags",
			file: configFile,
			settings: Settings{
				SettingsBase: SettingsBase{Data: DataSettings{DatabaseFile: database}},
				FromFlags:    SettingsBase{Web: WebSettings{KeyFile: keyFile}},
			},
			want: []string{
				database,
				database + "-journal",
				database + "-wal",
				database + "-shm",
				configFile,
				envFile,
				keyFile,
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			cfg := Config{File: tc.file, Settings: tc.settings}

			got := cfg.protectedPaths()

			if !slices.Equal(got, tc.want) {
				t.Errorf("mismatch\ngot:  %q\nwant: %q", got, tc.want)
			}
		})
	}
}

func TestSidecarBase(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlink creation may require elevated privileges")
	}
	tests := []struct {
		name string
		// setup builds the layout under root and returns the database path and the base wanted.
		setup func(t *testing.T, root string) (path, want string)
	}{
		{
			name: "regular file",
			setup: func(t *testing.T, root string) (string, string) {
				path := filepath.Join(root, "argus.db")
				test.WriteFile(t, path, "")
				return path, path
			},
		},
		{
			name: "missing file",
			setup: func(t *testing.T, root string) (string, string) {
				path := filepath.Join(root, "argus.db")
				return path, path
			},
		},
		{
			name: "absolute symlink to a file not yet created",
			setup: func(t *testing.T, root string) (string, string) {
				// root/
				// └── argus.db -> root/vol/real.db  # path; want the missing target
				link, target := filepath.Join(root, "argus.db"), filepath.Join(root, "vol", "real.db")
				symlink(t, target, link)
				return link, target
			},
		},
		{
			name: "relative symlink",
			setup: func(t *testing.T, root string) (string, string) {
				// root/
				// └── data/
				//     └── argus.db -> ../vol/real.db  # path; want root/vol/real.db
				link := filepath.Join(root, "data", "argus.db")
				symlink(t, filepath.Join("..", "vol", "real.db"), link)
				return link, filepath.Join(root, "vol", "real.db")
			},
		},
		{
			name: "chain of symlinks",
			setup: func(t *testing.T, root string) (string, string) {
				// root/
				// ├── data/
				// │   └── argus.db -> ../mid/hop.db   # path
				// └── mid/
				//     └── hop.db -> root/vol/real.db  # want the final target
				link, hop := filepath.Join(root, "data", "argus.db"), filepath.Join(root, "mid", "hop.db")
				target := filepath.Join(root, "vol", "real.db")
				symlink(t, filepath.Join("..", "mid", "hop.db"), link)
				symlink(t, target, hop)
				return link, target
			},
		},
		{
			name: "symlinked parent directory",
			setup: func(t *testing.T, root string) (string, string) {
				// root/
				// ├── data -> vol
				// └── vol/
				//     └── argus.db  # path and want, as root/data/argus.db
				test.WriteFile(t, filepath.Join(mkdir(t, root, "vol"), "argus.db"), "")
				symlink(t, "vol", filepath.Join(root, "data"))
				path := filepath.Join(root, "data", "argus.db")
				return path, path
			},
		},
		{
			name: "relative symlink under a symlinked directory",
			setup: func(t *testing.T, root string) (string, string) {
				// root/
				// ├── alias -> root/a/b
				// └── a/
				//     ├── real.db                     # want, missing
				//     └── b/
				//         └── argus.db -> ../real.db  # path, as root/alias/argus.db
				symlink(t, mkdir(t, root, "a", "b"), filepath.Join(root, "alias"))
				link := filepath.Join(root, "alias", "argus.db")
				symlink(t, filepath.Join("..", "real.db"), link)
				// ".." leaves the directory alias resolves to, not the alias itself.
				return link, filepath.Join(root, "a", "real.db")
			},
		},
		{
			name: "relative symlink through a symlinked directory",
			setup: func(t *testing.T, root string) (string, string) {
				// root/
				// ├── a/
				// │   ├── real.db                      # want, missing
				// │   └── b/
				// └── data/
				//     ├── sub -> root/a/b
				//     └── argus.db -> sub/../real.db  # path
				symlink(t, mkdir(t, root, "a", "b"), filepath.Join(root, "data", "sub"))
				link := filepath.Join(root, "data", "argus.db")
				// Concatenated, as filepath.Join would clean it first.
				sep := string(filepath.Separator)
				symlink(t, "sub"+sep+".."+sep+"real.db", link)
				// ".." leaves the directory sub resolves to, which cleaning the text cannot see.
				return link, filepath.Join(root, "a", "real.db")
			},
		},
		{
			name: "symlink loop",
			setup: func(t *testing.T, root string) (string, string) {
				// root/
				// ├── a.db -> b.db  # path and want
				// └── b.db -> a.db
				a, b := filepath.Join(root, "a.db"), filepath.Join(root, "b.db")
				symlink(t, b, a)
				symlink(t, a, b)
				// An even number of hops ends where it started.
				return a, a
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			path, want := tc.setup(t, resolvedTempDir(t))

			got := sidecarBase(path)

			if got != want {
				t.Errorf("mismatch\ngot:  %q\nwant: %q", got, want)
			}
		})
	}
}

func TestConfig_ProtectedPaths__symlinkedDatabase(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlink creation may require elevated privileges")
	}
	t.Parallel()

	// root/
	// └── data/
	//     └── argus.db -> root/vol/real.db  # database_file; target not yet created
	root := resolvedTempDir(t)
	link, target := filepath.Join(root, "data", "argus.db"), filepath.Join(root, "vol", "real.db")
	symlink(t, target, link)
	cfg := Config{
		Settings: Settings{SettingsBase: SettingsBase{Data: DataSettings{DatabaseFile: link}}},
	}

	got := cfg.protectedPaths()

	// SQLite names its sidecars after the target on Unix, even before it exists, and after the
	// link on Windows.
	want := []string{
		link, link + "-journal", link + "-wal", link + "-shm",
		target, target + "-journal", target + "-wal", target + "-shm",
	}
	if !slices.Equal(got, want) {
		t.Errorf("mismatch\ngot:  %q\nwant: %q", got, want)
	}
}

func TestConfig_CheckValues__protectsOwnFiles(t *testing.T) {
	// Serial: captures stdout and sets the process-wide allowed and protected paths.

	dir := t.TempDir()
	mkdir(t, dir, "data")
	certFile, keyFile := filepath.Join(dir, "cert.pem"), filepath.Join(dir, "key.pem")
	// CheckValues refuses a certificate or key it cannot read.
	test.WriteFile(t, certFile, "secret")
	test.WriteFile(t, keyFile, "secret")
	fileaccesstest.SetAllowedPaths(t)
	fileaccesstest.SetProtectedPaths(t)
	cfg := Config{
		File: filepath.Join(dir, "config.yml"),
		Settings: Settings{
			SettingsBase: SettingsBase{
				Data: DataSettings{
					DatabaseFile:  filepath.Join(dir, "data", "argus.db"),
					FileReadPaths: []string{dir},
				},
				Web: WebSettings{CertFile: certFile, KeyFile: keyFile},
			},
		},
	}
	releaseLog := test.CaptureLog(t, logx.Default())
	releaseStdout := test.CaptureStdout(t)
	test.AssertCallLog(t, true, cfg.CheckValues, logx.ExitCodeChannel(), nil, "")
	releaseStdout()
	releaseLog()

	tests := []struct {
		name    string
		path    string
		want    string
		wantErr error
	}{
		{name: "refused/config file", path: "config.yml", wantErr: fileaccess.ErrProtected},
		{name: "refused/.env", path: ".env", wantErr: fileaccess.ErrProtected},
		{name: "refused/database", path: filepath.Join("data", "argus.db"), wantErr: fileaccess.ErrProtected},
		{name: "refused/database/journal", path: filepath.Join("data", "argus.db-journal"), wantErr: fileaccess.ErrProtected},
		{name: "refused/database/WAL", path: filepath.Join("data", "argus.db-wal"), wantErr: fileaccess.ErrProtected},
		{name: "refused/database/shared memory", path: filepath.Join("data", "argus.db-shm"), wantErr: fileaccess.ErrProtected},
		{name: "refused/TLS certificate", path: "cert.pem", wantErr: fileaccess.ErrProtected},
		{name: "refused/TLS key", path: "key.pem", wantErr: fileaccess.ErrProtected},
		{name: "read/unprotected sibling", path: "VERSION", want: "1.2.3"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// Serial: reads the process-wide allowed and protected paths the parent set.

			path := filepath.Join(dir, tc.path)
			test.WriteFile(t, path, "1.2.3")

			got, err := fileaccess.Read(path)
			if !errors.Is(err, tc.wantErr) {
				t.Errorf(
					"fileaccess.Read() error type mismatch\ngot:  %v\nwant: %v",
					err, tc.wantErr,
				)
			}
			if string(got) != tc.want {
				t.Errorf("fileaccess.Read() mismatch\ngot:  %q\nwant: %q", got, tc.want)
			}
		})
	}
}

func TestConfig_Print(t *testing.T) {
	config := testVerify(t)
	tests := []struct {
		name string
		flag bool
		want string
	}{
		{
			name: "flag: true",
			flag: true,
			want: configStr,
		},
		{
			name: "flag: false",
			flag: false,
			want: "",
		},
	}

	originalExit := exitAfterPrint
	t.Cleanup(func() {
		exitAfterPrint = originalExit
	})
	exitAfterPrint = func(_ int) {}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// Serial: captures stdout.

			releaseStdout := test.CaptureStdout(t)

			config.Print(&tc.flag)

			stdout := releaseStdout()
			if stdout != tc.want {
				t.Errorf("stdout mismatch\ngot:  %q\nwant: %q", stdout, tc.want)
			}
		})
	}
}

func TestConfig_Print__exitsWhenNotTesting(t *testing.T) {
	config := testVerify(t)
	flag := true

	originalExit := exitAfterPrint
	t.Cleanup(func() {
		exitAfterPrint = originalExit
	})

	exitCode := -1
	exitAfterPrint = func(code int) { exitCode = code }

	_ = test.CaptureStdout(t)

	config.Print(&flag)

	if got, want := exitCode, 0; got != want {
		t.Errorf("exit code mismatch\ngot:  %d\nwant: %d", got, want)
	}
}

var configStr = test.TrimYAML(`
	defaults:
		service:
			options:
				interval: 10m
				semantic_versioning: true
			latest_version:
				type: github
				common:
					require:
						docker:
							type: hub
							tag: '{{ version }}'
				forgejo:
					common:
						use_prerelease: false
				github:
					use_prerelease: false
				url:
					allow_invalid_certs: false
			deployed_version:
				type: url
				url:
					allow_invalid_certs: false
					method: GET
			dashboard:
				auto_approve: false
		notify:
			bark:
				type: bark
				options:
					delay: 0s
					max_tries: '3'
					message: '{{ service_name | default:service_id }} - {{ version }} released'
				url_fields:
					port: '443'
				params:
					title: Argus
			discord:
				type: discord
				options:
					delay: 0s
					max_tries: '3'
					message: '{{ service_name | default:service_id }} - {{ version }} released'
				params:
					splitlines: 'yes'
					username: Argus
			generic:
				type: generic
				options:
					delay: 0s
					max_tries: '3'
					message: '{{ service_name | default:service_id }} - {{ version }} released'
				params:
					contenttype: application/json
					disabletls: 'no'
					messagekey: message
					method: POST
					titlekey: title
			googlechat:
				type: googlechat
				options:
					delay: 0s
					max_tries: '3'
					message: '{{ service_name | default:service_id }} - {{ version }} released'
			gotify:
				type: gotify
				options:
					delay: 0s
					max_tries: '3'
					message: '{{ service_name | default:service_id }} - {{ version }} released'
				url_fields:
					port: '443'
				params:
					disabletls: 'no'
					priority: '0'
					skiptlsverify: 'no'
					title: Argus
					useheader: 'yes'
			homeassistant:
				type: homeassistant
				options:
					delay: 0s
					max_tries: '3'
					message: '{{ service_name | default:service_id }} - {{ version }} released'
				params:
					disabletls: 'no'
					skiptlsverify: 'no'
					title: Argus
			ifttt:
				type: ifttt
				options:
					delay: 0s
					max_tries: '3'
					message: '{{ service_name | default:service_id }} - {{ version }} released'
				params:
					messagevalue: '2'
					titlevalue: '0'
			join:
				type: join
				options:
					delay: 0s
					max_tries: '3'
					message: '{{ service_name | default:service_id }} - {{ version }} released'
			lark:
				type: lark
				options:
					delay: 0s
					max_tries: '3'
					message: '{{ service_name | default:service_id }} - {{ version }} released'
				url_fields:
					host: open.larksuite.com
			matrix:
				type: matrix
				options:
					delay: 0s
					max_tries: '3'
					message: '{{ service_name | default:service_id }} - {{ version }} released'
				url_fields:
					port: '443'
				params:
					disabletls: 'no'
			mattermost:
				type: mattermost
				options:
					delay: 0s
					max_tries: '3'
					message: '<{{ service_url }}|{{ service_name | default:service_id }}> - {{ version }} released{% if web_url %} (<{{ web_url }}|changelog>){% endif %}'
				url_fields:
					port: '443'
					username: Argus
				params:
					disabletls: 'no'
			mqtt:
				type: mqtt
				options:
					delay: 0s
					max_tries: '3'
					message: '{{ service_name | default:service_id }} - {{ version }} released'
				params:
					cleansession: 'yes'
					disabletls: 'no'
			notifiarr:
				type: notifiarr
				options:
					delay: 0s
					max_tries: '3'
					message: '{{ service_name | default:service_id }} - {{ version }} released'
			ntfy:
				type: ntfy
				options:
					delay: 0s
					max_tries: '3'
					message: '{{ service_name | default:service_id }} - {{ version }} released'
				url_fields:
					host: ntfy.sh
				params:
					cache: 'yes'
					firebase: 'yes'
					skiptlsverify: 'no'
					title: Argus
			opsgenie:
				type: opsgenie
				options:
					delay: 0s
					max_tries: '3'
					message: '{{ service_name | default:service_id }} - {{ version }} released'
			pagerduty:
				type: pagerduty
				options:
					delay: 0s
					max_tries: '3'
					message: '{{ service_name | default:service_id }} - {{ version }} released'
			pushbullet:
				type: pushbullet
				options:
					delay: 0s
					max_tries: '3'
					message: '{{ service_name | default:service_id }} - {{ version }} released'
				params:
					title: Argus
			pushover:
				type: pushover
				options:
					delay: 0s
					max_tries: '3'
					message: '{{ service_name | default:service_id }} - {{ version }} released'
			rocketchat:
				type: rocketchat
				options:
					delay: 0s
					max_tries: '3'
					message: '{{ service_name | default:service_id }} - {{ version }} released'
				url_fields:
					port: '443'
			shoutrrr:
				type: shoutrrr
				options:
					delay: 0s
					max_tries: '3'
					message: '{{ service_name | default:service_id }} - {{ version }} released'
			signal:
				type: signal
				options:
					delay: 0s
					max_tries: '3'
					message: '{{ service_name | default:service_id }} - {{ version }} released'
				params:
					notifyself: 'yes'
			signalgrid:
				type: signalgrid
				options:
					delay: 0s
					max_tries: '3'
					message: '{{ service_name | default:service_id }} - {{ version }} released'
			slack:
				type: slack
				options:
					delay: 0s
					max_tries: '3'
					message: '{{ service_name | default:service_id }} - {{ version }} released'
				params:
					botname: Argus
			smtp:
				type: smtp
				options:
					delay: 0s
					max_tries: '3'
					message: '{{ service_name | default:service_id }} - {{ version }} released'
				params:
					requirestarttls: 'no'
					skiptlsverify: 'no'
					usehtml: 'no'
					usestarttls: 'yes'
			teams:
				type: teams
				options:
					delay: 0s
					max_tries: '3'
					message: '{{ service_name | default:service_id }} - {{ version }} released'
			telegram:
				type: telegram
				options:
					delay: 0s
					max_tries: '3'
					message: '{{ service_name | default:service_id }} - {{ version }} released'
				params:
					notification: 'yes'
					preview: 'yes'
			twilio:
				type: twilio
				options:
					delay: 0s
					max_tries: '3'
					message: '{{ service_name | default:service_id }} - {{ version }} released'
			wecom:
				type: wecom
				options:
					delay: 0s
					max_tries: '3'
					message: '{{ service_name | default:service_id }} - {{ version }} released'
			xmpp:
				type: xmpp
				options:
					delay: 0s
					max_tries: '3'
					message: '{{ service_name | default:service_id }} - {{ version }} released'
			zulip:
				type: zulip
				options:
					delay: 0s
					max_tries: '3'
					message: '{{ service_name | default:service_id }} - {{ version }} released'
		webhook:
			type: github
			allow_invalid_certs: false
			desired_status_code: 0
			delay: 0s
			max_tries: 3
			silent_fails: false
	notify:
		test:
			type: discord
			options:
				delay: 0s
				max_tries: '3'
				message: '{{ service_name | default:service_id }} - {{ version }} released'
			params:
				splitlines: 'yes'
				username: Argus

	webhook:
		test:
			type: github
			allow_invalid_certs: false
			desired_status_code: 0
			delay: 0s
			max_tries: 3
			silent_fails: false

	service:
		test:
			latest_version:
				type: github
				url: owner/repo
`) + "\n"
