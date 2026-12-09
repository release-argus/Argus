import { expect, test } from '@playwright/test';
import {
	mockServiceDefaults,
	screenshotsUnder,
	VERSION_FILE,
} from './fixtures/service';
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

		test('type=file - path is validated', async ({ page }, testInfo) => {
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

				// The server checks regex syntax, as JS RegExp and Go RE2 differ.
				await expectValid(
					regexInput,
					'(',
					shot,
					'03-regex-syntax-unchecked-toggle-on',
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
					'04-regex-valid-toggle-on',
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

		test('configured defaults - type, URL method and file RegEx apply', async ({
			page,
		}) => {
			await mockServiceDefaults(page, {
				deployed_version: {
					file: { regex: 'v([0-9.]+)', regex_template: '$1' },
					type: 'manual',
					url: { method: 'POST' },
				},
			});
			const dialog = await openCreateServiceModal(page);
			const section = await openSection(dialog, 'Deployed Version');
			const typeSelect = section.locator('#deployed_version\\.type');
			await expect(typeSelect).toContainText(/^manual \(default\)$/i);

			await selectLookupType(dialog, 'deployed_version', 'url');
			await expect(section.locator('#deployed_version\\.method')).toContainText(
				/^POST \(default\)$/i,
			);

			await selectLookupType(dialog, 'deployed_version', 'file');
			const regexInput = section.locator(
				'input[name="deployed_version.regex"]',
			);
			const templateInput = section.locator(
				'input[name="deployed_version.regex_template"]',
			);
			await expect(regexInput).toHaveAttribute('placeholder', 'v([0-9.]+)');
			const templateToggle = section.locator(
				'#deployed_version\\.template_toggle',
			);
			// A default template always applies, so it cannot be toggled off.
			await expect(templateToggle).toBeChecked();
			await expect(templateToggle).toBeDisabled();
			await expect(templateInput).toHaveAttribute('placeholder', '$1');
			await templateInput.fill('$1.0');
			await templateInput.blur();
			await regexInput.fill('v');
			await regexInput.fill('');
			await regexInput.blur();
			await expect(
				regexInput,
				'own template with the default RegEx',
			).toHaveAttribute('aria-invalid', 'false');
		});

		test('configured defaults - file RegEx Template needs no RegEx', async ({
			page,
		}) => {
			await mockServiceDefaults(page, {
				deployed_version: { file: { regex_template: '$1' } },
			});
			const dialog = await openCreateServiceModal(page);
			const section = await openSection(dialog, 'Deployed Version');
			await selectLookupType(dialog, 'deployed_version', 'file');
			const regexInput = section.locator(
				'input[name="deployed_version.regex"]',
			);
			const templateInput = section.locator(
				'input[name="deployed_version.regex_template"]',
			);

			await regexInput.fill('v');
			await regexInput.fill('');
			await regexInput.blur();
			await expect(regexInput, 'with the default template').toHaveAttribute(
				'aria-invalid',
				'false',
			);

			await templateInput.fill('$1.0');
			await templateInput.blur();
			await regexInput.fill('v');
			await regexInput.fill('');
			await regexInput.blur();
			await expect(regexInput, 'with an own template').toHaveAttribute(
				'aria-invalid',
				'true',
			);
		});

		test('configured defaults - file RegEx Template does not carry to url', async ({
			page,
		}) => {
			await mockServiceDefaults(page, {
				deployed_version: { file: { regex_template: '$1' } },
			});
			const dialog = await openCreateServiceModal(page);
			const section = await openSection(dialog, 'Deployed Version');
			const templateToggle = section.locator(
				'#deployed_version\\.template_toggle',
			);
			await selectLookupType(dialog, 'deployed_version', 'file');
			await expect(templateToggle, 'file').toBeChecked();

			await selectLookupType(dialog, 'deployed_version', 'url');

			await expect(templateToggle, 'url').not.toBeChecked();
		});

		test('configured defaults - URL headers are inherited until set', async ({
			page,
		}) => {
			await mockServiceDefaults(page, {
				deployed_version: {
					url: { headers: [{ key: 'X-Default', value: '<secret>' }] },
				},
			});
			// Record each refresh's overrides, answering without a query.
			const sentOverrides: Record<string, unknown>[] = [];
			await page.route(
				'**/api/v1/deployed_version/refresh_uncreated?*',
				async (route) => {
					const overrides = new URL(route.request().url()).searchParams.get(
						'overrides',
					);
					sentOverrides.push(JSON.parse(overrides || '{}'));
					await route.fulfill({ json: { version: '1.2.3' } });
				},
			);
			const dialog = await openCreateServiceModal(page);
			const section = await openSection(dialog, 'Deployed Version');
			const keyInput = section.locator(
				'input[name="deployed_version.headers.0.key"]',
			);
			const valueInput = section.locator(
				'input[name="deployed_version.headers.0.value"]',
			);
			const refreshButton = section.getByRole('button', {
				name: 'Refresh the version',
			});

			await expect(keyInput).toHaveAttribute('placeholder', 'X-Default');
			await expect(valueInput).toHaveAttribute('placeholder', '<secret>');
			await section
				.getByRole('textbox', { exact: true, name: 'Value field for URL' })
				.fill('https://example.com/version');
			await refreshButton.click();
			await expect.poll(() => sentOverrides.length).toBe(1);
			expect(sentOverrides[0].headers ?? null).toBeNull();

			// Rows the user fills are kept, even when identical to the defaults.
			await keyInput.fill('X-Default');
			await valueInput.fill('<secret>');
			// Refreshes are throttled, so retry until a second is sent.
			await expect(async () => {
				await refreshButton.click();
				expect(sentOverrides.length).toBeGreaterThan(1);
			}).toPass();
			expect(sentOverrides.at(-1)?.headers).toMatchObject([
				{ key: 'X-Default', value: '<secret>' },
			]);
		});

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
