import { defineConfig, devices, type Project } from '@playwright/test';

/**
 * Read environment variables from file.
 * https://github.com/motdotla/dotenv
 */
// import dotenv from 'dotenv';
// import path from 'path';
// dotenv.config({ path: path.resolve(__dirname, '.env') });

/**
 * Specs that create/delete services must run one-at-a-time per browser.
 * They suffix their service IDs per project to avoid cross-browser collisions,
 * but they all drive a single shared backend and a dashboard that re-renders on
 * every service add/remove. Running them concurrently makes the stateful flows
 * (modal create/save, the ordering drag) race that churn and time out, so each
 * `-mutating` project below caps itself to one worker AND chains onto the
 * previous browser's, leaving one mutator against the backend at any moment.
 */
const SERIAL_SPECS = [
	'create-service.spec.ts',
	'notify.spec.ts',
	'refresh-deployed-versions.spec.ts',
	'refresh-latest-versions.spec.ts',
	'service-actions-dv-manual.spec.ts',
	'service-ordering.spec.ts',
	'service-secret-inheritance.spec.ts',
	'webhook.spec.ts',
];

/* Every serial spec creates services, and each create blocks on the server
 * verifying the lookup upstream. */
const MUTATING_TEST_TIMEOUT = 90_000;

/**
 * Auth specs run against a second, auth-enabled Argus instance
 * (AUTH_BASE_URL; `make playwright-tests-setup` starts it on :8081), so they
 * get their own project and are excluded from every other one.
 */
const AUTH_SPECS = [
	'auth.spec.ts',
	'auth-account.spec.ts',
	'auth-defaults.spec.ts',
	'auth-permissions.spec.ts',
	'auth-responsive.spec.ts',
];

const BROWSERS = {
	chromium: devices['Desktop Chrome'],
	firefox: devices['Desktop Firefox'],
	webkit: devices['Desktop Safari'],
};

/**
 * See https://playwright.dev/docs/test-configuration.
 */
export default defineConfig({
	expect: { timeout: 15_000 },
	/* Fail the build on CI if you accidentally left test.only in the source code. */
	forbidOnly: !!process.env.CI,
	/* Run tests in files in parallel */
	fullyParallel: true,

	/* Hard ceiling on the whole run so a stuck backend (an unreachable endpoint
	 * or an exhausted API rate limit) can't hang the suite for very long. */
	globalTimeout: process.env.CI ? 30 * 60_000 : 15 * 60_000,

	/* One project per browser, split into a parallel-safe project and a
	 * single-worker `-mutating` project. */
	projects: [
		...Object.entries(BROWSERS).flatMap(([name, use], i, browsers) => {
			const readOnly = {
				name,
				testIgnore: [...SERIAL_SPECS, ...AUTH_SPECS],
				use,
			} satisfies Project;
			const mutating = {
				// Chained onto the previous browser: only one may mutate at a time.
				...(i > 0 && {
					dependencies: [`${browsers[i - 1][0]}-mutating`],
				}),
				name: `${name}-mutating`,
				testMatch: SERIAL_SPECS,
				timeout: MUTATING_TEST_TIMEOUT,
				use,
				/* Mutating specs run one-at-a-time per browser. */
				workers: 1,
			} satisfies Project;
			/* CI's WebKit job passes --no-deps, so listing its mutating project
			 * first starts it alongside the read-only tests. */
			return name === 'webkit' ? [mutating, readOnly] : [readOnly, mutating];
		}),

		/* Auth specs: stateful (users/groups/tokens CRUD on a shared
		 * auth-enabled backend) and rate-limited on login, so single-browser,
		 * single-worker against the auth-enabled instance. Their CRUD walks are
		 * as long as the serial specs', so they need the same timeout. */
		{
			name: 'chromium-auth',
			testMatch: AUTH_SPECS,
			timeout: MUTATING_TEST_TIMEOUT,
			use: {
				...devices['Desktop Chrome'],
				baseURL: process.env.AUTH_BASE_URL ?? 'http://localhost:8081',
			},
			workers: 1,
		},

		/* Mobile viewports run the read-only/validation specs only, to avoid
		 * cross-project contention. Skip navigation since navbar differs on mobile */
		{
			name: 'mobile--google-chrome',
			testIgnore: [...SERIAL_SPECS, ...AUTH_SPECS, 'navigation.spec.ts'],
			use: devices['Pixel 8'],
		},
		{
			/* Holds it back to run beside firefox-mutating, which alone leaves workers idle. */
			dependencies: ['chromium'],
			name: 'mobile--safari',
			testIgnore: [...SERIAL_SPECS, ...AUTH_SPECS, 'navigation.spec.ts'],
			use: devices['iPhone 16'],
		},
	],
	/* Reporter to use. See https://playwright.dev/docs/test-reporters */
	/* CI runs the projects across jobs; a later job merges their blob reports. */
	reporter: process.env.CI ? [['github'], ['blob']] : [['html']],
	/* Retry on CI only */
	retries: process.env.CI ? 2 : 0,
	testDir: './tests',

	/* Shared settings for all the projects below. See https://playwright.dev/docs/api/class-testoptions. */
	use: {
		/* Bound individual interactions/navigations so a single stuck action
		 * fails fast rather than riding out the whole test timeout. */
		actionTimeout: 15_000,
		/* Base URL to use in actions like `await page.goto('')`. */
		baseURL: process.env.BASE_URL ?? 'http://localhost:8080',
		navigationTimeout: 30_000,
		/* The app drops its animations for reduced motion, so tests don't wait them out. */
		reducedMotion: 'reduce',

		/* Keep the trace of the attempt that failed.
		 * See https://playwright.dev/docs/trace-viewer */
		trace: 'retain-on-failure',
	},
	/* Total worker pool. The `-mutating` and auth projects cap themselves to 1
	 * worker each; everything else uses the full pool. */
	workers: process.env.CI ? '50%' : undefined,
});
