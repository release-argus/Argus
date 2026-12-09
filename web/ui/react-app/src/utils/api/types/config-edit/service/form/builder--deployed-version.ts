import { type RefinementCtx, z } from 'zod';
import {
	DEPLOYED_VERSION_LOOKUP_TYPE,
	type DeployedVersionLookup,
	type DeployedVersionLookupDefaults,
	type DeployedVersionLookupURL,
} from '@/utils/api/types/config/service/deployed-version';
import {
	deployedVersionFileSchema,
	deployedVersionManualSchema,
	deployedVersionURLSchema,
	deployedVersionURLSchemaDefault,
	isDeployedVersionType,
} from '@/utils/api/types/config-edit/service/types/deployed-version';
import { buildHeadersSchemaWithFallbacks } from '@/utils/api/types/config-edit/shared/header/builder';
import {
	literalOrDefault,
	nullString,
	resolveNullString,
} from '@/utils/api/types/config-edit/shared/null-string';
import { safeParse } from '@/utils/api/types/config-edit/shared/safeparse';
import { applyDefaultsRecursive } from '@/utils/api/types/config-edit/util';
import {
	absoluteFilePathValidator,
	CUSTOM_ISSUE_CODE,
	REQUIRED_MESSAGE,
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
	arg: { regex?: string; template_toggle?: boolean },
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
	defaults?: DeployedVersionLookupDefaults,
	hardDefaults?: DeployedVersionLookupDefaults,
) => {
	const path = 'deployed_version';
	const combinedDefaults =
		applyDefaultsRecursive<DeployedVersionLookupDefaults>(
			defaults ?? null,
			hardDefaults,
		);
	// The 'web' alias is a URL lookup.
	const defaultType = isDeployedVersionType(combinedDefaults.type)
		? combinedDefaults.type
		: DEPLOYED_VERSION_LOOKUP_TYPE.URL.value;

	const typeSchemas = {
		file: {
			type: literalOrDefault(
				DEPLOYED_VERSION_LOOKUP_TYPE.FILE.value,
				defaultType,
			),
		},
		manual: {
			type: literalOrDefault(
				DEPLOYED_VERSION_LOOKUP_TYPE.MANUAL.value,
				defaultType,
			),
		},
		url: {
			type: literalOrDefault(
				DEPLOYED_VERSION_LOOKUP_TYPE.URL.value,
				defaultType,
			),
		},
	};

	// File schema.
	const dvFileSchema = deployedVersionFileSchema
		.extend({
			...typeSchemas.file,
			path: stringWithFallback(absoluteFilePathValidator, false),
		})
		.superRefine((arg, ctx) => {
			// A default `regex` satisfies the template, and a default template needs none.
			const templateFromDefault =
				!!combinedDefaults.file?.regex_template && !arg.regex_template;
			if (!combinedDefaults.file?.regex && !templateFromDefault)
				requireRegexForTemplate(arg, ctx);
		});

	// Manual schema.
	const dvManualSchema = deployedVersionManualSchema.extend(typeSchemas.manual);

	// URL schema.
	const defaultHeaders = combinedDefaults.url?.headers ?? [];
	const {
		schema: headersSchema,
		schemaData: headersSchemaData,
		schemaDataDefaults: headersSchemaDataDefaultsHollow,
	} = buildHeadersSchemaWithFallbacks(
		data && 'headers' in data ? data.headers : [],
		defaultHeaders,
	);
	const dvURLSchema = deployedVersionURLSchema
		.extend({
			...typeSchemas.url,
			headers: headersSchema,
			url: stringWithFallback(urlPrefixValidator, false),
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
		deployedVersionFileSchema
			.extend(typeSchemas.file)
			.transform(withTemplateToggle)
			// A default template always applies.
			.transform((data) => ({
				...data,
				template_toggle:
					data.template_toggle || !!combinedDefaults.file?.regex_template,
			})),
		dvManualSchema,
		deployedVersionURLSchema
			.extend(typeSchemas.url)
			.transform(withTemplateToggle),
	]);
	const schema = z.discriminatedUnion('type', [
		dvFileSchema,
		dvManualSchema,
		dvURLSchema,
	]);

	// Initial type - nullString when unset, so it follows the default.
	const schemaDataType = isDeployedVersionType(data?.type)
		? data.type
		: nullString;
	// Initial schema data.
	const fallbackData: Partial<z.infer<typeof schemaRaw>> = {
		type: schemaDataType,
	};
	// Type-specific schema data.
	if (
		resolveNullString(schemaDataType, defaultType) ===
		DEPLOYED_VERSION_LOOKUP_TYPE.URL.value
	) {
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

	// Type-specific defaults, each parsed as its own type so no type's fields are dropped.
	const schemaDataTypeDefaults = {
		[DEPLOYED_VERSION_LOOKUP_TYPE.FILE.value]: safeParse({
			data: {
				...combinedDefaults.file,
				type: DEPLOYED_VERSION_LOOKUP_TYPE.FILE.value,
			},
			fallback: { type: DEPLOYED_VERSION_LOOKUP_TYPE.FILE.value },
			path: `${path} (defaults-file)`,
			schema: deployedVersionFileSchema,
		}),
		[DEPLOYED_VERSION_LOOKUP_TYPE.URL.value]: safeParse({
			data: {
				...combinedDefaults.url,
				headers: defaultHeaders,
				type: DEPLOYED_VERSION_LOOKUP_TYPE.URL.value,
			},
			fallback: {
				headers: defaultHeaders,
				method: null,
				type: DEPLOYED_VERSION_LOOKUP_TYPE.URL.value,
			},
			path: `${path} (defaults-url)`,
			schema: deployedVersionURLSchemaDefault,
		}),
	};

	return {
		schema: schema,
		schemaData: schemaData,
		schemaDataDefaults: {
			type: defaultType,
		},
		schemaDataTypeDefaults: schemaDataTypeDefaults,
		schemaDataTypeDefaultsHollow: {
			[DEPLOYED_VERSION_LOOKUP_TYPE.URL.value]: {
				headers: headersSchemaDataDefaultsHollow,
			},
		},
	};
};
