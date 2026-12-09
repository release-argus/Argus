import { removeEmptyValues } from '@/utils';
import { hasDeployedVersionSource } from '@/utils/api/types/config/service/deployed-version';
import type { Headers } from '@/utils/api/types/config/shared';
import { mapCommandsSchemaToAPIPayload } from '@/utils/api/types/config-edit/command/api/conversions';
import { mapNotifiersSchemaToAPIPayload } from '@/utils/api/types/config-edit/notify/api/conversions';
import type { buildServiceSchemaWithFallbacks } from '@/utils/api/types/config-edit/service/form/builder';
import type {
	ServiceSchema,
	ServiceSchemaDefault,
	ServiceSchemaOutgoing,
} from '@/utils/api/types/config-edit/service/schemas';
import { preprocessHeadersToHeadersSchema } from '@/utils/api/types/config-edit/shared/header/preprocess';
import { mapWebhooksSchemaToAPIPayload } from '@/utils/api/types/config-edit/webhook/api/conversions';

/**
 * Nulls the `headers` of a lookup left on the blank default rows, so the lookup inherits them.
 *
 * @param lookup - The lookup form data.
 * @param defaultHeadersHollow - The blank rows the default headers give the form.
 * @returns `lookup`, with `headers` null if they use the defaults.
 */
export const omitDefaultHeaders = <T extends object>(
	lookup: T,
	defaultHeadersHollow?: Headers,
): T => {
	if (!('headers' in lookup)) return lookup;

	return {
		...lookup,
		headers: preprocessHeadersToHeadersSchema(defaultHeadersHollow).parse(
			lookup.headers,
		),
	};
};

/**
 * Converts a `ServiceSchema` object to a `ServiceSchemaOutgoing` object.
 *
 * @param data - The `ServiceSchema` data to map.
 * @param defaults - The default values to compare against (and omit where all defaults used and unmodified).
 * @param mainDefaults - The notify/webhook globals.
 * @param typeDefaults - Type-specific notify/webhook form data.
 * @param typeDefaultsHollow - Blank rows the type-specific defaults give the form.
 */
export const mapServiceToAPIRequest = (
	data: ServiceSchema,
	defaults: ServiceSchemaDefault | null,
	mainDefaults: ReturnType<
		typeof buildServiceSchemaWithFallbacks
	>['mainDataDefaults'],
	typeDefaults: ReturnType<
		typeof buildServiceSchemaWithFallbacks
	>['typeDataDefaults'],
	typeDefaultsHollow: ReturnType<
		typeof buildServiceSchemaWithFallbacks
	>['typeDataDefaultsHollow'],
): ServiceSchemaOutgoing => {
	const dv = data.deployed_version;
	// Have a deployed version lookup.
	const deployedVersion = hasDeployedVersionSource(
		dv,
		defaults?.deployed_version?.type,
	)
		? omitDefaultHeaders(dv, typeDefaultsHollow?.deployed_version?.url?.headers)
		: null;

	return removeEmptyValues({
		...data,
		command: mapCommandsSchemaToAPIPayload(data.command, defaults?.command),
		deployed_version: deployedVersion,
		id_name_separator: null,
		notify: mapNotifiersSchemaToAPIPayload(
			data.notify,
			defaults?.notify,
			mainDefaults?.notify,
			typeDefaults?.notify,
		),
		webhook: mapWebhooksSchemaToAPIPayload(
			data.webhook,
			defaults?.webhook,
			mainDefaults?.webhook,
			typeDefaults?.webhook,
		),
	}) as ServiceSchemaOutgoing;
};
