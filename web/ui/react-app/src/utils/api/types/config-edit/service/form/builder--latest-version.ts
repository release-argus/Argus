import { z } from 'zod';
import { urlCommandsTrimArray } from '@/components/modals/service-edit/util';
import {
	alignForgeHostNames,
	resolveForgeHost,
} from '@/components/modals/service-edit/util/service-url';
import type { NonNull } from '@/types/util';
import {
	type DockerFilter,
	type DockerFilterType,
	type DockerFilterUsernameToken,
	LATEST_VERSION_LOOKUP__REQUIRE_DOCKER_TYPE,
	LATEST_VERSION_LOOKUP_TYPE,
	type LatestVersionLookup,
	type LatestVersionLookupDefaults,
	type LatestVersionLookupForgejo,
	type LatestVersionLookupForgejoCommonDefaults,
	type LatestVersionLookupForgejoHostDefaults,
	type LatestVersionLookupGitHub,
	type LatestVersionLookupType,
	type LatestVersionLookupURL,
	type LatestVersionRequire,
	type LatestVersionRequireDefaults,
	type RequireDockerFilterDefaults,
	type URLCommand,
} from '@/utils/api/types/config/service/latest-version';
import { buildCommandSchemaWithFallbacks } from '@/utils/api/types/config-edit/command/form/builder';
import {
	dockerFilterSchema,
	dockerFilterSchemaDefaults,
	isLatestVersionType,
	latestVersionLookupRequireDockerTypeSchema,
	latestVersionLookupRequireDockerTypeSchemaAmazonECR,
	latestVersionLookupRequireDockerTypeSchemaDockerHub,
	latestVersionLookupSchemaDefault,
	latestVersionLookupSchemaForgejo,
	latestVersionLookupSchemaGitHub,
	latestVersionLookupSchemaURL,
	latestVersionRequireSchema,
	latestVersionRequireSchemaDefaults,
	urlCommandsSchema,
	urlCommandsSchemaWithValidation,
} from '@/utils/api/types/config-edit/service/types/latest-version';
import { addZodIssuesToContext } from '@/utils/api/types/config-edit/shared/add-issues';
import { buildHeadersSchemaWithFallbacks } from '@/utils/api/types/config-edit/shared/header/builder';
import {
	literalOrDefault,
	nullString,
	resolveNullString,
} from '@/utils/api/types/config-edit/shared/null-string';
import { stringDefault } from '@/utils/api/types/config-edit/shared/preprocess';
import { safeParse } from '@/utils/api/types/config-edit/shared/safeparse';
import type { BuilderResponse } from '@/utils/api/types/config-edit/shared/types';
import { applyDefaultsRecursive } from '@/utils/api/types/config-edit/util';
import {
	CUSTOM_ISSUE_CODE,
	REQUIRED_MESSAGE,
	safeParseListWithSchemas,
	validateForgeHost,
	validateRepoPath,
	validateRequired,
	validateURL,
} from '@/utils/api/types/config-edit/validators';

/**
 * Builds a schema for 'latest version lookup' URL commands.
 *
 * @param data - The current value from the API.
 * @param defaults - Default values.
 * @param hardDefaults - Hard default values.
 */
export const buildURLCommandsSchemaWithFallbacks = (
	data?: URLCommand[],
	defaults?: URLCommand[],
	hardDefaults?: URLCommand[],
) => {
	const path = 'latest_version.url_commands';
	const defaultItem = defaults ?? hardDefaults ?? [];
	const defaultValue = urlCommandsTrimArray(defaultItem);

	// Schema.
	const schema = urlCommandsSchema;
	const schemaFinal = schema.superRefine((arg, ctx) => {
		if (arg.length === 0) return;

		const { result } = safeParseListWithSchemas({
			arg: arg,
			defaultSchema: urlCommandsSchema,
			defaultValue: defaultValue,
			matchingFields: ['type'],
			schema: urlCommandsSchemaWithValidation,
		});

		if (!result.success) {
			addZodIssuesToContext({ ctx: ctx, error: result.error });
		}
	});

	// Initial schema data.
	const schemaData = safeParse({
		data: data ?? defaultValue,
		fallback: [],
		path: path,
		schema: schema,
	});

	// Defaults for the schema.
	const schemaDataDefaults = safeParse({
		data: defaultValue,
		fallback: [],
		path: `${path} (defaults)`,
		schema: schema,
	});

	return {
		schema: schemaFinal,
		schemaData: schemaData,
		schemaDataDefaults: schemaDataDefaults,
	};
};

/* require.docker */
/**
 * Builds a schema for the 'latest version' require.docker.
 *
 * @param data - The current value from the API.
 * @param defaults - Default values.
 * @param hardDefaults - Hard default values.
 */
export const buildDockerFilterSchemaWithFallbacks = (
	data?: DockerFilter,
	defaults?: RequireDockerFilterDefaults,
	hardDefaults?: RequireDockerFilterDefaults,
): BuilderResponse<
	typeof dockerFilterSchema,
	typeof dockerFilterSchemaDefaults
> => {
	const path = 'latest_version.require.docker';
	const defaultType = defaults?.type || hardDefaults?.type || undefined;

	const ecrValue = LATEST_VERSION_LOOKUP__REQUIRE_DOCKER_TYPE.AMAZON_ECR.value;
	const ghcrValue = LATEST_VERSION_LOOKUP__REQUIRE_DOCKER_TYPE.GHCR.value;
	const hubValue = LATEST_VERSION_LOOKUP__REQUIRE_DOCKER_TYPE.DOCKER_HUB.value;
	const quayValue = LATEST_VERSION_LOOKUP__REQUIRE_DOCKER_TYPE.QUAY.value;

	const combinedDefaults = {
		registry: [ecrValue, ghcrValue, hubValue, quayValue].reduce(
			(acc, type) => {
				acc[type] = applyDefaultsRecursive<Partial<DockerFilter>>(
					(defaults?.registry?.[type] as Partial<DockerFilter>) ?? null,
					{ tag: defaults?.tag },
					hardDefaults?.registry?.[type] as Partial<DockerFilter> | undefined,
					{ tag: hardDefaults?.tag },
				);
				return acc;
			},
			{} as Record<NonNullable<DockerFilterType>, Partial<DockerFilter>>,
		),
		type: defaultType,
	};

	// Docker registries that support username with tokens.
	const usernameTypes = new Set<DockerFilterType>([hubValue]);

	// Docker schema.
	const schema = z.preprocess(
		(data) => {
			// Convert {type: null} to {type: nullString}.
			if (
				data &&
				typeof data === 'object' &&
				'type' in data &&
				data.type === null
			) {
				return { ...data, type: nullString };
			}
			return data;
		},
		z.discriminatedUnion('type', [
			latestVersionLookupRequireDockerTypeSchemaAmazonECR.extend({
				type:
					defaultType === ecrValue
						? z.literal([ecrValue, nullString])
						: z.literal(ecrValue),
			}),
			latestVersionLookupRequireDockerTypeSchema.extend({
				type:
					defaultType === ghcrValue
						? z.literal([ghcrValue, nullString])
						: z.literal(ghcrValue),
			}),
			latestVersionLookupRequireDockerTypeSchemaDockerHub.extend({
				type:
					defaultType === hubValue
						? z.literal([hubValue, nullString])
						: z.literal(hubValue),
			}),
			latestVersionLookupRequireDockerTypeSchema.extend({
				type:
					defaultType === quayValue
						? z.literal([quayValue, nullString])
						: z.literal(quayValue),
			}),
		]),
	);

	// Add validation for required fields.
	const schemaFinal = schema.superRefine((arg, ctx) => {
		const schemaType = arg.type === nullString ? defaultType : arg.type;
		const schemaDefaults = schemaType && combinedDefaults.registry[schemaType];
		const hasImage = !!arg.image?.trim();
		const hasTag = !!arg.tag?.trim();
		const hasTagDefaulted = hasTag || !!schemaDefaults?.tag?.trim();

		// If we have an image/tag defined for this instance, we must have values for both.
		if (hasImage !== hasTag && hasImage !== hasTagDefaulted) {
			ctx.addIssue({
				code: CUSTOM_ISSUE_CODE,
				message: REQUIRED_MESSAGE,
				path: hasImage ? ['tag'] : ['image'],
			});
		}

		// If we have an image:tag specified and have a username field.
		if (
			hasImage &&
			hasTagDefaulted &&
			schemaType &&
			usernameTypes.has(schemaType)
		) {
			type DockerUsernameTyped = z.infer<
				typeof latestVersionLookupRequireDockerTypeSchemaDockerHub
			>;
			const argTyped = arg as DockerUsernameTyped;
			const defaultsTyped =
				schemaDefaults as Partial<DockerFilterUsernameToken>;
			const hasUsername = !!(
				argTyped.auth?.username || defaultsTyped.auth?.username
			)?.trim();
			const hasToken = !!(
				argTyped.auth?.token || defaultsTyped?.auth?.token
			)?.trim();

			// We must have a username and token, or neither.
			if (hasUsername !== hasToken) {
				ctx.addIssue({
					code: CUSTOM_ISSUE_CODE,
					message: REQUIRED_MESSAGE,
					path: hasUsername ? ['auth', 'token'] : ['auth', 'username'],
				});
			}
		}
		// 	'unknown' since we can't have dynamic {type: nullString, X} in the discriminated union.
	}) as unknown as typeof dockerFilterSchema;

	// Initial schema data.
	const schemaData = safeParse({
		data: {
			...data,
			type: data?.type ?? null,
		},
		fallback: { type: defaultType as NonNull<DockerFilterType> },
		path: path,
		schema: schemaFinal,
	});

	// Defaults for the schema.
	const schemaDataDefaults = safeParse({
		data: combinedDefaults,
		fallback: { type: defaultType },
		path: `${path} (defaults)`,
		schema: dockerFilterSchemaDefaults,
	});

	return {
		schema: schemaFinal,
		schemaData: schemaData,
		schemaDataDefaults: schemaDataDefaults,
	};
};

/* require */
/**
 * Builds a schema for the 'latest version' require.
 *
 * @param data - The current value from the API.
 * @param defaults - Default values.
 */
export const buildLatestVersionRequireSchemaWithFallbacks = (
	data?: LatestVersionRequire,
	defaults?: LatestVersionRequireDefaults,
): BuilderResponse<
	typeof latestVersionRequireSchema,
	typeof latestVersionRequireSchemaDefaults
> => {
	const path = 'latest_version.require';
	// command.
	const {
		schema: commandSchema,
		schemaData: commandSchemaData,
		schemaDataDefaultsHollow: commandDefaultsSchemaData,
	} = buildCommandSchemaWithFallbacks(data?.command, defaults?.command);
	// docker.
	const {
		schema: dockerSchema,
		schemaData: dockerSchemaData,
		schemaDataDefaults: dockerDefaultsSchemaData,
	} = buildDockerFilterSchemaWithFallbacks(data?.docker, defaults?.docker);

	// Latest version require schema.
	const schema = latestVersionRequireSchema.extend({
		command: commandSchema.default(commandSchemaData),
		docker: dockerSchema,
	});

	const invalidSchemaFallback = {
		command: [],
		docker: dockerFilterSchema.parse({
			type: LATEST_VERSION_LOOKUP__REQUIRE_DOCKER_TYPE.DOCKER_HUB.value,
		}),
		regex_content: '',
		regex_version: '',
	};

	// Initial schema data.
	const schemaData = safeParse({
		data: {
			command: commandSchemaData,
			docker: dockerSchemaData,
			regex_content: data?.regex_content ?? '',
			regex_version: data?.regex_version ?? '',
		},
		fallback: invalidSchemaFallback,
		path: path,
		schema: schema,
	});

	// Defaults for the schema.
	const schemaDataDefaults = safeParse({
		data: {
			...defaults,
			command: commandDefaultsSchemaData,
			docker: dockerDefaultsSchemaData,
		},
		fallback: invalidSchemaFallback,
		path: `${path} (defaults)`,
		schema: latestVersionRequireSchemaDefaults,
	});

	return {
		schema: schema,
		schemaData: schemaData,
		schemaDataDefaults: schemaDataDefaults,
	};
};

/**
 * Per-type defaults as the form holds them.
 *
 * Forgejo nests its defaults, so its entry is the flattened shape the form builds;
 * every other type carries the API shape unchanged.
 */
type FlattenedTypeDefaults = {
	[T in LatestVersionLookupType]: T extends typeof LATEST_VERSION_LOOKUP_TYPE.FORGEJO.value
		? LatestVersionLookupForgejoCommonDefaults & {
				hosts?: Record<string, LatestVersionLookupForgejoHostDefaults>;
			}
		: LatestVersionLookupDefaults[T];
};

/**
 * Builds a schema for the 'latest version' lookup.
 *
 * @param data - The current value from the API.
 * @param defaults - Default values.
 * @param hardDefaults - Hard default values.
 */
export const buildLatestVersionLookupSchemaWithFallbacks = (
	data?: LatestVersionLookup,
	defaults?: LatestVersionLookupDefaults,
	hardDefaults?: LatestVersionLookupDefaults,
) => {
	const path = 'latest_version';
	const combinedDefaults = applyDefaultsRecursive<LatestVersionLookupDefaults>(
		defaults ?? null,
		hardDefaults?.forgejo?.host
			? {
					...hardDefaults,
					forgejo: {
						...hardDefaults.forgejo,
						host: alignForgeHostNames(
							defaults?.forgejo?.host,
							hardDefaults.forgejo.host,
						),
					},
				}
			: hardDefaults,
	);
	const defaultType = isLatestVersionType(combinedDefaults.type)
		? combinedDefaults.type
		: undefined;

	// url_commands.
	const { schema: urlCommandsSchema, schemaData: urlCommandsSchemaData } =
		buildURLCommandsSchemaWithFallbacks(data?.url_commands, []);
	// require.
	const {
		schema: requireSchema,
		schemaData: requireSchemaData,
		schemaDataDefaults: requireSchemaDataDefaults,
	} = buildLatestVersionRequireSchemaWithFallbacks(
		data?.require,
		combinedDefaults.common?.require,
	);
	// headers (URL-type only).
	const { schema: headersSchema, schemaData: headersSchemaData } =
		buildHeadersSchemaWithFallbacks(
			data && 'headers' in data ? data.headers : [],
			[],
		);

	const buildTypeDefaults = <T extends LatestVersionLookupType>(
		type: T,
		typeDefaults: FlattenedTypeDefaults[T] | undefined,
	) =>
		safeParse({
			data: {
				...typeDefaults,
				require: requireSchemaDataDefaults,
				type: type,
			},
			fallback: {
				require: requireSchemaDataDefaults,
				type: type,
			},
			path: `${path} (defaults-${type})`,
			schema: latestVersionLookupSchemaDefault,
		});

	const schemaDataTypeDefaults = {
		// Forgejo nests its defaults - flatten 'common' to sit beside the other
		// types' fields, and keep the instances under 'hosts' so the map does not
		// collide with a service's own 'host'.
		[LATEST_VERSION_LOOKUP_TYPE.FORGEJO.value]: buildTypeDefaults(
			LATEST_VERSION_LOOKUP_TYPE.FORGEJO.value,
			{
				...combinedDefaults.forgejo?.common,
				hosts: combinedDefaults.forgejo?.host,
			},
		),
		[LATEST_VERSION_LOOKUP_TYPE.GITHUB.value]: buildTypeDefaults(
			LATEST_VERSION_LOOKUP_TYPE.GITHUB.value,
			combinedDefaults.github,
		),
		[LATEST_VERSION_LOOKUP_TYPE.URL.value]: buildTypeDefaults(
			LATEST_VERSION_LOOKUP_TYPE.URL.value,
			combinedDefaults.url,
		),
	};

	// Schemas shared between multiple types.
	const sharedSchemas = {
		require: requireSchema,
		url_commands: urlCommandsSchema,
	};

	const typeSchemas = {
		forgejo: {
			type: literalOrDefault(
				LATEST_VERSION_LOOKUP_TYPE.FORGEJO.value,
				defaultType,
			),
		},
		github: {
			type: literalOrDefault(
				LATEST_VERSION_LOOKUP_TYPE.GITHUB.value,
				defaultType,
			),
		},
		url: {
			type: literalOrDefault(LATEST_VERSION_LOOKUP_TYPE.URL.value, defaultType),
		},
	};

	// Latest version schema.
	const schemaRaw = z.discriminatedUnion('type', [
		latestVersionLookupSchemaForgejo.extend({
			...sharedSchemas,
			...typeSchemas.forgejo,
		}),
		latestVersionLookupSchemaGitHub.extend({
			...sharedSchemas,
			...typeSchemas.github,
		}),
		latestVersionLookupSchemaURL.extend({
			...sharedSchemas,
			...typeSchemas.url,
			headers: headersSchema,
		}),
	]);
	const schema = z.discriminatedUnion('type', [
		latestVersionLookupSchemaForgejo.extend({
			...sharedSchemas,
			...typeSchemas.forgejo,
			host: stringDefault.superRefine((arg, ctx) => {
				validateRequired({ arg: arg, ctx: ctx });
				validateForgeHost({
					arg:
						typeof arg === 'string'
							? resolveForgeHost(arg, combinedDefaults.forgejo?.host)
							: arg,
					ctx: ctx,
				});
			}),
			url: stringDefault.superRefine((arg, ctx) => {
				validateRequired({ arg: arg, ctx: ctx });
				validateRepoPath({ arg: arg, ctx: ctx });
			}),
		}),
		latestVersionLookupSchemaGitHub.extend({
			...sharedSchemas,
			...typeSchemas.github,
			url: stringDefault.superRefine((arg, ctx) => {
				validateRequired({ arg: arg, ctx: ctx });
				validateRepoPath({ arg: arg, ctx: ctx });
			}),
		}),
		latestVersionLookupSchemaURL.extend({
			...sharedSchemas,
			...typeSchemas.url,
			headers: headersSchema,
			url: z.string().superRefine((arg, ctx) => {
				validateRequired({ arg: arg, ctx: ctx });
				validateURL({ arg: arg, ctx: ctx });
			}),
		}),
	]);

	// Initial type - nullString when unset, so it follows the default.
	const schemaDataType = isLatestVersionType(data?.type)
		? data.type
		: defaultType && nullString;
	const resolvedDataType = resolveNullString(schemaDataType, defaultType);
	// Initial schema data.
	const fallbackData: Partial<z.infer<typeof schemaRaw>> = {
		require: requireSchemaData,
		type: schemaDataType,
		url_commands: urlCommandsSchemaData,
	};
	// Type-specific schema data.
	if (resolvedDataType === LATEST_VERSION_LOOKUP_TYPE.FORGEJO.value) {
		const typedLatestVersion = (data ?? {}) as LatestVersionLookupForgejo;
		const forgejoFallback = fallbackData as LatestVersionLookupForgejo;
		forgejoFallback.host = typedLatestVersion.host;
		forgejoFallback.access_token = typedLatestVersion.access_token;
		forgejoFallback.allow_invalid_certs =
			typedLatestVersion.allow_invalid_certs;
		forgejoFallback.use_prerelease = typedLatestVersion.use_prerelease;
	} else if (resolvedDataType === LATEST_VERSION_LOOKUP_TYPE.GITHUB.value) {
		const typedLatestVersion = (data ?? {}) as LatestVersionLookupGitHub;
		(fallbackData as LatestVersionLookupGitHub).use_prerelease =
			typedLatestVersion.use_prerelease;
	} else {
		// URL.
		const typedLatestVersion = (data ?? {}) as LatestVersionLookupURL;
		(fallbackData as LatestVersionLookupURL).allow_invalid_certs =
			typedLatestVersion.allow_invalid_certs;
		(fallbackData as LatestVersionLookupURL).headers = headersSchemaData;
	}
	const schemaData = safeParse({
		data: {
			url: '',
			...data,
			...fallbackData,
		},
		// biome-ignore lint/suspicious/noExplicitAny: couldn't get the discriminated union type to work as fallback.
		fallback: fallbackData as any,
		path: path,
		schema: schemaRaw,
	});

	return {
		schema: schema,
		schemaData: schemaData,
		schemaDataDefaults: {
			require: requireSchemaDataDefaults,
			type: defaultType,
		},
		schemaDataTypeDefaults: schemaDataTypeDefaults,
	};
};
