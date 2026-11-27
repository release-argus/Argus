import type { QueryClient } from '@tanstack/react-query';
import { formatRFC3339 } from 'date-fns';
import { QUERY_KEYS } from '@/lib/query-keys';
import { DEPLOYED_VERSION_LOOKUP_TYPE } from '@/utils/api/types/config/service/deployed-version';
import type {
	ServiceSummary,
	ServiceUpdateState,
	StatusSummaryType,
} from '@/utils/api/types/config/summary';
import type { ServiceEditDetailResponse } from '@/utils/api/types/requests/defaults';

export type ServiceEditRequestBuilder = {
	/* The service ID. */
	serviceID: string | null;
	/* Service JSON */
	body: unknown;
};

export type ServiceEditResponse = {
	/* The result of the edit. */
	message: string;
};

export const serviceSummaryReducer = (
	service?: Partial<ServiceSummary>,
	oldData?: ServiceSummary,
): ServiceSummary => {
	const status = {
		...oldData?.status,
		...service?.status,
	};
	// Without a deployed_version lookup, the deployed version follows the latest version.
	if (!(service?.deployed_version_type ?? oldData?.deployed_version_type)) {
		status.deployed_version ??= status?.latest_version;
		status.deployed_version_timestamp ??= status?.latest_version_timestamp;
	}
	// Treat all version updates as both latest/deployed if no deployed version for this service.
	if (oldData?.deployed_version_type === '' && service?.status) {
		service.status.deployed_version ??= service.status.latest_version;
		service.status.deployed_version_timestamp ??=
			service.status.latest_version_timestamp;
		service.status.latest_version ??= service.status.deployed_version;
		service.status.latest_version_timestamp ??=
			service.status.deployed_version_timestamp;
	}

	return {
		...oldData,
		...service,
		loading: false,
		status: {
			...status,
			state: getServiceUpdateState(status),
		},
	} as ServiceSummary;
};

/**
 * Applies a new `deployed_version` to a service's cached summary, re-deriving
 * `status.state` (and stamping `deployed_version_timestamp`) via `serviceSummaryReducer`
 * so 'update available'/'approve'/'skip' UI stays in sync with the new version.
 *
 * Also patches the cached service detail, as a 'manual' lookup reports the deployed
 * version as its `version`, and the edit modal seeds the field from that cache.
 *
 * @param queryClient - The React Query client.
 * @param serviceID - The ID of the service to update.
 * @param version - The new `deployed_version`.
 */
export const applyDeployedVersionUpdate = (
	queryClient: QueryClient,
	serviceID: string,
	version: string,
) => {
	queryClient.setQueryData<ServiceSummary>(
		QUERY_KEYS.SERVICE.SUMMARY_ITEM(serviceID),
		(oldData) =>
			serviceSummaryReducer(
				{
					id: serviceID,
					status: {
						// Clear approved_version only when the current latest version is being deployed.
						approved_version:
							version === oldData?.status?.latest_version
								? ''
								: oldData?.status?.approved_version,
						deployed_version: version,
						deployed_version_timestamp: formatRFC3339(new Date()),
					},
				},
				oldData,
			),
	);

	const isManual =
		queryClient.getQueryData<ServiceSummary>(
			QUERY_KEYS.SERVICE.SUMMARY_ITEM(serviceID),
		)?.deployed_version_type === DEPLOYED_VERSION_LOOKUP_TYPE.MANUAL.value;
	queryClient.setQueryData<ServiceEditDetailResponse>(
		QUERY_KEYS.SERVICE.EDIT_ITEM(serviceID),
		(oldData) =>
			isManual && oldData?.deployed_version
				? {
						...oldData,
						deployed_version: { ...oldData.deployed_version, version: version },
					}
				: oldData,
	);
};

/**
 * Reports whether the service has a release to action, as the API refuses
 * actions until its latest_version lookup finds a version.
 *
 * @param service - The service's summary.
 */
export const hasRelease = (service: ServiceSummary) =>
	Boolean(service.status?.latest_version);

export const getServiceUpdateState = (
	status: StatusSummaryType,
): ServiceUpdateState => {
	// Loading, or nothing to action until the latest_version lookup finds a version.
	if (!status.latest_version) return null;

	// Latest version is deployed.
	if (status.latest_version === status.deployed_version) return 'UP_TO_DATE';

	// Latest version is skipped.
	if (
		status.approved_version &&
		status.approved_version === `SKIP_${status.latest_version}`
	)
		return 'SKIPPED';

	// Latest version must not be deployed/skipped.
	return 'AVAILABLE';
};
