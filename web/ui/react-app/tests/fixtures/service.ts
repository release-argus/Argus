import { fileURLToPath } from 'node:url';
import { expect, type Locator, type Page, test } from '@playwright/test';
import {
	DASHBOARD_SHOW_ALL,
	openDashboardInEditMode,
	serviceCard,
	waitForVersionRefresh,
} from './dashboard';
import { bareEndpoint } from './test-endpoints';
import {
	openSection,
	selectInputFor,
	selectLookupType,
	selectOrCreate,
	valueInputFor,
} from './validation';

export type KeyVal = { key: string; value: string };

// The masked placeholder the API returns in place of any stored secret. When it
// round-trips on save without being re-entered, the backend inherits the prior
// real value.
export const SECRET_VALUE = '<secret>';

/**
 * Appends the browser project's name to a base ID so browser tests never
 * collide on the same literal name against the shared backend.
 *
 * @param id - The base service ID.
 * @param projectName - The browser project name (`testInfo.project.name`).
 * @returns The project-suffixed ID.
 */
export const withProject = (id: string, projectName: string) =>
	`${id}-${projectName}`;

export type LatestVersionOptions = {
	/** `latest_version.type` - defaults to 'github'. */
	type?: 'forgejo' | 'github' | 'url';
	/** Leave `latest_version.type` on its '(default)' option, which must be `type`. */
	defaultType?: boolean;
	/** `latest_version.url` (the forge "Repository" or generic "URL" field). */
	url: string;
	/** `latest_version.host` - only applicable to type 'forgejo'. */
	host?: string;
	/** `latest_version.access_token` - not applicable to type 'url'. */
	accessToken?: string;
	/** `latest_version.allow_invalid_certs` - not applicable to type 'github'. */
	allowInvalidCerts?: boolean;
	/** `latest_version.headers` - only applicable to type 'url'. */
	headers?: KeyVal[];
	/** `latest_version.url_commands` (only the first command, type 'regex') -
	 * only applicable to type 'url'. Used to extract a version from a
	 * response body that isn't a bare semver string. */
	urlCommandRegex?: { regex: string; index?: string };
};

export type DeployedVersionOptions =
	| {
			/** `deployed_version.type` = 'file'. */
			type: 'file';
			/** `deployed_version.path`. */
			path: string;
			/** `deployed_version.regex`. */
			regex: string;
			/** `deployed_version.regex_template`. */
			regexTemplate?: string;
	  }
	| {
			/** `deployed_version.type` = 'manual'. */
			type: 'manual';
			/** `deployed_version.version`. */
			version: string;
	  }
	| {
			/** `deployed_version.type` = 'url'. */
			type: 'url';
			/** `deployed_version.url`. */
			url: string;
			/** `deployed_version.method` - defaults to 'GET'. */
			method?: 'GET' | 'POST';
			/** `deployed_version.allow_invalid_certs`. */
			allowInvalidCerts?: boolean;
			/** `deployed_version.basic_auth`. */
			basicAuth?: { username: string; password: string };
			/** `deployed_version.headers`. */
			headers?: KeyVal[];
			/** `deployed_version.body` - only sent when `method` is 'POST'. */
			body?: string;
			/** `deployed_version.target_header`. */
			targetHeader?: string;
			/** `deployed_version.json`. */
			json?: string;
			/** `deployed_version.regex`. */
			regex?: string;
	  };

export type WebhookOptions = {
	/** `webhook.X.name`. */
	name: string;
	/** `webhook.X.url`. */
	url: string;
	/** `webhook.X.secret`. */
	secret: string;
	/** `webhook.X.max_tries`. */
	maxTries?: string;
};

/** A notifier of any type, filled by field. */
export type NotifyFieldsOptions = {
	/** `notify.X.type`, as labelled in the type select (e.g. 'Gotify'). */
	typeLabel: string;
	/** `notify.X.name`. */
	name: string;
	/** Text fields, keyed by label. */
	text?: Record<string, string>;
	/** Selects, keyed by path under the notifier (e.g. 'params.qos'), valued by option label. */
	selects?: Record<string, string>;
	/** Yes/No toggles, keyed by path under the notifier. */
	booleans?: Record<string, boolean>;
	/** `notify.X.url_fields.headers` - only applicable to type 'generic'. */
	headers?: KeyVal[];
};

export type CreateServiceOptions = {
	/** `name` - a display name distinct from the service ID. */
	name?: string;
	latestVersion?: LatestVersionOptions;
	deployedVersion?: DeployedVersionOptions;
	/** `options.semantic_versioning` - set to `false` for lookups whose raw
	 * response isn't a parseable MAJOR.MINOR.PATCH version. */
	semanticVersioning?: boolean;
	active?: boolean;
	notifiers?: NotifyFieldsOptions[];
	webhooks?: WebhookOptions[];
};

/** A version file within the Playwright instance's `settings.data.file_read_paths`. */
export const VERSION_FILE = fileURLToPath(
	new URL('./files/VERSION', import.meta.url),
);

// A `url` latest-version lookup against the JSON fixture, extracting its
// version via a regex url_command.
export const LOOKUP_LATEST_VERSION_JSON: LatestVersionOptions = {
	allowInvalidCerts: false,
	type: 'url',
	url: bareEndpoint('{"version":"1.2.3"}'),
	urlCommandRegex: {
		index: '0',
		regex: '"version":\\s*"([\\d.]+)"',
	},
};

/**
 * Screenshots `page` to `test-results/screenshots/<dir>/<browser>/<file>.png`.
 *
 * @param page - The page to capture.
 * @param name - Path-like `<dir>/<file>` (no browser segment or extension).
 * @param projectName - Browser project; becomes the `<browser>` segment (its
 *   `-mutating` suffix stripped) so projects don't collide.
 * @param centerOn - If set, scroll this field to centre and capture only the
 *   viewport rather than the full page.
 * @returns The screenshot buffer.
 */
export const screenshot = async (
	page: Page,
	name: string,
	projectName: string,
	centerOn?: Locator,
) => {
	const lastSlash = name.lastIndexOf('/');
	const dir = name.slice(0, lastSlash + 1);
	const file = name.slice(lastSlash + 1);
	const browser = projectName.replace(/-mutating$/, '');
	if (centerOn) {
		await centerOn.evaluate((el) =>
			el.scrollIntoView({ behavior: 'instant', block: 'center' }),
		);
	}
	return page.screenshot({
		// Fast-forward in-flight CSS transitions so a field whose validation
		// just cleared isn't captured mid-fade.
		animations: 'disabled',
		fullPage: !centerOn,
		path: `test-results/screenshots/${dir}${browser}/${file}.png`,
	});
};

// A filesystem-safe slug of a test's title, used as a per-test folder name.
const titleSlug = (title: string) =>
	title.replace(/[^\w=.]+/g, '-').replace(/^-+|-+$/g, '');

/**
 * Binds `screenshot` to a fixed `base` dir and project. Each call's screenshot
 * lands under `base/<test-title>/`, so every test in a describe gets its own
 * folder (the test title comes from `test.info()`).
 *
 * @param page - The page to capture.
 * @param projectName - The browser project name.
 * @param base - The shared screenshot directory prefix.
 * @returns A bound screenshot taker.
 */
export const screenshotsUnder =
	(page: Page, projectName: string, base: string) =>
	(file: string, centerOn?: Locator) =>
		screenshot(
			page,
			`${base}/${titleSlug(test.info().title)}/${file}`,
			projectName,
			centerOn,
		);

/**
 * Fills the headers map in `section`, adding a row per entry.
 *
 * @param section - The accordion section containing the headers map.
 * @param prefix - The field-name prefix (`latest_version`, `deployed_version`,
 *   `notify.<index>.url_fields`); the rows live under `<prefix>.headers`.
 * @param entries - The key/value pairs to add.
 */
const fillHeaders = async (
	section: Locator,
	prefix: 'latest_version' | 'deployed_version' | `notify.${number}.url_fields`,
	entries: KeyVal[],
) => {
	for (let index = 0; index < entries.length; index++) {
		await section.getByRole('button', { name: /add new headers/i }).click();
		await section
			.locator(`input[name="${prefix}.headers.${index}.key"]`)
			.fill(entries[index].key);
		await section
			.locator(`input[name="${prefix}.headers.${index}.value"]`)
			.fill(entries[index].value);
	}
};

/**
 * Sets a Yes/No/Default toggle for `fieldName`.
 *
 * @param section - The accordion section containing the toggle.
 * @param fieldName - The form field name.
 * @param value - `true` selects Yes, `false` No; omit to select Default.
 */
export const setBooleanWithDefault = async (
	section: Locator,
	fieldName: string,
	value?: boolean,
) => {
	const name =
		value === undefined ? /^Default:?$/i : value ? /^Yes$/i : /^No$/i;
	await section
		.locator(`[aria-labelledby="${fieldName}-label"]`)
		.getByRole('radio', { name })
		.click();
};

/**
 * Fills in the `latest_version` accordion section.
 *
 * @param dialog - The modal dialog.
 * @param options - The latest-version lookup options.
 */
const fillLatestVersion = async (
	dialog: Locator,
	options: LatestVersionOptions,
) => {
	const type = options.type ?? 'github';

	await dialog.getByRole('button', { name: /^Latest Version:?$/i }).click();
	const section = dialog
		.locator('[data-slot="accordion-item"]', { hasText: 'Latest Version' })
		.first();

	if (!options.defaultType) {
		await selectLookupType(dialog, 'latest_version', type);
	}

	if (type === 'forgejo' || type === 'github') {
		await section
			.getByRole('textbox', { name: /repository/i })
			.fill(options.url);
		if (type === 'forgejo' && options.host !== undefined) {
			await selectOrCreate(selectInputFor(section, 'Host'), options.host);
		}
		if (options.accessToken !== undefined) {
			await section
				.getByRole('textbox', { name: /^Value field for Access Token$/i })
				.fill(options.accessToken);
		}
		if (type === 'forgejo' && options.allowInvalidCerts !== undefined) {
			await setBooleanWithDefault(
				section,
				'latest_version.allow_invalid_certs',
				options.allowInvalidCerts,
			);
		}
		return;
	}

	// type === 'url'
	await section
		.getByRole('textbox', { name: /^Value field for URL$/i })
		.fill(options.url);

	if (options.allowInvalidCerts !== undefined) {
		await setBooleanWithDefault(
			section,
			'latest_version.allow_invalid_certs',
			options.allowInvalidCerts,
		);
	}

	if (options.headers?.length) {
		await fillHeaders(section, 'latest_version', options.headers);
	}

	if (options.urlCommandRegex) {
		await section.getByRole('button', { name: /add new url command/i }).click();
		await section
			.locator('input[name="latest_version.url_commands.0.regex"]')
			.fill(options.urlCommandRegex.regex);
		if (options.urlCommandRegex.index !== undefined) {
			await section
				.locator('input[name="latest_version.url_commands.0.index"]')
				.fill(options.urlCommandRegex.index);
		}
	}
};

/**
 * Fills in the `deployed_version` accordion section.
 *
 * @param dialog - The modal dialog.
 * @param options - The deployed-version lookup options.
 */
const fillDeployedVersion = async (
	dialog: Locator,
	options: DeployedVersionOptions,
) => {
	await dialog.getByRole('button', { name: /^Deployed Version:?$/i }).click();
	const section = dialog
		.locator('[data-slot="accordion-item"]', { hasText: 'Deployed Version' })
		.first();

	await selectLookupType(dialog, 'deployed_version', options.type);

	if (options.type === 'manual') {
		await section
			.locator('input[name="deployed_version.version"]')
			.fill(options.version);
		return;
	}

	if (options.type === 'file') {
		await valueInputFor(section, 'Path', { exact: true }).fill(options.path);
		await valueInputFor(section, 'RegEx', { exact: true }).fill(options.regex);
		if (options.regexTemplate) {
			await section.locator('#deployed_version\\.template_toggle').click();
			await valueInputFor(section, 'RegEx Template', { exact: true }).fill(
				options.regexTemplate,
			);
		}
		return;
	}

	// type === 'url'
	await section
		.getByRole('textbox', { name: /^Value field for URL$/i })
		.fill(options.url);

	if (options.method) {
		await section.locator('#deployed_version\\.method').click();
		await dialog
			.getByRole('option', { exact: true, name: options.method })
			.click();
	}

	if (options.allowInvalidCerts !== undefined) {
		await setBooleanWithDefault(
			section,
			'deployed_version.allow_invalid_certs',
			options.allowInvalidCerts,
		);
	}

	if (options.basicAuth) {
		await section
			.locator('input[name="deployed_version.basic_auth.username"]')
			.fill(options.basicAuth.username);
		await section
			.locator('input[name="deployed_version.basic_auth.password"]')
			.fill(options.basicAuth.password);
	}

	if (options.headers?.length) {
		await fillHeaders(section, 'deployed_version', options.headers);
	}

	if (options.method === 'POST' && options.body !== undefined) {
		await section.getByRole('textbox', { name: /^Body$/i }).fill(options.body);
	}

	if (options.targetHeader !== undefined) {
		await section
			.getByRole('textbox', { name: /target header/i })
			.fill(options.targetHeader);
	}

	if (options.json !== undefined) {
		await section.getByRole('textbox', { name: /json/i }).fill(options.json);
	}

	if (options.regex !== undefined) {
		await section
			.getByRole('textbox', { name: 'Value field for RegEx' })
			.fill(options.regex);
	}
};

/**
 * Fills in the `webhook` accordion section, adding one item per entry.
 *
 * @param dialog - The modal dialog.
 * @param webhooks - The webhooks to add.
 */
const fillWebhooks = async (dialog: Locator, webhooks: WebhookOptions[]) => {
	await dialog.getByRole('button', { name: /^Webhook:?$/i }).click();
	const section = dialog
		.locator('[data-slot="accordion-item"]', { hasText: 'Webhook' })
		.first();

	for (let index = 0; index < webhooks.length; index++) {
		await section.getByRole('button', { name: /add webhook/i }).click();

		const item = section.locator('[data-slot="accordion-item"]').nth(index);
		await item.locator('[data-slot="accordion-trigger"]').click();

		await item
			.getByRole('textbox', { name: /^Value field for Name$/i })
			.fill(webhooks[index].name);
		await item
			.getByRole('textbox', { name: /^Value field for Target URL$/i })
			.fill(webhooks[index].url);
		await item
			.getByRole('textbox', { name: /^Value field for Secret$/i })
			.fill(webhooks[index].secret);

		const { maxTries } = webhooks[index];
		if (maxTries !== undefined) {
			await item
				.getByRole('textbox', { name: /^Value field for Max tries$/i })
				.fill(maxTries);
		}
	}
};

/**
 * The notifier at `index` within the Notify `section`.
 *
 * @param section - The Notify accordion section.
 * @param index - The notifier's index.
 * @returns The notifier's accordion item.
 */
export const notifyItem = (section: Locator, index: number) =>
	section.locator('[data-slot="accordion-item"]', {
		has: section.page().locator('[data-slot="accordion-trigger"]', {
			hasText: new RegExp(`^${index}:`),
		}),
	});

/**
 * Expands the notifier at `index` within the Notify `section`.
 *
 * @param section - The Notify accordion section.
 * @param index - The notifier's index.
 * @returns The notifier's accordion item.
 */
export const openNotifyItem = async (section: Locator, index: number) => {
	const item = notifyItem(section, index);
	await item.locator('[data-slot="accordion-trigger"]').click();
	return item;
};

/**
 * Fills a notifier's text fields, selects, toggles (and headers when type=generic).
 *
 * @param dialog - The modal dialog, which hosts the select options.
 * @param item - The notifier's accordion item.
 * @param index - The notifier's index.
 * @param notify - The notifier's options.
 */
const fillNotifyFields = async (
	dialog: Locator,
	item: Locator,
	index: number,
	notify: NotifyFieldsOptions,
) => {
	for (const [label, value] of Object.entries(notify.text ?? {})) {
		await item
			.getByRole('textbox', { exact: true, name: `Value field for ${label}` })
			.fill(value);
	}
	for (const [path, option] of Object.entries(notify.selects ?? {})) {
		await item.locator(`[id="notify.${index}.${path}"]`).click();
		await dialog.getByRole('option', { exact: true, name: option }).click();
	}
	for (const [path, value] of Object.entries(notify.booleans ?? {})) {
		await setBooleanWithDefault(item, `notify.${index}.${path}`, value);
	}
	await fillHeaders(item, `notify.${index}.url_fields`, notify.headers ?? []);
};

/**
 * Fills in the `notify` accordion section, adding one item per entry.
 *
 * @param dialog - The modal dialog.
 * @param notifiers - The notifiers to add.
 */
const fillNotify = async (
	dialog: Locator,
	notifiers: NotifyFieldsOptions[],
) => {
	await dialog.getByRole('button', { name: /^Notify:?$/i }).click();
	const section = dialog
		.locator('[data-slot="accordion-item"]', { hasText: 'Notify' })
		.first();

	for (let index = 0; index < notifiers.length; index++) {
		const notify = notifiers[index];
		await section.getByRole('button', { name: /add notify/i }).click();
		const item = await openNotifyItem(section, index);

		await section.locator(`#notify\\.${index}\\.type`).click();
		await dialog
			.getByRole('option', { exact: true, name: notify.typeLabel })
			.click();

		await item
			.getByRole('textbox', { name: /^Value field for Name$/i })
			.fill(notify.name);
		await fillNotifyFields(dialog, item, index, notify);
	}
};

/**
 * Retries a service create for up to 90s, skipping the test when the lookup's upstream is
 * unreachable. The server verifies the lookup over the network before responding, so this can be
 * slow.
 *
 * @param create - Sends the create request and returns its response.
 */
const retryCreate = async (
	create: () => Promise<{ ok(): boolean; text(): Promise<string> }>,
) => {
	let lastError = '';
	try {
		await expect(async () => {
			const response = await create();
			lastError = response.ok() ? '' : await response.text();
			expect(response.ok(), lastError).toBeTruthy();
		}).toPass({ timeout: 90_000 });
	} catch (err) {
		test.skip(
			/i\/o timeout|no such host|connection refused|TLS handshake timeout/.test(
				lastError,
			),
			`upstream unreachable: ${lastError}`,
		);
		throw err;
	}
};

/**
 * Serves the service defaults with `service` merged over the server's.
 *
 * @param page - The page to route.
 * @param service - The `defaults.service` keys to replace.
 */
export const mockServiceDefaults = async (
	page: Page,
	service: Record<string, unknown>,
) => {
	await page.route('**/api/v1/service/defaults', async (route) => {
		const response = await route.fetch();
		const body = await response.json();
		body.defaults = {
			...body.defaults,
			service: { ...body.defaults?.service, ...service },
		};
		await route.fulfill({ json: body, response });
	});
};

/**
 * Creates a service through the API with the `LOOKUP_LATEST_VERSION_JSON` lookup, merging `extra`
 * into the request body.
 *
 * @param page - The dashboard page.
 * @param id - The service ID.
 * @param extra - Further service fields, as the API takes them. A `latest_version`
 *   here replaces the default lookup.
 */
export const createServiceViaAPI = async (
	page: Page,
	id: string,
	extra: Record<string, unknown>,
) => {
	const { url, urlCommandRegex } = LOOKUP_LATEST_VERSION_JSON;
	await retryCreate(() =>
		page.request.put('api/v1/service/new', {
			data: {
				latest_version: {
					type: 'url',
					url,
					url_commands: [
						{ index: 0, regex: urlCommandRegex?.regex, type: 'regex' },
					],
				},
				...extra,
				id,
			},
		}),
	);
};

/**
 * Creates a service and waits for it to appear on the dashboard. Defaults to a
 * `url` 'latest version' lookup against the test server's `/bare/1.2.3`
 * endpoint; pass `latestVersion`/`deployedVersion` to exercise other lookup
 * types.
 *
 * @param page - The dashboard page (edit mode must already be on).
 * @param id - The service ID.
 * @param options - Lookup/notify/webhook options for the service.
 */
export const createService = async (
	page: Page,
	id: string,
	options?: CreateServiceOptions,
) => {
	await page.getByRole('button', { name: /create a service/i }).click();
	const dialog = page.getByRole('dialog');
	await expect(dialog).toBeVisible();
	// The form is disabled until its data has loaded.
	await expect(dialog.locator('input[name="id"]')).toBeEditable();
	await dialog.locator('input[name="id"]').fill(id);

	if (options?.name !== undefined) {
		await dialog
			.getByRole('button', { name: /toggle to separate id/i })
			.click();
		await dialog.locator('input[name="name"]').fill(options.name);
	}

	await fillLatestVersion(
		dialog,
		options?.latestVersion ?? LOOKUP_LATEST_VERSION_JSON,
	);

	if (options?.deployedVersion) {
		await fillDeployedVersion(dialog, options.deployedVersion);
	}

	if (options?.semanticVersioning !== undefined || options?.active === false) {
		await dialog.getByRole('button', { name: /^Options:?$/i }).click();
		const optionsSection = dialog
			.locator('[data-slot="accordion-item"]', { hasText: 'Options' })
			.first();

		if (options.active === false) {
			await optionsSection.locator('[id="options.active"]').uncheck();
		}

		if (options.semanticVersioning !== undefined) {
			await setBooleanWithDefault(
				optionsSection,
				'options.semantic_versioning',
				options.semanticVersioning,
			);
		}
	}

	if (options?.notifiers?.length) {
		await fillNotify(dialog, options.notifiers);
	}

	if (options?.webhooks?.length) {
		await fillWebhooks(dialog, options.webhooks);
	}

	// A transient upstream failure leaves the modal open, so the submit is retried.
	await retryCreate(async () => {
		const [response] = await Promise.all([
			page.waitForResponse(
				(res) =>
					res.url().includes('/api/v1/service/new') &&
					res.request().method() === 'PUT',
			),
			dialog.locator('#modal-action').click(),
		]);
		return response;
	});
	await expect(dialog).not.toBeVisible({ timeout: 30_000 });
	// The card, not the heading, as only the grid layout renders a heading.
	await expect(serviceCard(page, id)).toBeVisible();
};

/**
 * Opens the edit modal for an existing service (edit mode must already be on).
 *
 * @param page - The dashboard page.
 * @param id - The ID of the service to edit.
 * @returns The open edit dialog.
 */
export const openEditModal = async (page: Page, id: string) => {
	const card = serviceCard(page, id);
	await expect(card).toBeVisible();
	await card.getByRole('button', { name: /edit/i }).click();
	const dialog = page.getByRole('dialog');
	await expect(dialog).toBeVisible();
	return dialog;
};

/**
 * Reloads, then opens the edit modal, so it loads the service from the backend,
 * where secrets come back masked, rather than from create-time state.
 *
 * @param page - The dashboard page.
 * @param id - The ID of the service to edit.
 * @returns The open edit dialog.
 */
export const openEditModalFromBackend = async (page: Page, id: string) => {
	await page.reload();
	return openEditModal(page, id);
};

/**
 * Submits the edit modal via "Confirm" and waits for it to close. The button
 * only enables once the form is dirty, so asserting it's enabled also confirms
 * the edit registered. The save re-verifies server-side.
 *
 * @param dialog - The open edit dialog.
 */
export const saveEdit = async (dialog: Locator) => {
	const confirm = dialog.locator('#modal-action');
	await expect(confirm).toBeEnabled();
	await confirm.click();
	await expect(dialog).not.toBeVisible({ timeout: 30_000 });
};

/**
 * Opens a service's edit modal and uses the inline 'Save version' action next
 * to the `deployed_version.version` field to persist a new manual deployed
 * version, then closes the modal without submitting the rest of the form.
 *
 * @param page - The dashboard page (edit mode must already be on).
 * @param serviceID - The ID of the service to edit (must have a manual
 *   `deployed_version`).
 * @param version - The new deployed version to save.
 */
export const saveDeployedVersionManual = async (
	page: Page,
	serviceID: string,
	version: string,
) => {
	await serviceCard(page, serviceID)
		.getByRole('button', { name: /edit/i })
		.click();

	const dialog = page.getByRole('dialog');
	await expect(dialog).toBeVisible();
	const section = await openSection(dialog, 'Deployed Version');
	await section.locator('input[name="deployed_version.version"]').fill(version);

	const saveButton = section.getByRole('button', { name: 'Save version' });
	await expect(saveButton).toBeEnabled();
	// Manual deployed_version updates are server-side rate-limited, so retry the
	// click until it lands outside that window.
	await expect(async () => {
		const [response] = await Promise.all([
			waitForVersionRefresh(page, 'deployed_version'),
			saveButton.click(),
		]);
		expect(response.ok()).toBeTruthy();
	}).toPass();

	// Close the modal without submitting the rest of the form.
	await page.keyboard.press('Escape');
	await expect(dialog).not.toBeVisible();
};

/**
 * Deletes the service with the given ID via its edit modal.
 *
 * @param page - The dashboard page (edit mode must already be on).
 * @param serviceID - The ID of the service to delete.
 */
export const deleteService = async (page: Page, serviceID: string) => {
	await serviceCard(page, serviceID)
		.getByRole('button', { name: /edit/i })
		.click();

	const dialog = page.getByRole('dialog');
	await expect(dialog).toBeVisible();
	await dialog.getByRole('button', { name: /^Delete$/i }).click();

	// Confirm in the resulting dialog.
	await page
		.getByRole('button', { name: /^Delete$/i })
		.last()
		.click();

	// The card disappears once the delete is broadcast over the WebSocket -
	// allow extra time under parallel load.
	await expect(serviceCard(page, serviceID)).not.toBeVisible({
		timeout: 30_000,
	});
};

/**
 * Registers an `afterEach` deleting every service ID pushed onto the returned
 * array, so each test only has to record what it creates. Call from inside the
 * `describe` whose tests share the cleanup.
 *
 * @returns The IDs to delete after the current test.
 */
export const trackCreatedServices = () => {
	const serviceIDs: string[] = [];
	test.afterEach(async ({ page }) => {
		try {
			if (serviceIDs.length) await cleanupServices(page, serviceIDs);
		} finally {
			serviceIDs.length = 0;
		}
	});
	return serviceIDs;
};

/**
 * Deletes each of `serviceIDs` that is currently present.
 *
 * @param page - The dashboard page.
 * @param serviceIDs - The IDs to remove if present.
 */
export const cleanupServices = async (page: Page, serviceIDs: string[]) => {
	await openDashboardInEditMode(page, DASHBOARD_SHOW_ALL);
	for (const id of serviceIDs) {
		if (await serviceCard(page, id).isVisible()) {
			await deleteService(page, id);
		}
	}
};
