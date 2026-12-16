import { expect, type Page, type Response } from '@playwright/test';

/**
 * Dashboard URL with every 'hide' filter off.
 */
export const DASHBOARD_SHOW_ALL = '/approvals?hide=';

/**
 * Loads the dashboard and turns edit mode on.
 *
 * @param page - The dashboard page.
 * @param url - Dashboard URL to load (Default='/').
 */
export const openDashboardInEditMode = async (page: Page, url = '/') => {
	await page.goto(url);
	await page.getByRole('button', { name: /toggle edit mode/i }).click();
	await expect(
		page.getByRole('button', { name: 'Create a service' }),
	).toBeVisible();
	await expect(page.locator('[data-service-id]').first()).toBeVisible();
};

/**
 * Locates a service's card/row on the dashboard.
 *
 * @param page - The dashboard page.
 * @param serviceID - The service ID.
 * @returns The service's `[data-service-id]` container.
 */
export const serviceCard = (page: Page, serviceID: string) =>
	page.locator(`[data-service-id="${serviceID}"]`);

/** The update states a loaded card reports via `data-update-state`. */
export type ServiceUpdateStateName = 'AVAILABLE' | 'SKIPPED' | 'UP_TO_DATE';

/**
 * Locates one of a service's two version items.
 *
 * @param page - The dashboard page.
 * @param serviceID - The service ID.
 * @param versionType - Which version to locate.
 */
const versionItem = (
	page: Page,
	serviceID: string,
	versionType: 'deployed' | 'latest',
) =>
	serviceCard(page, serviceID).locator(`[data-version-type="${versionType}"]`);

export type ExpectedVersions = {
	/** Expected deployed version, or null if that item must not render. */
	deployed: string | null;
	/** Expected latest version, or null if that item must not render. */
	latest: string | null;
};

/**
 * Asserts both of a service's version items.
 *
 * - `{deployed: X, latest: null}`  - a deployed_version lookup, already up to date.
 * - `{deployed: X, latest: Y}`     - a deployed_version lookup, behind the latest.
 * - `{deployed: null, latest: Y}`  - no deployed_version lookup.
 *
 * @param page - The dashboard page.
 * @param serviceID - The service ID.
 * @param versions - The expected version items.
 */
export const expectVersions = async (
	page: Page,
	serviceID: string,
	versions: ExpectedVersions,
) => {
	await expectServiceLoaded(page, serviceID);

	for (const versionType of ['deployed', 'latest'] as const) {
		const item = versionItem(page, serviceID, versionType);
		const expected = versions[versionType];
		if (expected === null) await expect(item).toHaveCount(0);
		else await expect(item).toHaveText(expected);
	}
};

/**
 * Waits for a service's summary to arrive.
 *
 * @param page - The dashboard page.
 * @param serviceID - The service ID.
 */
export const expectServiceLoaded = (page: Page, serviceID: string) =>
	expect(serviceCard(page, serviceID)).toHaveAttribute(
		'data-update-state',
		/AVAILABLE|SKIPPED|UP_TO_DATE/,
	);

/**
 * Asserts a service's update state.
 *
 * @param page - The dashboard page.
 * @param serviceID - The service ID.
 * @param state - The expected `data-update-state`.
 */
export const expectUpdateState = (
	page: Page,
	serviceID: string,
	state: ServiceUpdateStateName,
) =>
	expect(serviceCard(page, serviceID)).toHaveAttribute(
		'data-update-state',
		state,
	);

type VersionTarget = 'latest_version' | 'deployed_version';

/**
 * The `service_id` a `<target>/refresh` response was for, or null for any
 * other response.
 *
 * @param response - The response to inspect.
 * @param target - The version the refresh is for.
 */
const refreshedServiceID = (response: Response, target: VersionTarget) => {
	const url = new URL(response.url());
	if (!url.pathname.endsWith(`/api/v1/${target}/refresh`)) return null;
	if (response.request().method() !== 'GET') return null;
	return url.searchParams.get('service_id');
};

/**
 * Waits for a `<target>/refresh` response.
 *
 * @param page - The dashboard page.
 * @param target - The version the refresh is for.
 * @param serviceID - Restrict to the refresh of this service; omit to match the
 *   next refresh of any service.
 */
export const waitForVersionRefresh = (
	page: Page,
	target: VersionTarget,
	serviceID?: string,
) =>
	page.waitForResponse((response) => {
		const refreshedID = refreshedServiceID(response, target);
		if (refreshedID === null) return false;
		return serviceID === undefined || refreshedID === serviceID;
	});

/**
 * Starts recording the service IDs of every `<target>/refresh` response, so a
 * test can assert which services were (and weren't) targeted. Reset between
 * phases with `.length = 0`.
 *
 * @param page - The dashboard page.
 * @param target - The version the refresh is for.
 * @returns The recorded IDs, appended to as responses arrive.
 */
export const recordVersionRefreshes = (page: Page, target: VersionTarget) => {
	const serviceIDs: string[] = [];
	page.on('response', (response) => {
		const serviceID = refreshedServiceID(response, target);
		if (serviceID) serviceIDs.push(serviceID);
	});
	return serviceIDs;
};

/**
 * Holds each `<target>/refresh` request that `shouldHold` picks until the
 * returned function is called, and lets the rest through.
 *
 * @param page - The dashboard page.
 * @param target - The version the refresh is for.
 * @param shouldHold - Picks the requests to hold by service ID (Default=all).
 * @returns Releases every held request.
 */
export const holdVersionRefreshes = async (
	page: Page,
	target: VersionTarget,
	shouldHold: (serviceID: string | null) => boolean = () => true,
) => {
	let release!: () => void;
	const released = new Promise<void>((resolve) => {
		release = resolve;
	});
	await page.route(
		(url) => url.pathname.endsWith(`/api/v1/${target}/refresh`),
		async (route) => {
			const serviceID = new URL(route.request().url()).searchParams.get(
				'service_id',
			);
			if (shouldHold(serviceID)) await released;
			await route.continue();
		},
	);
	return release;
};

export const FILTER_BUTTON_NAME = 'Filter shown services';

const TARGET_LABEL: Record<VersionTarget, string> = {
	deployed_version: 'deployed versions',
	latest_version: 'latest versions',
};

/**
 * The filter dropdown's action that refreshes the visible services' `target`.
 *
 * @param page - The dashboard page.
 * @param target - The version the action refreshes.
 */
export const refreshMenuItem = (page: Page, target: VersionTarget) =>
	page.getByRole('menuitem', {
		exact: true,
		name: `Refresh visible ${TARGET_LABEL[target]}`,
	});

/**
 * Opens the filter dropdown and picks the `target` refresh action.
 *
 * @param page - The dashboard page.
 * @param target - The version the action refreshes.
 */
export const pickRefreshFromFilterDropdown = async (
	page: Page,
	target: VersionTarget,
) => {
	await page.getByRole('button', { name: FILTER_BUTTON_NAME }).click();
	const menuItem = refreshMenuItem(page, target);
	await expect(menuItem).toBeVisible();
	await menuItem.click();
};

/**
 * Picks the `target` refresh action and waits for each of `serviceIDs` to be
 * re-queried.
 *
 * @param page - The dashboard page.
 * @param target - The version the action refreshes.
 * @param serviceIDs - The IDs expected to be refreshed.
 */
export const refreshAndAwait = async (
	page: Page,
	target: VersionTarget,
	serviceIDs: string[],
) => {
	const [responses] = await Promise.all([
		Promise.all(
			serviceIDs.map((id) => waitForVersionRefresh(page, target, id)),
		),
		pickRefreshFromFilterDropdown(page, target),
	]);
	for (const response of responses) {
		expect(response.ok()).toBeTruthy();
	}
	const toast = page
		.locator('[data-sonner-toast][data-type="success"]')
		.filter({ hasText: `Refreshed ${TARGET_LABEL[target]}` })
		.first();
	await expect(toast).toBeVisible();
	await expect(toast).toContainText(`Succeeded: ${serviceIDs.length}`);
};

/**
 * Narrows the dashboard to the services matching `term`. The refresh actions
 * target every visible service, so this keeps them off other specs' services.
 *
 * @param page - The dashboard page.
 * @param term - The search term to filter by.
 */
export const filterServices = (page: Page, term: string) =>
	page
		.getByRole('textbox', { name: 'Search and filter services by name' })
		.fill(term);

/**
 * Flips one of the filter dropdown's 'hide' toggles.
 *
 * @param page - The dashboard page.
 * @param label - The toggle's label, e.g. 'Hide inactive'.
 */
export const toggleHideOption = async (page: Page, label: string) => {
	await page.getByRole('button', { name: FILTER_BUTTON_NAME }).click();
	await page.getByRole('menuitemcheckbox', { name: label }).click();
	await page.keyboard.press('Escape');
	await expect(page.getByRole('menu')).toHaveCount(0);
};
