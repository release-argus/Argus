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
	"bytes"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"time"

	"github.com/release-argus/Argus/auth/rbac"
	"github.com/release-argus/Argus/auth/store"
	"github.com/release-argus/Argus/config/decode"
	"github.com/release-argus/Argus/internal/logx"
	"github.com/release-argus/Argus/notify/shoutrrr"
	"github.com/release-argus/Argus/service"
	"github.com/release-argus/Argus/service/dashboard"
	deployedver "github.com/release-argus/Argus/service/deployed_version"
	dvbase "github.com/release-argus/Argus/service/deployed_version/types/base"
	latestver "github.com/release-argus/Argus/service/latest_version"
	"github.com/release-argus/Argus/service/latest_version/types/forge"
	opt "github.com/release-argus/Argus/service/option"
	"github.com/release-argus/Argus/service/shared"
	"github.com/release-argus/Argus/service/status"
	serviceinfo "github.com/release-argus/Argus/service/status/info"
	"github.com/release-argus/Argus/util"
	apitype "github.com/release-argus/Argus/web/api/types"
)

// mayUpdateService reports whether the request's identity holds service:update
// on the given service id / tags. Always true when auth is disabled.
func (api *API) mayUpdateService(r *http.Request, serviceID string, tags []string) bool {
	if api.auth == nil {
		return true
	}

	authCtx := authContextFrom(r)
	target := rbac.Target{ServiceID: serviceID, Tags: tags}
	return authCtx != nil &&
		authCtx.Permissions.Allowed(rbac.ResourceService, rbac.ActionUpdate, &target)
}

// mayUpdateAnyService reports whether the request's identity holds service:update
// globally. Always true when auth is disabled.
func (api *API) mayUpdateAnyService(r *http.Request) bool {
	if api.auth == nil {
		return true
	}

	authCtx := authContextFrom(r)
	return authCtx != nil &&
		authCtx.Permissions.Allowed(rbac.ResourceService, rbac.ActionUpdate, nil)
}

// renameServiceGrants moves service-scoped permission grants from oldID to newID
// when a service's ID changes. Rows moved and rows merged are returned to
// restore grants in cases where the service move fails (ok=false).
// It is a no-op unless auth is enabled and the ID actually changed.
func (api *API) renameServiceGrants(
	w http.ResponseWriter, r *http.Request,
	reqType serviceAction,
	oldID, newID string,
	logFrom logx.LogFrom,
) (move *store.ServiceScopeMove, ok bool) {
	if api.auth == nil || reqType != actionEdit || oldID == newID {
		return nil, true
	}

	ctx, cancel := detachedContext(r)
	defer cancel()
	move, err := api.auth.Store.RenameServiceScopeRefs(ctx, oldID, newID)
	if err != nil {
		logx.Error(err, logFrom, true)
		failRequest(&w,
			fmt.Errorf(
				"edit %q failed, could not move its permission grants to %q",
				oldID, newID,
			),
			http.StatusInternalServerError,
		)
		return nil, false
	}
	return move, true
}

// restoreServiceGrants puts back what renameServiceGrants moved, after the
// service move it accompanied failed. A failure here is only logged.
func (api *API) restoreServiceGrants(
	r *http.Request,
	move *store.ServiceScopeMove,
	logFrom logx.LogFrom,
) {
	if move == nil {
		return
	}

	ctx, cancel := detachedContext(r)
	defer cancel()
	if err := api.auth.Store.UndoServiceScopeMove(ctx, move); err != nil {
		logx.Error(
			fmt.Errorf(
				"could not move the permission grants of %q back to %q: %w",
				move.To(), move.From(), err,
			),
			logFrom, true)
	}
}

// httpLatestVersionRefreshUncreated handles GET /api/v1/latest_version/refresh_uncreated:
// creating a latest version lookup and querying it.
//
// Query parameters:
//
//	semantic_versioning: Optional boolean parameter to override semantic versioning defaults.
//	overrides: Required parameter to provide parameters for the version lookup.
//
// Response:
//
//	200 OK: JSON object containing the refreshed version and the current UTC datetime.
//	400 Bad Request: Error message.
func (api *API) httpLatestVersionRefreshUncreated(w http.ResponseWriter, r *http.Request) {
	logFrom := logx.LogFrom{Primary: "httpVersionRefreshUncreated_Latest", Secondary: getIP(r)}

	queryParams := r.URL.Query()

	overrides := queryParams.Get("overrides")
	// Verify overrides are provided.
	if overrides == "" {
		err := errors.New("overrides: <required>")
		logx.Warn(err, logFrom, true)
		failRequest(&w, err, http.StatusBadRequest)
		return
	}

	// Status
	svcStatus := status.Status{}
	svcStatus.Init(
		0, 0, 0,
		status.ServiceInfo{
			ID: logFrom.Primary,
		},
		&dashboard.Options{},
	)

	// Options
	options, _ := opt.Decode(
		"json", []byte("{}"),
		opt.DefaultsConfig{
			Soft: api.Config.Defaults.Service.LatestVersion.Common.Options,
			Hard: api.Config.HardDefaults.Service.LatestVersion.Common.Options,
		},
	)
	options.SemanticVersioning = util.StringToBoolPtr(queryParams.Get("semantic_versioning"))

	// Create the LatestVersionLookup.
	lv, err := latestver.Decode(
		"json", []byte(overrides),
		options,
		&svcStatus,
		latestver.DefaultsConfig{
			Soft: &api.Config.Defaults.Service.LatestVersion,
			Hard: &api.Config.HardDefaults.Service.LatestVersion,
		},
	)
	if err == nil {
		err = lv.CheckValues()
	}
	// Error creating/validating the LatestVersionLookup.
	if err != nil {
		logx.Warn(err, logFrom, true)
		failRequest(&w, err, http.StatusBadRequest)
		return
	}

	// Query the latest version lookup.
	if _, err := lv.Query(false, logFrom); err != nil {
		failRequest(&w, err, http.StatusBadRequest)
		return
	}
	version := lv.GetStatus().LatestVersion()

	// Return the version found.
	api.writeJSON(
		w,
		apitype.RefreshAPI{
			Version: version,
			Date:    time.Now().UTC(),
		},
		logFrom,
	)
}

// httpDeployedVersionRefreshUncreated handles GET /api/v1/deployed_version/refresh_uncreated:
// creating a deployed version lookup and querying it.
//
// Query parameters:
//
//	semantic_versioning: Optional boolean parameter to override semantic versioning defaults.
//	overrides: Required parameter to provide parameters for the version lookup.
//
// Response:
//
//	200 OK: JSON object containing the refreshed version and the current UTC datetime.
//	400 Bad Request: Error message.
func (api *API) httpDeployedVersionRefreshUncreated(w http.ResponseWriter, r *http.Request) {
	logFrom := logx.LogFrom{Primary: "httpVersionRefreshUncreated_Deployed", Secondary: getIP(r)}

	queryParams := r.URL.Query()
	overrides := queryParams.Get("overrides")

	// Verify overrides are provided.
	if overrides == "" {
		err := errors.New("overrides: <required>")
		logx.Warn(err, logFrom, true)
		failRequest(&w, err, http.StatusBadRequest)
		return
	}

	// Status
	svcStatus := status.Status{}
	svcStatus.Init(
		0, 0, 0,
		status.ServiceInfo{
			ID: logFrom.Primary,
		},
		&dashboard.Options{},
	)

	// Options.
	options, _ := opt.Decode(
		"json", []byte("{}"),
		opt.DefaultsConfig{
			Soft: api.Config.Defaults.Service.LatestVersion.Common.Options,
			Hard: api.Config.HardDefaults.Service.LatestVersion.Common.Options,
		},
	)
	options.SemanticVersioning = util.StringToBoolPtr(queryParams.Get("semantic_versioning"))

	// Create the DeployedVersionLookup.
	dvl, err := deployedver.Decode(
		"json", []byte(overrides),
		options,
		&svcStatus,
		dvbase.DefaultsConfig{
			Soft: &api.Config.Defaults.Service.DeployedVersionLookup,
			Hard: &api.Config.HardDefaults.Service.DeployedVersionLookup,
		},
	)
	if err == nil {
		err = dvl.CheckValues()
	}
	// Error creating/validating the DeployedVersionLookup.
	if err != nil {
		logx.Warn(err, logFrom, true)
		failRequest(&w, err, http.StatusBadRequest)
		return
	}

	// Query the deployed version lookup.
	if err := dvl.Query(false, logFrom); err != nil {
		failRequest(&w, err, http.StatusBadRequest)
		return
	}
	version := dvl.GetStatus().DeployedVersion()

	// Return the version found.
	api.writeJSON(
		w,
		apitype.RefreshAPI{
			Version: version,
			Date:    time.Now().UTC(),
		},
		logFrom,
	)
}

// httpLatestVersionRefresh handles GET /api/v1/latest_version/refresh:
// refreshing the latest version of the target service.
//
// Query parameters:
//
//	service_id: The ID of the Service to refresh the LatestVersion of.
//	overrides: Optional parameter to provide parameters for the version lookup.
//	semantic_versioning: Optional boolean parameter to override semantic versioning defaults.
//
// Response:
//
//	200 OK: JSON object containing the refreshed version and the current UTC datetime.
//	400 Bad Request: Error message.
//	403 Forbidden: with 'overrides' set, but no service:update on the service.
//	429 Too Many Requests: the source rate-limited the query.
func (api *API) httpLatestVersionRefresh(w http.ResponseWriter, r *http.Request) {
	logFrom := logx.LogFrom{Primary: "httpVersionRefresh_Latest", Secondary: getIP(r)}
	// Service to refresh.
	serviceID, ok := requireQueryParam(w, r, "service_id")
	if !ok {
		return
	}

	// Refreshes take the per-service lock shared; reject if an edit/delete holds it.
	op := api.acquireServiceOp(serviceID)
	defer api.releaseServiceOp(serviceID, op)
	if !op.mu.TryRLock() {
		failRequest(
			&w,
			fmt.Errorf("refresh %q failed, another operation is in progress for this service", serviceID),
			http.StatusConflict,
		)
		return
	}
	defer op.mu.RUnlock()

	queryParams := r.URL.Query()

	// Check whether service exists.
	api.Config.OrderMu.RLock()
	svc := api.Config.Service[serviceID]
	api.Config.OrderMu.RUnlock()
	if svc == nil {
		err := fmt.Errorf("service %q not found", serviceID)
		logx.Warn(err, logFrom, true)
		failRequest(&w, err, http.StatusNotFound)
		return
	}

	// Parameters
	var (
		overrides          = queryParams.Get("overrides")
		semanticVersioning = getParam(queryParams, "semantic_versioning")
	)

	var overrideBytes []byte
	// SecretRefs.
	var secretRefs *shared.VSecretRef
	if overrides != "" {
		// Require service:update to inherit secrets.
		if !api.mayUpdateService(r, serviceID, svc.Dashboard.Tags) {
			failRequest(&w, errForbidden, http.StatusForbidden)
			return
		}
		overrideBytes = []byte(overrides)
		if err := decode.Unmarshal("json", overrideBytes, &secretRefs); err != nil {
			logx.Warn(err, logFrom, true)
			failRequest(&w, err, http.StatusBadRequest)
			return
		}
	}

	// Query the latest version lookup.
	version, announce, err := latestver.Refresh(
		svc.LatestVersion,
		overrideBytes,
		semanticVersioning,
		secretRefs,
		latestver.DefaultsConfig{
			Soft: &api.Config.Defaults.Service.LatestVersion,
			Hard: &api.Config.HardDefaults.Service.LatestVersion,
		},
	)
	if announce {
		svc.HandleUpdateActions(true)
	}
	if err != nil {
		failRequest(&w, err, latestVersionRefreshStatus(err))
		return
	}

	// Return the version found.
	api.writeJSON(
		w,
		apitype.RefreshAPI{
			Version: version,
			Date:    time.Now().UTC(),
		},
		logFrom,
	)
}

// latestVersionRefreshStatus returns the HTTP status for a failed latest_version refresh.
func latestVersionRefreshStatus(err error) int {
	if errors.Is(err, forge.ErrRateLimited) {
		return http.StatusTooManyRequests
	}
	return http.StatusBadRequest
}

// httpDeployedVersionRefresh handles GET /api/v1/deployed_version/refresh:
// refreshing the deployed version of the target service.
//
// Query parameters:
//
//	service_id: The ID of the Service to refresh the DeployedVersion of.
//	overrides: Optional parameter to provide parameters for the version lookup.
//	semantic_versioning: Optional boolean parameter to override semantic versioning defaults.
//
// Response:
//
//	200 OK: JSON object containing the refreshed version and the current UTC datetime.
//	400 Bad Request: Error message.
//	403 Forbidden: with 'overrides' set, but no service:update on the service.
func (api *API) httpDeployedVersionRefresh(w http.ResponseWriter, r *http.Request) {
	logFrom := logx.LogFrom{Primary: "httpVersionRefresh_Deployed", Secondary: getIP(r)}
	// Service to refresh.
	serviceID, ok := requireQueryParam(w, r, "service_id")
	if !ok {
		return
	}

	// Refreshes take the per-service lock shared; reject if an edit/delete holds it.
	op := api.acquireServiceOp(serviceID)
	defer api.releaseServiceOp(serviceID, op)
	if !op.mu.TryRLock() {
		failRequest(
			&w,
			fmt.Errorf("refresh %q failed, another operation is in progress for this service", serviceID),
			http.StatusConflict,
		)
		return
	}
	defer op.mu.RUnlock()

	queryParams := r.URL.Query()

	// Check whether service exists.
	api.Config.OrderMu.RLock()
	svc := api.Config.Service[serviceID]
	api.Config.OrderMu.RUnlock()
	if svc == nil {
		err := fmt.Errorf("service %q not found", serviceID)
		logx.Warn(err, logFrom, true)
		failRequest(&w, err, http.StatusNotFound)
		return
	}

	// Parameters.
	var (
		overrides          = queryParams.Get("overrides")
		semanticVersioning = getParam(queryParams, "semantic_versioning")
	)

	var overrideBytes []byte
	// SecretRefs.
	var secretRefs *shared.VSecretRef
	if overrides != "" {
		// Require service:update to inherit secrets.
		if !api.mayUpdateService(r, serviceID, svc.Dashboard.Tags) {
			failRequest(&w, errForbidden, http.StatusForbidden)
			return
		}
		overrideBytes = []byte(overrides)
		if err := decode.Unmarshal("json", overrideBytes, &secretRefs); err != nil {
			logx.Warn(err, logFrom, true)
			failRequest(&w, err, http.StatusBadRequest)
			return
		}
	}

	// Existing DeployedVersionLookup?
	var previousType string
	dvl := svc.DeployedVersionLookup
	// Must create the DeployedVersionLookup if it doesn't exist.
	if dvl == nil {
		if overrides == "" {
			err := errors.New("missing required parameter: overrides")
			failRequest(&w, err, http.StatusBadRequest)
			return
		}

		// Status
		svcStatus := status.Status{}
		svcStatus.Init(
			0, 0, 0,
			status.ServiceInfo{
				ID: logFrom.Primary,
			},
			&dashboard.Options{},
		)

		dvl, _ = deployedver.Decode(
			"json", overrideBytes,
			&svc.Options,
			&svcStatus,
			dvbase.DefaultsConfig{
				Soft: &api.Config.Defaults.Service.DeployedVersionLookup,
				Hard: &api.Config.HardDefaults.Service.DeployedVersionLookup,
			},
		)
	} else {
		previousType = dvl.GetType()
	}

	// Query the deployed version lookup.
	version, err := deployedver.Refresh(
		dvl,
		previousType,
		overrideBytes,
		semanticVersioning,
		secretRefs,
	)
	if err != nil {
		failRequest(&w, err, http.StatusBadRequest)
		return
	}

	// Return the version found.
	api.writeJSON(
		w,
		apitype.RefreshAPI{
			Version: version,
			Date:    time.Now().UTC(),
		},
		logFrom,
	)
}

// httpServiceDetail handles GET /api/v1/service/config: sending details about
// a Service.
//
// Query parameters:
//
//	service_id: The ID of the Service to get details for.
//
// Response:
//
//	200 OK: JSON object containing the service details.
func (api *API) httpServiceDetail(w http.ResponseWriter, r *http.Request) {
	logFrom := logx.LogFrom{Primary: "httpServiceDetail", Secondary: getIP(r)}
	// Service to get details of.
	serviceID, ok := requireQueryParam(w, r, "service_id")
	if !ok {
		return
	}

	// Find the Service.
	api.Config.OrderMu.RLock()
	svc := api.Config.Service[serviceID]
	// Convert to API Type, censoring secrets.
	serviceConfig := convertAndCensorService(svc)
	api.Config.OrderMu.RUnlock()

	if svc == nil {
		err := fmt.Errorf("service %q not found", serviceID)
		logx.Warn(err, logFrom, true)
		failRequest(&w, err, http.StatusNotFound)
		return
	}

	// Convert to JSON type that swaps slices for lists.
	serviceJSON := apitype.ServiceEdit{
		Name:                  serviceConfig.Name,
		Comment:               serviceConfig.Comment,
		Options:               serviceConfig.Options,
		LatestVersion:         serviceConfig.LatestVersion,
		Command:               serviceConfig.Command,
		Notify:                serviceConfig.Notify.Flatten(),
		Webhook:               serviceConfig.Webhook.Flatten(),
		DeployedVersionLookup: serviceConfig.DeployedVersionLookup,
		Dashboard:             serviceConfig.Dashboard,
		Status:                serviceConfig.Status,
	}

	api.writeJSON(w, serviceJSON, logFrom)
}

// httpOtherServiceDetails handles GET /api/v1/service/defaults: sending details
// about the global notify/webhooks, defaults and hard defaults.
//
// Response:
//
//	200 OK: JSON object containing the global details.
func (api *API) httpOtherServiceDetails(w http.ResponseWriter, r *http.Request) {
	logFrom := logx.LogFrom{Primary: "httpOtherServiceDetails", Secondary: getIP(r)}

	// Convert to JSON type that swaps slices for lists.
	api.writeJSON(
		w,
		apitype.Config{
			HardDefaults: convertAndCensorDefaults(&api.Config.HardDefaults),
			Defaults:     convertAndCensorDefaults(&api.Config.Defaults),
			Notify:       convertAndCensorNotifiersDefaults(api.Config.Notify),
			Webhook:      convertAndCensorWebhooksDefaults(api.Config.Webhook),
		},
		logFrom,
	)
}

// httpTemplateParse handles GET /api/v1/template: parsing a template
// with the provided (or default parameters).
//
// Query parameters:
//
//	service_id: The ID of the Service to get the default parameters from.
//	template: The template to parse.
//	params: Optional JSON object containing the parameters to override the defaults.
//		id: string
//		name: string
//		url: string
//		icon: string
//		icon_link_to: string
//		web_url: string
//		approved_version: string
//		deployed_version: string
//		latest_version: string
//
// Response:
//
//	200 OK: JSON object containing the parsed template.
func (api *API) httpTemplateParse(w http.ResponseWriter, r *http.Request) {
	logFrom := logx.LogFrom{Primary: "httpTemplateParse", Secondary: getIP(r)}

	// Extract query parameters.
	serviceID, ok := requireQueryParam(w, r, "service_id")
	if !ok {
		return
	}
	template, ok := requireQueryParam(w, r, "template")
	if !ok {
		return
	}
	params := r.URL.Query().Get("params")

	fullParams := serviceinfo.ServiceInfo{}

	// Fetch default parameters from the service configuration.
	api.Config.OrderMu.RLock()
	defer api.Config.OrderMu.RUnlock()
	serviceConfig, exists := api.Config.Service[serviceID]
	// Decode default parameters.
	if exists {
		fullParams = serviceConfig.Status.GetServiceInfo()
	}

	if e := util.CheckTemplate(template); !e {
		failRequest(
			&w,
			errors.New("failed to parse template"),
			http.StatusBadRequest,
		)
		return
	}

	// Override with query parameters.
	if params != "" {
		if err := decode.Unmarshal("json", []byte(params), &fullParams); err != nil {
			failRequest(
				&w,
				fmt.Errorf("invalid 'params' query parameter format - %w", err),
				http.StatusBadRequest,
			)
			return
		}
	}

	// Expand any environment variables in the template.
	template = util.EvalEnvVars(template)

	// Decode the template with the parameters.
	parsed := util.TemplateString(template, fullParams)

	// Respond with the parsed template.
	api.writeJSON(w, map[string]string{"parsed": parsed}, logFrom)
}

// serviceAction distinguishes a create from an edit in [API.httpServiceEdit].
type serviceAction string

const (
	actionCreate serviceAction = "create"
	actionEdit   serviceAction = "edit"
)

// httpServiceCreate handles PUT /api/v1/service/new: creating a Service.
// Requires an empty 'service_id' and calls [API.httpServiceEdit] (which
// rejects an id that already exists).
func (api *API) httpServiceCreate(w http.ResponseWriter, r *http.Request) {
	api.httpServiceEdit(w, r, actionCreate)
}

// httpServiceUpdate handles PUT /api/v1/service/config: editing a Service.
// Requires a 'service_id' and calls [API.httpServiceEdit] (which checks the
// service exists).
func (api *API) httpServiceUpdate(w http.ResponseWriter, r *http.Request) {
	api.httpServiceEdit(w, r, actionEdit)
}

// httpServiceEdit handles PUT /api/v1/service/(config|new): creating/editing a
// Service.
//
// The body is a full replacement, not a merge. The payload builds an entirely new
// Service, so any field it omits is dropped rather than carried over from the
// existing Service. The previous Service is consulted only to inherit masked
// secrets (see [service.FromPayload]) and to keep versions where the lookup is
// unchanged.
//
// Query parameters:
//
//	service_id: The ID of the Service to edit (empty for a new service).
//
// Body:
//
//	JSON object containing the service details.
//
// Response:
//
//	200 OK: Created/Edited.
//	400 Bad Request: Error message.
//	403 Forbidden: The edit would remove the caller's permission to edit the service.
//	404 Not Found: Unknown service.
//	500 Internal Server Error: Failed to move the service's permission grants.
func (api *API) httpServiceEdit(w http.ResponseWriter, r *http.Request, reqType serviceAction) {
	logFrom := logx.LogFrom{Primary: "httpServiceEdit", Secondary: getIP(r)}
	// Service to modify (empty for create new).
	serviceID := r.URL.Query().Get("service_id")

	switch reqType {
	case actionCreate:
		if serviceID != "" {
			failRequest(
				&w,
				errors.New("service_id must be empty to create a service"),
				http.StatusBadRequest,
			)
			return
		}
	case actionEdit:
		if serviceID == "" {
			failRequest(
				&w,
				errors.New("service_id is required to edit a service"),
				http.StatusBadRequest,
			)
			return
		}
	}

	// EDIT: wait out any in-flight operations on this service (a refresh, another
	// edit, or a delete) rather than failing fast, so a background refresh can't
	// bounce a user's save. If the service was deleted or renamed while we waited,
	// return 404.
	if reqType == actionEdit {
		op := api.acquireServiceOp(serviceID)
		defer api.releaseServiceOp(serviceID, op)
		op.mu.Lock()
		defer op.mu.Unlock()
	}

	api.Config.OrderMu.RLock()

	var oldServiceSummary *apitype.ServiceSummary
	// EDIT the existing service.
	if reqType == actionEdit {
		if api.Config.Service[serviceID] == nil {
			api.Config.OrderMu.RUnlock()
			failRequest(
				&w,
				fmt.Errorf("edit %q failed, service could not be found", serviceID),
				http.StatusNotFound,
			)
			return
		}
		oldServiceSummary = api.Config.Service[serviceID].Summary()
	}

	// Payload.
	payload := http.MaxBytesReader(w, r.Body, 1024_00)

	svcDefaults, notifyDefaults, webhookDefaults := api.Config.GetDefaults()

	// Create the new/modified service.
	targetServicePtr := api.Config.Service[serviceID]
	newService, err := service.FromPayload(
		targetServicePtr, // nil if creating new.
		&payload,
		svcDefaults, notifyDefaults, webhookDefaults,
	)
	api.Config.OrderMu.RUnlock()
	if err != nil {
		err = fmt.Errorf(
			`%s %q failed: %w`,
			reqType, serviceID, err,
		)
		logx.Warn(err, logFrom, true)
		failRequest(&w, err, http.StatusBadRequest)
		return
	}

	if newService.ID == "" {
		err := fmt.Errorf(
			"%s %q failed: %w",
			reqType, serviceID,
			&decode.ErrField{Key: "id"},
		)
		logx.Warn(err, logFrom, true)
		failRequest(&w, err, http.StatusBadRequest)
		return
	}

	// EDIT: the edit must not strip the caller's own permission to edit the service.
	if reqType == actionEdit {
		// A service-scoped grant follows a rename, so authority keyed to the
		// old ID survives one.
		retainsUpdate := api.mayUpdateService(r, newService.ID, newService.Dashboard.Tags) ||
			(newService.ID != serviceID && api.mayUpdateService(r, serviceID, nil))
		if !retainsUpdate {
			failRequest(&w, fmt.Errorf(
				"edit %q failed, it would remove your own permission to edit this service",
				serviceID,
			), http.StatusForbidden)
			return
		}
	}

	// CREATE/EDIT: service with this ID/Name already exists. Shares the guard
	// AddService applies, so a move it would reject never gets part-way through.
	if api.Config.ServiceIDTaken(serviceID, newService) {
		failRequest(
			&w,
			fmt.Errorf(
				"%s %q failed, a service with this id or name already exists",
				reqType, newService.ID,
			),
			http.StatusBadRequest,
		)
		return
	}

	// CREATE: new ID is known, reject a concurrent create of the same ID.
	if reqType == actionCreate {
		op := api.acquireServiceOp(newService.ID)
		defer api.releaseServiceOp(newService.ID, op)
		if !op.mu.TryLock() {
			failRequest(
				&w,
				fmt.Errorf(
					"create %q failed, another operation is in progress for this service",
					newService.ID),
				http.StatusConflict,
			)
			return
		}
		defer op.mu.Unlock()
	}

	// Ensure LatestVersion and DeployedVersion (if set) can fetch.
	if err := newService.CheckFetches(); err != nil {
		err = fmt.Errorf(
			`%s %q failed: %w`,
			reqType, util.FirstNonDefault(serviceID, newService.ID),
			err,
		)
		logx.Warn(err, logFrom, true)
		failRequest(&w, err, http.StatusBadRequest)
		return
	}

	// Without a DeployedVersionLookup, DeployedVersion follows LatestVersion,
	// unless it is behind a release awaiting its Commands/Webhooks.
	if newService.DeployedVersionLookup == nil &&
		(newService.Status.DeployedVersion() == "" ||
			(len(newService.Command) == 0 && len(newService.Webhook) == 0)) {
		newService.Status.SetDeployedVersion(
			newService.Status.LatestVersion(),
			newService.Status.LatestVersionTimestamp(),
			false,
		)
	}

	// Rename any service-scoped permission grants before moving the service.
	grantMove, ok := api.renameServiceGrants(w, r, reqType, serviceID, newService.ID, logFrom)
	if !ok {
		return
	}

	// Add the new service to the config.
	if err := api.Config.AddService(serviceID, newService); err != nil {
		api.restoreServiceGrants(r, grantMove, logFrom)
		err = fmt.Errorf(
			`%s %q failed: %w`,
			reqType, util.FirstNonDefault(serviceID, newService.ID),
			err,
		)
		logx.Warn(err, logFrom, true)
		failRequest(&w, err, http.StatusBadRequest)
		return
	}

	// IDs/tags may have changed what restricted clients may see.
	if serviceEditAffectsVisibility(oldServiceSummary, newService) {
		api.kickRestrictedWebSocketClients()
	}

	newServiceSummary := newService.Summary()
	// Announce the edit.
	api.announceEdit(oldServiceSummary, newServiceSummary)

	msg := "created"
	if reqType == actionEdit {
		msg = "edited"
	}
	api.writeJSON(
		w,
		apitype.Response{
			Message: fmt.Sprintf(
				"%s service %q",
				msg, util.ValueOr(serviceID, newService.ID),
			),
		},
		logFrom,
	)
}

// serviceEditAffectsVisibility reports whether a service create/edit can
// change what restricted permitted-service sets should match: creation,
// a rename, or a tag-set change (plain edits cannot).
func serviceEditAffectsVisibility(
	oldService *apitype.ServiceSummary,
	newService *service.Service,
) bool {
	// Create.
	if oldService == nil {
		return true
	}
	// Rename.
	if oldService.ID != newService.ID {
		return true
	}
	// Tag-set change.
	var oldTags []string
	if oldService.Tags != nil {
		oldTags = *oldService.Tags
	}
	return !slices.Equal(oldTags, newService.Dashboard.Tags)
}

// httpServiceDelete handles DELETE /api/v1/service/delete: deleting a Service.
//
// Query parameters:
//
//	service_id: The ID of the Service to delete.
//
// Response:
//
//	200 OK: Deleted.
//	400 Bad Request: Error message.
//	404 Not Found: Unknown service.
//	500 Internal Server Error: Failed to prune the service's permission grants.
func (api *API) httpServiceDelete(w http.ResponseWriter, r *http.Request) {
	logFrom := logx.LogFrom{Primary: "httpServiceDelete", Secondary: getIP(r)}
	// Service to delete.
	serviceID, ok := requireQueryParam(w, r, "service_id")
	if !ok {
		return
	}

	// Delete waits out any in-flight operations on this service, then takes the lock exclusively.
	op := api.acquireServiceOp(serviceID)
	defer api.releaseServiceOp(serviceID, op)
	op.mu.Lock()
	defer op.mu.Unlock()

	// If the service no longer exists (e.g. an edit we waited out renamed it), then 404.
	api.Config.OrderMu.RLock()
	exists := api.Config.Service[serviceID] != nil
	api.Config.OrderMu.RUnlock()
	if !exists {
		failRequest(
			&w,
			fmt.Errorf("delete %q failed, service not found", serviceID),
			http.StatusNotFound,
		)
		return
	}

	// Prune service-scoped grants before removing the service.
	if api.auth != nil {
		ctx, cancel := detachedContext(r)
		defer cancel()
		if err := api.auth.Store.DeleteServiceScopeRefs(ctx, serviceID); err != nil {
			logx.Error(err, logFrom, true)
			failRequest(
				&w,
				fmt.Errorf("delete %q failed, could not prune its permission grants", serviceID),
				http.StatusInternalServerError,
			)
			return
		}
	}

	api.Config.DeleteService(serviceID)

	// Announce deletion.
	api.announceDelete(serviceID)

	api.writeJSON(
		w,
		apitype.Response{
			Message: fmt.Sprintf("deleted service %q", serviceID),
		},
		logFrom,
	)
}

// httpNotifyTest handles POST /api/v1/notify/test: testing a Notify.
//
// Body:
//
//	service_id_previous?: string (the service ID before the current changes)
//	service_id: string
//	service_name: string
//	name_previous?: string (the name of the notifier before the current changes)
//	name?: string (required if name_previous not set)
//	type?: string
//	options?: map[string]string
//	url_fields?: map[string]string
//	params?: map[string]string
//	service_url?: string
//	web_url?: string
//
// Response:
//
//	200 OK: JSON object containing the test result.
//	400 Bad Request: on a missing/malformed body or a failed test send.
//	403 Forbidden: naming a root notifier, but without global service:update.
func (api *API) httpNotifyTest(w http.ResponseWriter, r *http.Request) {
	logFrom := logx.LogFrom{Primary: "httpNotifyTest", Secondary: getIP(r)}

	// Read the payload.
	payload := http.MaxBytesReader(w, r.Body, 1024_00)
	var buf bytes.Buffer
	if _, err := buf.ReadFrom(payload); err != nil {
		logx.Warn(err, logFrom, true)
		failRequest(&w, err, http.StatusBadRequest)
		return
	}
	if buf.Len() == 0 {
		err := errors.New("body required")
		logx.Warn(err, logFrom, true)
		failRequest(&w, err, http.StatusBadRequest)
		return
	}
	// Decode it.
	var parsedPayload shoutrrr.TestPayload
	if err := decode.Unmarshal("json", buf.Bytes(), &parsedPayload); err != nil {
		err = fmt.Errorf("failed to unmarshal payload: %w", err)
		logx.Warn(err, logFrom, true)
		failRequest(&w, err, http.StatusBadRequest)
		return
	}

	// Get the Notify.
	var serviceNotify *shoutrrr.Shoutrrr
	var serviceStatus *status.Status
	// From the ServiceIDPrevious.
	if parsedPayload.ServiceIDPrevious != "" {
		api.Config.OrderMu.RLock()
		defer api.Config.OrderMu.RUnlock()
		// Check whether service exists.
		svc := api.Config.Service[parsedPayload.ServiceIDPrevious]
		if svc != nil {
			// Require service:update to inherit secrets.
			if !api.mayUpdateService(r, parsedPayload.ServiceIDPrevious, svc.Dashboard.Tags) {
				failRequest(&w, errForbidden, http.StatusForbidden)
				return
			}
			// Check whether notifier exists.
			if svc.Notify != nil {
				serviceNotify = svc.Notify[parsedPayload.NamePrevious]
			}
			serviceStatus = svc.Status.Copy(false)
		}
	}

	if serviceStatus == nil {
		dash := dashboard.Options{
			WebURL: parsedPayload.WebURL,
		}
		serviceStatus = status.New(
			nil, nil, nil,
			"",
			"", "",
			"", "",
			"",
			&dash,
		)
	}
	serviceStatus.Init(
		0, 1, 0,
		status.ServiceInfo{
			ID:         parsedPayload.ServiceID,
			Name:       parsedPayload.ServiceName,
			ServiceURL: "service_url",
		},
		serviceStatus.Dashboard,
	)

	// Root notifiers hold config-level secrets, so inheriting them needs edit rights.
	rootName := util.FirstNonDefault(parsedPayload.Name, parsedPayload.NamePrevious)
	if api.Config.Notify[rootName] != nil && !api.mayUpdateAnyService(r) {
		failRequest(&w, errForbidden, http.StatusForbidden)
		return
	}

	// Apply any overrides.
	testNotify, err := shoutrrr.FromPayload(
		parsedPayload,
		serviceNotify, serviceStatus,
		shoutrrr.Config{
			Root:         api.Config.Notify,
			Defaults:     api.Config.Defaults.Notify,
			HardDefaults: api.Config.HardDefaults.Notify,
		},
	)
	if err != nil {
		logx.Warn(err, logFrom, true)
		failRequest(&w, err, http.StatusBadRequest)
		return
	}

	// Send the message.
	err = testNotify.TestSend(parsedPayload.ServiceURL)
	if err != nil {
		logx.Warn(err, logFrom, true)
		failRequest(&w, err, http.StatusBadRequest)
		return
	}

	api.writeJSON(
		w,
		apitype.Response{
			Message: "message sent",
		},
		logFrom,
	)
}
