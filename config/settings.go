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

// Package config provides the configuration for Argus.
package config

import (
	"errors"
	"flag"
	"net/netip"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/goccy/go-yaml"

	"github.com/release-argus/Argus/auth/session"
	"github.com/release-argus/Argus/config/decode"
	"github.com/release-argus/Argus/internal/fileaccess"
	"github.com/release-argus/Argus/util"
)

// Export the flags.
var (
	LogLevel = flag.String(
		"log.level",
		"INFO",
		"ERROR, WARN, INFO, VERBOSE or DEBUG (env_var=ARGUS_LOG_LEVEL)",
	)
	LogTimestamps = flag.Bool(
		"log.timestamps",
		false,
		"Enable timestamps in CLI output (env_var=ARGUS_LOG_TIMESTAMPS)",
	)
	DataDatabaseFile = flag.String(
		"data.database-file",
		"data/argus.db",
		"Database file path (env_var=ARGUS_DATA_DATABASE_FILE)",
	)
	DataReadonly = flag.Bool(
		"data.readonly",
		false,
		"Disable persisting config changes back to the config file (env_var=ARGUS_DATA_READONLY)",
	)
	WebListenHost = flag.String(
		"web.listen-host",
		"0.0.0.0",
		"IP address to listen on for UI, API, and telemetry (env_var=ARGUS_WEB_LISTEN_HOST)",
	)
	WebListenPort = flag.String(
		"web.listen-port",
		"8080",
		"Port to listen on for UI, API, and telemetry (env_var=ARGUS_WEB_LISTEN_PORT)",
	)
	WebCertFile = flag.String(
		"web.cert-file",
		"",
		"HTTPS certificate file path (env_var=ARGUS_WEB_CERT_FILE)",
	)
	WebPKeyFile = flag.String(
		"web.pkey-file",
		"",
		"HTTPS private key file path (env_var=ARGUS_WEB_PKEY_FILE)",
	)
	WebRoutePrefix = flag.String(
		"web.route-prefix",
		"/",
		"Prefix for web endpoints (env_var=ARGUS_WEB_ROUTE_PREFIX)",
	)
	WebBasicAuthUsername = flag.String(
		"web.basic-auth.username",
		"",
		"Username for basic auth (env_var=ARGUS_WEB_BASIC_AUTH_USERNAME)",
	)
	WebBasicAuthPassword = flag.String(
		"web.basic-auth.password",
		"",
		"Password for basic auth (env_var=ARGUS_WEB_BASIC_AUTH_PASSWORD)",
	)
	AuthCreateAdmin = flag.String(
		"auth.create-admin",
		"",
		"Username of the first administrator to create at startup (a password is generated and"+
			" printed to stdout); only valid before any account exists",
	)
	AuthResetPassword = flag.String(
		"auth.reset-password",
		"",
		"Username whose password to reset at startup (a new password is generated and printed to stdout);"+
			" their sessions are revoked, but their API tokens are unchanged",
	)
)

// SettingsBase holds the base settings for the binary.
type SettingsBase struct {
	Auth AuthSettings `json:"auth,omitzero" yaml:"auth,omitzero"` // Auth settings.
	Data DataSettings `json:"data,omitzero" yaml:"data,omitzero"` // Data settings.
	Log  LogSettings  `json:"log,omitzero" yaml:"log,omitzero"`   // Log settings.
	Web  WebSettings  `json:"web,omitzero" yaml:"web,omitzero"`   // Web settings.
}

// IsZero implements the yaml.IsZeroer interface.
func (s SettingsBase) IsZero() bool {
	return s.Auth.IsZero() &&
		s.Log.IsZero() &&
		s.Data.IsZero() &&
		s.Web.IsZero()
}

// CheckValues validates the fields of the receiver.
func (s *SettingsBase) CheckValues() error {
	var errs []error

	if err := s.Auth.CheckValues(); err != nil {
		errs = append(
			errs,
			&decode.ErrKeyField{
				Key: "auth",
				Err: err,
			},
		)
	}

	if err := s.Data.CheckValues(); err != nil {
		errs = append(
			errs,
			&decode.ErrKeyField{
				Key: "data",
				Err: err,
			},
		)
	}

	if err := s.Web.CheckValues(); err != nil {
		errs = append(
			errs,
			&decode.ErrKeyField{
				Key: "web",
				Err: err,
			},
		)
	}

	if len(errs) == 0 {
		return nil
	}
	return errors.Join(errs...)
}

// MapEnvToStruct maps environment variables to this struct.
func (s *SettingsBase) MapEnvToStruct() error {
	if err := mapEnvToStruct(s, "", nil); err != nil {
		return err
	}

	var errs []error
	// Set hash values, remove empty structs, and validate cert/pkey.
	if err := s.CheckValues(); err != nil {
		errs = append(
			errs,
			&decode.ErrKeyField{
				Key: "hard_defaults",
				Err: &decode.ErrKeyField{
					Key: "settings",
					Err: err,
				},
			},
		)
	}

	if len(errs) == 0 {
		return nil
	}
	return errors.Join(errs...)
}

// AuthSettings holds authentication/authorisation settings for the binary.
type AuthSettings struct {
	Enabled *bool               `json:"enabled,omitzero" yaml:"enabled,omitzero"` // Enable user/RBAC auth.
	Session AuthSessionSettings `json:"session,omitzero" yaml:"session,omitzero"` // Session bounds.
	Local   AuthLocalSettings   `json:"local,omitzero" yaml:"local,omitzero"`     // Local provider.
}

// IsZero implements the yaml.IsZeroer interface.
func (a AuthSettings) IsZero() bool {
	return a.Enabled == nil &&
		a.Session.IsZero() &&
		a.Local.IsZero()
}

// CheckValues validates the fields of the receiver.
func (a *AuthSettings) CheckValues() error {
	var errs []error

	// Session durations.
	for _, field := range []struct {
		key   string
		value string
	}{
		{key: "lifetime", value: a.Session.Lifetime},
		{key: "idle_timeout", value: a.Session.IdleTimeout},
	} {
		if field.value == "" {
			continue
		}
		duration, err := time.ParseDuration(field.value)
		if err != nil {
			errs = append(
				errs,
				&decode.ErrKeyField{
					Key: "session",
					Err: &decode.ErrField{
						Key:         field.key,
						Value:       field.value,
						Description: "invalid duration (e.g. '720h')",
					},
				},
			)
			continue
		}
		// Non-positive durations expire every session the moment it is minted.
		if duration <= 0 {
			errs = append(
				errs,
				&decode.ErrKeyField{
					Key: "session",
					Err: &decode.ErrField{
						Key:         field.key,
						Value:       field.value,
						Description: "must be a positive duration (e.g. '720h')",
					},
				},
			)
		}
	}

	if a.Session.MaxPerUser != nil && *a.Session.MaxPerUser < 1 {
		errs = append(
			errs,
			&decode.ErrKeyField{
				Key: "session",
				Err: &decode.ErrField{
					Key:         "max_per_user",
					Value:       strconv.Itoa(*a.Session.MaxPerUser),
					Description: "must be a positive integer",
				},
			},
		)
	}

	if len(errs) == 0 {
		return nil
	}
	return errors.Join(errs...)
}

// AuthSessionSettings bounds login session validity.
type AuthSessionSettings struct {
	Lifetime     string `json:"lifetime,omitzero" yaml:"lifetime,omitzero"`           // Absolute cap.
	IdleTimeout  string `json:"idle_timeout,omitzero" yaml:"idle_timeout,omitzero"`   // Sliding window.
	SecureCookie *bool  `json:"secure_cookie,omitzero" yaml:"secure_cookie,omitzero"` // Session cookie 'Secure' attribute override.
	MaxPerUser   *int   `json:"max_per_user,omitzero" yaml:"max_per_user,omitzero"`   // Concurrent sessions per user.
}

// Default sets the values of the receiver to their default values.
func (a *AuthSessionSettings) Default() {
	a.Lifetime = session.DefaultLifetime
	a.IdleTimeout = session.DefaultIdleTimeout

	maxPerUser := session.DefaultMaxSessionsPerUser
	a.MaxPerUser = &maxPerUser
}

// IsZero implements the yaml.IsZeroer interface.
func (a AuthSessionSettings) IsZero() bool {
	return a.Lifetime == "" &&
		a.IdleTimeout == "" &&
		a.SecureCookie == nil &&
		a.MaxPerUser == nil
}

// AuthLocalSettings configures the local (username/password) auth provider.
type AuthLocalSettings struct {
	Enabled *bool `json:"enabled,omitzero" yaml:"enabled,omitzero"`
}

// IsZero implements the yaml.IsZeroer interface.
func (a AuthLocalSettings) IsZero() bool {
	return a.Enabled == nil
}

// DataSettings holds data-related settings for the binary.
type DataSettings struct {
	DatabaseFile  string   `json:"database_file,omitzero" yaml:"database_file,omitzero"`       // Database path.
	FileReadPaths []string `json:"file_read_paths,omitempty" yaml:"file_read_paths,omitempty"` // Absolute directories or individual files local-file lookups may read.
	Readonly      *bool    `json:"readonly,omitzero" yaml:"readonly,omitzero"`                 // Disable saving config changes to disk.
}

// IsZero implements the yaml.IsZeroer interface.
func (s DataSettings) IsZero() bool {
	return s.DatabaseFile == "" &&
		len(s.FileReadPaths) == 0 &&
		s.Readonly == nil
}

// CheckValues validates the fields of the receiver.
func (s *DataSettings) CheckValues() error {
	var errs []error
	for _, path := range s.FileReadPaths {
		// An empty env var would silently widen an entry (e.g. "${APP_DIR}/" to "/").
		if empty := util.EmptyEnvVars(path); len(empty) > 0 {
			errs = append(errs, &decode.ErrField{
				Value:       path,
				Description: "uses empty environment variables: " + strings.Join(empty, ", "),
			})
			continue
		}
		if err := fileaccess.ValidateAllowedPath(util.EvalEnvVars(path)); err != nil {
			errs = append(errs, &decode.ErrField{Value: path, Description: err.Error()})
		}
	}

	if len(errs) == 0 {
		return nil
	}
	return &decode.ErrKeyField{Key: "file_read_paths", Err: errors.Join(errs...)}
}

// LogSettings holds log-related settings for the binary.
type LogSettings struct {
	Timestamps *bool  `json:"timestamps,omitzero" yaml:"timestamps,omitzero"` // Timestamps in CLI output.
	Level      string `json:"level,omitzero" yaml:"level,omitzero"`           // Log level.
}

// IsZero implements the yaml.IsZeroer interface.
func (s LogSettings) IsZero() bool {
	return s.Timestamps == nil &&
		s.Level == ""
}

// WebSettingsBasicAuth contains the basic auth credentials to use (if any).
type WebSettingsBasicAuth struct {
	Username     string   `json:"username,omitzero" yaml:"username,omitzero"`
	UsernameHash [32]byte `json:"-" yaml:"-"` // SHA256 hash.
	Password     string   `json:"password,omitzero" yaml:"password,omitzero"`
	PasswordHash [32]byte `json:"-" yaml:"-"` // SHA256 hash.
}

// String returns a string representation of the receiver.
func (b *WebSettingsBasicAuth) String(prefix string) string {
	if b == nil {
		return ""
	}
	return decode.ToYAMLString(b, prefix)
}

// CheckValues ensures the fields of the receiver struct are SHA256 hashed.
func (b *WebSettingsBasicAuth) CheckValues() {
	// Username.
	b.UsernameHash = util.GetHash(util.EvalEnvVars(b.Username))

	// Password.
	password := util.EvalEnvVars(b.Password)
	b.PasswordHash = util.GetHash(password)
	if password == b.Password && b.Password != "" {
		// Password doesn't include an env var, so hash the config val.
		b.Password = util.FmtHash(b.PasswordHash)
	}
}

// FaviconSettings contains the favicon override settings.
type FaviconSettings struct {
	SVG string `json:"svg,omitzero" yaml:"svg,omitzero"`
	PNG string `json:"png,omitzero" yaml:"png,omitzero"`
}

// WebSettingsDemo holds the public demo instance settings: the credentials
// its login form prefills, and the group whose members are read-only.
type WebSettingsDemo struct {
	Username string `json:"username,omitzero" yaml:"username,omitzero"`
	Password string `json:"password,omitzero" yaml:"password,omitzero"`
	Group    string `json:"group,omitzero" yaml:"group,omitzero"`
}

// tableColumnIDs are the column IDs accepted by the dashboard table.
var tableColumnIDs = []string{
	"icon", "id", "name", "deployed_version", "deployed_version_timestamp",
	"latest_version", "latest_version_timestamp", "last_queried", "state", "actions",
}

// WebTableSettings holds installation-wide dashboard table defaults.
type WebTableSettings struct {
	ColumnOrder   []string `json:"column_order,omitzero" yaml:"column_order,omitzero"`
	HiddenColumns []string `json:"hidden_columns,omitzero" yaml:"hidden_columns,omitzero"`
}

// IsZero reports whether neither table default was configured.
func (s WebTableSettings) IsZero() bool {
	return s.ColumnOrder == nil && s.HiddenColumns == nil
}

// CheckValues checks column IDs, duplicates, and the visibility constraint.
func (s WebTableSettings) CheckValues() error {
	var errs []error
	for _, field := range []struct {
		key    string
		values []string
	}{
		{key: "column_order", values: s.ColumnOrder},
		{key: "hidden_columns", values: s.HiddenColumns},
	} {
		seen := make(map[string]bool, len(field.values))
		for _, id := range field.values {
			description := ""
			switch {
			case !slices.Contains(tableColumnIDs, id):
				description = "unknown table column"
			case seen[id]:
				description = "duplicate table column"
			}
			if description != "" {
				errs = append(errs, &decode.ErrField{
					Key: field.key, Value: id, Description: description,
				})
			}
			seen[id] = true
		}
	}
	if len(s.HiddenColumns) > 0 {
		allHidden := true
		for _, id := range tableColumnIDs {
			if !slices.Contains(s.HiddenColumns, id) {
				allHidden = false
				break
			}
		}
		if allHidden {
			errs = append(errs, &decode.ErrField{
				Key: "hidden_columns", Value: strings.Join(s.HiddenColumns, ","),
				Description: "at least one table column must remain visible",
			})
		}
	}
	return errors.Join(errs...)
}

// WebDashboardSettings holds dashboard display defaults.
type WebDashboardSettings struct {
	Table WebTableSettings `json:"table,omitzero" yaml:"table,omitzero"`
}

// IsZero reports whether dashboard defaults are absent.
func (s WebDashboardSettings) IsZero() bool { return s.Table.IsZero() }

// WebSettings holds web server settings for the binary.
type WebSettings struct {
	ListenHost     string                `json:"listen_host,omitzero" yaml:"listen_host,omitzero"`           // Web listen host.
	ListenPort     string                `json:"listen_port,omitzero" yaml:"listen_port,omitzero"`           // Web listen port.
	RoutePrefix    string                `json:"route_prefix,omitzero" yaml:"route_prefix,omitzero"`         // Web endpoint prefix.
	CertFile       string                `json:"cert_file,omitzero" yaml:"cert_file,omitzero"`               // HTTPS certificate path.
	KeyFile        string                `json:"pkey_file,omitzero" yaml:"pkey_file,omitzero"`               // HTTPS privkey path.
	BasicAuth      *WebSettingsBasicAuth `json:"basic_auth,omitzero" yaml:"basic_auth,omitzero"`             // Basic auth creds.
	DisabledRoutes []string              `json:"disabled_routes,omitempty" yaml:"disabled_routes,omitempty"` // Disabled API routes.
	TrustedProxies []string              `json:"trusted_proxies,omitempty" yaml:"trusted_proxies,omitempty"` // Proxies (IP/CIDR) whose forwarded headers are trusted.
	Favicon        *FaviconSettings      `json:"favicon,omitzero" yaml:"favicon,omitzero"`                   // Favicon settings.
	Demo           *WebSettingsDemo      `json:"demo,omitzero" yaml:"demo,omitzero"`                         // Credentials a public demo instance prefills its login form with.
	Dashboard      WebDashboardSettings  `json:"dashboard,omitzero" yaml:"dashboard,omitzero"`               // Dashboard display defaults.
}

// IsZero implements the yaml.IsZeroer interface.
func (s WebSettings) IsZero() bool {
	return s.ListenHost == "" &&
		s.ListenPort == "" &&
		s.RoutePrefix == "" &&
		s.CertFile == "" &&
		s.KeyFile == "" &&
		s.BasicAuth == nil &&
		len(s.DisabledRoutes) == 0 &&
		len(s.TrustedProxies) == 0 &&
		s.Favicon == nil &&
		s.Demo == nil &&
		s.Dashboard.IsZero()
}

// String returns a string representation of the receiver.
func (s *WebSettings) String(prefix string) string {
	if s == nil {
		return ""
	}
	return decode.ToYAMLString(s, prefix)
}

// CheckValues validates the fields of the receiver.
func (s *WebSettings) CheckValues() error {
	var errs []error

	if err := s.Dashboard.Table.CheckValues(); err != nil {
		errs = append(errs, &decode.ErrKeyField{
			Key: "dashboard", Err: &decode.ErrKeyField{Key: "table", Err: err},
		})
	}

	// BasicAuth.
	if s.BasicAuth != nil {
		// Remove the BasicAuth if both the Username and Password are empty.
		if s.BasicAuth.Username == "" && s.BasicAuth.Password == "" {
			s.BasicAuth = nil
		} else {
			s.BasicAuth.CheckValues()
		}
	}

	// Route Prefix.
	if s.RoutePrefix != "" {
		// Ensure the RoutePrefix starts with one '/' and doesn't end with a '/'.
		s.RoutePrefix = strings.TrimLeft(s.RoutePrefix, "/")
		s.RoutePrefix = "/" + strings.TrimRight(s.RoutePrefix, "/")
	}

	// Favicon.
	if s.Favicon != nil {
		// Remove the Favicon override if both the SVG and PNG are empty.
		if s.Favicon.SVG == "" && s.Favicon.PNG == "" {
			s.Favicon = nil
		}
	}

	// Demo.
	if s.Demo != nil {
		if s.Demo.Username == "" && s.Demo.Password == "" && s.Demo.Group == "" {
			s.Demo = nil
		}
	}

	// CertFile.
	if err := util.CheckFileReadable(s.CertFile); err != nil {
		errs = append(
			errs,
			&decode.ErrField{
				Key:         "cert_file",
				Value:       s.CertFile,
				Description: err.Error(),
			},
		)
	}

	// KeyFile.
	if err := util.CheckFileReadable(s.KeyFile); err != nil {
		errs = append(
			errs,
			&decode.ErrField{
				Key:         "pkey_file",
				Value:       s.KeyFile,
				Description: err.Error(),
			},
		)
	}

	// TrustedProxies.
	for _, proxy := range s.TrustedProxies {
		if _, err := parseProxyPrefix(proxy); err != nil {
			errs = append(
				errs,
				&decode.ErrField{
					Key:         "trusted_proxies",
					Value:       proxy,
					Description: "must be an IP address or CIDR range",
				},
			)
		}
	}

	if len(errs) == 0 {
		return nil
	}
	return errors.Join(errs...)
}

// parseProxyPrefix parses an IP address or CIDR range into a prefix.
func parseProxyPrefix(value string) (netip.Prefix, error) {
	if prefix, err := netip.ParsePrefix(value); err == nil {
		return unmapPrefix(prefix), nil
	}
	addr, err := netip.ParseAddr(value)
	if err != nil {
		return netip.Prefix{}, err //nolint:wrapcheck
	}
	addr = addr.Unmap()
	return netip.PrefixFrom(addr, addr.BitLen()), nil
}

// unmapPrefix rewrites an IPv4-mapped IPv6 prefix (e.g. '::ffff:10.0.0.0/104')
// as its IPv4 equivalent. Peers are unmapped before matching since
// [netip.Prefix.Contains] doesn't match across families.
func unmapPrefix(prefix netip.Prefix) netip.Prefix {
	addr := prefix.Addr()
	if !addr.Is4In6() {
		return prefix
	}

	bits := prefix.Bits() - (addr.BitLen() - addr.Unmap().BitLen())
	if bits < 0 {
		return prefix
	}
	return netip.PrefixFrom(addr.Unmap(), bits)
}

// Settings holds the runtime configuration for the binary.
type Settings struct {
	SettingsBase `json:",embed" yaml:",inline"` // SettingsBase for the binary.

	FromFlags    SettingsBase `json:"-" yaml:"-"` // Values from flags.
	HardDefaults SettingsBase `json:"-" yaml:"-"` // Hard defaults.
	Indentation  uint8        `json:"-" yaml:"-"` // Number of spaces used in the config.yml for indentation.
}

// IsZero implements the yaml.IsZeroer interface.
func (s Settings) IsZero() bool {
	return s.SettingsBase.IsZero()
}

// String returns a string representation of the receiver.
func (s *Settings) String(prefix string) string {
	if s == nil {
		return ""
	}
	return decode.ToYAMLString(s, prefix)
}

// CheckValues validates the fields of the receiver,
// including rules that span the flag/YAML/env layers.
func (s *Settings) CheckValues() error {
	if s.Indentation == 0 {
		s.Indentation = yaml.DefaultIndentSpaces
	}

	var errs []error

	if err := s.SettingsBase.CheckValues(); err != nil {
		errs = append(errs, err)
	}

	// Empty credentials let any request through the login they appear to guard.
	if s.Web.BasicAuth != nil ||
		s.FromFlags.Web.BasicAuth != nil ||
		s.HardDefaults.Web.BasicAuth != nil {
		flags := util.DerefOrZero(s.FromFlags.Web.BasicAuth)
		config := util.DerefOrZero(s.Web.BasicAuth)
		hardDefaults := util.DerefOrZero(s.HardDefaults.Web.BasicAuth)
		if util.FirstNonDefault(flags.Username, config.Username, hardDefaults.Username) == "" &&
			util.FirstNonDefault(flags.Password, config.Password, hardDefaults.Password) == "" {
			errs = append(
				errs,
				&decode.ErrKeyField{
					Key: "web",
					Err: &decode.ErrKeyField{
						Key: "basic_auth",
						Err: errors.New("a username and/or a password is required"),
					},
				},
			)
		}
	}

	if s.AuthEnabled() {
		// auth and web.basic_auth are mutually exclusive - fail fast rather
		// than letting one silently take precedence.
		if s.Web.BasicAuth != nil ||
			s.FromFlags.Web.BasicAuth != nil ||
			s.HardDefaults.Web.BasicAuth != nil {
			errs = append(
				errs,
				&decode.ErrKeyField{
					Key: "auth",
					Err: errors.New("cannot be enabled together with web.basic_auth; remove one"),
				},
			)
		}

		// A sliding window wider than the absolute cap can never be the binding
		// constraint, so configuring one is always a mistake.
		if idle, lifetime := s.AuthSessionIdleTimeout(), s.AuthSessionLifetime(); idle > lifetime {
			errs = append(
				errs,
				&decode.ErrKeyField{
					Key: "auth",
					Err: &decode.ErrKeyField{
						Key: "session",
						Err: &decode.ErrField{
							Key:         "idle_timeout",
							Value:       idle.String(),
							Description: "must not exceed lifetime (" + lifetime.String() + ")",
						},
					},
				},
			)
		}

		// At least one provider must be enabled.
		if !s.AuthLocalEnabled() {
			errs = append(
				errs,
				&decode.ErrKeyField{
					Key: "auth",
					Err: errors.New("enabled, but every provider is disabled (enable auth.local)"),
				},
			)
		}
	}

	if len(errs) == 0 {
		return nil
	}
	return errors.Join(errs...)
}

// NilUndefinedFlags sets the flags to nil if they are not set.
func (s *Settings) NilUndefinedFlags(flagset *map[string]bool) {
	for _, f := range []struct {
		Flag     string
		Variable any
	}{
		{"log.level", &LogLevel},
		{"log.timestamps", &LogTimestamps},
		{"data.database-file", &DataDatabaseFile},
		{"data.readonly", &DataReadonly},
		{"web.listen-host", &WebListenHost},
		{"web.listen-port", &WebListenPort},
		{"web.cert-file", &WebCertFile},
		{"web.pkey-file", &WebPKeyFile},
		{"web.route-prefix", &WebRoutePrefix},
		{"web.basic-auth.username", &WebBasicAuthUsername},
		{"web.basic-auth.password", &WebBasicAuthPassword},
		{"auth.create-admin", &AuthCreateAdmin},
		{"auth.reset-password", &AuthResetPassword},
	} {
		if !(*flagset)[f.Flag] {
			if strPtr, ok := f.Variable.(**string); ok {
				*strPtr = nil
			} else if boolPtr, ok := f.Variable.(**bool); ok {
				*boolPtr = nil
			}
		}
	}
}

// Default sets the values of the receiver to their default values, returning an error describing
// any invalid ARGUS_* environment variables.
func (s *Settings) Default() error {
	// ########
	// # AUTH #
	// ########

	// Enabled.
	authEnabled := false
	s.HardDefaults.Auth.Enabled = &authEnabled

	// Session bounds.
	s.HardDefaults.Auth.Session.Default()

	// Local provider.
	authLocalEnabled := true
	s.HardDefaults.Auth.Local.Enabled = &authLocalEnabled

	// #######
	// # LOG #
	// #######
	s.FromFlags.Log = LogSettings{}

	// Timestamps.
	s.FromFlags.Log.Timestamps = LogTimestamps
	logTimestamps := false
	s.HardDefaults.Log.Timestamps = &logTimestamps

	// Level.
	s.FromFlags.Log.Level = util.DerefOrZero(LogLevel)
	s.HardDefaults.Log.Level = "INFO"

	// ########
	// # DATA #
	// ########
	s.FromFlags.Data = DataSettings{}

	// DatabaseFile.
	s.FromFlags.Data.DatabaseFile = util.DerefOrZero(DataDatabaseFile)
	s.HardDefaults.Data.DatabaseFile = "data/argus.db"

	// Readonly.
	s.FromFlags.Data.Readonly = DataReadonly
	dataReadonly := false
	s.HardDefaults.Data.Readonly = &dataReadonly

	// #######
	// # WEB #
	// #######
	s.FromFlags.Web = WebSettings{}

	// ListenHost.
	s.FromFlags.Web.ListenHost = util.DerefOrZero(WebListenHost)
	s.HardDefaults.Web.ListenHost = "0.0.0.0"

	// ListenPort.
	s.FromFlags.Web.ListenPort = util.DerefOrZero(WebListenPort)
	s.HardDefaults.Web.ListenPort = "8080"

	// CertFile.
	s.FromFlags.Web.CertFile = util.DerefOrZero(WebCertFile)
	// KeyFile.
	s.FromFlags.Web.KeyFile = util.DerefOrZero(WebPKeyFile)

	// RoutePrefix.
	s.FromFlags.Web.RoutePrefix = util.DerefOrZero(WebRoutePrefix)
	s.HardDefaults.Web.RoutePrefix = "/"

	// BasicAuth.
	if WebBasicAuthUsername != nil || WebBasicAuthPassword != nil {
		s.FromFlags.Web.BasicAuth = &WebSettingsBasicAuth{}
		s.FromFlags.Web.BasicAuth.Username = util.EvalEnvVars(util.DerefOrZero(WebBasicAuthUsername))
		s.FromFlags.Web.BasicAuth.Password = util.EvalEnvVars(util.DerefOrZero(WebBasicAuthPassword))
		s.FromFlags.Web.BasicAuth.CheckValues()
	}

	// Overwrite defaults with environment variables.
	return s.HardDefaults.MapEnvToStruct()
}

// AuthEnabled reports whether user/RBAC authentication is enabled.
func (s *Settings) AuthEnabled() bool {
	return util.DerefOrZero(
		util.FirstNonNilPtr(
			s.Auth.Enabled,
			s.HardDefaults.Auth.Enabled,
		),
	)
}

// AuthLocalEnabled reports whether the local auth provider is enabled.
func (s *Settings) AuthLocalEnabled() bool {
	return util.DerefOrZero(
		util.FirstNonNilPtr(
			s.Auth.Local.Enabled,
			s.HardDefaults.Auth.Local.Enabled,
		),
	)
}

// AuthSessionLifetime resolves the absolute session lifetime.
func (s *Settings) AuthSessionLifetime() time.Duration {
	return s.authDuration(
		s.Auth.Session.Lifetime,
		s.HardDefaults.Auth.Session.Lifetime,
	)
}

// AuthSessionIdleTimeout resolves the sliding session idle window.
func (s *Settings) AuthSessionIdleTimeout() time.Duration {
	return s.authDuration(
		s.Auth.Session.IdleTimeout,
		s.HardDefaults.Auth.Session.IdleTimeout,
	)
}

// AuthSessionMaxPerUser resolves the per-user concurrent session cap.
func (s *Settings) AuthSessionMaxPerUser() int {
	return util.DerefOrZero(
		util.FirstNonNilPtr(
			s.Auth.Session.MaxPerUser,
			s.HardDefaults.Auth.Session.MaxPerUser,
		),
	)
}

// AuthSessionSecureCookie resolves the configured override for the session
// cookie's Secure attribute. A nil result means infer it from the request.
func (s *Settings) AuthSessionSecureCookie() *bool {
	return util.FirstNonNilPtr(
		s.Auth.Session.SecureCookie,
		s.HardDefaults.Auth.Session.SecureCookie,
	)
}

// authDuration parses the first non-default (must-be-valid) duration string,
// falling back to the hard default on a parse failure.
func (s *Settings) authDuration(value, hardDefault string) time.Duration {
	resolved := util.FirstNonDefault(value, hardDefault)
	duration, err := time.ParseDuration(resolved)
	if err != nil {
		duration, _ = time.ParseDuration(hardDefault)
	}
	return duration
}

// LogTimestamps returns the log timestamps setting.
func (s *Settings) LogTimestamps() *bool {
	return util.FirstNonNilPtr(
		s.FromFlags.Log.Timestamps,
		s.Log.Timestamps,
		s.HardDefaults.Log.Timestamps,
	)
}

// LogLevel resolves the log level.
func (s *Settings) LogLevel() string {
	return strings.ToUpper(
		util.FirstNonDefaultWithEnv(
			s.FromFlags.Log.Level,
			s.Log.Level,
			s.HardDefaults.Log.Level,
		),
	)
}

// DataDatabaseFile resolves the path to the database file.
func (s *Settings) DataDatabaseFile() string {
	return util.FirstNonDefaultWithEnv(
		s.FromFlags.Data.DatabaseFile,
		s.Data.DatabaseFile,
		s.HardDefaults.Data.DatabaseFile,
	)
}

// DataFileReadPaths resolves the allowed local-file lookup paths.
func (s *Settings) DataFileReadPaths() []string {
	paths := util.FirstNonEmptySlice(s.Data.FileReadPaths, s.HardDefaults.Data.FileReadPaths)
	resolved := make([]string, len(paths))
	for i, path := range paths {
		resolved[i] = util.EvalEnvVars(path)
	}
	return resolved
}

// DataReadonly resolves whether config changes should be withheld from disk.
func (s *Settings) DataReadonly() bool {
	return util.DerefOrZero(
		util.FirstNonNilPtr(
			s.FromFlags.Data.Readonly,
			s.Data.Readonly,
			s.HardDefaults.Data.Readonly,
		),
	)
}

// WebListenHost resolves the host to listen on.
func (s *Settings) WebListenHost() string {
	return util.FirstNonDefaultWithEnv(
		s.FromFlags.Web.ListenHost,
		s.Web.ListenHost,
		s.HardDefaults.Web.ListenHost,
	)
}

// WebListenPort resolves the port to listen on.
func (s *Settings) WebListenPort() string {
	return util.FirstNonDefaultWithEnv(
		s.FromFlags.Web.ListenPort,
		s.Web.ListenPort,
		s.HardDefaults.Web.ListenPort,
	)
}

// WebRoutePrefix resolves the prefix for the web endpoints.
func (s *Settings) WebRoutePrefix() string {
	return util.FirstNonDefaultWithEnv(
		s.FromFlags.Web.RoutePrefix,
		s.Web.RoutePrefix,
		s.HardDefaults.Web.RoutePrefix,
	)
}

// WebCertFile resolves the path to the certificate file.
func (s *Settings) WebCertFile() string {
	return util.FirstNonDefaultWithEnv(
		s.FromFlags.Web.CertFile,
		s.Web.CertFile,
		s.HardDefaults.Web.CertFile,
	)
}

// WebKeyFile resolves the path to the private key file.
func (s *Settings) WebKeyFile() string {
	return util.FirstNonDefaultWithEnv(
		s.FromFlags.Web.KeyFile,
		s.Web.KeyFile,
		s.HardDefaults.Web.KeyFile,
	)
}

// WebDisabledRoutes resolves the API routes to leave unregistered.
func (s *Settings) WebDisabledRoutes() []string {
	if len(s.Web.DisabledRoutes) > 0 {
		return s.Web.DisabledRoutes
	}
	return s.HardDefaults.Web.DisabledRoutes
}

// WebTableDefaults resolves each configured table default independently.
func (s *Settings) WebTableDefaults() WebTableSettings {
	value := s.Web.Dashboard.Table
	if value.ColumnOrder == nil {
		value.ColumnOrder = s.HardDefaults.Web.Dashboard.Table.ColumnOrder
	}
	if value.HiddenColumns == nil {
		value.HiddenColumns = s.HardDefaults.Web.Dashboard.Table.HiddenColumns
	}
	return value
}

// WebDemoCredentials resolves the credentials to prefill the login form with,
// nil unless this is a public demo instance.
func (s *Settings) WebDemoCredentials() *WebSettingsDemo {
	if s.Web.Demo == nil && s.HardDefaults.Web.Demo == nil {
		return nil
	}

	value := util.DerefOrZero(s.Web.Demo)
	hardDefault := util.DerefOrZero(s.HardDefaults.Web.Demo)
	demo := WebSettingsDemo{
		Username: util.FirstNonDefaultWithEnv(value.Username, hardDefault.Username),
		Password: util.FirstNonDefaultWithEnv(value.Password, hardDefault.Password),
	}
	if demo.Username == "" || demo.Password == "" {
		return nil
	}
	return &demo
}

// WebDemoGroup resolves the group whose members are held read-only,
// empty when no such group is configured.
func (s *Settings) WebDemoGroup() string {
	value := util.DerefOrZero(s.Web.Demo)
	hardDefault := util.DerefOrZero(s.HardDefaults.Web.Demo)
	return util.FirstNonDefaultWithEnv(value.Group, hardDefault.Group)
}

// WebTrustedProxies resolves the reverse proxies whose forwarded headers
// are trusted.
func (s *Settings) WebTrustedProxies() []netip.Prefix {
	entries := s.Web.TrustedProxies
	if len(entries) == 0 {
		entries = s.HardDefaults.Web.TrustedProxies
	}

	prefixes := make([]netip.Prefix, 0, len(entries))
	for _, entry := range entries {
		if prefix, err := parseProxyPrefix(entry); err == nil {
			prefixes = append(prefixes, prefix)
		}
	}
	return prefixes
}

// WebBasicAuthUsernameHash resolves the SHA256 hash of the basic auth username.
func (s *Settings) WebBasicAuthUsernameHash() [32]byte {
	// Username set through flag.
	if s.FromFlags.Web.BasicAuth != nil && s.FromFlags.Web.BasicAuth.Username != "" {
		return s.FromFlags.Web.BasicAuth.UsernameHash
	}
	// Username set through config.
	if s.Web.BasicAuth != nil && s.Web.BasicAuth.Username != "" {
		return s.Web.BasicAuth.UsernameHash
	}
	// Username set through an env var.
	if s.HardDefaults.Web.BasicAuth != nil && s.HardDefaults.Web.BasicAuth.Username != "" {
		return s.HardDefaults.Web.BasicAuth.UsernameHash
	}
	// Unset - an empty username authenticates.
	return util.GetHash("")
}

// WebBasicAuthPasswordHash resolves the SHA256 hash of the password.
func (s *Settings) WebBasicAuthPasswordHash() [32]byte {
	// Password set through flag.
	if s.FromFlags.Web.BasicAuth != nil && s.FromFlags.Web.BasicAuth.Password != "" {
		return s.FromFlags.Web.BasicAuth.PasswordHash
	}
	// Password set through config.
	if s.Web.BasicAuth != nil && s.Web.BasicAuth.Password != "" {
		return s.Web.BasicAuth.PasswordHash
	}
	// Password set through an env var.
	if s.HardDefaults.Web.BasicAuth != nil && s.HardDefaults.Web.BasicAuth.Password != "" {
		return s.HardDefaults.Web.BasicAuth.PasswordHash
	}
	// Unset - an empty password authenticates.
	return util.GetHash("")
}
