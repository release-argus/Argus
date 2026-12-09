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

// Package v1 provides the API for the webserver.
package v1

import (
	"github.com/release-argus/Argus/command"
	"github.com/release-argus/Argus/config"
	"github.com/release-argus/Argus/notify/shoutrrr"
	"github.com/release-argus/Argus/service"
	deployedver "github.com/release-argus/Argus/service/deployed_version"
	dvfile "github.com/release-argus/Argus/service/deployed_version/types/file"
	dvmanual "github.com/release-argus/Argus/service/deployed_version/types/manual"
	dvweb "github.com/release-argus/Argus/service/deployed_version/types/web"
	latestver "github.com/release-argus/Argus/service/latest_version"
	"github.com/release-argus/Argus/service/latest_version/filter"
	"github.com/release-argus/Argus/service/latest_version/filter/docker"
	"github.com/release-argus/Argus/service/latest_version/types/forgejo"
	"github.com/release-argus/Argus/service/latest_version/types/github"
	lvweb "github.com/release-argus/Argus/service/latest_version/types/web"
	"github.com/release-argus/Argus/util"
	apitype "github.com/release-argus/Argus/web/api/types"
	"github.com/release-argus/Argus/webhook"
)

//
// Defaults.
//

// convertAndCensorDefaults converts Defaults to API Type and censor secrets.
func convertAndCensorDefaults(input *config.Defaults) apitype.Defaults {
	if input == nil {
		return apitype.Defaults{}
	}

	// Convert to API Type, censoring secrets.
	apiDefaults := apitype.Defaults{
		Service: apitype.ServiceDefaults{
			Options: apitype.ServiceOptions{
				Interval:           input.Service.Options.Interval,
				SemanticVersioning: input.Service.Options.SemanticVersioning,
			},
			LatestVersion:         convertAndCensorLatestVersionDefaults(&input.Service.LatestVersion),
			DeployedVersionLookup: convertAndCensorDeployedVersionDefaults(&input.Service.DeployedVersionLookup),
			Dashboard: apitype.DashboardOptions{
				AutoApprove: input.Service.Dashboard.AutoApprove,
			},
			Command: convertCommands(input.Service.Command),
			Notify:  util.SortedKeys(input.Service.Notify),
			Webhook: util.SortedKeys(input.Service.Webhook),
		},
		Notify:  convertAndCensorNotifiersDefaults(input.Notify),
		Webhook: convertAndCensorWebhookDefaults(input.Webhook),
	}

	return apiDefaults
}

//
// Service.
//

// convertAndCensorService converts Service to API type, censoring any secrets.
func convertAndCensorService(input *service.Service) *apitype.Service {
	if input == nil {
		return nil
	}

	apiService := apitype.Service{}

	apiService.Name = input.Name
	apiService.Comment = input.Comment

	apiService.Options = apitype.ServiceOptions{
		Active:             input.Options.Active,
		Interval:           input.Options.Interval,
		SemanticVersioning: input.Options.SemanticVersioning,
	}

	apiService.LatestVersion = convertAndCensorLatestVersion(input.LatestVersion)
	apiService.DeployedVersionLookup = convertAndCensorDeployedVersionLookup(input.DeployedVersionLookup)
	if !input.NotifyFromDefaults {
		apiService.Notify = convertAndCensorNotifiers(input.Notify)
	}
	if !input.CommandFromDefaults {
		apiService.Command = convertCommands(input.Command)
	}
	if !input.WebhookFromDefaults {
		apiService.Webhook = convertAndCensorWebhooks(input.Webhook)
	}

	apiService.Dashboard = apitype.DashboardOptions{
		AutoApprove: input.Dashboard.AutoApprove,
		Icon:        input.Dashboard.Icon,
		IconLinkTo:  input.Dashboard.IconLinkTo,
		WebURL:      input.Dashboard.WebURL,
		Tags:        input.Dashboard.Tags,
	}

	return &apiService
}

// convertAndCensorLatestVersionForgejoHosts converts host-keyed Forgejo defaults to
// API Type, censoring each token.
func convertAndCensorLatestVersionForgejoHosts(
	input map[string]forgejo.HostDefaults,
) map[string]apitype.LatestVersionForgejoHostDefaults {
	if len(input) == 0 {
		return nil
	}

	hosts := make(map[string]apitype.LatestVersionForgejoHostDefaults, len(input))
	for host, entry := range input {
		hosts[host] = apitype.LatestVersionForgejoHostDefaults{
			URL:               entry.URL,
			AccessToken:       util.ValueUnlessZero(entry.AccessToken, util.SecretValue),
			AllowInvalidCerts: entry.AllowInvalidCerts,
		}
	}

	return hosts
}

// convertAndCensorDeployedVersionDefaults converts deployed_version defaults to API Type,
// censoring any secrets.
func convertAndCensorDeployedVersionDefaults(
	input *deployedver.Defaults,
) apitype.DeployedVersionLookupDefaults {
	var headers []apitype.Header
	for _, header := range input.URL.Headers {
		headers = append(headers, apitype.Header{Key: header.Key, Value: util.SecretValue})
	}

	return apitype.DeployedVersionLookupDefaults{
		Type: input.Type,
		URL: apitype.DeployedVersionLookupURLDefaults{
			AllowInvalidCerts: input.URL.AllowInvalidCerts,
			Method:            input.URL.Method,
			Headers:           headers,
		},
		File: apitype.DeployedVersionLookupFileDefaults{
			Regex:         input.File.Regex,
			RegexTemplate: input.File.RegexTemplate,
		},
	}
}

// convertAndCensorLatestVersionDefaults converts latest_version defaults to API Type,
// censoring any secrets.
func convertAndCensorLatestVersionDefaults(
	input *latestver.Defaults,
) apitype.LatestVersionDefaults {
	return apitype.LatestVersionDefaults{
		Type: input.Type,
		Common: apitype.LatestVersionCommonDefaults{
			Require: convertAndCensorLatestVersionRequireDefaults(&input.Common.Require),
		},
		Forgejo: apitype.LatestVersionForgejoDefaults{
			Common: apitype.LatestVersionForgejoCommonDefaults{
				UsePreRelease: input.Forgejo.Common.UsePreRelease,
			},
			Host: convertAndCensorLatestVersionForgejoHosts(input.Forgejo.Host),
		},
		GitHub: apitype.LatestVersionGitHubDefaults{
			AccessToken:   util.ValueUnlessZero(input.GitHub.AccessToken, util.SecretValue),
			UsePreRelease: input.GitHub.UsePreRelease,
		},
		URL: apitype.LatestVersionURLDefaults{
			AllowInvalidCerts: input.URL.AllowInvalidCerts,
		},
	}
}

//
// Latest Version.
//

// convertAndCensorLatestVersion converts Lookup to API Type, censoring any secrets.
func convertAndCensorLatestVersion(input latestver.Lookup) *apitype.LatestVersion {
	if input == nil {
		return nil
	}

	switch lv := input.(type) {
	case *forgejo.Lookup:
		return &apitype.LatestVersion{
			Type:              lv.Type,
			URL:               lv.URL,
			Host:              lv.Host,
			AccessToken:       util.ValueUnlessZero(lv.AccessToken, util.SecretValue),
			AllowInvalidCerts: lv.AllowInvalidCerts,
			UsePreRelease:     lv.UsePreRelease,
			URLCommands:       convertURLCommands(lv.URLCommands),
			Require:           convertAndCensorLatestVersionRequire(lv.Require),
		}
	case *github.Lookup:
		return &apitype.LatestVersion{
			Type:          lv.Type,
			URL:           lv.URL,
			AccessToken:   util.ValueUnlessZero(lv.AccessToken, util.SecretValue),
			UsePreRelease: lv.UsePreRelease,
			URLCommands:   convertURLCommands(lv.URLCommands),
			Require:       convertAndCensorLatestVersionRequire(lv.Require),
		}
	case *lvweb.Lookup:
		apiLV := &apitype.LatestVersion{
			Type:              lv.Type,
			URL:               lv.URL,
			AllowInvalidCerts: lv.AllowInvalidCerts,
			URLCommands:       convertURLCommands(lv.URLCommands),
			Require:           convertAndCensorLatestVersionRequire(lv.Require),
		}

		// Headers (censoring each value).
		if len(lv.Headers) > 0 {
			apiLV.Headers = make([]apitype.Header, len(lv.Headers))
			for i := range lv.Headers {
				apiLV.Headers[i] = apitype.Header{
					Key:   lv.Headers[i].Key,
					Value: util.SecretValue,
				}
			}
		}

		return apiLV
	}

	return nil
}

// convertAndCensorLatestVersionRequireDefaults converts RequireDefaults to API Type, censoring any secrets.
func convertAndCensorLatestVersionRequireDefaults(input *filter.RequireDefaults) *apitype.LatestVersionRequireDefaults {
	if input == nil {
		return nil
	}

	apiRequire := &apitype.LatestVersionRequireDefaults{
		Docker: apitype.RequireDockerDefaults{
			Type: input.Docker.Type,
			Tag:  input.Docker.Tag,
		},
	}

	if !input.Docker.Registry.IsZero() {
		registry := apitype.RequireDockerRegistriesDefaults{}
		if val := convertAndCensorRequireDockerRegistryDefaults(input.Docker.Registry.GHCR); val != nil {
			registry.GHCR = val
		}
		if val := convertAndCensorRequireDockerRegistryDefaults(input.Docker.Registry.Hub); val != nil {
			registry.Hub = val
		}
		if val := convertAndCensorRequireDockerRegistryDefaults(input.Docker.Registry.Quay); val != nil {
			registry.Quay = val
		}
		apiRequire.Docker.Registry = registry
	}

	return apiRequire
}

// convertAndCensorRequireDockerRegistryDefaults converts docker registry defaults
// to the API type, censoring any secrets.
func convertAndCensorRequireDockerRegistryDefaults(input docker.RegistryDefaults) apitype.RequireDockerRegistryDefaults {
	if input.IsZero() {
		return nil
	}

	switch v := input.(type) {
	case *docker.GHCRRegistryDefaults:
		if auth, ok := v.GetAuth().(*docker.GHCRAuthDefaults); ok {
			return &apitype.RequireDockerRegistryDefaultsToken{
				Token: util.ValueUnlessZero(auth.GetTokenSelf(), util.SecretValue),
			}
		}
	case *docker.QuayRegistryDefaults:
		if auth, ok := v.GetAuth().(*docker.QuayAuthDefaults); ok {
			return &apitype.RequireDockerRegistryDefaultsToken{
				Token: util.ValueUnlessZero(auth.GetTokenSelf(), util.SecretValue),
			}
		}
	case *docker.HubRegistryDefaults:
		if auth, ok := v.GetAuth().(*docker.HubAuthDefaults); ok {
			return &apitype.RequireDockerCheckRegistryDefaultsTokenWithUsername{
				Username: auth.GetUsernameSelf(),
				Token:    util.ValueUnlessZero(auth.GetTokenSelf(), util.SecretValue),
			}
		}
	}
	return nil
}

// convertAndCensorLatestVersionRequire converts Require to API Type, censoring any secrets.
func convertAndCensorLatestVersionRequire(input *filter.Require) *apitype.LatestVersionRequire {
	if input == nil {
		return nil
	}

	var dockerResp *apitype.RequireDocker
	if input.Docker != nil {
		dockerInput := input.Docker
		dockerAuth := dockerInput.GetAuth()
		dockerResp = &apitype.RequireDocker{
			Type:  dockerInput.GetTypeSelf(),
			Image: dockerInput.GetImageSelf(),
			Tag:   dockerInput.GetTagSelf(),
			Token: util.ValueUnlessZero(dockerAuth.GetTokenSelf(), util.SecretValue),
		}
		if a, ok := dockerAuth.(*docker.HubAuth); ok {
			dockerResp.Username = a.Username
		}
	}

	apiRequire := apitype.LatestVersionRequire{
		Command:      input.Command,
		Docker:       dockerResp,
		RegexContent: input.RegexContent,
		RegexVersion: input.RegexVersion,
	}

	return &apiRequire
}

// convertURLCommands converts URLCommands to API Type.
func convertURLCommands(input filter.URLCommands) apitype.URLCommands {
	if len(input) == 0 {
		return nil
	}

	urlCommands := make(apitype.URLCommands, len(input))
	for i, cmd := range input {
		urlCommands[i] = apitype.URLCommand{
			Type:     cmd.Type,
			Regex:    cmd.Regex,
			Index:    cmd.Index,
			Template: cmd.Template,
			Text:     cmd.Text,
			Old:      cmd.Old,
			New:      cmd.New,
		}
	}

	return urlCommands
}

//
// Deployed Version.
//

// convertAndCensorDeployedVersionLookup converts Lookup to API Type, censoring any secrets.
func convertAndCensorDeployedVersionLookup(input deployedver.Lookup) *apitype.DeployedVersionLookup {
	if input == nil {
		return nil
	}

	switch dvl := input.(type) {
	case *dvfile.Lookup:
		return &apitype.DeployedVersionLookup{
			Type:          util.ValueUnlessZero(dvl.Type, input.GetType()),
			Path:          dvl.Path,
			Regex:         dvl.Regex,
			RegexTemplate: dvl.RegexTemplate,
		}
	case *dvweb.Lookup:
		apiDVL := apitype.DeployedVersionLookup{
			Type:              util.ValueUnlessZero(dvl.Type, input.GetType()),
			Method:            dvl.Method,
			URL:               dvl.URL,
			AllowInvalidCerts: dvl.AllowInvalidCerts,
			TargetHeader:      dvl.TargetHeader,
			Headers:           nil,
			Body:              dvl.Body,
			JSON:              dvl.JSON,
			Regex:             dvl.Regex,
			RegexTemplate:     dvl.RegexTemplate,
		}

		// Basic auth.
		if dvl.BasicAuth != nil {
			apiDVL.BasicAuth = &apitype.BasicAuth{
				Username: dvl.BasicAuth.Username,
				Password: util.SecretValue,
			}
		}

		// Headers.
		apiDVL.Headers = make([]apitype.Header, len(dvl.Headers))
		for i := range dvl.Headers {
			apiDVL.Headers[i] = apitype.Header{
				Key:   dvl.Headers[i].Key,
				Value: util.SecretValue,
			}
		}

		return &apiDVL
	case *dvmanual.Lookup:
		return &apitype.DeployedVersionLookup{
			Type:    util.ValueUnlessZero(dvl.Type, input.GetType()),
			Version: dvl.Status.DeployedVersion(),
		}
	}

	return nil
}

//
// Notify.
//

// convertAndCensorNotifiersDefaults converts Shoutrrrs to Notifiers, censoring any secrets.
func convertAndCensorNotifiersDefaults(input shoutrrr.ShoutrrrsDefaults) apitype.Notifiers {
	if input == nil {
		return nil
	}

	notifiers := make(apitype.Notifiers, len(input))
	for name, notify := range input {
		n := &apitype.Notify{
			Type:      notify.Type,
			Options:   notify.Options,
			URLFields: notify.URLFields,
			Params:    notify.Params,
		}
		n.Censor(util.FirstNonDefault(notify.Type, name))
		notifiers[name] = n
	}

	return notifiers
}

// convertAndCensorNotifiers converts Shoutrrrs to API Type, censoring any secrets.
func convertAndCensorNotifiers(input shoutrrr.Shoutrrrs) apitype.Notifiers {
	if len(input) == 0 {
		return nil
	}

	notifiers := make(apitype.Notifiers, len(input))
	for name, notify := range input {
		n := &apitype.Notify{
			Type:      notify.Type,
			Options:   notify.Options,
			URLFields: notify.URLFields,
			Params:    notify.Params,
		}
		n.Censor(notify.GetType())
		notifiers[name] = n
	}

	return notifiers
}

//
// Command.
//

// convertCommands converts Commands to API type.
func convertCommands(input command.Commands) apitype.Commands {
	if len(input) == 0 {
		return nil
	}

	commands := make(apitype.Commands, len(input))
	for index, cmd := range input {
		commands[index] = apitype.Command(cmd)
	}

	return commands
}

//
// Webhook.
//

// convertAndCensorWebhooksDefaults converts WebhooksDefaults to API Type, censoring any secrets.
func convertAndCensorWebhooksDefaults(input webhook.WebhooksDefaults) apitype.Webhooks {
	if input == nil {
		return nil
	}

	webhooks := make(apitype.Webhooks, len(input))
	for name, wh := range input {
		webhooks[name] = convertAndCensorWebhookDefaults(*wh)
	}

	return webhooks
}

// convertAndCensorWebhookDefaults converts Defaults to API type, censoring any secrets.
func convertAndCensorWebhookDefaults(input webhook.Defaults) apitype.Webhook {
	apiElement := apitype.Webhook{
		Type:              input.Type,
		URL:               input.URL,
		AllowInvalidCerts: input.AllowInvalidCerts,
		Secret:            util.ValueUnlessZero(input.Secret, util.SecretValue),
		Headers:           convertWebhookHeaders(input.Headers),
		DesiredStatusCode: input.DesiredStatusCode,
		Delay:             input.Delay,
		MaxTries:          input.MaxTries,
		SilentFails:       input.SilentFails,
	}
	apiElement.Censor()

	return apiElement
}

// convertAndCensorWebhooks converts Webhooks to API Type, censoring any secrets.
func convertAndCensorWebhooks(input webhook.Webhooks) apitype.Webhooks {
	if input == nil {
		return nil
	}

	webhooks := make(apitype.Webhooks, len(input))
	for index, wh := range input {
		webhooks[index] = convertAndCensorWebhook(wh)
	}

	return webhooks
}

// convertAndCensorWebhook converts Webhook to API type, censoring any secrets.
func convertAndCensorWebhook(input *webhook.Webhook) apitype.Webhook {
	if input == nil {
		return apitype.Webhook{}
	}

	apiElement := apitype.Webhook{
		Type:              input.Type,
		URL:               input.URL,
		AllowInvalidCerts: input.AllowInvalidCerts,
		Secret:            util.ValueUnlessZero(input.Secret, util.SecretValue),
		Headers:           convertWebhookHeaders(input.Headers),
		DesiredStatusCode: input.DesiredStatusCode,
		Delay:             input.Delay,
		MaxTries:          input.MaxTries,
		SilentFails:       input.SilentFails,
	}
	apiElement.Censor()

	return apiElement
}

// convertWebhookHeaders converts Webhook Headers to API type.
func convertWebhookHeaders(input webhook.Headers) []apitype.Header {
	if len(input) == 0 {
		return nil
	}

	apiHeaders := make([]apitype.Header, len(input))
	for index, header := range input {
		apiHeaders[index] = apitype.Header(header)
	}

	return apiHeaders
}
