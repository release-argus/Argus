import { createServer } from 'node:http';
import type { AddressInfo } from 'node:net';
import { expect, type Page, test } from '@playwright/test';
import {
	DASHBOARD_SHOW_ALL,
	expectServiceLoaded,
	expectUpdateState,
	expectVersions,
	FILTER_BUTTON_NAME,
	filterServices,
	holdVersionRefreshes,
	openDashboardInEditMode,
	pickRefreshFromFilterDropdown,
	recordVersionRefreshes,
	refreshAndAwait,
	refreshMenuItem,
	type ServiceUpdateStateName,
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
 * summary toast. The second is named `<prefix>, ok name`; the first has no name.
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
	await createServiceViaAPI(page, okID, { name: `${prefix}, ok name` });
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

	test('shows a zero success count that cannot be opened', async ({
		page,
	}, testInfo) => {
		const id = withProject('REFRESH-LV-NONE, 1', testInfo.project.name);
		createdIDs.push(id);

		await openDashboardInEditMode(page);

		await createServiceViaAPI(page, id, {});
		await filterServices(page, 'REFRESH-LV-NONE');
		await expectServiceLoaded(page, id);

		await page.route(
			(url) => url.pathname.endsWith(REFRESH_PATH),
			(route) =>
				route.fulfill({ json: { message: 'refresh failed' }, status: 400 }),
		);
		await pickRefreshFromFilterDropdown(page, 'latest_version');

		const toast = page
			.locator('[data-sonner-toast][data-type="error"]')
			.filter({ hasText: 'Refreshed latest versions' });
		await expect(toast).toContainText('Succeeded: 0');
		await expect(
			toast.getByRole('button', { name: 'Succeeded: 0' }),
		).toHaveCount(0);
	});

	test('lists the services of each outcome when opened', async ({
		page,
	}, testInfo) => {
		const prefix = withProject('REFRESH-LV-OUTCOMES', testInfo.project.name);
		const toast = await refreshWithOneFailure(page, createdIDs, prefix, 400);
		const failedList = toast.locator('#refresh-latest_version-failed');
		const succeededList = toast.locator('#refresh-latest_version-succeeded');
		const failedButton = toast.getByRole('button', { name: 'Failed: 1' });

		await failedButton.click();
		await expect(failedList).toHaveText(`${prefix}, failed`);
		await expect(failedList).toHaveAccessibleName('Failed services');
		await expect(succeededList).toHaveCount(0);
		await failedList.focus();
		await expect(failedList).toBeFocused();

		await toast.getByRole('button', { name: 'Succeeded: 1' }).click();
		await expect(succeededList).toHaveText(`${prefix}, ok name`);
		await expect(failedList, 'after opening Succeeded').toHaveText(
			`${prefix}, failed`,
		);

		await failedButton.click();
		await expect(failedList).toHaveCount(0);
		await expect(failedButton).toHaveAttribute('aria-expanded', 'false');
		await expect(succeededList, 'after closing Failed').toHaveText(
			`${prefix}, ok name`,
		);
	});

	test('a results toast closes by itself after 6s', async ({
		page,
	}, testInfo) => {
		// Lets the auto-close be fast-forwarded; time otherwise passes as normal.
		await page.clock.install();
		const toast = await refreshWithOneFailure(
			page,
			createdIDs,
			withProject('REFRESH-LV-SHORT', testInfo.project.name),
			400,
		);

		// Sonner pauses its timers while the toaster is hovered.
		await page.mouse.move(0, 0);
		await page.clock.runFor(5_000);
		await expect(toast).toBeVisible();
		await page.clock.runFor(2_000);
		await expect(toast).toBeHidden();
	});

	test('an opened results toast stays 30s, then closes by itself', async ({
		page,
	}, testInfo) => {
		// Lets the auto-close be fast-forwarded; time otherwise passes as normal.
		await page.clock.install();
		const toast = await refreshWithOneFailure(
			page,
			createdIDs,
			withProject('REFRESH-LV-LINGER', testInfo.project.name),
			400,
		);

		await toast.getByRole('button', { name: 'Failed: 1' }).click();
		// Sonner pauses its timers while the toaster is hovered.
		await page.mouse.move(0, 0);
		await page.clock.runFor(28_000);
		await expect(toast).toBeVisible();
		await page.clock.runFor(3_000);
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
		const latestToast = toasts.filter({
			hasText: 'Refreshed latest versions',
		});
		const deployedToast = toasts.filter({
			hasText: 'Refreshed deployed versions',
		});
		await expect(latestToast).toContainText('Succeeded: 1');
		await expect(deployedToast).toContainText('Succeeded: 1');

		const [latestBox, deployedBox] = await Promise.all([
			latestToast.boundingBox(),
			deployedToast.boundingBox(),
		]);
		if (!latestBox || !deployedBox) {
			throw new Error('a results toast has no bounding box');
		}
		const [upper, lower] =
			latestBox.y < deployedBox.y
				? [latestToast, deployedToast]
				: [deployedToast, latestToast];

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

test.describe('new release', () => {
	const createdIDs = trackCreatedServices();

	const cases: {
		name: string;
		extra: Record<string, unknown>;
		deployed: string | null;
		state: ServiceUpdateStateName;
	}[] = [
			{
				deployed: null,
				extra: {},
				name: 'without a deployed_version lookup',
				state: 'UP_TO_DATE',
			},
			{
				deployed: '1.0.0',
				extra: { deployed_version: { type: 'manual', version: '1.0.0' } },
				name: 'with a deployed_version lookup',
				state: 'AVAILABLE',
			},
		];

	for (const { name, extra, deployed, state } of cases) {
		test(`its version and date reach an open dashboard, ${name}`, async ({
			page,
		}, testInfo) => {
			const id = withProject(`NEW-RELEASE, ${name}`, testInfo.project.name);
			createdIDs.push(id);

			let version = '1.0.0';
			const upstream = createServer((_, res) => res.end(version));
			await new Promise<void>((resolve) => {
				upstream.listen(0, '127.0.0.1', resolve);
			});

			try {
				const { port } = upstream.address() as AddressInfo;
				await createServiceViaAPI(page, id, {
					...extra,
					latest_version: { type: 'url', url: `http://127.0.0.1:${port}` },
				});

				// The dashboard loads with 1.0.0 found long ago.
				await page.route(
					(url) =>
						url.pathname.endsWith('/api/v1/service/summary') &&
						url.searchParams.get('service_id') === id,
					async (route) => {
						const response = await route.fetch();
						const summary = await response.json();
						summary.status.latest_version_timestamp = '2020-01-01T00:00:00Z';
						await route.fulfill({ json: summary, response });
					},
				);
				await page.goto(DASHBOARD_SHOW_ALL);
				await toggleHideOption(page, 'Show found');
				const found = serviceCard(page, id).locator('[data-timestamp="found"]');
				await expect(found).toContainText('years ago');

				version = '2.0.0';
				const refresh = await page.request.get(
					'api/v1/latest_version/refresh',
					{
						params: { service_id: id },
					},
				);
				expect(refresh.ok()).toBeTruthy();

				await expectVersions(page, id, { deployed, latest: '2.0.0' });
				await expectUpdateState(page, id, state);
				await expect(found).toContainText('less than a minute ago');
			} finally {
				upstream.close();
			}
		});
	}
});
