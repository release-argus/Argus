import { expect, test } from '@playwright/test';
import {
	FILTER_BUTTON_NAME,
	openDashboardInEditMode,
	serviceCard,
} from './fixtures/dashboard';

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

	test('hiding and reordering columns in edit mode moves the cells with the headers', async ({
		page,
	}) => {
		await openDashboardInEditMode(page, '/approvals?view=table');
		const headers = page.getByRole('columnheader');
		const cells = serviceCard(page, EXAMPLE_SERVICE.id).getByRole('cell');

		const expectIDColumn = async (step: string, index: number) => {
			await expect(headers.nth(index), step).toHaveText('ID');
			await expect(cells.nth(index), step).toHaveText(EXAMPLE_SERVICE.id);
			await expect(cells, step).toHaveCount(await headers.count());
		};
		// The first column holds the drag handles.
		await expectIDColumn('before hide', 2);

		await headers.getByRole('button', { name: 'Icon' }).click();
		await page.getByRole('menuitem', { name: 'Hide' }).click();
		await expectIDColumn('after hide', 1);

		await page.getByRole('button', { name: FILTER_BUTTON_NAME }).click();
		const columnDragHandle = (name: string) =>
			page
				.getByRole('menuitemcheckbox', { exact: true, name })
				.locator('..')
				.getByRole('button', { name: 'Drag handle' });
		await columnDragHandle('ID').hover();
		await page.mouse.down();
		const target = await columnDragHandle('Deployed Version').boundingBox();
		if (!target) throw new Error('Missing bounding box for the drop target');
		await page.mouse.move(
			target.x + target.width / 2,
			target.y + target.height / 2,
			{ steps: 10 },
		);
		// A drop before dnd-kit reports another column moves nothing.
		await expect(
			page.getByText(/item id was moved over droppable area (?!id\.)/),
		).toBeAttached();
		await page.mouse.up();
		await page.keyboard.press('Escape');
		await expect(headers.nth(1), 'after reorder').not.toHaveText('ID');
		// The menu scrolls during the drag on small screens, so the drop position varies.
		const names = await headers.allTextContents();
		await expectIDColumn('after reorder', names.indexOf('ID'));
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
