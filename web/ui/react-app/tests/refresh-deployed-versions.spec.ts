import { expect, type Page, test } from '@playwright/test';
import {
	expectServiceLoaded,
	expectUpdateState,
	FILTER_BUTTON_NAME,
	filterServices,
	holdVersionRefreshes,
	openDashboardInEditMode,
	pickRefreshFromFilterDropdown,
	recordVersionRefreshes,
	refreshAndAwait,
	refreshMenuItem,
	serviceCard,
	toggleHideOption,
} from './fixtures/dashboard';
import {
	createService,
	createServiceViaAPI,
	LOOKUP_LATEST_VERSION_JSON,
	screenshotsUnder,
	trackCreatedServices,
	withProject,
} from './fixtures/service';
import { bareEndpoint } from './fixtures/test-endpoints';

// The version LOOKUP_LATEST_VERSION_JSON resolves to.
const LATEST_VERSION = '1.2.3';

/**
 * Creates a service whose deployed_version is a url lookup, so the refresh
 * action can re-query it.
 *
 * @param page - The dashboard page (edit mode must already be on).
 * @param id - The service ID.
 * @param version - The version the lookup resolves to (Default='0.0.1').
 */
const createTrackedService = (page: Page, id: string, version = '0.0.1') =>
	createService(page, id, {
		deployedVersion: {
			json: 'version',
			type: 'url',
			url: bareEndpoint(`{"version":"${version}"}`),
		},
		latestVersion: LOOKUP_LATEST_VERSION_JSON,
	});

/**
 * Asserts the refresh action isn't offered for the currently visible services.
 *
 * @param page - The dashboard page.
 */
const expectRefreshActionHidden = async (page: Page) => {
	await page.getByRole('button', { name: FILTER_BUTTON_NAME }).click();
	// Wait for the menu to render, so the absence below isn't just "not yet".
	await expect(page.getByRole('menu')).toBeVisible();
	await expect(refreshMenuItem(page, 'deployed_version')).toHaveCount(0);
};

test.describe('refresh visible deployed versions', () => {
	const createdIDs = trackCreatedServices();

	test('filter dropdown item re-queries the deployed_version of 2+ visible services', async ({
		page,
	}, testInfo) => {
		const shot = screenshotsUnder(
			page,
			testInfo.project.name,
			'refresh-deployed-versions',
		);
		const ids = ['REFRESH-ALL, DV, 1', 'REFRESH-ALL, DV, 2'].map((baseID) =>
			withProject(baseID, testInfo.project.name),
		);
		createdIDs.push(...ids);

		await openDashboardInEditMode(page);

		for (const id of ids) {
			await createTrackedService(page, id);
		}

		await filterServices(page, 'REFRESH-ALL');
		await shot('01-before-refresh');

		await refreshAndAwait(page, 'deployed_version', ids);
		await shot('02-after-refresh');
	});

	test('only re-queries deployed_version for services visible under the current search filter', async ({
		page,
	}, testInfo) => {
		const shot = screenshotsUnder(
			page,
			testInfo.project.name,
			'refresh-deployed-versions',
		);
		const visibleIDs = ['REFRESH-VISIBLE, DV, 1', 'REFRESH-VISIBLE, DV, 2'].map(
			(baseID) => withProject(baseID, testInfo.project.name),
		);
		const hiddenID = withProject(
			'REFRESH-HIDDEN, DV, 1',
			testInfo.project.name,
		);
		const ids = [...visibleIDs, hiddenID];
		createdIDs.push(...ids);

		await openDashboardInEditMode(page);

		for (const id of ids) {
			await createTrackedService(page, id);
		}
		await shot('01-before-filter');

		await filterServices(page, 'REFRESH-VISIBLE');
		await expect(page.getByRole('heading', { name: hiddenID })).toHaveCount(0);
		for (const id of visibleIDs) {
			await expect(page.getByRole('heading', { name: id })).toBeVisible();
		}
		await shot('02-filtered');

		// Record every deployed_version refresh fired while the filter is
		// applied, so we can assert the hidden service's id never appears.
		const refreshedServiceIDs = recordVersionRefreshes(
			page,
			'deployed_version',
		);

		await refreshAndAwait(page, 'deployed_version', visibleIDs);
		await shot('03-after-refresh');

		await page.getByRole('button', { name: 'Clear search' }).click();
		await expect(page.getByRole('heading', { name: hiddenID })).toBeVisible();
		await shot('04-filters-cleared');

		expect(refreshedServiceIDs).toEqual(expect.arrayContaining(visibleIDs));
		expect(refreshedServiceIDs).not.toContain(hiddenID);
	});

	test('only re-queries deployed_version for services visible under the current hide filter', async ({
		page,
	}, testInfo) => {
		const upToDateID = withProject(
			'REFRESH-HIDE, DV, up-to-date',
			testInfo.project.name,
		);
		const updatableID = withProject(
			'REFRESH-HIDE, DV, updatable',
			testInfo.project.name,
		);
		createdIDs.push(upToDateID, updatableID);

		await openDashboardInEditMode(page);

		await createTrackedService(page, upToDateID, LATEST_VERSION);
		await createTrackedService(page, updatableID, '0.0.1');

		await filterServices(page, 'REFRESH-HIDE');
		await expectUpdateState(page, upToDateID, 'UP_TO_DATE');
		await expectUpdateState(page, updatableID, 'AVAILABLE');

		await toggleHideOption(page, 'Hide up to date');
		await expect(page.getByRole('heading', { name: upToDateID })).toHaveCount(
			0,
		);
		await expect(
			page.getByRole('heading', { name: updatableID }),
		).toBeVisible();

		const refreshedServiceIDs = recordVersionRefreshes(
			page,
			'deployed_version',
		);

		await refreshAndAwait(page, 'deployed_version', [updatableID]);

		expect(refreshedServiceIDs).toContain(updatableID);
		expect(refreshedServiceIDs).not.toContain(upToDateID);
	});

	test('only re-queries deployed_version for services visible under the current skipped filter', async ({
		page,
	}, testInfo) => {
		const skippedID = withProject(
			'REFRESH-SKIP, DV, skipped',
			testInfo.project.name,
		);
		const updatableID = withProject(
			'REFRESH-SKIP, DV, updatable',
			testInfo.project.name,
		);
		createdIDs.push(skippedID, updatableID);

		await openDashboardInEditMode(page);

		await createTrackedService(page, skippedID);
		await createTrackedService(page, updatableID);

		await filterServices(page, 'REFRESH-SKIP');
		await expectUpdateState(page, skippedID, 'AVAILABLE');
		await expectUpdateState(page, updatableID, 'AVAILABLE');

		await serviceCard(page, skippedID)
			.getByRole('button', { name: /reject release/i })
			.click();
		const dialog = page.getByRole('dialog', { name: /skip this release\?/i });
		await dialog.locator('#modal-action').click();
		await expect(dialog).not.toBeVisible();
		await expectUpdateState(page, skippedID, 'SKIPPED');

		await toggleHideOption(page, 'Hide skipped');
		await expect(page.getByRole('heading', { name: skippedID })).toHaveCount(0);
		await expect(
			page.getByRole('heading', { name: updatableID }),
		).toBeVisible();

		const refreshedServiceIDs = recordVersionRefreshes(
			page,
			'deployed_version',
		);

		await refreshAndAwait(page, 'deployed_version', [updatableID]);

		// SKIPPED maps to its own hide toggle, so the up-to-date case does not cover it.
		expect(refreshedServiceIDs).toContain(updatableID);
		expect(refreshedServiceIDs).not.toContain(skippedID);
	});

	test('re-queries a service whose deployed_version already matches latest_version', async ({
		page,
	}, testInfo) => {
		const id = withProject('REFRESH-UP-TO-DATE, DV, 1', testInfo.project.name);
		createdIDs.push(id);

		await openDashboardInEditMode(page);

		await createTrackedService(page, id, LATEST_VERSION);
		await filterServices(page, 'REFRESH-UP-TO-DATE');
		await expectUpdateState(page, id, 'UP_TO_DATE');

		// Its deployed_version may change, so being up to date doesn't exclude it.
		await refreshAndAwait(page, 'deployed_version', [id]);
	});

	test('lists the services being refreshed in the progress toast', async ({
		page,
	}, testInfo) => {
		const id = withProject('REFRESH-PROGRESS, DV, 1', testInfo.project.name);
		createdIDs.push(id);

		await openDashboardInEditMode(page);

		await createTrackedService(page, id);
		await filterServices(page, 'REFRESH-PROGRESS');
		await expectServiceLoaded(page, id);

		// The refresh is held, so the toast stays on its in-flight state.
		const release = await holdVersionRefreshes(page, 'deployed_version');

		await pickRefreshFromFilterDropdown(page, 'deployed_version');

		const progress = page.locator('[data-sonner-toast][data-type="loading"]');
		await expect(progress).toContainText('Refreshing deployed versions: 0/1');
		await expect(progress).toContainText(`${id}…`);

		release();
		const toast = page
			.locator('[data-sonner-toast][data-type="success"]')
			.filter({ hasText: 'Refreshed deployed versions' });
		await expect(toast).toContainText('Succeeded: 1');
	});

	test('refresh is disabled while a refresh runs', async ({
		page,
	}, testInfo) => {
		const id = withProject('REFRESH-RUNNING, DV, 1', testInfo.project.name);
		createdIDs.push(id);

		await openDashboardInEditMode(page);

		await createServiceViaAPI(page, id, {
			deployed_version: {
				json: 'version',
				type: 'url',
				url: bareEndpoint('{"version":"0.0.1"}'),
			},
		});
		await filterServices(page, 'REFRESH-RUNNING');
		await expectServiceLoaded(page, id);

		const release = await holdVersionRefreshes(page, 'deployed_version');
		await pickRefreshFromFilterDropdown(page, 'deployed_version');
		await page.getByRole('button', { name: FILTER_BUTTON_NAME }).click();

		await expect(
			refreshMenuItem(page, 'deployed_version'),
			'during refresh',
		).toBeDisabled();
		await expect(
			refreshMenuItem(page, 'latest_version'),
			'during refresh',
		).toBeEnabled();

		release();
		await expect(
			page
				.locator('[data-sonner-toast][data-type="success"]')
				.filter({ hasText: 'Refreshed deployed versions' }),
		).toContainText('Succeeded: 1');
		await expect(
			refreshMenuItem(page, 'deployed_version'),
			'after refresh',
		).toBeEnabled();
	});

	test('excludes manual deployed_version services from the refresh action', async ({
		page,
	}, testInfo) => {
		const urlID = withProject(
			'REFRESH-EXCLUDE-MANUAL, DV, url',
			testInfo.project.name,
		);
		const manualID = withProject(
			'REFRESH-EXCLUDE-MANUAL, DV, manual',
			testInfo.project.name,
		);
		createdIDs.push(urlID, manualID);

		await openDashboardInEditMode(page);

		await createTrackedService(page, urlID);
		await createService(page, manualID, {
			deployedVersion: { type: 'manual', version: '0.0.1' },
			latestVersion: LOOKUP_LATEST_VERSION_JSON,
		});

		await filterServices(page, 'REFRESH-EXCLUDE-MANUAL');
		await expectServiceLoaded(page, urlID);
		await expectServiceLoaded(page, manualID);

		const refreshedServiceIDs = recordVersionRefreshes(
			page,
			'deployed_version',
		);

		await refreshAndAwait(page, 'deployed_version', [urlID]);

		expect(refreshedServiceIDs).toContain(urlID);
		// A manual deployed_version has no source to re-query.
		expect(refreshedServiceIDs).not.toContain(manualID);
	});

	test('excludes services with no deployed_version lookup from the refresh action', async ({
		page,
	}, testInfo) => {
		const trackedID = withProject(
			'REFRESH-EXCLUDE-NONE, DV, url',
			testInfo.project.name,
		);
		const untrackedID = withProject(
			'REFRESH-EXCLUDE-NONE, DV, none',
			testInfo.project.name,
		);
		createdIDs.push(trackedID, untrackedID);

		await openDashboardInEditMode(page);

		await createTrackedService(page, trackedID);
		await createService(page, untrackedID, {
			latestVersion: LOOKUP_LATEST_VERSION_JSON,
		});

		await filterServices(page, 'REFRESH-EXCLUDE-NONE');
		await expectServiceLoaded(page, trackedID);
		await expectServiceLoaded(page, untrackedID);

		const refreshedServiceIDs = recordVersionRefreshes(
			page,
			'deployed_version',
		);

		await refreshAndAwait(page, 'deployed_version', [trackedID]);

		expect(refreshedServiceIDs).toContain(trackedID);
		expect(refreshedServiceIDs).not.toContain(untrackedID);
	});

	test('excludes inactive services from the refresh action', async ({
		page,
	}, testInfo) => {
		const activeID = withProject(
			'REFRESH-INACTIVE, DV, active',
			testInfo.project.name,
		);
		const inactiveID = withProject(
			'REFRESH-INACTIVE, DV, inactive',
			testInfo.project.name,
		);
		createdIDs.push(activeID, inactiveID);

		await openDashboardInEditMode(page);

		// Hide inactive is turned off, so an inactive service renders once created.
		await toggleHideOption(page, 'Hide inactive');

		await createTrackedService(page, activeID);
		await createService(page, inactiveID, {
			active: false,
			deployedVersion: {
				json: 'version',
				type: 'url',
				url: bareEndpoint('{"version":"0.0.1"}'),
			},
			latestVersion: LOOKUP_LATEST_VERSION_JSON,
		});

		await filterServices(page, 'REFRESH-INACTIVE');
		await expectServiceLoaded(page, activeID);
		await expect(
			serviceCard(page, inactiveID).locator('[data-version-type="deployed"]'),
		).toBeVisible();

		const refreshedServiceIDs = recordVersionRefreshes(
			page,
			'deployed_version',
		);

		await refreshAndAwait(page, 'deployed_version', [activeID]);

		expect(refreshedServiceIDs).toContain(activeID);
		// Inactive services aren't tracked, so they're skipped even when visible.
		expect(refreshedServiceIDs).not.toContain(inactiveID);
	});

	test('is hidden when the only visible service has a manual deployed_version', async ({
		page,
	}, testInfo) => {
		const id = withProject('REFRESH-ONLY-MANUAL, DV, 1', testInfo.project.name);
		createdIDs.push(id);

		await openDashboardInEditMode(page);

		await createService(page, id, {
			deployedVersion: { type: 'manual', version: '0.0.1' },
			latestVersion: LOOKUP_LATEST_VERSION_JSON,
		});

		await filterServices(page, id);
		await expectServiceLoaded(page, id);

		// A manual deployed_version has no source to re-query.
		await expectRefreshActionHidden(page);
	});

	test('is hidden when the current filters leave no visible service with a deployed version', async ({
		page,
	}, testInfo) => {
		const id = withProject(
			'REFRESH-NONE-VISIBLE, DV, 1',
			testInfo.project.name,
		);
		createdIDs.push(id);

		await openDashboardInEditMode(page);

		await createTrackedService(page, id);
		await filterServices(page, 'REFRESH-NONE-VISIBLE');
		await expectServiceLoaded(page, id);
		await page.getByRole('button', { name: FILTER_BUTTON_NAME }).click();
		// A refreshable service is visible, so the action is on offer.
		await expect(refreshMenuItem(page, 'deployed_version')).toBeVisible();
		await page.keyboard.press('Escape');

		await filterServices(page, 'z-no-service-matches-this-filter-z');
		await expect(page.getByRole('heading', { name: id })).toHaveCount(0);

		await expectRefreshActionHidden(page);
	});

	test('is reachable the same way regardless of viewport width', async ({
		page,
	}, testInfo) => {
		const id = withProject('REFRESH-VIEWPORT, DV, 1', testInfo.project.name);
		createdIDs.push(id);

		await openDashboardInEditMode(page);

		await createTrackedService(page, id);

		await page.setViewportSize({ height: 844, width: 390 });
		await filterServices(page, 'REFRESH-VIEWPORT');
		await expectServiceLoaded(page, id);

		// The action is only ever reachable through the filter dropdown.
		await expect(refreshMenuItem(page, 'deployed_version')).toHaveCount(0);

		await page.getByRole('button', { name: FILTER_BUTTON_NAME }).click();
		await expect(refreshMenuItem(page, 'deployed_version')).toBeVisible();
	});
});
