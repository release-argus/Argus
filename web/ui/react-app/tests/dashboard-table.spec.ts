import { expect, type Locator, type Page, test } from '@playwright/test';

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

const columnHandle = (page: Page, name: string) =>
	page
		.getByRole('menuitemcheckbox', { exact: true, name })
		.locator('..')
		.getByRole('button', { name: 'Drag handle' });

const relevantColumns = (page: Page) =>
	page
		.getByRole('columnheader')
		.allTextContents()
		.then((names) =>
			names
				.map((name) => name.trim())
				.filter((name) => ['ID', 'Icon'].includes(name)),
		);

const dragColumn = async (page: Page, source: Locator, target: Locator) => {
	const from = await source.boundingBox();
	const to = await target.boundingBox();
	if (!from || !to) throw new Error('Missing column drag handle');

	const direction = Math.sign(to.y - from.y);
	await page.mouse.move(from.x + from.width / 2, from.y + from.height / 2);
	await page.mouse.down();
	await page.mouse.move(
		from.x + from.width / 2,
		from.y + from.height / 2 + direction * 10,
		{ steps: 5 },
	);
	await page.mouse.move(
		to.x + to.width / 2,
		to.y + to.height / 2 + direction * 6,
		{ steps: 15 },
	);
	await page.mouse.up();
};

test.describe('Dashboard table view', () => {
	test.beforeEach(async ({ page }) => {
		await page.goto('/approvals?view=table');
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

	test('column order survives a reload and can be reset', async ({
		page,
		isMobile,
	}) => {
		await expect(
			page.getByRole('columnheader', { name: 'Icon' }),
		).toBeVisible();
		await page.getByRole('button', { name: 'Filter shown services' }).click();
		await dragColumn(
			page,
			columnHandle(page, 'ID'),
			columnHandle(page, 'Icon'),
		);
		await page.keyboard.press('Escape');

		await expect.poll(() => relevantColumns(page)).toEqual(['ID', 'Icon']);

		await page.getByRole('button', { name: 'Filter shown services' }).click();
		await page.getByRole('menuitemcheckbox', { name: 'Icon' }).click();
		await page.keyboard.press('Escape');
		await page.reload();
		await expect(page.getByRole('columnheader', { name: 'ID' })).toBeVisible();
		await expect(page.getByRole('columnheader', { name: 'Icon' })).toBeHidden();

		await page.getByRole('button', { name: 'Filter shown services' }).click();
		await page.getByRole('menuitemcheckbox', { name: 'Icon' }).click();
		await page.keyboard.press('Escape');
		await expect(
			page.getByRole('columnheader', { name: 'Icon' }),
		).toBeVisible();
		await expect.poll(() => relevantColumns(page)).toEqual(['ID', 'Icon']);

		if (isMobile) {
			await page.getByRole('button', { name: 'Filter shown services' }).click();
			await page
				.getByRole('menuitemcheckbox', { exact: true, name: 'Grid' })
				.click();
			await page.keyboard.press('Escape');
			await page.getByRole('button', { name: 'Filter shown services' }).click();
			await page
				.getByRole('menuitemcheckbox', { exact: true, name: 'Table' })
				.click();
			await page.keyboard.press('Escape');
		} else {
			await page.getByRole('radio', { name: 'Grid layout' }).click();
			await page.getByRole('radio', { name: 'Table layout' }).click();
		}
		await expect.poll(() => relevantColumns(page)).toEqual(['ID', 'Icon']);

		await page.getByRole('button', { name: 'Filter shown services' }).click();
		await page.getByRole('menuitem', { name: 'Reset columns' }).click();
		await page.keyboard.press('Escape');
		await page.reload();
		await expect(
			page.getByRole('columnheader', { name: 'Icon' }),
		).toBeVisible();
		await expect.poll(() => relevantColumns(page)).toEqual(['Icon', 'ID']);
	});

	test('dropping a column outside the menu does not change its order', async ({
		page,
	}) => {
		await expect(
			page.getByRole('columnheader', { name: 'Icon' }),
		).toBeVisible();
		await page.getByRole('button', { name: 'Filter shown services' }).click();
		const handle = await columnHandle(page, 'ID').boundingBox();
		if (!handle) throw new Error('Missing column drag handle');

		await page.mouse.move(
			handle.x + handle.width / 2,
			handle.y + handle.height / 2,
		);
		await page.mouse.down();
		await page.mouse.move(handle.x + handle.width / 2, handle.y - 10, {
			steps: 5,
		});
		await page.mouse.move(0, 0, { steps: 15 });
		await page.mouse.up();

		await expect
			.poll(() =>
				page.evaluate(() => localStorage.getItem('tableColumnsOrder')),
			)
			.toBeNull();
		await page.keyboard.press('Escape');
		await expect
			.poll(async () =>
				(await page.getByRole('columnheader').allTextContents())
					.map((name) => name.trim())
					.slice(0, 2),
			)
			.toEqual(['Icon', 'ID']);
	});

	test('a stored column order from an older version can be reordered', async ({
		page,
	}) => {
		await page.evaluate(() =>
			localStorage.setItem(
				'tableColumnsOrder',
				'id,retired_column,id,icon,name,deployed_version,deployed_version_timestamp,latest_version,latest_version_timestamp,last_queried,state',
			),
		);
		await page.reload();
		await expect(
			page.getByRole('columnheader', { name: 'Icon' }),
		).toBeVisible();

		await expect.poll(() => relevantColumns(page)).toEqual(['ID', 'Icon']);

		await page.getByRole('button', { name: 'Filter shown services' }).click();
		await dragColumn(
			page,
			columnHandle(page, 'Icon'),
			columnHandle(page, 'ID'),
		);
		await page.keyboard.press('Escape');
		await expect.poll(() => relevantColumns(page)).toEqual(['Icon', 'ID']);
		const stored = await page.evaluate(() =>
			localStorage.getItem('tableColumnsOrder')?.split(','),
		);
		expect(stored).toContain('actions');
		expect(stored).not.toContain('retired_column');
		expect(stored?.filter((id) => id === 'id')).toHaveLength(1);
		await page.reload();
		await expect.poll(() => relevantColumns(page)).toEqual(['Icon', 'ID']);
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
