import { expect, type Page, test } from '@playwright/test';
import {
	expectUpdateState,
	expectVersions,
	openDashboardInEditMode,
	serviceCard,
	waitForVersionRefresh,
} from './fixtures/dashboard';
import {
	type CreateServiceOptions,
	createService,
	createServiceViaAPI,
	deleteService,
	LOOKUP_LATEST_VERSION_JSON,
	mockServiceDefaults,
	openEditModal,
	openEditModalFromBackend,
	saveEdit,
	screenshot,
	screenshotsUnder,
	trackCreatedServices,
	VERSION_FILE,
	withProject,
} from './fixtures/service';
import {
	bareEndpoint,
	LOOKUP_BASIC_AUTH,
	LOOKUP_WITH_HEADER_AUTH,
} from './fixtures/test-endpoints';
import {
	expectError,
	expectValid,
	MUST_BE_UNIQUE,
	openSection,
	selectLookupType,
	valueInputFor,
} from './fixtures/validation';

/**
 * Runs a create -> verify -> refresh -> delete cycle, screenshotting each stage.
 *
 * @param page - The dashboard page.
 * @param id - The (project-suffixed) ID used for backend operations.
 * @param baseID - The raw name used for screenshot paths.
 * @param projectName - The browser project name.
 * @param options - Options passed through to `createService`.
 */
const runCreateServiceTest = async (
	page: Page,
	id: string,
	baseID: string,
	projectName: string,
	options?: CreateServiceOptions,
) => {
	await openDashboardInEditMode(page);
	await screenshot(
		page,
		`service-create/${baseID}/01-before-create`,
		projectName,
	);

	await createService(page, id, options);
	// exact: true, as some IDs here are prefixes of others and name matching is
	// substring-based by default (would match multiple headings).
	await expect(
		page.getByRole('heading', { exact: true, name: id }),
		'after create',
	).toBeVisible();
	await screenshot(
		page,
		`service-create/${baseID}/02-after-create`,
		projectName,
	);

	// reload (unlike goto) keeps edit mode active, so no re-toggle is needed.
	await page.reload();
	await expect(
		page.getByRole('heading', { exact: true, name: id }),
		'after reload',
	).toBeVisible();
	await screenshot(
		page,
		`service-create/${baseID}/03-after-refresh`,
		projectName,
	);

	await deleteService(page, id);
	await screenshot(
		page,
		`service-create/${baseID}/04-after-delete`,
		projectName,
	);
};

test.describe('Service creation', () => {
	const createdIDs = trackCreatedServices();

	test('latest-version=forgejo', async ({ page }, testInfo) => {
		const baseID = 'LATEST_VERSION=FORGEJO';
		const id = withProject(baseID, testInfo.project.name);
		createdIDs.push(id);
		await runCreateServiceTest(page, id, baseID, testInfo.project.name, {
			latestVersion: {
				host: 'Project',
				type: 'forgejo',
				url: 'argus/releases-happy',
			},
		});
	});

	test('latest-version=github', async ({ page }, testInfo) => {
		const baseID = 'LATEST_VERSION=GITHUB';
		const id = withProject(baseID, testInfo.project.name);
		createdIDs.push(id);
		await runCreateServiceTest(page, id, baseID, testInfo.project.name, {
			latestVersion: {
				type: 'github',
				url: 'release-argus/Argus',
			},
		});
	});

	test('latest-version=url', async ({ page }, testInfo) => {
		const baseID = 'LATEST_VERSION=URL';
		const id = withProject(baseID, testInfo.project.name);
		createdIDs.push(id);
		await runCreateServiceTest(page, id, baseID, testInfo.project.name, {
			latestVersion: {
				type: 'url',
				url: bareEndpoint('1.2.3'),
			},
		});
	});

	test('deployed-version=manual', async ({ page }, testInfo) => {
		const baseID = 'DEPLOYED_VERSION=MANUAL';
		const id = withProject(baseID, testInfo.project.name);
		createdIDs.push(id);
		await runCreateServiceTest(page, id, baseID, testInfo.project.name, {
			deployedVersion: {
				type: 'manual',
				version: '1.2.3',
			},
		});
	});

	test('deployed-version=url (JSON)', async ({ page }, testInfo) => {
		const baseID = 'DEPLOYED_VERSION=URL';
		const id = withProject(baseID, testInfo.project.name);
		createdIDs.push(id);
		await runCreateServiceTest(page, id, baseID, testInfo.project.name, {
			deployedVersion: {
				json: 'version',
				type: 'url',
				url: bareEndpoint('{"version":"1.2.3"}'),
			},
		});
	});

	test('latest-version on its default type is saved without a type', async ({
		page,
	}, testInfo) => {
		const baseID = 'LATEST_VERSION=DEFAULT';
		const id = withProject(baseID, testInfo.project.name);
		createdIDs.push(id);
		await openDashboardInEditMode(page);

		const createRequest = page.waitForRequest(
			(req) => req.method() === 'PUT' && req.url().includes('service/new'),
		);
		await createService(page, id, {
			latestVersion: {
				defaultType: true,
				type: 'github',
				url: 'release-argus/Argus',
			},
		});
		// An omitted type follows the default.
		const sent = (await createRequest).postDataJSON().latest_version;
		expect(sent).not.toHaveProperty('type');
		expect(sent).toHaveProperty('url', 'release-argus/Argus');

		const response = await page.request.get(
			`api/v1/service/config?service_id=${encodeURIComponent(id)}`,
		);
		expect(response.ok()).toBeTruthy();
		const saved = (await response.json()).latest_version;
		expect(saved).not.toHaveProperty('type');
		expect(saved).toHaveProperty('url', 'release-argus/Argus');
	});

	test('deployed-version=file reads and extracts the version', async ({
		page,
	}, testInfo) => {
		const baseID = 'DEPLOYED_VERSION=FILE';
		const id = withProject(baseID, testInfo.project.name);
		createdIDs.push(id);
		await openDashboardInEditMode(page);

		await createService(page, id, {
			deployedVersion: {
				path: VERSION_FILE,
				regex: 'productversion="([0-9.]+)-([0-9]+)"',
				regexTemplate: '$1+$2',
				type: 'file',
			},
		});
		await expectVersions(page, id, {
			deployed: '1.2.3+54321',
			latest: '1.2.3',
		});

		const dialog = await openEditModalFromBackend(page, id);
		const section = await openSection(dialog, 'Deployed Version');
		await expect(section.locator('#deployed_version\\.type')).toContainText(
			/^file$/i,
		);
		await expect(valueInputFor(section, 'Path', { exact: true })).toHaveValue(
			VERSION_FILE,
		);
		await expect(valueInputFor(section, 'RegEx', { exact: true })).toHaveValue(
			'productversion="([0-9.]+)-([0-9]+)"',
		);
		await expect(
			section.locator('#deployed_version\\.template_toggle'),
		).toBeChecked();
		await expect(
			valueInputFor(section, 'RegEx Template', { exact: true }),
		).toHaveValue('$1+$2');
		// A changed template makes the refreshed version differ from the cached one.
		await valueInputFor(section, 'RegEx Template', { exact: true }).fill(
			'$2.0.0',
		);
		const [refreshResponse] = await Promise.all([
			waitForVersionRefresh(page, 'deployed_version', id),
			section.getByRole('button', { name: 'Refresh the version' }).click(),
		]);
		expect(refreshResponse.ok()).toBeTruthy();
		await expect(section).toContainText('Deployed version: 54321.0.0');
		await page.keyboard.press('Escape');
		await expect(dialog).not.toBeVisible();

		await deleteService(page, id);
	});

	test('deployed-version=url (basic auth)', async ({ page }, testInfo) => {
		const baseID = 'DEPLOYED_VERSION=URL BASIC-AUTH';
		const id = withProject(baseID, testInfo.project.name);
		createdIDs.push(id);
		await runCreateServiceTest(page, id, baseID, testInfo.project.name, {
			deployedVersion: {
				basicAuth: {
					password: LOOKUP_BASIC_AUTH.password,
					username: LOOKUP_BASIC_AUTH.username,
				},
				type: 'url',
				url: LOOKUP_BASIC_AUTH.urlValid,
			},
			// /basic-auth returns a sentence, not a bare semver, so semver is off.
			semanticVersioning: false,
		});
	});

	test('deployed-version=url (header auth)', async ({ page }, testInfo) => {
		const baseID = 'DEPLOYED_VERSION=URL HEADER-AUTH';
		const id = withProject(baseID, testInfo.project.name);
		createdIDs.push(id);
		await runCreateServiceTest(page, id, baseID, testInfo.project.name, {
			deployedVersion: {
				headers: [
					{
						key: LOOKUP_WITH_HEADER_AUTH.headerKey,
						value: LOOKUP_WITH_HEADER_AUTH.headerValuePass,
					},
				],
				type: 'url',
				url: LOOKUP_WITH_HEADER_AUTH.urlValid,
			},
		});
	});
});

// A url latest_version lookup of LOOKUP_LATEST_VERSION_JSON with Go-only regexes.
const GO_REGEX_LATEST_VERSION = {
	require: {
		regex_content: String.raw`(?m)^\{"version":"{{ version }}"`,
		regex_version: String.raw`(?i)^[\d.]+$`,
	},
	type: 'url',
	url: LOOKUP_LATEST_VERSION_JSON.url,
	url_commands: [
		{
			index: 0,
			regex: String.raw`(?i)"version":\s*"(?P<v>[\d.]+)"`,
			type: 'regex',
		},
	],
};

test.describe('Service edit - Go-only regex', () => {
	const createdIDs = trackCreatedServices();

	test('deployed-version=url opens with its type, URL and Go-only regex', async ({
		page,
	}, testInfo) => {
		const id = withProject('DV_GO_REGEX=URL', testInfo.project.name);
		const url = bareEndpoint('v1.2.3');
		const regex = 'v(?P<v>[0-9.]+)';
		createdIDs.push(id);
		await openDashboardInEditMode(page);
		await createServiceViaAPI(page, id, {
			deployed_version: { regex, type: 'url', url },
		});

		const dialog = await openEditModalFromBackend(page, id);
		const section = await openSection(dialog, 'Deployed Version');

		await expect(section.locator('#deployed_version\\.type')).toContainText(
			/^url$/i,
		);
		await expect(valueInputFor(section, 'URL', { exact: true })).toHaveValue(
			url,
		);
		await expect(valueInputFor(section, 'RegEx', { exact: true })).toHaveValue(
			regex,
		);
	});

	test('deployed-version=file opens with its type, path and Go-only regex', async ({
		page,
	}, testInfo) => {
		const id = withProject('DV_GO_REGEX=FILE', testInfo.project.name);
		const regex = 'productversion="(?P<v>[^"]+)"';
		createdIDs.push(id);
		await openDashboardInEditMode(page);
		await createServiceViaAPI(page, id, {
			deployed_version: { path: VERSION_FILE, regex, type: 'file' },
		});

		const dialog = await openEditModalFromBackend(page, id);
		const section = await openSection(dialog, 'Deployed Version');

		await expect(section.locator('#deployed_version\\.type')).toContainText(
			/^file$/i,
		);
		await expect(valueInputFor(section, 'Path', { exact: true })).toHaveValue(
			VERSION_FILE,
		);
		await expect(valueInputFor(section, 'RegEx', { exact: true })).toHaveValue(
			regex,
		);
	});

	test('latest-version=url opens with its Go-only url_command and require regexes', async ({
		page,
	}, testInfo) => {
		const id = withProject('LV_GO_REGEX=URL', testInfo.project.name);
		createdIDs.push(id);
		await openDashboardInEditMode(page);
		await createServiceViaAPI(page, id, {
			latest_version: GO_REGEX_LATEST_VERSION,
		});

		const dialog = await openEditModalFromBackend(page, id);
		const section = await openSection(dialog, 'Latest Version');
		await section.getByRole('button', { name: /^require:?$/i }).click();

		await expect(section.locator('#latest_version\\.type')).toContainText(
			/^url$/i,
		);
		await expect(
			section.locator('input[name="latest_version.url_commands.0.regex"]'),
		).toHaveValue(GO_REGEX_LATEST_VERSION.url_commands[0].regex);
		await expect(
			section.locator('input[name="latest_version.require.regex_content"]'),
		).toHaveValue(GO_REGEX_LATEST_VERSION.require.regex_content);
		await expect(
			section.locator('input[name="latest_version.require.regex_version"]'),
		).toHaveValue(GO_REGEX_LATEST_VERSION.require.regex_version);
	});

	test('latest-version=url refreshes with a Go-only url_command regex', async ({
		page,
	}, testInfo) => {
		const id = withProject('LV_GO_REGEX=REFRESH', testInfo.project.name);
		createdIDs.push(id);
		await openDashboardInEditMode(page);
		await createServiceViaAPI(page, id, {
			latest_version: GO_REGEX_LATEST_VERSION,
		});

		const dialog = await openEditModalFromBackend(page, id);
		const section = await openSection(dialog, 'Latest Version');

		const [refreshResponse] = await Promise.all([
			page.waitForResponse(
				(res) =>
					res.url().includes('/api/v1/latest_version/refresh') &&
					res.request().method() === 'GET',
			),
			section.getByRole('button', { name: 'Refresh the version' }).click(),
		]);
		expect(refreshResponse.ok()).toBeTruthy();
		await expect(section.getByText('Failed to refresh:')).toHaveCount(0);
		await expect(section.getByText('Latest version: 1.2.3')).toBeVisible();
	});

	for (const deployedVersion of [
		{ regex: 'v(?P<v>[0-9.]+)', type: 'url', url: bareEndpoint('v1.2.3') },
		{
			path: VERSION_FILE,
			regex: 'productversion="(?P<v>[^"]+)"',
			type: 'file',
		},
	]) {
		test(`deployed-version=${deployedVersion.type} - a service with Go-only regexes saves an edit`, async ({
			page,
		}, testInfo) => {
			const id = withProject(
				`GO_REGEX=SAVE_${deployedVersion.type.toUpperCase()}`,
				testInfo.project.name,
			);
			createdIDs.push(id);
			await openDashboardInEditMode(page);
			await createServiceViaAPI(page, id, {
				deployed_version: deployedVersion,
				latest_version: GO_REGEX_LATEST_VERSION,
			});

			const dialog = await openEditModalFromBackend(page, id);
			const section = await openSection(dialog, 'Dashboard:');
			await section
				.locator('input[name="dashboard.web_url"]')
				.fill('https://example.com');

			await saveEdit(dialog);

			const reopened = await openEditModalFromBackend(page, id);
			const dv = await openSection(reopened, 'Deployed Version');
			await expect(valueInputFor(dv, 'RegEx', { exact: true })).toHaveValue(
				deployedVersion.regex,
			);
			const lv = await openSection(reopened, 'Latest Version');
			await lv.getByRole('button', { name: /^require:?$/i }).click();
			await expect(
				lv.locator('input[name="latest_version.url_commands.0.regex"]'),
			).toHaveValue(GO_REGEX_LATEST_VERSION.url_commands[0].regex);
			await expect(
				lv.locator('input[name="latest_version.require.regex_content"]'),
			).toHaveValue(GO_REGEX_LATEST_VERSION.require.regex_content);
			await expect(
				lv.locator('input[name="latest_version.require.regex_version"]'),
			).toHaveValue(GO_REGEX_LATEST_VERSION.require.regex_version);
		});
	}

	test('an edit with a regex Go rejects shows the server error', async ({
		page,
	}, testInfo) => {
		const id = withProject('GO_REGEX=REJECTED', testInfo.project.name);
		createdIDs.push(id);
		await openDashboardInEditMode(page);
		await createServiceViaAPI(page, id, {
			latest_version: GO_REGEX_LATEST_VERSION,
		});

		const dialog = await openEditModalFromBackend(page, id);
		const section = await openSection(dialog, 'Latest Version');
		await section
			.locator('input[name="latest_version.url_commands.0.regex"]')
			.fill('(');
		await dialog.locator('#modal-action').click();

		await expect(dialog.getByText(/error parsing regexp/)).toBeVisible();
		await expect(dialog).toBeVisible();
	});
});

test.describe('Service update status', () => {
	const createdIDs = trackCreatedServices();

	test('latest_version === deployed_version (up to date)', async ({
		page,
	}, testInfo) => {
		const baseID = 'UPDATE_STATUS=UP_TO_DATE';
		const id = withProject(baseID, testInfo.project.name);
		createdIDs.push(id);

		await openDashboardInEditMode(page);

		await createService(page, id, {
			deployedVersion: { type: 'manual', version: '1.2.3' },
			latestVersion: LOOKUP_LATEST_VERSION_JSON,
		});

		const card = serviceCard(page, id);

		// The latest version matches, so it collapses into the Deployed item.
		await expectVersions(page, id, { deployed: '1.2.3', latest: null });
		await expectUpdateState(page, id, 'UP_TO_DATE');
		await expect(
			card.getByRole('button', { name: /reject release/i }),
		).not.toBeVisible();

		await screenshot(
			page,
			`service-update-status/${baseID}/01-up-to-date`,
			testInfo.project.name,
		);
	});

	test('no deployed_version lookup shows only the latest version', async ({
		page,
	}, testInfo) => {
		const baseID = 'UPDATE_STATUS=NO_DEPLOYED_VERSION';
		const id = withProject(baseID, testInfo.project.name);
		createdIDs.push(id);

		await openDashboardInEditMode(page);

		await createService(page, id, {
			latestVersion: LOOKUP_LATEST_VERSION_JSON,
		});

		await expectVersions(page, id, { deployed: null, latest: '1.2.3' });
		// An untracked deployed_version is taken to be the latest, so the card
		// still reports itself as up to date.
		await expectUpdateState(page, id, 'UP_TO_DATE');
	});

	test('latest_version !== deployed_version (update available)', async ({
		page,
	}, testInfo) => {
		const baseID = 'UPDATE_STATUS=AVAILABLE';
		const id = withProject(baseID, testInfo.project.name);
		createdIDs.push(id);

		await openDashboardInEditMode(page);

		await createService(page, id, {
			deployedVersion: { type: 'manual', version: '0.0.1' },
			latestVersion: LOOKUP_LATEST_VERSION_JSON,
		});

		const card = serviceCard(page, id);
		const skipButton = card.getByRole('button', {
			name: /reject release/i,
		});

		await expectVersions(page, id, { deployed: '0.0.1', latest: '1.2.3' });
		await expectUpdateState(page, id, 'AVAILABLE');
		await expect(skipButton).toBeVisible();
		await screenshot(
			page,
			`service-update-status/${baseID}/01-update-available`,
			testInfo.project.name,
		);

		await skipButton.click();
		const dialog = page.getByRole('dialog', { name: /skip this release\?/i });
		await expect(dialog).toBeVisible();
		await expect(dialog.getByText('Stay on: 0.0.1')).toBeVisible();
		await expect(dialog.getByText('Skip: 1.2.3')).toBeVisible();
		await screenshot(
			page,
			`service-update-status/${baseID}/02-skip-modal`,
			testInfo.project.name,
		);

		await dialog.locator('#modal-action').click();
		await expect(dialog).not.toBeVisible();

		// The release reads as skipped, rather than merely no update available.
		await expectUpdateState(page, id, 'SKIPPED');
		await expect(skipButton).not.toBeVisible();
		await screenshot(
			page,
			`service-update-status/${baseID}/03-after-skip`,
			testInfo.project.name,
		);
	});
});

test.describe('Service edit - deployed_version switched to the default type', () => {
	const createdIDs = trackCreatedServices();

	/**
	 * Creates a service with an explicit `manual` deployed_version, then opens
	 * its edit modal and switches the type to the default ('URL (default)').
	 *
	 * @returns The open edit dialog and its Deployed Version section.
	 */
	const switchManualToDefault = async (page: Page, id: string) => {
		await openDashboardInEditMode(page);
		await createService(page, id, {
			deployedVersion: { type: 'manual', version: '0.0.1' },
			latestVersion: LOOKUP_LATEST_VERSION_JSON,
		});

		const dialog = await openEditModalFromBackend(page, id);
		const section = await openSection(dialog, 'Deployed Version');
		const typeSelect = section.locator('#deployed_version\\.type');
		await expect(typeSelect).toContainText(/^manual$/i);
		await selectLookupType(dialog, 'deployed_version', 'url', {
			isDefault: true,
		});
		return { dialog, section };
	};

	test('refresh queries with the default type', async ({ page }, testInfo) => {
		const shot = screenshotsUnder(
			page,
			testInfo.project.name,
			'service-edit/deployed-version-default-type',
		);
		const baseID = 'DV=MANUAL->DEFAULT, REFRESH';
		const id = withProject(baseID, testInfo.project.name);
		createdIDs.push(id);

		const { section } = await switchManualToDefault(page, id);
		await section
			.getByRole('textbox', { name: /^Value field for URL$/i })
			.fill(bareEndpoint('4.5.6'));
		await section.getByRole('button', { name: 'Refresh the version' }).click();

		await expect(section).toContainText('Deployed version: 4.5.6');
		await shot('01-refreshed', section);
	});

	test('saving with a source keeps following the default type', async ({
		page,
	}, testInfo) => {
		const baseID = 'DV=MANUAL->DEFAULT, SAVE';
		const id = withProject(baseID, testInfo.project.name);
		createdIDs.push(id);
		const url = bareEndpoint('4.5.6');

		const { dialog, section } = await switchManualToDefault(page, id);
		await section
			.getByRole('textbox', { name: /^Value field for URL$/i })
			.fill(url);
		const saveRequest = page.waitForRequest(
			(req) => req.method() === 'PUT' && req.url().includes('service/config'),
		);
		await saveEdit(dialog);
		// An omitted type follows the default, rather than keeping 'manual'.
		const sent = (await saveRequest).postDataJSON().deployed_version;
		expect(sent).not.toHaveProperty('type');
		expect(sent).toHaveProperty('url', url);

		const response = await page.request.get(
			`api/v1/service/config?service_id=${encodeURIComponent(id)}`,
		);
		expect(response.ok()).toBeTruthy();
		const saved = (await response.json()).deployed_version;
		expect(saved).not.toHaveProperty('type');
		expect(saved).toHaveProperty('url', url);
	});

	test('saving without a source removes the lookup', async ({
		page,
	}, testInfo) => {
		const baseID = 'DV=MANUAL->DEFAULT, REMOVE';
		const id = withProject(baseID, testInfo.project.name);
		createdIDs.push(id);

		const { dialog } = await switchManualToDefault(page, id);
		await saveEdit(dialog);

		const response = await page.request.get(
			`api/v1/service/config?service_id=${encodeURIComponent(id)}`,
		);
		expect(response.ok()).toBeTruthy();
		expect(await response.json()).not.toHaveProperty('deployed_version');
	});
});

test.describe('Service edit - latest_version switched to the default type', () => {
	const createdIDs = trackCreatedServices();

	test('saving follows the default type', async ({ page }, testInfo) => {
		const baseID = 'LV=URL->DEFAULT, SAVE';
		const id = withProject(baseID, testInfo.project.name);
		createdIDs.push(id);
		await openDashboardInEditMode(page);
		// No url_commands, as they would also apply to the default (github) type.
		await createService(page, id, {
			latestVersion: { type: 'url', url: bareEndpoint('1.2.3') },
		});

		const dialog = await openEditModalFromBackend(page, id);
		const section = await openSection(dialog, 'Latest Version');
		const typeSelect = section.locator('#latest_version\\.type');
		await expect(typeSelect).toContainText(/^url$/i);
		await selectLookupType(dialog, 'latest_version', 'github', {
			isDefault: true,
		});
		await section
			.getByRole('textbox', { name: /repository/i })
			.fill('release-argus/Argus');
		const saveRequest = page.waitForRequest(
			(req) => req.method() === 'PUT' && req.url().includes('service/config'),
		);
		await saveEdit(dialog);
		const sent = (await saveRequest).postDataJSON().latest_version;
		expect(sent).not.toHaveProperty('type');
		expect(sent).toHaveProperty('url', 'release-argus/Argus');

		const response = await page.request.get(
			`api/v1/service/config?service_id=${encodeURIComponent(id)}`,
		);
		expect(response.ok()).toBeTruthy();
		const saved = (await response.json()).latest_version;
		expect(saved).not.toHaveProperty('type');
		expect(saved).toHaveProperty('url', 'release-argus/Argus');
	});
});

test.describe('Service edit - deployed_version inheriting a manual default', () => {
	const createdIDs = trackCreatedServices();

	test('offers Save version', async ({ page }, testInfo) => {
		const baseID = 'DV=DEFAULT MANUAL, SAVE VERSION';
		const id = withProject(baseID, testInfo.project.name);
		createdIDs.push(id);
		await openDashboardInEditMode(page);
		await createService(page, id, {
			deployedVersion: { type: 'manual', version: '0.0.1' },
			latestVersion: LOOKUP_LATEST_VERSION_JSON,
		});

		// Serve the lookup as inheriting its type from a 'manual' default.
		await mockServiceDefaults(page, {
			deployed_version: { type: 'manual' },
		});
		await page.route(
			(url) =>
				url.pathname.endsWith('/api/v1/service/config') &&
				url.searchParams.has('service_id'),
			async (route) => {
				const response = await route.fetch();
				const body = await response.json();
				delete body.deployed_version.type;
				await route.fulfill({ json: body, response });
			},
		);

		const dialog = await openEditModalFromBackend(page, id);
		const section = await openSection(dialog, 'Deployed Version');
		await expect(section.locator('#deployed_version\\.type')).toContainText(
			/^manual \(default\)$/i,
		);
		await section
			.locator('input[name="deployed_version.version"]')
			.fill('0.0.2');
		const saveButton = section.getByRole('button', { name: 'Save version' });
		await expect(saveButton).toBeEnabled();
		// Manual updates are rate-limited server-side, so retry until one lands.
		await expect(async () => {
			const [response] = await Promise.all([
				waitForVersionRefresh(page, 'deployed_version'),
				saveButton.click(),
			]);
			expect(response.ok()).toBeTruthy();
		}).toPass();
		await page.keyboard.press('Escape');
		await expect(dialog).not.toBeVisible();

		// The cached detail, whose lookup has no type, takes the saved version.
		const reopened = await openEditModal(page, id);
		const reopenedSection = await openSection(reopened, 'Deployed Version');
		await expect(
			reopenedSection.locator('input[name="deployed_version.version"]'),
		).toHaveValue('0.0.2');
	});
});

test.describe('Service edit - deployed_version url headers with defaults', () => {
	const createdIDs = trackCreatedServices();

	test("keeps a header of the service's own that shares a default's key", async ({
		page,
	}, testInfo) => {
		const baseID = 'DV=URL, OWN HEADER WITH DEFAULT KEY';
		const id = withProject(baseID, testInfo.project.name);
		createdIDs.push(id);
		await openDashboardInEditMode(page);
		await createService(page, id, {
			deployedVersion: {
				headers: [
					{
						key: LOOKUP_WITH_HEADER_AUTH.headerKey,
						value: LOOKUP_WITH_HEADER_AUTH.headerValuePass,
					},
				],
				type: 'url',
				url: LOOKUP_WITH_HEADER_AUTH.urlValid,
			},
			latestVersion: LOOKUP_LATEST_VERSION_JSON,
		});

		// Serve a default header with the same key, censored like the service's own.
		await mockServiceDefaults(page, {
			deployed_version: {
				url: {
					headers: [
						{ key: LOOKUP_WITH_HEADER_AUTH.headerKey, value: '<secret>' },
					],
				},
			},
		});

		const dialog = await openEditModalFromBackend(page, id);
		const section = await openSection(dialog, 'Deployed Version');
		await expect(
			section.locator('input[name="deployed_version.headers.0.key"]'),
		).toHaveValue(LOOKUP_WITH_HEADER_AUTH.headerKey);
		// Refreshing only passes the header auth with the service's own header.
		await section.getByRole('button', { name: 'Refresh the version' }).click();
		await expect(section).toContainText(/Deployed version: \d/);

		// Save with an unrelated change, leaving the headers as loaded.
		await (await openSection(dialog, 'Dashboard:'))
			.locator('input[name="dashboard.web_url"]')
			.fill('https://example.com');
		const saveRequest = page.waitForRequest(
			(req) => req.method() === 'PUT' && req.url().includes('service/config'),
		);
		await saveEdit(dialog);
		const sent = (await saveRequest).postDataJSON().deployed_version;
		expect(sent.headers).toMatchObject([
			{ key: LOOKUP_WITH_HEADER_AUTH.headerKey, old_index: 0 },
		]);
	});
});

test.describe('Service name uniqueness', () => {
	const createdIDs = trackCreatedServices();

	test('a Name already used by another service is flagged as not unique', async ({
		page,
	}, testInfo) => {
		const shot = screenshotsUnder(
			page,
			testInfo.project.name,
			'service-name-uniqueness',
		);
		const baseID = 'NAME_UNIQUE=EXISTING';
		const id = withProject(baseID, testInfo.project.name);
		const name = withProject(`${baseID}-display`, testInfo.project.name);
		createdIDs.push(id);

		await openDashboardInEditMode(page);

		await createService(page, id, { name });

		await page.getByRole('button', { name: /create a service/i }).click();
		const dialog = page.getByRole('dialog');
		await expect(dialog).toBeVisible();
		const idInput = dialog.locator('input[name="id"]');
		await expect(idInput).toBeEditable();
		// A unique ID, so only the Name can collide.
		await idInput.fill(`${id}-second`);
		await dialog
			.getByRole('button', { name: /toggle to separate id/i })
			.click();
		const nameInput = dialog.locator('input[name="name"]');

		await expectError(
			nameInput,
			name,
			MUST_BE_UNIQUE,
			shot,
			'01-name-duplicate',
		);

		await expectValid(nameInput, `${name}-second`, shot, '02-name-unique');

		await dialog.locator('#modal-cancel').click();
		await expect(dialog).not.toBeVisible();
	});
});
