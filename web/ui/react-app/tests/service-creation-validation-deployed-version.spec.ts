import { expect, test } from '@playwright/test';
import { screenshotsUnder, VERSION_FILE } from './fixtures/service';
import {
	clickViaKeyboard,
	expectError,
	expectValid,
	fieldOf,
	openCreateServiceModal,
	openSection,
} from './fixtures/validation';

test.describe('Service creation modal - field validation', () => {
	// These tests never submit, so they're safe to run fully parallel.
	test.describe.configure({ mode: 'parallel' });

	test.describe('Deployed Version', () => {
		test('type=url - URL is optional but must be valid http(s):// if set', async ({
			page,
		}, testInfo) => {
			const shot = screenshotsUnder(
				page,
				testInfo.project.name,
				'service-creation-validation/deployed-version',
			);
			const dialog = await openCreateServiceModal(page);
			const section = await openSection(dialog, 'Deployed Version');

			await section.locator('#deployed_version\\.type').click();
			await dialog.getByRole('option', { name: /^url$/i }).click();

			const urlInput = section.getByRole('textbox', {
				name: /^Value field for URL$/i,
			});

			await expectValid(urlInput, undefined, shot, '01-url-empty-ok');

			await expectError(
				urlInput,
				'example.com',
				"Invalid URL (Must start with 'http://' or 'https://').",
				shot,
				'02-url-invalid',
			);

			await expectValid(urlInput, 'https://example.com', shot, '03-url-valid');
			await expectError(
				urlInput,
				'file:///etc/passwd',
				"Invalid URL (Must start with 'http://' or 'https://').",
				shot,
				'04-url-file-invalid',
			);
		});

		test('type=file - path is optional but must be absolute if set, and optional regex is validated', async ({
			page,
		}, testInfo) => {
			const shot = screenshotsUnder(
				page,
				testInfo.project.name,
				'service-creation-validation/deployed-version',
			);
			const dialog = await openCreateServiceModal(page);
			const section = await openSection(dialog, 'Deployed Version');

			await section.locator('#deployed_version\\.type').click();
			await dialog.getByRole('option', { name: /^file$/i }).click();

			// Each valid value follows an error, so the check waits on its revalidation.
			const pathInput = section.locator('input[name="deployed_version.path"]');
			const pathMustBeAbsolute = (name: string) =>
				expectError(
					pathInput,
					'relative/VERSION',
					'Must be an absolute path.',
					shot,
					name,
				);
			await pathMustBeAbsolute('01-file-path-must-be-absolute');
			await expectValid(pathInput, '', shot, '02-file-path-empty-ok');
			await pathMustBeAbsolute('03-file-path-must-be-absolute');
			await expectValid(
				pathInput,
				'/path/to/allowed/files/VERSION',
				shot,
				'04-file-path-valid',
			);
			await pathMustBeAbsolute('05-file-path-must-be-absolute');
			await expectValid(
				pathInput,
				// biome-ignore lint/suspicious/noTemplateCurlyInString: literal env var reference.
				'${APP_DIR}/VERSION',
				shot,
				'06-file-path-env-var-valid',
			);

			const regexInput = section.locator(
				'input[name="deployed_version.regex"]',
			);
			const regexInvalid = (name: string) =>
				expectError(regexInput, '(', 'Invalid regular expression.', shot, name);
			await regexInvalid('07-file-regex-invalid');
			await expectValid(regexInput, '', shot, '08-file-regex-optional');
			await regexInvalid('09-file-regex-invalid');
			await expectValid(
				regexInput,
				'.*',
				shot,
				'10-file-regex-without-capture',
			);
		});

		test('type=file - refresh is disabled until a path is set', async ({
			page,
		}, testInfo) => {
			const shot = screenshotsUnder(
				page,
				testInfo.project.name,
				'service-creation-validation/deployed-version',
			);
			const dialog = await openCreateServiceModal(page);
			const section = await openSection(dialog, 'Deployed Version');

			await section.locator('#deployed_version\\.type').click();
			await dialog.getByRole('option', { name: /^file$/i }).click();

			const pathInput = section.locator('input[name="deployed_version.path"]');
			const refreshButton = section.getByRole('button', {
				name: 'Refresh the version',
			});

			await expect(refreshButton).toBeDisabled();
			await shot('01-file-refresh-disabled-without-path', section);

			await pathInput.fill('/path/to/allowed/files/VERSION');
			await pathInput.blur();

			await expect(refreshButton).toBeEnabled();
			await shot('02-file-refresh-enabled-with-path', section);
		});

		test('type=file - refresh reads the version from an allowed file', async ({
			page,
		}, testInfo) => {
			const shot = screenshotsUnder(
				page,
				testInfo.project.name,
				'service-creation-validation/deployed-version',
			);
			const dialog = await openCreateServiceModal(page);
			const section = await openSection(dialog, 'Deployed Version');

			await section.locator('#deployed_version\\.type').click();
			await dialog.getByRole('option', { name: /^file$/i }).click();

			await section
				.locator('input[name="deployed_version.path"]')
				.fill(VERSION_FILE);
			await section
				.locator('input[name="deployed_version.regex"]')
				.fill('productversion="([^"]+)"');

			await section
				.getByRole('button', { name: 'Refresh the version' })
				.click();

			await expect(section).toContainText('Deployed version: 1.2.3-54321');
			await shot('01-file-refresh-version', section);
		});

		test("switching type clears the previous type's errors", async ({
			page,
		}) => {
			const dialog = await openCreateServiceModal(page);
			const section = await openSection(dialog, 'Deployed Version');
			const typeSelect = section.locator('#deployed_version\\.type');

			await typeSelect.click();
			await dialog.getByRole('option', { name: /^url$/i }).click();
			const urlInput = section.getByRole('textbox', {
				exact: true,
				name: 'Value field for URL',
			});
			await urlInput.fill('file:///etc/passwd');
			await urlInput.blur();
			await expect(section.getByRole('alert')).not.toHaveCount(0);

			await typeSelect.click();
			await dialog.getByRole('option', { name: /^file$/i }).click();
			await expect(section.getByRole('alert')).toHaveCount(0);
		});

		test('type=url - regex becomes required when the template toggle is enabled', async ({
			page,
		}, testInfo) => {
			const shot = screenshotsUnder(
				page,
				testInfo.project.name,
				'service-creation-validation/deployed-version',
			);
			const dialog = await openCreateServiceModal(page);
			const section = await openSection(dialog, 'Deployed Version');

			await section.locator('#deployed_version\\.type').click();
			await dialog.getByRole('option', { name: /^url$/i }).click();

			const regexInput = section.getByRole('textbox', {
				exact: true,
				name: 'Value field for RegEx',
			});

			await expectValid(
				regexInput,
				undefined,
				shot,
				'01-regex-empty-toggle-off',
			);

			const templateToggle = section.locator(
				'#deployed_version\\.template_toggle',
			);
			await templateToggle.click();

			await expectError(
				regexInput,
				undefined,
				'Required.',
				shot,
				'02-regex-required-toggle-on',
			);

			await expectValid(
				regexInput,
				'v([0-9.]+)',
				shot,
				'03-regex-valid-toggle-on',
			);
		});

		test('type=file - regex becomes required when the template toggle is enabled', async ({
			page,
		}, testInfo) => {
			const shot = screenshotsUnder(
				page,
				testInfo.project.name,
				'service-creation-validation/deployed-version',
			);
			const dialog = await openCreateServiceModal(page);
			const section = await openSection(dialog, 'Deployed Version');

			await section.locator('#deployed_version\\.type').click();
			await dialog.getByRole('option', { name: /^file$/i }).click();

			const regexInput = section.locator(
				'input[name="deployed_version.regex"]',
			);

			await expectValid(
				regexInput,
				undefined,
				shot,
				'01-file-regex-empty-toggle-off',
			);

			const templateToggle = section.locator(
				'#deployed_version\\.template_toggle',
			);
			await templateToggle.click();

			await expectError(
				regexInput,
				undefined,
				'Required.',
				shot,
				'02-file-regex-required-toggle-on',
			);

			// Turning the toggle off revalidates the RegEx.
			await templateToggle.click();
			await expect(regexInput).toHaveAttribute('aria-invalid', 'false');
			await templateToggle.click();

			await expectValid(
				regexInput,
				'v([0-9.]+)',
				shot,
				'03-file-regex-valid-toggle-on',
			);
		});

		for (const [from, via] of [
			['file', 'url'],
			['url', 'file'],
		] as const) {
			test(`type=${from} -> ${via} -> ${from} - keeps the regex and its template`, async ({
				page,
			}) => {
				const dialog = await openCreateServiceModal(page);
				const section = await openSection(dialog, 'Deployed Version');
				const selectType = async (type: string) => {
					await section.locator('#deployed_version\\.type').click();
					await dialog
						.getByRole('option', { name: new RegExp(`^${type}$`, 'i') })
						.click();
				};
				const regexInput = section.locator(
					'input[name="deployed_version.regex"]',
				);
				const templateInput = section.locator(
					'input[name="deployed_version.regex_template"]',
				);
				const templateToggle = section.locator(
					'#deployed_version\\.template_toggle',
				);

				await selectType(from);
				await regexInput.fill('v([0-9]+)-([0-9]+)');
				await templateToggle.click();
				await templateInput.fill('$1.$2');

				for (const type of [via, from]) {
					await selectType(type);
					await expect(templateToggle).toBeChecked();
					await expect(regexInput).toHaveValue('v([0-9]+)-([0-9]+)');
					await expect(templateInput).toHaveValue('$1.$2');
				}
			});
		}

		test('type=manual - version field has no field-level validation', async ({
			page,
		}, testInfo) => {
			const shot = screenshotsUnder(
				page,
				testInfo.project.name,
				'service-creation-validation/deployed-version',
			);
			const dialog = await openCreateServiceModal(page);
			const section = await openSection(dialog, 'Deployed Version');

			await section.locator('#deployed_version\\.type').click();
			await dialog.getByRole('option', { name: /^manual$/i }).click();

			const versionInput = section.locator(
				'input[name="deployed_version.version"]',
			);
			await expect(versionInput).toBeVisible();
			const versionField = fieldOf(versionInput);

			await versionInput.fill('not-a-semver-and-thats-fine');
			await versionInput.blur();
			await shot('01-manual-version-no-validation', versionField);

			await expect(versionInput).not.toHaveAttribute('aria-invalid', 'true');
			await expect(versionField.getByRole('alert')).not.toBeVisible();
		});

		test('type=url - header key and value are both required', async ({
			page,
		}, testInfo) => {
			const shot = screenshotsUnder(
				page,
				testInfo.project.name,
				'service-creation-validation/deployed-version',
			);
			const dialog = await openCreateServiceModal(page);
			const section = await openSection(dialog, 'Deployed Version');

			await section.locator('#deployed_version\\.type').click();
			await dialog.getByRole('option', { name: /^url$/i }).click();
			await clickViaKeyboard(
				section.getByRole('button', { name: /add new headers/i }),
			);

			const keyInput = section.locator(
				'input[name="deployed_version.headers.0.key"]',
			);
			const valueInput = section.locator(
				'input[name="deployed_version.headers.0.value"]',
			);

			await expectError(
				keyInput,
				undefined,
				'Required.',
				shot,
				'01-header-key-empty',
				section,
			);
			await expectError(
				valueInput,
				undefined,
				'Required.',
				shot,
				'02-header-value-empty',
				section,
			);

			await expectValid(
				keyInput,
				'X-Example',
				shot,
				'03-header-key-valid',
				section,
			);
			await expectValid(
				valueInput,
				'abc',
				shot,
				'04-header-value-valid',
				section,
			);
		});
	});
});
