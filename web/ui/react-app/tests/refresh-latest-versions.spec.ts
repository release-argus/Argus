import { expect, type Page, test } from '@playwright/test';
import {
	expectServiceLoaded,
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
	waitForVersionRefresh,
} from './fixtures/dashboard';
import {
	createServiceViaAPI,
	trackCreatedServices,
	withProject,
} from './fixtures/service';
import { bareEndpoint } from './fixtures/test-endpoints';

const REFRESH_PATH = '/api/v1/latest_version/refresh';

const URL_DEPLOYED_VERSION = {
	deployed_version: {
		json: 'version',
		type: 'url',
		url: bareEndpoint('{"version":"0.0.1"}'),
	},
};

/**
 * Refreshes two services, the first failing with `status`, and returns the
 * summary toast.
 *
 * @param page - The dashboard page.
 * @param createdIDs - The spec's created-service list, for cleanup.
 * @param prefix - The ID prefix the services share, also the search filter.
 * @param status - The HTTP status the first refresh fails with.
 */
const refreshWithOneFailure = async (
	page: Page,
	createdIDs: string[],
	prefix: string,
	status: number,
) => {
	const failedID = `${prefix}, failed`;
	const okID = `${prefix}, ok`;
	createdIDs.push(failedID, okID);

	await openDashboardInEditMode(page);

	await createServiceViaAPI(page, failedID, {});
	await createServiceViaAPI(page, okID, {});
	await filterServices(page, prefix);
	await expectServiceLoaded(page, failedID);
	await expectServiceLoaded(page, okID);

	await page.route(
		(url) => url.pathname.endsWith(REFRESH_PATH),
		async (route) => {
			const serviceID = new URL(route.request().url()).searchParams.get(
				'service_id',
			);
			if (serviceID !== failedID) return route.continue();
			await route.fulfill({ json: { message: 'refresh failed' }, status });
		},
	);

	await Promise.all([
		waitForVersionRefresh(page, 'latest_version', failedID),
		waitForVersionRefresh(page, 'latest_version', okID),
		pickRefreshFromFilterDropdown(page, 'latest_version'),
	]);

	const toast = page
		.locator('[data-sonner-toast][data-type="error"]')
		.filter({ hasText: 'Refreshed latest versions' })
		.first();
	await expect(toast).toBeVisible();
	return toast;
};

test.describe('refresh visible latest versions', () => {
	const createdIDs = trackCreatedServices();

	test('only re-queries latest_version for services visible under the current search filter', async ({
		page,
	}, testInfo) => {
		const visibleIDs = ['REFRESH-LV-VISIBLE, 1', 'REFRESH-LV-VISIBLE, 2'].map(
			(baseID) => withProject(baseID, testInfo.project.name),
		);
		const hiddenID = withProject('REFRESH-LV-HIDDEN, 1', testInfo.project.name);
		const ids = [...visibleIDs, hiddenID];
		createdIDs.push(...ids);

		await openDashboardInEditMode(page);

		for (const id of ids) {
			await createServiceViaAPI(page, id, {});
		}

		await filterServices(page, 'REFRESH-LV-VISIBLE');
		await expect(page.getByRole('heading', { name: hiddenID })).toHaveCount(0);
		for (const id of visibleIDs) {
			await expectServiceLoaded(page, id);
		}

		const refreshedServiceIDs = recordVersionRefreshes(page, 'latest_version');

		await refreshAndAwait(page, 'latest_version', visibleIDs);

		expect(refreshedServiceIDs).toEqual(expect.arrayContaining(visibleIDs));
		expect(refreshedServiceIDs).not.toContain(hiddenID);
	});

	test('lists the services being refreshed in the progress toast', async ({
		page,
	}, testInfo) => {
		const heldID = withProject(
			'REFRESH-LV-PROGRESS, held',
			testInfo.project.name,
		);
		const heldName = withProject(
			'REFRESH-LV-PROGRESS, held name',
			testInfo.project.name,
		);
		const doneID = withProject(
			'REFRESH-LV-PROGRESS, done',
			testInfo.project.name,
		);
		createdIDs.push(heldID, doneID);

		await openDashboardInEditMode(page);

		await createServiceViaAPI(page, heldID, { name: heldName });
		await createServiceViaAPI(page, doneID, {});
		await filterServices(page, 'REFRESH-LV-PROGRESS');
		await expectServiceLoaded(page, heldID);
		await expectServiceLoaded(page, doneID);

		// Only heldID's refresh is held, so the toast stays on its in-flight state.
		const release = await holdVersionRefreshes(
			page,
			'latest_version',
			(serviceID) => serviceID === heldID,
		);

		await pickRefreshFromFilterDropdown(page, 'latest_version');

		const progress = page.locator('[data-sonner-toast][data-type="loading"]');
		await expect(progress).toContainText('Refreshing latest versions: 1/2');
		await expect(progress).toContainText(`${heldName}…`);
		await expect(progress).not.toContainText(`${heldID}…`);
		await expect(progress).not.toContainText(`${doneID}…`);

		release();
		const toast = page
			.locator('[data-sonner-toast][data-type="success"]')
			.filter({ hasText: 'Refreshed latest versions' });
		await expect(toast).toContainText('Succeeded: 2');
	});

	test('refresh is disabled while a refresh runs', async ({
		page,
	}, testInfo) => {
		const id = withProject('REFRESH-LV-RUNNING, 1', testInfo.project.name);
		createdIDs.push(id);

		await openDashboardInEditMode(page);

		// A url deployed_version, so the deployed refresh is offered too.
		await createServiceViaAPI(page, id, URL_DEPLOYED_VERSION);
		await filterServices(page, 'REFRESH-LV-RUNNING');
		await expectServiceLoaded(page, id);

		const release = await holdVersionRefreshes(page, 'latest_version');
		await pickRefreshFromFilterDropdown(page, 'latest_version');
		await page.getByRole('button', { name: FILTER_BUTTON_NAME }).click();

		await expect(
			refreshMenuItem(page, 'latest_version'),
			'during refresh',
		).toBeDisabled();
		await expect(
			refreshMenuItem(page, 'deployed_version'),
			'during refresh',
		).toBeEnabled();

		release();
		await expect(
			page
				.locator('[data-sonner-toast][data-type="success"]')
				.filter({ hasText: 'Refreshed latest versions' }),
		).toContainText('Succeeded: 1');
		await expect(
			refreshMenuItem(page, 'latest_version'),
			'after refresh',
		).toBeEnabled();
	});

	test('excludes inactive services from the refresh action', async ({
		page,
	}, testInfo) => {
		const activeID = withProject(
			'REFRESH-LV-INACTIVE, active',
			testInfo.project.name,
		);
		const inactiveID = withProject(
			'REFRESH-LV-INACTIVE, inactive',
			testInfo.project.name,
		);
		createdIDs.push(activeID, inactiveID);

		await openDashboardInEditMode(page);

		// Hide inactive is turned off, so the inactive service is visible.
		await toggleHideOption(page, 'Hide inactive');

		await createServiceViaAPI(page, activeID, {});
		await createServiceViaAPI(page, inactiveID, {
			options: { active: false },
		});

		await filterServices(page, 'REFRESH-LV-INACTIVE');
		await expectServiceLoaded(page, activeID);
		await expect(
			serviceCard(page, inactiveID).locator('[data-version-type="latest"]'),
		).toBeVisible();

		const refreshedServiceIDs = recordVersionRefreshes(page, 'latest_version');

		await refreshAndAwait(page, 'latest_version', [activeID]);

		expect(refreshedServiceIDs).toContain(activeID);
		// Inactive services aren't tracked, so they're skipped even when visible.
		expect(refreshedServiceIDs).not.toContain(inactiveID);
	});

	test('reports a rate-limited refresh separately from a failure', async ({
		page,
	}, testInfo) => {
		const toast = await refreshWithOneFailure(
			page,
			createdIDs,
			withProject('REFRESH-LV-LIMIT', testInfo.project.name),
			429,
		);

		await expect(toast).toContainText('Succeeded: 1');
		await expect(toast).toContainText('Rate limited: 1');
		await expect(toast).not.toContainText('Failed');
	});

	test('reports a failure that is not a rate limit as failed', async ({
		page,
	}, testInfo) => {
		const toast = await refreshWithOneFailure(
			page,
			createdIDs,
			withProject('REFRESH-LV-FAIL', testInfo.project.name),
			400,
		);

		await expect(toast).toContainText('Succeeded: 1');
		await expect(toast).toContainText('Failed: 1');
		await expect(toast).not.toContainText('Rate limited');
	});

	test('lists the services of each outcome when opened', async ({
		page,
	}, testInfo) => {
		// Lets the auto-close be fast-forwarded; time otherwise passes as normal.
		await page.clock.install();
		const prefix = withProject('REFRESH-LV-OUTCOMES', testInfo.project.name);
		const toast = await refreshWithOneFailure(page, createdIDs, prefix, 400);
		const failedList = toast.locator('#refresh-latest_version-failed');
		const succeededList = toast.locator('#refresh-latest_version-succeeded');

		await toast.getByRole('button', { name: 'Failed: 1' }).click();
		await expect(failedList).toHaveText(`${prefix}, failed`);
		await expect(succeededList).toHaveCount(0);

		await toast.getByRole('button', { name: 'Succeeded: 1' }).click();
		await expect(succeededList).toHaveText(`${prefix}, ok`);

		// Once opened, it outlasts Sonner's 4s default, but still closes by itself.
		await page.mouse.move(0, 0);
		await page.clock.runFor(20_000);
		await expect(toast).toBeVisible();
		await page.clock.runFor(11_000);
		await expect(toast).toBeHidden();
	});

	test('an opened results list pushes the results toast below it down', async ({
		page,
	}, testInfo) => {
		const id = withProject('REFRESH-LV-STACKED, 1', testInfo.project.name);
		createdIDs.push(id);

		await openDashboardInEditMode(page);

		await createServiceViaAPI(page, id, URL_DEPLOYED_VERSION);
		await filterServices(page, 'REFRESH-LV-STACKED');
		await expectServiceLoaded(page, id);

		// Both refreshes are held, so their results toasts show together.
		const releaseLatest = await holdVersionRefreshes(page, 'latest_version');
		await pickRefreshFromFilterDropdown(page, 'latest_version');
		const releaseDeployed = await holdVersionRefreshes(
			page,
			'deployed_version',
		);
		await pickRefreshFromFilterDropdown(page, 'deployed_version');
		releaseLatest();
		releaseDeployed();

		const toasts = page.locator('[data-sonner-toast][data-type="success"]');
		await expect(
			toasts.filter({ hasText: 'Refreshed latest versions' }),
		).toContainText('Succeeded: 1');
		await expect(
			toasts.filter({ hasText: 'Refreshed deployed versions' }),
		).toContainText('Succeeded: 1');

		const boxes = await Promise.all(
			[0, 1].map(async (i) => ({
				box: await toasts.nth(i).boundingBox(),
				toast: toasts.nth(i),
			})),
		);
		boxes.sort((a, b) => (a.box?.y ?? 0) - (b.box?.y ?? 0));
		const [upper, lower] = boxes.map(({ toast }) => toast);

		await upper.getByRole('button', { name: 'Succeeded: 1' }).click();
		await expect(upper.getByRole('list')).toHaveText(id);

		await expect
			.poll(async () => {
				const upperBox = await upper.boundingBox();
				const lowerBox = await lower.boundingBox();
				if (!upperBox || !lowerBox) return false;
				return lowerBox.y >= upperBox.y + upperBox.height;
			})
			.toBe(true);
	});
});
