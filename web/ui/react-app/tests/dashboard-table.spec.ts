import { expect, test } from '@playwright/test';

/**
 * The service seeded from fixtures/noauth-config.yml.
 * It has an icon, an icon link, and a web URL.
 */
const EXAMPLE_SERVICE = {
	/** `dashboard.icon`. */
	icon:
		'https://raw.githubusercontent.com/release-argus/Argus/master/web/ui/' +
		'react-app/public/favicon.svg',
	/** `dashboard.icon_link_to`. */
	iconLinkTo: 'https://release-argus.io',
	/** The service ID. */
	id: 'release-argus/Argus',
	/** `dashboard.web_url`. */
	webURL: 'https://github.com/release-argus/Argus/blob/master/CHANGELOG.md',
} as const;

test.describe('Dashboard table view', () => {
	test.beforeEach(async ({ page }) => {
		await page.goto('/approvals?view=table');
	});

	test.describe('Configured table defaults', () => {
		test.beforeEach(async ({ page }) => {
			await page.route('**/api/v1/ui/table-defaults', (route) =>
				route.fulfill({
					json: {
						column_order: ['id', 'icon'],
						hidden_columns: ['name'],
					},
				}),
			);
			await page.evaluate(() => localStorage.clear());
			await page.goto('/approvals?view=table');
		});

		test('apply on a fresh browser and after reload', async ({ page }) => {
			await expect(
				page.getByRole('columnheader', { name: 'ID' }),
			).toBeVisible();
			await expect(
				page.getByRole('columnheader', { name: 'Name' }),
			).toBeHidden();
			const relevantColumns = async () =>
				(await page.getByRole('columnheader').allTextContents())
					.map((name) => name.trim())
					.filter((name) => name === 'Icon' || name === 'ID');
			await expect.poll(relevantColumns).toEqual(['ID', 'Icon']);
			// Columns omitted from the configured order remain available.
			for (const name of [
				'Deployed Version',
				'Deployed At',
				'Latest Version',
				'Found At',
				'Last Queried',
				'State',
				'Actions',
			]) {
				await expect(
					page.getByRole('columnheader', { exact: true, name }),
				).toBeVisible();
			}
			await page.reload();
			await expect.poll(relevantColumns).toEqual(['ID', 'Icon']);
			await expect(
				page.getByRole('columnheader', { name: 'Name' }),
			).toBeHidden();
		});

		test('each browser override is independent of the other default', async ({
			page,
		}) => {
			await expect(page.getByRole('table')).toBeVisible();
			await page.evaluate(() =>
				localStorage.setItem('tableColumnsOrder', 'icon,id'),
			);
			await page.reload();
			await expect(
				page.getByRole('columnheader', { name: 'Name' }),
			).toBeHidden();
			const relevantColumns = async () =>
				(await page.getByRole('columnheader').allTextContents())
					.map((name) => name.trim())
					.filter((name) => name === 'Icon' || name === 'ID');
			await expect.poll(relevantColumns).toEqual(['Icon', 'ID']);
			await page.evaluate(() => {
				localStorage.removeItem('tableColumnsOrder');
				localStorage.setItem('tableColumnsHidden', '');
			});
			await page.reload();
			await expect(
				page.getByRole('columnheader', { name: 'Name' }),
			).toBeVisible();
			await expect.poll(relevantColumns).toEqual(['ID', 'Icon']);
		});

		test('defaults remain applied when switching layouts', async ({ page }) => {
			await expect(page.getByRole('table')).toBeVisible();
			const grid = page.getByRole('radio', { name: 'Grid layout' });
			if (await grid.isVisible()) {
				await grid.click();
				await page.getByRole('radio', { name: 'Table layout' }).click();
			} else {
				await page
					.getByRole('button', { name: 'Filter shown services' })
					.click();
				await page
					.getByRole('menuitemcheckbox', { exact: true, name: 'Grid' })
					.click();
				await page
					.getByRole('button', { name: 'Filter shown services' })
					.click();
				await page
					.getByRole('menuitemcheckbox', { exact: true, name: 'Table' })
					.click();
			}
			await expect(
				page.getByRole('columnheader', { name: 'Name' }),
			).toBeHidden();
			await expect(
				page.getByRole('columnheader', { name: 'ID' }),
			).toBeVisible();
		});

		test('browser overrides win until reset and reset survives reload', async ({
			page,
		}) => {
			await expect(
				page.getByRole('columnheader', { name: 'ID' }),
			).toBeVisible();
			await page.evaluate(() => {
				localStorage.setItem('tableColumnsOrder', 'icon,id');
				localStorage.setItem('tableColumnsHidden', '');
			});
			await page.reload();
			await expect(
				page.getByRole('columnheader', { name: 'Name' }),
			).toBeVisible();
			const relevantColumns = async () =>
				(await page.getByRole('columnheader').allTextContents())
					.map((name) => name.trim())
					.filter((name) => name === 'Icon' || name === 'ID');
			await expect.poll(relevantColumns).toEqual(['Icon', 'ID']);

			await page.getByRole('button', { name: 'Filter shown services' }).click();
			await page.getByRole('menuitem', { name: 'Reset columns' }).click();
			await page.keyboard.press('Escape');
			await expect(
				page.getByRole('columnheader', { name: 'Name' }),
			).toBeHidden();
			await expect.poll(relevantColumns).toEqual(['ID', 'Icon']);
			expect(
				await page.evaluate(() => [
					localStorage.getItem('tableColumnsOrder'),
					localStorage.getItem('tableColumnsHidden'),
				]),
			).toEqual([null, null]);
			await page.reload();
			await expect.poll(relevantColumns).toEqual(['ID', 'Icon']);
			await expect(
				page.getByRole('columnheader', { name: 'Name' }),
			).toBeHidden();
		});
	});

	test('table defaults fetch errors are visible', async ({ page }) => {
		await page.route('**/api/v1/ui/table-defaults', (route) =>
			route.fulfill({ body: 'Table defaults unavailable', status: 500 }),
		);
		await page.goto('/approvals?view=table');
		await expect(page.getByText('Table defaults unavailable')).toBeVisible();
		await expect(page.getByRole('table')).toHaveCount(0);
	});

	test('the ID links to the service web URL', async ({ page }) => {
		const link = page.getByRole('link', {
			exact: true,
			name: EXAMPLE_SERVICE.id,
		});
		await expect(link).toHaveAttribute('href', EXAMPLE_SERVICE.webURL);
		await expect(link).toHaveAttribute('target', '_blank');
	});

	test('the icon column shows the service icon, linking to icon_link_to', async ({
		page,
	}) => {
		await expect(
			page.getByRole('columnheader', { name: 'Icon' }),
		).toBeVisible();

		// The icon is presentational (empty alt), so it has no accessible role.
		const row = page
			.getByRole('row')
			.filter({ hasText: EXAMPLE_SERVICE.id })
			.first();
		await expect(row.locator('img').first()).toHaveAttribute(
			'src',
			EXAMPLE_SERVICE.icon,
		);

		const iconLink = row.getByRole('link', {
			name: `${EXAMPLE_SERVICE.id} icon link`,
		});
		await expect(iconLink).toHaveAttribute('href', EXAMPLE_SERVICE.iconLinkTo);
		await expect(iconLink).toHaveAttribute('target', '_blank');
	});

	test('the icon column can be hidden, and stays hidden', async ({ page }) => {
		const iconHeader = page.getByRole('columnheader', { name: 'Icon' });
		await expect(iconHeader).toBeVisible();

		await page.getByRole('button', { name: 'Filter shown services' }).click();
		await page.getByRole('menuitemcheckbox', { name: 'Icon' }).click();
		await page.keyboard.press('Escape');
		await expect(iconHeader, 'before reload').toBeHidden();

		await page.reload();
		await expect(page.getByRole('table')).toBeVisible();
		await expect(iconHeader, 'after reload').toBeHidden();
	});

	test('the card timestamp options are not offered', async ({ page }) => {
		const timestampLabels = ['Show deployed', 'Show found', 'Show queried'];

		await page.getByRole('button', { name: 'Filter shown services' }).click();
		await expect(page.getByRole('menu')).toBeVisible();

		// Timestamps are a grid-only option.
		for (const label of timestampLabels)
			await expect(
				page.getByRole('menuitemcheckbox', { exact: true, name: label }),
			).toHaveCount(0);
	});
});
