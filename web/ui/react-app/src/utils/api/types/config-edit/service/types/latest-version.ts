import { z } from 'zod';
import { toZodEnumTuple } from '@/types/util';
import {
	LATEST_VERSION__URL_COMMAND_TYPE,
	LATEST_VERSION_LOOKUP__REQUIRE_DOCKER_TYPE,
	LATEST_VERSION_LOOKUP_TYPE,
	type LatestVersionLookupType,
	latestVersionLookupTypeOptions,
} from '@/utils/api/types/config/service/latest-version';
import { commandSchema } from '@/utils/api/types/config-edit/command/schemas';
import { headersSchema } from '@/utils/api/types/config-edit/shared/header/preprocess.ts';
import type { WithDefaultType } from '@/utils/api/types/config-edit/shared/null-string';
import { zodStringToNumber } from '@/utils/api/types/config-edit/shared/number-string';
import { stringDefault } from '@/utils/api/types/config-edit/shared/preprocess.ts';
import {
	NUMBER_REQUIRED_MESSAGE,
	REQUIRED_MESSAGE,
	stringWithFallback,
} from '@/utils/api/types/config-edit/validators';

export const LatestVersionTypeEnum = z.enum(
	toZodEnumTuple(latestVersionLookupTypeOptions),
);

/* url_command: 'regex' | 'replace' | 'split' */

/* type: 'regex' */
export const urlCommandRegexSchemaWithValidation = z.object({
	index: zodStringToNumber(z.number().optional()),
	regex: stringWithFallback(),
	template: stringDefault,
	template_toggle: z.boolean(),
	type: z.literal(LATEST_VERSION__URL_COMMAND_TYPE.REGEX.value),
});
export const urlCommandRegexSchema = urlCommandRegexSchemaWithValidation
	.extend({
		regex: stringDefault,
		template_toggle: z.boolean().default(false),
	})
	.transform((data) => ({
		...data,
		// template_toggle starts true if `template` not empty.
		template_toggle: !!data.template,
	}));
const urlCommandRegexSchemaOutgoing = z.object({
	index: zodStringToNumber(z.number().optional()),
	regex: stringWithFallback(),
	template: stringDefault,
	type: z.literal(LATEST_VERSION__URL_COMMAND_TYPE.REGEX.value),
});

/* type: 'replace' */
export const urlCommandReplaceSchema = z.object({
	new: stringDefault,
	old: stringDefault,
	type: z.literal(LATEST_VERSION__URL_COMMAND_TYPE.REPLACE.value),
});
export const urlCommandReplaceSchemaWithValidation =
	urlCommandReplaceSchema.extend({
		old: z.string().min(1, REQUIRED_MESSAGE),
	});

/* type: 'split' */
export const urlCommandSplitSchema = z.object({
	index: z.union([z.string(), z.number()]).default(''),
	text: stringDefault,
	type: z.literal(LATEST_VERSION__URL_COMMAND_TYPE.SPLIT.value),
});
export const urlCommandSplitSchemaWithValidation = urlCommandSplitSchema.extend(
	{
		index: zodStringToNumber(
			z.number({
				error: (issue) =>
					issue.input ? NUMBER_REQUIRED_MESSAGE : REQUIRED_MESSAGE,
			}),
		),
		text: z.string().min(1, REQUIRED_MESSAGE),
	},
);

/* url_command */
export const urlCommandSchema = z.discriminatedUnion('type', [
	urlCommandRegexSchema,
	urlCommandReplaceSchema,
	urlCommandSplitSchema,
]);
export type URLCommand = z.infer<typeof urlCommandSchema>;
export const urlCommandsSchema = z.array(urlCommandSchema).default([]);
export type URLCommands = z.infer<typeof urlCommandsSchema>;

export const urlCommandSchemaWithValidation = z.discriminatedUnion('type', [
	urlCommandRegexSchemaWithValidation,
	urlCommandReplaceSchemaWithValidation,
	urlCommandSplitSchemaWithValidation,
]);
export const urlCommandsSchemaWithValidation = z
	.array(urlCommandSchemaWithValidation)
	.default([]);
export type URLCommandsSchemaWithValidation = z.infer<
	typeof urlCommandsSchemaWithValidation
>;

export const urlCommandMap = {
	regex: urlCommandRegexSchema,
	replace: urlCommandReplaceSchema,
	split: urlCommandSplitSchema,
};

const urlCommandSchemaOutgoing = z.discriminatedUnion('type', [
	urlCommandRegexSchemaOutgoing,
	urlCommandReplaceSchemaWithValidation,
	urlCommandSplitSchemaWithValidation,
]);
export const urlCommandsSchemaOutgoing = z
	.array(urlCommandSchemaOutgoing)
	.nullable()
	.default(null);

/* require.docker */
const dockerFilterSchemaBase = [
	LATEST_VERSION_LOOKUP__REQUIRE_DOCKER_TYPE.AMAZON_ECR.value,
	LATEST_VERSION_LOOKUP__REQUIRE_DOCKER_TYPE.DOCKER_HUB.value,
	LATEST_VERSION_LOOKUP__REQUIRE_DOCKER_TYPE.GHCR.value,
	LATEST_VERSION_LOOKUP__REQUIRE_DOCKER_TYPE.QUAY.value,
] as const;

export const latestVersionLookupRequireDockerAuthSchemaBase = z.object({
	token: stringDefault,
});
export const latestVersionLookupRequireDockerTypeSchemaBase = z.object({
	image: stringDefault,
	tag: stringDefault,
});
export const latestVersionLookupRequireDockerTypeSchema =
	latestVersionLookupRequireDockerTypeSchemaBase.extend({
		auth: latestVersionLookupRequireDockerAuthSchemaBase.default({
			token: '',
		}),
		type: z.literal([
			LATEST_VERSION_LOOKUP__REQUIRE_DOCKER_TYPE.GHCR.value,
			LATEST_VERSION_LOOKUP__REQUIRE_DOCKER_TYPE.QUAY.value,
		]),
	});

export const latestVersionLookupRequireDockerAuthSchemaDockerHubBase =
	latestVersionLookupRequireDockerAuthSchemaBase.extend({
		username: stringDefault,
	});
export const latestVersionLookupRequireDockerTypeSchemaDockerHubBase = z.object(
	{
		image: stringDefault,
		tag: stringDefault,
	},
);
export const latestVersionLookupRequireDockerTypeSchemaDockerHub =
	latestVersionLookupRequireDockerTypeSchemaDockerHubBase.extend({
		auth: latestVersionLookupRequireDockerAuthSchemaDockerHubBase.default({
			token: '',
			username: '',
		}),
		type: z.literal(
			LATEST_VERSION_LOOKUP__REQUIRE_DOCKER_TYPE.DOCKER_HUB.value,
		),
	});

export const latestVersionLookupRequireDockerTypeSchemaAmazonECR =
	latestVersionLookupRequireDockerTypeSchemaBase.extend({
		type: z.literal(
			LATEST_VERSION_LOOKUP__REQUIRE_DOCKER_TYPE.AMAZON_ECR.value,
		),
	});

export const dockerFilterSchema = z.discriminatedUnion('type', [
	latestVersionLookupRequireDockerTypeSchema,
	latestVersionLookupRequireDockerTypeSchemaAmazonECR,
	latestVersionLookupRequireDockerTypeSchemaDockerHub,
]);
export type DockerTypeDockerHub = z.infer<
	typeof latestVersionLookupRequireDockerTypeSchemaDockerHub
>;
export const latestVersionLookupRequireDockerDefaultsSchemaBase = z.object({
	tag: stringDefault,
});
export const latestVersionLookupRequireDockerRegistryDefaultsSchema =
	latestVersionLookupRequireDockerDefaultsSchemaBase.extend({
		auth: latestVersionLookupRequireDockerAuthSchemaBase.default({
			token: '',
		}),
	});
export const latestVersionLookupRequireDockerRegistryDefaultsSchemaDockerHub =
	latestVersionLookupRequireDockerDefaultsSchemaBase.extend({
		auth: latestVersionLookupRequireDockerAuthSchemaDockerHubBase.default({
			token: '',
			username: '',
		}),
	});
export const dockerFilterSchemaDefaults =
	latestVersionLookupRequireDockerDefaultsSchemaBase.extend({
		registry: z
			.object({
				ecr: latestVersionLookupRequireDockerDefaultsSchemaBase.partial(),
				ghcr: latestVersionLookupRequireDockerRegistryDefaultsSchema.partial(),
				hub: latestVersionLookupRequireDockerRegistryDefaultsSchemaDockerHub.partial(),
				quay: latestVersionLookupRequireDockerRegistryDefaultsSchema.partial(),
			})
			.optional(),
		type: z.literal(dockerFilterSchemaBase).optional(),
	});

/* require */
export const latestVersionRequireSchema = z.object({
	command: commandSchema.default([]),
	docker: dockerFilterSchema,
	regex_content: stringDefault,
	regex_version: stringDefault,
});
export type LatestVersionRequire = z.infer<typeof latestVersionRequireSchema>;
export const latestVersionRequireSchemaDefaults =
	latestVersionRequireSchema.extend({
		docker: dockerFilterSchemaDefaults.optional(),
	});

export const latestVersionLookupSchemaBase = z.object({
	require: latestVersionRequireSchema,
	url_commands: urlCommandsSchema,
});

export const latestVersionLookupSchemaForgejo =
	latestVersionLookupSchemaBase.extend({
		access_token: stringDefault,
		allow_invalid_certs: z.boolean().nullable().default(null),
		host: stringDefault,
		type: z.literal(LATEST_VERSION_LOOKUP_TYPE.FORGEJO.value),
		url: stringDefault,
		use_prerelease: z.boolean().nullable().default(null),
	});
export const latestVersionLookupSchemaGitHub =
	latestVersionLookupSchemaBase.extend({
		access_token: stringDefault,
		allow_invalid_certs: z.boolean().nullable().default(null),
		type: z.literal(LATEST_VERSION_LOOKUP_TYPE.GITHUB.value),
		url: stringDefault,
		use_prerelease: z.boolean().nullable().default(null),
	});
export const latestVersionLookupSchemaURL =
	latestVersionLookupSchemaBase.extend({
		allow_invalid_certs: z.boolean().nullable().default(null),
		headers: headersSchema,
		type: z.literal(LATEST_VERSION_LOOKUP_TYPE.URL.value),
		url: z.string(),
	});

export const latestVersionLookupSchema = z.discriminatedUnion('type', [
	latestVersionLookupSchemaForgejo,
	latestVersionLookupSchemaGitHub,
	latestVersionLookupSchemaURL,
]);

export type LatestVersionLookupSchema = WithDefaultType<
	z.infer<typeof latestVersionLookupSchema>
>;

export const isLatestVersionType = (
	value?: string | null,
): value is LatestVersionLookupType =>
	value != null &&
	latestVersionLookupTypeOptions.some((v) => v.value === value);

/* Forgejo instances, keyed by a friendly name. */
export const latestVersionLookupForgejoHostsSchema = z
	.record(
		z.string(),
		z.object({
			access_token: stringDefault,
			allow_invalid_certs: z.boolean().nullable().default(null),
			url: stringDefault,
		}),
	)
	.optional();

export const latestVersionLookupSchemaDefault = z
	.object({
		access_token: stringDefault,
		allow_invalid_certs: z.boolean().nullable().optional(),
		headers: headersSchema.optional(),
		host: stringDefault.optional(),
		hosts: latestVersionLookupForgejoHostsSchema,
		require: latestVersionRequireSchemaDefaults.optional(),
		type: LatestVersionTypeEnum.nullable().optional(),
		url_commands: urlCommandsSchema.optional(),
		use_prerelease: z.boolean().nullable().optional(),
	})
	.optional();
export type LatestVersionLookupSchemaDefault = z.infer<
	typeof latestVersionLookupSchemaDefault
>;

export const latestVersionLookupSchemaOutgoing = z.discriminatedUnion('type', [
	latestVersionLookupSchemaForgejo.extend({
		url_commands: urlCommandsSchemaOutgoing,
	}),
	latestVersionLookupSchemaGitHub.extend({
		url_commands: urlCommandsSchemaOutgoing,
	}),
	latestVersionLookupSchemaURL,
]);
