import { expect, test } from '@playwright/test';
import { screenshotsUnder, VERSION_FILE } from './fixtures/service';
import {
	clickViaKeyboard,
	expectError,
	expectValid,
	fieldOf,
	openCreateServiceModal,
	openSection,
	runValidations,
	selectLookupType,
	valueInputFor,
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

			await selectLookupType(dialog, 'deployed_version', 'url');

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

		test('type=file - path and regex are validated', async ({
			page,
		}, testInfo) => {
			const shot = screenshotsUnder(
				page,
				testInfo.project.name,
				'service-creation-validation/deployed-version',
			);
			const dialog = await openCreateServiceModal(page);
			const section = await openSection(dialog, 'Deployed Version');

			await selectLookupType(dialog, 'deployed_version', 'file');

			// Each valid value follows an error, so the check waits on its revalidation.
			const badPath = {
				bad: 'relative/VERSION',
				badSlug: 'file-path-must-be-absolute',
				error: 'Must be an absolute path.',
				input: valueInputFor(section, 'Path', { exact: true }),
			};
			const badRegex = {
				bad: '(',
				badSlug: 'file-regex-invalid',
				error: 'Invalid regular expression.',
				input: valueInputFor(section, 'RegEx', { exact: true }),
			};
			await runValidations(section, shot, [
				{ ...badPath, good: '', goodSlug: 'file-path-empty-ok' },
				{
					...badPath,
					good: '/path/to/allowed/files/VERSION',
					goodSlug: 'file-path-valid',
				},
				{
					...badPath,
					// biome-ignore lint/suspicious/noTemplateCurlyInString: literal env var reference.
					good: '${APP_DIR}/VERSION',
					goodSlug: 'file-path-env-var-valid',
				},
				{ ...badRegex, good: '', goodSlug: 'file-regex-optional' },
				{ ...badRegex, good: '.*', goodSlug: 'file-regex-without-capture' },
			]);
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

			await selectLookupType(dialog, 'deployed_version', 'file');

			const pathInput = valueInputFor(section, 'Path', { exact: true });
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

			await selectLookupType(dialog, 'deployed_version', 'file');

			await valueInputFor(section, 'Path', { exact: true }).fill(VERSION_FILE);
			await valueInputFor(section, 'RegEx', { exact: true }).fill(
				'productversion="([^"]+)"',
			);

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

			await selectLookupType(dialog, 'deployed_version', 'url');
			const urlInput = valueInputFor(section, 'URL', { exact: true });
			await urlInput.fill('file:///etc/passwd');
			await urlInput.blur();
			await expect(section.getByRole('alert')).not.toHaveCount(0);

			await selectLookupType(dialog, 'deployed_version', 'file');
			await expect(section.getByRole('alert')).toHaveCount(0);
		});

		for (const type of ['url', 'file'] as const) {
			test(`type=${type} - regex becomes required when the template toggle is enabled`, async ({
				page,
			}, testInfo) => {
				const shot = screenshotsUnder(
					page,
					testInfo.project.name,
					'service-creation-validation/deployed-version',
				);
				const dialog = await openCreateServiceModal(page);
				const section = await openSection(dialog, 'Deployed Version');

				await selectLookupType(dialog, 'deployed_version', type);

				const regexInput = valueInputFor(section, 'RegEx', { exact: true });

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

				await templateToggle.click();
				await expect(regexInput, 'after toggle off').toHaveAttribute(
					'aria-invalid',
					'false',
				);
				await templateToggle.click();

				await expectValid(
					regexInput,
					'v([0-9.]+)',
					shot,
					'03-regex-valid-toggle-on',
				);
			});
		}

		for (const [from, via] of [
			['file', 'url'],
			['url', 'file'],
		] as const) {
			test(`type=${from} -> ${via} -> ${from} - keeps the regex and its template`, async ({
				page,
			}) => {
				const dialog = await openCreateServiceModal(page);
				const section = await openSection(dialog, 'Deployed Version');
				const regexInput = valueInputFor(section, 'RegEx', { exact: true });
				const templateInput = valueInputFor(section, 'RegEx Template', {
					exact: true,
				});
				const templateToggle = section.locator(
					'#deployed_version\\.template_toggle',
				);

				await selectLookupType(dialog, 'deployed_version', from);
				await regexInput.fill('v([0-9]+)-([0-9]+)');
				await templateToggle.click();
				await templateInput.fill('$1.$2');

				for (const type of [via, from]) {
					await selectLookupType(dialog, 'deployed_version', type);
					const step = `after switch to ${type}`;
					await expect(templateToggle, step).toBeChecked();
					await expect(regexInput, step).toHaveValue('v([0-9]+)-([0-9]+)');
					await expect(templateInput, step).toHaveValue('$1.$2');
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

			await selectLookupType(dialog, 'deployed_version', 'manual');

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

			await selectLookupType(dialog, 'deployed_version', 'url');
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
