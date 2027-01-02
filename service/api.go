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

// Package service provides the service functionality for Argus.
package service

import (
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/release-argus/Argus/config/decode"
	"github.com/release-argus/Argus/internal/logx"
	"github.com/release-argus/Argus/notify/shoutrrr"
	shoutrrr_types "github.com/release-argus/Argus/notify/shoutrrr/types"
	deployedver "github.com/release-argus/Argus/service/deployed_version"
	dvmanual "github.com/release-argus/Argus/service/deployed_version/types/manual"
	latestver "github.com/release-argus/Argus/service/latest_version"
	"github.com/release-argus/Argus/service/shared"
	"github.com/release-argus/Argus/util"
	"github.com/release-argus/Argus/webhook"
)

// secretRefs contains the indexes to use for SecretValues.
type secretRefs struct {
	ID                    string                           `json:"id"`
	LatestVersion         shared.VSecretRef                `json:"latest_version,omitzero"`
	DeployedVersionLookup shared.VSecretRef                `json:"deployed_version,omitzero"`
	Notify                map[string]shared.OldStringIndex `json:"notify,omitempty"`
	Webhook               map[string]shared.WHSecretRef    `json:"webhook,omitempty"`
}

type secretRefsIncoming struct {
	ID                    string                  `json:"id"`
	LatestVersion         shared.VSecretRef       `json:"latest_version,omitzero"`
	DeployedVersionLookup shared.VSecretRef       `json:"deployed_version,omitzero"`
	Notify                []shared.OldStringIndex `json:"notify,omitempty"`
	Webhook               []shared.WHSecretRef    `json:"webhook,omitempty"`
}

// UnmarshalJSON implements json.Unmarshaler for oldSecretRefs.
//
// The Web API represents Notify and Webhook entries as lists,
// but internally they are stored as maps keyed by each entry's ID field.
func (o *secretRefs) UnmarshalJSON(data []byte) error {
	var aux secretRefsIncoming
	if err := decode.Unmarshal("json", data, &aux); err != nil {
		return err //nolint:wrapcheck
	}

	o.ID = aux.ID
	o.LatestVersion = aux.LatestVersion
	o.DeployedVersionLookup = aux.DeployedVersionLookup

	// Convert Notify array -> map
	if aux.Notify != nil {
		o.Notify = make(map[string]shared.OldStringIndex, len(aux.Notify))
		for _, n := range aux.Notify {
			o.Notify[n.Name] = n
		}
	}

	// Convert Webhook array -> map
	if aux.Webhook != nil {
		o.Webhook = make(map[string]shared.WHSecretRef, len(aux.Webhook))
		for _, wh := range aux.Webhook {
			o.Webhook[wh.Name] = wh
		}
	}

	return nil
}

// checkIDs returns an error if any ID would not survive a save to the YAML config.
func (o *secretRefs) checkIDs() error {
	if !decode.IsYAMLKey(o.ID) {
		return errUnsupportedID("id", o.ID)
	}
	for _, id := range util.SortedKeys(o.Notify) {
		if !decode.IsYAMLKey(id) {
			return &decode.ErrKeyField{Key: "notify", Err: errUnsupportedID("name", id)}
		}
	}
	for _, id := range util.SortedKeys(o.Webhook) {
		if !decode.IsYAMLKey(id) {
			return &decode.ErrKeyField{Key: "webhook", Err: errUnsupportedID("name", id)}
		}
	}
	return nil
}

// errUnsupportedID returns the error for an ID that the YAML config cannot hold.
func errUnsupportedID(key, id string) error {
	return &decode.ErrField{
		Key:         key,
		Value:       id,
		Description: "cannot be saved as a YAML key, use a different name",
	}
}

// decodeServiceFromPayload decodes a Service from JSON (overridable for tests).
// see [DecodeService].
var decodeServiceFromPayload = DecodeService

// FromPayload creates a new/edited Service from a payload.
func FromPayload(
	previous *Service,
	payload *io.ReadCloser,

	defaultsCfg DefaultsConfig,
	notifyCfg shoutrrr.Config,
	whCfg webhook.Config,
) (*Service, error) {
	var raw []byte
	raw, err := io.ReadAll(*payload)
	if err != nil {
		return nil, err //nolint:wrapcheck
	}

	// SecretRefs.
	var secretRefs secretRefs
	if err := decode.Unmarshal("json", raw, &secretRefs); err != nil {
		return nil, fmt.Errorf("unmarshal service payload: %w", err)
	}
	if err := secretRefs.checkIDs(); err != nil {
		return nil, err
	}

	field, err := decodeServiceFromPayload(
		"json", raw,
		secretRefs.ID,
		defaultsCfg, notifyCfg, whCfg,
	)
	if err != nil {
		return nil, err
	}
	if field == nil {
		return nil, errors.New("no service created from payload")
	}

	// Channels.
	field.Status.AnnounceChannel = defaultsCfg.Hard.Status.AnnounceChannel
	field.Status.DatabaseChannel = defaultsCfg.Hard.Status.DatabaseChannel
	field.Status.SaveChannel = defaultsCfg.Hard.Status.SaveChannel

	// If EDIT, give the secrets from the previous.
	field.giveSecrets(previous, secretRefs)
	// If EDIT, keep the state of unchanged Actions.
	field.carryOver(previous)

	// Turn Active true into nil.
	if field.Options.GetActive() {
		field.Options.Active = nil
	}

	if err, _ := field.CheckValues(); err != nil {
		return nil, err
	}
	if err := field.Notify.CheckURLs(); err != nil {
		return nil, &decode.ErrKeyField{
			Key: "notify",
			Err: err,
		}
	}
	return field, nil
}

// CheckFetches verifies that, if set, the LatestVersion and DeployedVersion can be retrieved,
// filling any version the Service lacks.
func (s *Service) CheckFetches() error {
	// Don't check if the Service is inactive.
	if !s.Options.GetActive() {
		return nil
	}

	logFrom := logx.LogFrom{Primary: s.ID, Secondary: "CheckFetches"}

	// A copy finding a different version leaves it for Track to handle.
	var versionPending bool

	// Fetch latest version.
	if s.LatestVersion != nil {
		lookup := s.LatestVersion
		if s.Status.LatestVersion() != "" {
			lookup = lookup.Copy(s.Status.Copy(false))
		}
		if _, err := lookup.Query(
			false,
			logFrom,
		); err != nil {
			return fmt.Errorf("latest_version fetches failed: %w", err)
		}
		versionPending = lookup.GetStatus().LatestVersion() != s.Status.LatestVersion()
	}

	// Fetch deployed version.
	if s.DeployedVersionLookup != nil && s.DeployedVersionLookup.GetType() != dvmanual.Type {
		lookup := s.DeployedVersionLookup
		if s.Status.DeployedVersion() != "" {
			lookup = lookup.Copy(s.Status.Copy(false))
		}
		if err := lookup.Query(
			false,
			logFrom,
		); err != nil {
			return fmt.Errorf("deployed_version fetches failed: %w", err)
		}
		versionPending = versionPending || lookup.GetStatus().DeployedVersion() != s.Status.DeployedVersion()
	}

	// Track queries straight away to handle what a copy found, else waits an interval.
	if versionPending {
		s.Status.SetLastQueried(time.Time{}.Format(time.RFC3339))
	} else {
		s.Status.SetLastQueried("")
	}
	return nil
}

// giveSecrets replaces `SecretValue` in this Service with the corresponding value from oldService,
// using secretRefs to locate secrets in maps/lists.
func (s *Service) giveSecrets(oldService *Service, secretRefs secretRefs) {
	if oldService == nil {
		// A new Service has no secrets to give, but its Notify JSON may hold old indices and keys.
		s.giveSecretsNotify(nil, nil)
		return
	}

	// Latest Version.
	s.giveSecretsLatestVersion(oldService.LatestVersion, &secretRefs.LatestVersion)
	// Deployed Version.
	s.giveSecretsDeployedVersion(oldService.DeployedVersionLookup, &secretRefs.DeployedVersionLookup)
	// Notify.
	s.giveSecretsNotify(oldService.Notify, secretRefs.Notify)
	// Webhook.
	s.giveSecretsWebhook(oldService.Webhook, secretRefs.Webhook)

	// Keep LatestVersion if the LatestVersion Lookup is unchanged.
	sameLatestVersion := latestver.IsEqual(s.LatestVersion, oldService.LatestVersion)
	if sameLatestVersion {
		s.Status.SetLatestVersion(oldService.Status.LatestVersion(), oldService.Status.LatestVersionTimestamp(), false)
		s.Status.SetLastQueried(oldService.Status.LastQueried())
	}
	// Keep DeployedVersion if the DeployedVersionLookup is unchanged.
	if deployedver.IsEqual(s.DeployedVersionLookup, oldService.DeployedVersionLookup) &&
		oldService.Options.SameSemanticVersioning(&s.Options) {
		s.Status.SetDeployedVersion(oldService.Status.DeployedVersion(), oldService.Status.DeployedVersionTimestamp(), false)
	}
	// Keep ApprovedVersion last, as SetApprovedVersion compares LatestVersion to DeployedVersion.
	if sameLatestVersion {
		s.Status.SetApprovedVersion(oldService.Status.ApprovedVersion(), false)
	}
}

// giveSecretsLatestVersion copies secrets from oldLatestVersion into the receiver's LatestVersion.
func (s *Service) giveSecretsLatestVersion(oldLatestVersion latestver.Lookup, secretRefs *shared.VSecretRef) {
	if s == nil || s.LatestVersion == nil || oldLatestVersion == nil {
		return
	}

	s.LatestVersion.InheritSecrets(oldLatestVersion, secretRefs)
}

// giveSecretsDeployedVersion copies secrets from oldDeployedVersion into the receiver's DeployedVersionLookup.
func (s *Service) giveSecretsDeployedVersion(oldDeployedVersion deployedver.Lookup, secretRefs *shared.VSecretRef) {
	if s.DeployedVersionLookup == nil || oldDeployedVersion == nil {
		return
	}

	s.DeployedVersionLookup.InheritSecrets(oldDeployedVersion, secretRefs)
}

// giveSecretsNotify copies secrets from oldNotifiers into the receiver's Notify.
func (s *Service) giveSecretsNotify(oldNotifiers shoutrrr.Shoutrrrs, secretRefs map[string]shared.OldStringIndex) {
	for i, notify := range s.Notify {
		// {OldIndex: "disc", Type: "discord", ...} - SecretValue maps to values in the 'disc' Notify.
		sType := notify.GetType()
		var oldURLFields, oldParams map[string]string
		// Restore only from the same type, as another type may show what this one censors.
		oldIndex := secretRefs[i].OldIndex
		if old := oldNotifiers[oldIndex]; oldIndex != "" && old != nil && old.GetType() == sType {
			oldURLFields, oldParams = old.URLFields, old.Params
		}

		// Restore without a same-type old Notify too, to drop the old indices and keys referenced.
		safeFields := shoutrrr_types.SafeFieldsOf(sType)
		safeFields.RestoreURLFields(oldURLFields, notify.URLFields)
		safeFields.RestoreParams(oldParams, notify.Params)
	}
}

// giveSecretsWebhook copies secrets from oldWebhooks into the receiver's Webhook.
func (s *Service) giveSecretsWebhook(oldWebhooks webhook.Webhooks, secretRefs map[string]shared.WHSecretRef) {
	if s.Webhook == nil || oldWebhooks == nil ||
		len(secretRefs) == 0 {
		return
	}

	for i, wh := range s.Webhook {
		// {OldIndex: "update", Type: "github", ...} - SecretValue maps values in the 'update' Webhook.
		// Map SecretValue in `i` to this index.
		oldIndex := secretRefs[i].OldIndex
		// Not a reference to an old Webhook?
		if oldIndex == "" {
			continue
		}
		// Reference doesn't exist?.
		oldWebhook := oldWebhooks[oldIndex]
		if oldWebhook == nil {
			continue
		}
		whSecretRefs := secretRefs[i]

		// secret.
		if wh.Secret == util.SecretValue {
			wh.Secret = oldWebhook.Secret
		}

		// headers.
		// Check we have headers in old and new.
		if wh.Headers != nil && oldWebhook.Headers != nil ||
			len(whSecretRefs.Headers) != 0 {
			for headerIndex := range wh.Headers {
				// Skip if out of range,
				// or not referencing a secret of an existing header.
				if headerIndex >= len(whSecretRefs.Headers) ||
					wh.Headers[headerIndex].Value != util.SecretValue {
					continue
				}

				// Index for this headers secret in the old Service.
				// Map SecretValue in `i.hI` to this index.
				oldHeaderIndex := whSecretRefs.Headers[headerIndex].OldIndex
				// Decode header, or not referencing a previous secret.
				if oldHeaderIndex == nil || len(oldWebhook.Headers) <= *oldHeaderIndex {
					continue
				}

				// Set the new header value to the old one.
				wh.Headers[headerIndex].Value = oldWebhook.Headers[*oldHeaderIndex].Value
			}
		}
	}
}

// carryOver keeps the fail state and next runnable time of each unchanged Action in oldService.
//
// A changed LatestVersion lookup may have found the wrong version, so every Action then starts fresh.
func (s *Service) carryOver(oldService *Service) {
	if oldService == nil ||
		!latestver.IsEqual(s.LatestVersion, oldService.LatestVersion) {
		return
	}

	s.CommandController.CarryOverFrom(oldService.CommandController)
	s.Webhook.CarryOverFrom(oldService.Webhook)
}
