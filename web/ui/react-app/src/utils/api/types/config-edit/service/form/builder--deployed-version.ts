import { type RefinementCtx, z } from 'zod';
import {
	DEPLOYED_VERSION_LOOKUP_TYPE,
	type DeployedVersionLookup,
	type DeployedVersionLookupType,
	type DeployedVersionLookupURL,
} from '@/utils/api/types/config/service/deployed-version';
import {
	deployedVersionFileSchema,
	type deployedVersionLookupSchema,
	deployedVersionLookupSchemaDefault,
	deployedVersionManualSchema,
	deployedVersionURLSchema,
	isDeployedVersionType,
} from '@/utils/api/types/config-edit/service/types/deployed-version';
import { buildHeadersSchemaWithFallbacks } from '@/utils/api/types/config-edit/shared/header/builder';
import { safeParse } from '@/utils/api/types/config-edit/shared/safeparse';
import type { BuilderResponse } from '@/utils/api/types/config-edit/shared/types';
import { applyDefaultsRecursive } from '@/utils/api/types/config-edit/util';
import {
	absoluteFilePathValidator,
	CUSTOM_ISSUE_CODE,
	REQUIRED_MESSAGE,
	regexStringWithFallback,
	stringWithFallback,
	urlPrefixValidator,
} from '@/utils/api/types/config-edit/validators';

/**
 * Requires `regex` when `template_toggle` is `true`.
 *
 * @param arg - The lookup being validated.
 * @param ctx - Zod refinement context for reporting validation issues.
 */
const requireRegexForTemplate = (
	arg: { regex?: string | null; template_toggle?: boolean | null },
	ctx: RefinementCtx,
) => {
	if (arg.template_toggle && !arg.regex) {
		ctx.addIssue({
			code: CUSTOM_ISSUE_CODE,
			message: REQUIRED_MESSAGE,
			path: ['regex'],
		});
	}
};

/**
 * Builds a schema for deployed version lookup.
 *
 * @param data - The current value from the API.
 * @param defaults - Default values.
 * @param hardDefaults - Hard default values.
 */
export const buildDeployedVersionLookupSchemaWithFallbacks = (
	data?: DeployedVersionLookup,
	defaults?: DeployedVersionLookup,
	hardDefaults?: DeployedVersionLookup,
): BuilderResponse<
	typeof deployedVersionLookupSchema,
	typeof deployedVersionLookupSchemaDefault
> => {
	const path = 'deployed_version';
	const combinedDefaults = applyDefaultsRecursive<DeployedVersionLookup>(
		defaults ?? null,
		hardDefaults,
	);
	const defaultType = isDeployedVersionType(combinedDefaults.type)
		? combinedDefaults.type
		: undefined;

	// File schema.
	const dvFileSchema = deployedVersionFileSchema
		.extend({
			path: stringWithFallback(absoluteFilePathValidator, false),
			regex: regexStringWithFallback(false),
		})
		.superRefine(requireRegexForTemplate);

	// Manual schema.
	const dvManualSchema = deployedVersionManualSchema;

	// URL schema.
	const {
		schema: headersSchema,
		schemaData: headersSchemaData,
		schemaDataDefaults: headersSchemaDataDefaults,
	} = buildHeadersSchemaWithFallbacks(
		data && 'headers' in data ? data.headers : [],
		'headers' in combinedDefaults ? combinedDefaults.headers : [],
	);
	const dvURLSchema = deployedVersionURLSchema
		.extend({
			headers: headersSchema,
			regex: regexStringWithFallback(false),
			url: stringWithFallback(
				urlPrefixValidator,
				false,
				'url' in combinedDefaults ? combinedDefaults.url : undefined,
			),
		})
		.superRefine(requireRegexForTemplate);

	// template_toggle starts true if `regex_template` not empty.
	const withTemplateToggle = <
		T extends { regex_template: string; template_toggle: boolean },
	>(
		data: T,
	) => ({
		...data,
		template_toggle: data.template_toggle || !!data.regex_template,
	});
	// Deployed version schema.
	const schemaRaw = z.discriminatedUnion('type', [
		deployedVersionFileSchema.transform(withTemplateToggle),
		deployedVersionManualSchema,
		deployedVersionURLSchema.transform(withTemplateToggle),
	]);
	const schema = z.discriminatedUnion('type', [
		dvFileSchema,
		dvManualSchema,
		dvURLSchema,
	]);

	// Initial type.
	const schemaDataType = isDeployedVersionType(data?.type)
		? data.type
		: defaultType;
	// Initial schema data.
	const fallbackData: Partial<z.infer<typeof schemaRaw>> = {
		type: schemaDataType,
	};
	// Type-specific schema data.
	if (schemaDataType === DEPLOYED_VERSION_LOOKUP_TYPE.URL.value) {
		(fallbackData as DeployedVersionLookupURL).headers = headersSchemaData;
	}
	const schemaData = safeParse({
		data: {
			allow_invalid_certs: null,
			...data,
			...fallbackData,
		},
		// biome-ignore lint/suspicious/noExplicitAny: couldn't get the discriminated union type to work as fallback.
		fallback: fallbackData as any,
		path: path,
		schema: schemaRaw,
	});

	// Defaults for the schema.
	const schemaDataDefaults = safeParse({
		data: {
			...combinedDefaults,
			headers: headersSchemaDataDefaults,
			type: DEPLOYED_VERSION_LOOKUP_TYPE.URL.value,
		},
		fallback: {
			headers: headersSchemaDataDefaults,
			method: null,
			type: DEPLOYED_VERSION_LOOKUP_TYPE.URL.value as DeployedVersionLookupType,
		},
		path: `${path} (defaults)`,
		schema: deployedVersionLookupSchemaDefault,
	});

	return {
		schema: schema,
		schemaData: schemaData,
		schemaDataDefaults: schemaDataDefaults,
	};
};
