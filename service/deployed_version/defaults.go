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

package deployedver

import (
	"errors"

	"github.com/release-argus/Argus/config/decode"
	"github.com/release-argus/Argus/internal/logx"
	"github.com/release-argus/Argus/service/deployed_version/types/file"
	"github.com/release-argus/Argus/service/deployed_version/types/web"
	"github.com/release-argus/Argus/util/polymorphic"
)

// DefaultsConfig pairs soft and hard deployed version defaults.
type DefaultsConfig struct {
	Soft *Defaults
	Hard *Defaults
}

// Defaults are the default values for a Lookup - fields specific to a single
// type live under that type's own key. The 'manual' type has no defaults.
type Defaults struct {
	Type string `json:"type,omitzero" yaml:"type,omitzero"` // "file" | "manual" | "url".

	URL  web.Defaults  `json:"url,omitzero" yaml:"url,omitzero"`
	File file.Defaults `json:"file,omitzero" yaml:"file,omitzero"`

	// Deprecated: moved to 'url.allow_invalid_certs'.
	AllowInvalidCertsDeprecated *bool `json:"allow_invalid_certs,omitzero" yaml:"allow_invalid_certs,omitzero"`
	// Deprecated: moved to 'url.method'.
	MethodDeprecated string `json:"method,omitzero" yaml:"method,omitzero"`
}

// DecodeDefaults creates and returns new [Defaults] from format-encoded data.
func DecodeDefaults(format string, data []byte) (*Defaults, error) {
	var field Defaults

	if err := decode.Unmarshal(format, data, &field); err != nil {
		return nil, &decode.ErrKeyField{
			Key: "deployed_version",
			Err: err,
		}
	}

	return &field, nil
}

// IsZero implements the yaml.IsZeroer interface.
func (d Defaults) IsZero() bool {
	return d.Type == "" &&
		d.URL.IsZero() &&
		d.File.IsZero() &&
		d.AllowInvalidCertsDeprecated == nil &&
		d.MethodDeprecated == ""
}

// Default sets the values of the receiver to their default values.
func (d *Defaults) Default() {
	d.Type = "url"
	d.URL.Default()
}

// MigrateDeprecated renames deprecated fields to their new locations.
func (d *Defaults) MigrateDeprecated() {
	// Deprecated: allow_invalid_certs -> url.allow_invalid_certs.
	if d.AllowInvalidCertsDeprecated != nil && d.URL.AllowInvalidCerts == nil {
		d.URL.AllowInvalidCerts = d.AllowInvalidCertsDeprecated
		logx.Deprecated("Renaming 'defaults.service.deployed_version.allow_invalid_certs' to 'defaults.service.deployed_version.url.allow_invalid_certs'")
	}
	d.AllowInvalidCertsDeprecated = nil

	// Deprecated: method -> url.method.
	if d.MethodDeprecated != "" && d.URL.Method == "" {
		d.URL.Method = d.MethodDeprecated
		logx.Deprecated("Renaming 'defaults.service.deployed_version.method' to 'defaults.service.deployed_version.url.method'")
	}
	d.MethodDeprecated = ""
}

// CheckValues validates the fields of the receiver.
func (d *Defaults) CheckValues() error {
	var errs []error

	// Type.
	if _, ok := ServiceMap[d.Type]; d.Type != "" && !ok {
		errs = append(errs,
			polymorphic.ErrInvalidValue{
				Key:     "type",
				Value:   d.Type,
				Allowed: PossibleTypes,
			})
	}
	if err := d.URL.CheckValues(); err != nil {
		errs = append(errs,
			&decode.ErrKeyField{
				Key: "url",
				Err: err,
			})
	}
	if err := d.File.CheckValues(); err != nil {
		errs = append(errs,
			&decode.ErrKeyField{
				Key: "file",
				Err: err,
			})
	}

	if len(errs) == 0 {
		return nil
	}
	return errors.Join(errs...)
}

// applyTypeDefaults assigns the cfg's per-type Soft/Hard defaults onto
// lookup, based on its concrete type. It is a no-op for types without defaults.
func applyTypeDefaults(lookup Lookup, cfg DefaultsConfig) {
	switch v := lookup.(type) {
	case *file.Lookup:
		v.SetTypeDefaults(&cfg.Soft.File, &cfg.Hard.File)
	case *web.Lookup:
		v.SetTypeDefaults(&cfg.Soft.URL, &cfg.Hard.URL)
	}
}
