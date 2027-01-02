# Changelog

All notable changes to this project will be documented in this file. See [standard-version](https://github.com/conventional-changelog/standard-version) for commit guidelines.

## [0.43.8](https://github.com/release-argus/Argus/compare/0.43.7...0.43.8) (2027-01-02)


### Bug Fixes

* **api:** keep previews from changing the live service ([#1223](https://github.com/release-argus/Argus/issues/1223)) ([9cd9419](https://github.com/release-argus/Argus/commit/9cd941942861cde8b52f83a3de75a959ac341e51))
* **api:** reject names that YAML can't save ([#1244](https://github.com/release-argus/Argus/issues/1244)) ([2a443d7](https://github.com/release-argus/Argus/commit/2a443d7ea2f66da505132e497f63e4133db9907e))
* **config:** don't block edits while a save is pending ([#1227](https://github.com/release-argus/Argus/issues/1227)) ([83e1066](https://github.com/release-argus/Argus/commit/83e10660a9a931d2179b497ba22ad8c45530fc82))
* **config:** keep all lines of multi-line strings on save ([#1225](https://github.com/release-argus/Argus/issues/1225)) ([1285f5b](https://github.com/release-argus/Argus/commit/1285f5b3efdf935b7dd04b5f7b22b6c78d4c52b0))
* **lv-url:** enforce `semantic_versioning` on version lists ([#1246](https://github.com/release-argus/Argus/issues/1246)) ([c528d14](https://github.com/release-argus/Argus/commit/c528d14a96798a2524752b26d163681ff096b0b7))
* **notify:** censor secrets in config errors ([#1241](https://github.com/release-argus/Argus/issues/1241)) ([7eb67f5](https://github.com/release-argus/Argus/commit/7eb67f5ab594e062fa4ff4141338f21f5a11ea8c))
* **notify:** censor secrets in the failed-send log ([#1206](https://github.com/release-argus/Argus/issues/1206)) ([63aeff5](https://github.com/release-argus/Argus/commit/63aeff574f05579750139db49b67153ae404c136))
* **notify:** normalise negative delays ([#1245](https://github.com/release-argus/Argus/issues/1245)) ([39d0104](https://github.com/release-argus/Argus/commit/39d0104e9bd91093fb1e55b8acf8d41ada2ba8ad))
* **service:** announce every new latest version to the web UI ([#1226](https://github.com/release-argus/Argus/issues/1226)) ([c1d8b59](https://github.com/release-argus/Argus/commit/c1d8b5955d81a9141836a9d2f73178f4098ac420))
* **ui:** keep table cells under their headers in edit mode ([#1228](https://github.com/release-argus/Argus/issues/1228)) ([3cb476d](https://github.com/release-argus/Argus/commit/3cb476d00cae1c197a23a7cb21a3eea6eb223d77))
* **webhook:** censor header values in config errors ([#1242](https://github.com/release-argus/Argus/issues/1242)) ([b5a0270](https://github.com/release-argus/Argus/commit/b5a0270af2d74b3ad3a5183514ae82353820782d))

## [0.43.7](https://github.com/release-argus/Argus/compare/0.43.6...0.43.7) (2026-12-22)


### Bug Fixes

* **service:** preserve approved version on lv-lookup edits ([#1217](https://github.com/release-argus/Argus/issues/1217)) ([15078de](https://github.com/release-argus/Argus/commit/15078dedc2a76f650d978b1338a5e0718e23c7ba))
* **util:** don't split UTF-8 characters when truncating ([#1220](https://github.com/release-argus/Argus/issues/1220)) ([bdc5d44](https://github.com/release-argus/Argus/commit/bdc5d44362e680637944a780376502021116ee6a))

## [0.43.6](https://github.com/release-argus/Argus/compare/0.43.5...0.43.6) (2026-12-21)


### Bug Fixes

* **auth:** require a session for user writes ([#1208](https://github.com/release-argus/Argus/issues/1208)) ([c1a3d49](https://github.com/release-argus/Argus/commit/c1a3d4925648028f4eab35bae3e723ae9bc8c2a9))

## [0.43.5](https://github.com/release-argus/Argus/compare/0.43.4...0.43.5) (2026-12-18)


### Bug Fixes

* **config:** preserve order of services with special characters ([#1194](https://github.com/release-argus/Argus/issues/1194)) ([7893dab](https://github.com/release-argus/Argus/commit/7893dabb2992ec16304e9f82b6aa97264cff2a85))
* **db:** move the status row when a service is renamed ([#1199](https://github.com/release-argus/Argus/issues/1199)) ([14f6075](https://github.com/release-argus/Argus/commit/14f607577134f96719a4daf7ada81f229d07abff))

## [0.43.4](https://github.com/release-argus/Argus/compare/0.43.3...0.43.4) (2026-12-16)


### Bug Fixes

* **notify:** read smtp, matrix and ntfy logins as plain text ([#1187](https://github.com/release-argus/Argus/issues/1187)) ([a5f6bb9](https://github.com/release-argus/Argus/commit/a5f6bb90e6f6cc4c3dae2863c9b94a4bb4383692))

## [0.43.3](https://github.com/release-argus/Argus/compare/0.43.2...0.43.3) (2026-12-15)


### Bug Fixes

* **ui:** open table action modals for the clicked row's service ([#1181](https://github.com/release-argus/Argus/issues/1181)) ([7f77d2e](https://github.com/release-argus/Argus/commit/7f77d2efbcf41f96743fbf75fd5328115d6538bc))

## [0.43.2](https://github.com/release-argus/Argus/compare/0.43.1...0.43.2) (2026-12-15)


### Bug Fixes

* **config:** report 255 as the maximum for 8-bit env vars ([#1175](https://github.com/release-argus/Argus/issues/1175)) ([fc8f5b2](https://github.com/release-argus/Argus/commit/fc8f5b2ef34f98cecf4f58aa6b9cb67ba5fbb071))
* **service:** carry over action state by content on edit ([#1171](https://github.com/release-argus/Argus/issues/1171)) ([aa4404a](https://github.com/release-argus/Argus/commit/aa4404a745b3fb3f95f5c5b5a31b968f49311f70))

## [0.43.1](https://github.com/release-argus/Argus/compare/0.43.0...0.43.1) (2026-12-14)


### Bug Fixes

* **api:** omit zero `next_runnable` from action summaries ([#1164](https://github.com/release-argus/Argus/issues/1164)) ([cc5e0b7](https://github.com/release-argus/Argus/commit/cc5e0b7cc6c090de27012a2da21ed44a42a88ee6))
* **lv-forgejo:** stop double-escaping API request paths ([#1160](https://github.com/release-argus/Argus/issues/1160)) ([da940f2](https://github.com/release-argus/Argus/commit/da940f20be13eb541966e30df2e4993f4811ea31))

## [0.43.0](https://github.com/release-argus/Argus/compare/0.42.0...0.43.0) (2026-12-13)


### Features

* **ui:** list the services behind each bulk refresh ([#1145](https://github.com/release-argus/Argus/issues/1145)) ([35de1fc](https://github.com/release-argus/Argus/commit/35de1fcc543f5d4b529732c982114ac45b5bad0e))

## [0.42.0](https://github.com/release-argus/Argus/compare/0.41.2...0.42.0) (2026-12-10)


### Features

* **api:** return 429 for rate-limited latest_version refreshes ([fad9c24](https://github.com/release-argus/Argus/commit/fad9c242be3252d965bcfcb1580bde0255f9ae3d))
* **dv-url:** support default headers ([fbf06b4](https://github.com/release-argus/Argus/commit/fbf06b4ef024136599672342c612240916c90443))
* **dv:** per-type defaults ([6b7c12f](https://github.com/release-argus/Argus/commit/6b7c12faccde3a5f4e97e1e71a13d5674c348b6c))
* **ui:** refresh visible latest versions ([1078840](https://github.com/release-argus/Argus/commit/107884021a7190687b72b284e9d148ef72ea1f42))


### Bug Fixes

* **binary:** add `.exe` to Windows release binaries ([#1143](https://github.com/release-argus/Argus/issues/1143)) ([91db54c](https://github.com/release-argus/Argus/commit/91db54c9c79ffed66283b85ae0a97a29cf509ae2))
* **docker:** cross-compile instead of building under QEMU ([92bcf9b](https://github.com/release-argus/Argus/commit/92bcf9bf1b8f46b2a305adde7a1a2529574deef5))
* **lv:** read unset type defaults as empty ([5cab793](https://github.com/release-argus/Argus/commit/5cab793767192fcce30fac5e5787a842686521c4))
* **ui:** follow the default `latest_version` type ([2395207](https://github.com/release-argus/Argus/commit/239520718f74277b0bd7e76c7408e57a1a34edd7))

## [0.41.2](https://github.com/release-argus/Argus/compare/0.41.1...0.41.2) (2026-12-09)


### Bug Fixes

* **ui:** leave regex syntax checks to the server ([#1134](https://github.com/release-argus/Argus/issues/1134)) ([9b01e34](https://github.com/release-argus/Argus/commit/9b01e34cabf6b509df92987827b61e8328a9e86f))

## [0.41.1](https://github.com/release-argus/Argus/compare/0.41.0...0.41.1) (2026-12-08)


### Bug Fixes

* **dv-file:** refuse lookups of Argus's own files ([#1127](https://github.com/release-argus/Argus/issues/1127)) ([ae1c32d](https://github.com/release-argus/Argus/commit/ae1c32d8bafd4dba61d8ef746b909845b97ca32b))

## [0.41.0](https://github.com/release-argus/Argus/compare/0.40.2...0.41.0) (2026-12-08)


### Features

* **dv:** add `file` type ([#1091](https://github.com/release-argus/Argus/issues/1091)) ([668c37a](https://github.com/release-argus/Argus/commit/668c37aed630be95c0a08a3fb9c4356af77193c5))


### Bug Fixes

* **api,ui:** refuse release actions before a latest version is found ([92f6133](https://github.com/release-argus/Argus/commit/92f613325d570bd5008a469d3121e6741f5cbdfc))
* **api:** keep a DeployedVersion awaiting approval on edit ([a779ca3](https://github.com/release-argus/Argus/commit/a779ca3b3b855c2ccf5bb2bfac46466d3429d161))
* **api:** stop version refreshes of unsaved services leaving metrics ([04909d5](https://github.com/release-argus/Argus/commit/04909d58d49125002747dd8044877852d875d0f1))
* **config:** report every invalid `ARGUS_*` env var at once ([668c37a](https://github.com/release-argus/Argus/commit/668c37aed630be95c0a08a3fb9c4356af77193c5))
* **dv-url:** warn when `regex_template` is set without `regex` ([668c37a](https://github.com/release-argus/Argus/commit/668c37aed630be95c0a08a3fb9c4356af77193c5))
* **logx:** don't block on repeated `Fatal` calls ([668c37a](https://github.com/release-argus/Argus/commit/668c37aed630be95c0a08a3fb9c4356af77193c5))
* **lv,dv:** make writeToDB=false queries side-effect free ([d3aaf25](https://github.com/release-argus/Argus/commit/d3aaf25110a917df22c28dee17119f3845b50a19))
* **service:** keep versions across edits that keep the lookup ([58bee5a](https://github.com/release-argus/Argus/commit/58bee5ac413b816f88781d37238431bbae6b4547))
* **service:** leave DeployedVersion to its lookup ([c319989](https://github.com/release-argus/Argus/commit/c319989ecee58e2e4578a30fb759a1ebb8b4174f))
* **service:** stop CheckFetches overwriting existing versions ([d3f3859](https://github.com/release-argus/Argus/commit/d3f3859630c1ca718c009d96bcfdb09ac6494c94))

## [0.40.2](https://github.com/release-argus/Argus/compare/0.40.1...0.40.2) (2026-11-27)


### Bug Fixes

* **lv-docker:** inherit query token on require override ([#1099](https://github.com/release-argus/Argus/issues/1099)) ([7f33f21](https://github.com/release-argus/Argus/commit/7f33f21b9e282fcc4eaac33f76d749c6ec1f7455))
* **lv,dv:** reject blank versions from queries ([#1110](https://github.com/release-argus/Argus/issues/1110)) ([0d4d2ab](https://github.com/release-argus/Argus/commit/0d4d2abe0be5191eb26abd5dafb767607db5b3c3))

## [0.40.1](https://github.com/release-argus/Argus/compare/0.40.0...0.40.1) (2026-11-21)


### Bug Fixes

* **ui:** merge forgejo env-var hosts with config-file hosts case-insensitively ([#1097](https://github.com/release-argus/Argus/issues/1097)) ([1562c12](https://github.com/release-argus/Argus/commit/1562c12310a1aa44595fc3fa3311bcbb667b899d))

## [0.40.0](https://github.com/release-argus/Argus/compare/0.39.1...0.40.0) (2026-11-20)


### Features

* **notify:** add basic auth to generic webhooks ([b54304b](https://github.com/release-argus/Argus/commit/b54304b19344ff9654056a67038d08b6cd862379))
* **notify:** keep secrets of renamed map keys ([#1096](https://github.com/release-argus/Argus/issues/1096)) ([a46be2a](https://github.com/release-argus/Argus/commit/a46be2a857167118f1a83dc19c5960760da90831))
* **notify:** support Shoutrrr v0.25.0 services and params ([9bd1077](https://github.com/release-argus/Argus/commit/9bd107741af289d4714d7dce8988bb6f4b61b12a))
* **notify:** validate boolean params ([ce2cd9d](https://github.com/release-argus/Argus/commit/ce2cd9dd1cc62493f31c0d082fc1381368604bd8))


### Bug Fixes

* **lv-github:** re-check the page a release was found on ([#1095](https://github.com/release-argus/Argus/issues/1095)) ([9641dfe](https://github.com/release-argus/Argus/commit/9641dfefcd18bcfb71ffe2679b42c67a0a877c78))
* **notify:** censor all but each type's safe fields ([205ed18](https://github.com/release-argus/Argus/commit/205ed18c140609b8db3677bec004dcaca46c0886))
* **notify:** censor ntfy actions and gotify extras by value ([b95bfec](https://github.com/release-argus/Argus/commit/b95bfecae483b3b5dcd4b45960f099c2b4ea565e))
* **notify:** restore secrets only from a same-type notifier ([ab0254f](https://github.com/release-argus/Argus/commit/ab0254f1be833bb4b154b0e6c2e5aa84498c941a))
* **ui:** restore instance secrets by value, not RHF dirty state ([e360164](https://github.com/release-argus/Argus/commit/e3601647bfb8e9b5f23c6e29e0a1f4813813739b))

## [0.39.1](https://github.com/release-argus/Argus/compare/0.39.0...0.39.1) (2026-11-17)


### Bug Fixes

* **api:** read every X-Forwarded-For header line ([f71dc87](https://github.com/release-argus/Argus/commit/f71dc87a8769fbeff717a67165ad6dc6d60dd91d))
* **errfmt:** stop repeating or dropping wrapped error text ([1a91983](https://github.com/release-argus/Argus/commit/1a91983b72f16629b1607a548cf62c8e796cc5b3))
* ignore empty data in lookup ApplyOverrides ([f1e4eb5](https://github.com/release-argus/Argus/commit/f1e4eb5541b6bc8f749a179017ee23722f3e5ad3))
* **lv-docker:** restore GHCR token when the image differs ([85c8b24](https://github.com/release-argus/Argus/commit/85c8b2414d6bb31787bb04f8c9a95001b49e9d52))
* **lv-forge:** only parse pre-release tags from semver versions ([#1079](https://github.com/release-argus/Argus/issues/1079)) ([2431427](https://github.com/release-argus/Argus/commit/24314272d7de1c4610d83c96d5a1aeb89c718e82))
* **url-commands:** don't skip versions after one expands ([4cc213a](https://github.com/release-argus/Argus/commit/4cc213ab094771bbb0bef9985746572b45124cb2))
* **url-commands:** reject out-of-range negative indices ([aa8e703](https://github.com/release-argus/Argus/commit/aa8e7038e0abaee0d86e5e8df1ecea2aa6b4fa66))

## [0.39.0](https://github.com/release-argus/Argus/compare/0.38.0...0.39.0) (2026-10-02)


### Features

* **latest_version:** add `forgejo` type ([6d26d7b](https://github.com/release-argus/Argus/commit/6d26d7bac31a444ea59efba1eec0b6f110d0c3f2))
* **lv-forgejo:** add `access_token` and `allow_invalid_certs` ([d7eda86](https://github.com/release-argus/Argus/commit/d7eda86e7d838fdab1ed1ba5078e016ded642c80))
* **lv-forgejo:** host defaults from environment variables ([44c1992](https://github.com/release-argus/Argus/commit/44c19921208d898543c0b72a50e340ceee33d81b))
* **ui:** offer default 'forgejo' instances in a select dropdown ([945f2bf](https://github.com/release-argus/Argus/commit/945f2bf73762d5e71ad0e143b818052437cf6185))


### Bug Fixes

* **config:** don't panic on an error line naming no field ([f46d7a0](https://github.com/release-argus/Argus/commit/f46d7a052997fbee224a6240564320ae3a4b7590))
* **httpx:** report an oversized response body instead of truncating it ([9a0332b](https://github.com/release-argus/Argus/commit/9a0332b76d6bdef54fcddea8db67e94a5e42e1ef))
* **latest_version:** name the 'common' level in defaults errors ([6c35066](https://github.com/release-argus/Argus/commit/6c35066a056232d171a292875694611496dd6605))
* **lv-github:** validate repo, escape paths, derive prerelease from tags ([80f75b5](https://github.com/release-argus/Argus/commit/80f75b54354afe995b72a3929cab2e3c82b2c7f8))
* **ui:** give boolean-with-default groups an accessible name ([4a56b1c](https://github.com/release-argus/Argus/commit/4a56b1c10d2ca741269f41f9a3730e552dfb2ebc))

## [0.38.0](https://github.com/release-argus/Argus/compare/0.37.1...0.38.0) (2026-09-12)


### Features

* **auth:** per-user dashboard display defaults ([554ed23](https://github.com/release-argus/Argus/commit/554ed230d76cfb93b82e92522b907817f4109918))

## [0.37.1](https://github.com/release-argus/Argus/compare/0.37.0...0.37.1) (2026-09-09)


### Bug Fixes

* **ui:** toast command/webhook send failures instead of spinning forever ([#1007](https://github.com/release-argus/Argus/issues/1007)) ([faf50e8](https://github.com/release-argus/Argus/commit/faf50e87f6c98528ddeb67c32d3ad054546736da))

## [0.37.0](https://github.com/release-argus/Argus/compare/0.36.0...0.37.0) (2026-09-09)


### Features

* **auth:** self-service account settings ([#1005](https://github.com/release-argus/Argus/issues/1005)) ([ccdfa33](https://github.com/release-argus/Argus/commit/ccdfa33ca907e854c4fb9ac96d168426fd5017bc))
* **notify:** add Home-Assistant type ([74db42e](https://github.com/release-argus/Argus/commit/74db42e23e5b9a1b88fb622b3fc474b09b48470e))

## [0.36.0](https://github.com/release-argus/Argus/compare/0.35.0...0.36.0) (2026-09-05)


### Features

* **api:** add session/RBAC auth, user management, and WS scoping ([9421169](https://github.com/release-argus/Argus/commit/9421169d776b490ced279f801520fcabe765d478))
* **auth:** add -auth.create-admin to bootstrap the first admin ([fe20de4](https://github.com/release-argus/Argus/commit/fe20de45bfceb074ad82dcae5416a8ebd09068d9))
* **auth:** add RBAC, local provider, and auth stores ([453d892](https://github.com/release-argus/Argus/commit/453d892fe500ac8da7cf53d9075aaebff1037e90))
* **auth:** cap sessions and kick WS clients on grant change ([3ea1a40](https://github.com/release-argus/Argus/commit/3ea1a40d248bf674e076fba7a1fb874e4cc67321))
* **config:** add settings.auth and password recovery CLI flag ([59b25bc](https://github.com/release-argus/Argus/commit/59b25bc71c787a2f9f1f7d4bcf1aebc77a46ec99))
* **notify:** support smtp AUTH LOGIN and pushover end-to-end encryption ([edd2502](https://github.com/release-argus/Argus/commit/edd250245a9267fd9fc71e100bb05dbf18167efe))
* **ui:** add login and RBAC-aware admin pages ([323ae45](https://github.com/release-argus/Argus/commit/323ae45f51297bb6158f91f767d2fa3ea07590bf))
* **ui:** toggle timestamps for release/deployed/queried timestamps ([#984](https://github.com/release-argus/Argus/issues/984)) ([da1c075](https://github.com/release-argus/Argus/commit/da1c0751cc22f415d6bcc7bb75e5f9c13543e897))
* **web:** resolve the client IP behind trusted proxies ([d00e6c9](https://github.com/release-argus/Argus/commit/d00e6c9543083c3889c7b406777b234b5b2c06f9))
* **web:** use the forwarded host for CSRF and cookies ([3615c98](https://github.com/release-argus/Argus/commit/3615c988b254ddc24820ce2a4e047962ca75aa98))


### Bug Fixes

* **notify:** honour the smtp timeout, TLS and auth params ([80182de](https://github.com/release-argus/Argus/commit/80182de536981a957e40a2c555dab7f9d5aeec03))
* **notify:** send param names Shoutrrr accepts ([5c3764c](https://github.com/release-argus/Argus/commit/5c3764c21ddfe19ad1fde023e84cd1986153fa1e))
* **ui:** declare missing params in the notify API types ([124b965](https://github.com/release-argus/Argus/commit/124b9658153e2ae66fe85c0acce9fc4dd82afccb))
* **util:** deny template loads from disk ([fe6be1f](https://github.com/release-argus/Argus/commit/fe6be1f0e80cbe312fe55eb6bf14c721561c6243))

## [0.35.0](https://github.com/release-argus/Argus/compare/0.34.0...0.35.0) (2026-08-05)


### Features

* **notify-ntfy:** add Markdown toggle ([207fa74](https://github.com/release-argus/Argus/commit/207fa74885cce539fea6ac097173370e1874b2a1))
* **ui:** refresh deployed versions for visible services only ([aab29f6](https://github.com/release-argus/Argus/commit/aab29f60c5a26c51e377361ee828369a42f3c029))


### Bug Fixes

* **api:** guard concurrent service-config access ([fce35ca](https://github.com/release-argus/Argus/commit/fce35caab52a22aa344befd0b0479e18cabb14dd))
* **ui:** check service name uniqueness against other names ([b421c95](https://github.com/release-argus/Argus/commit/b421c956138f4aec66e840489debd10ee643cbab))
* **ui:** report no update state until a version resolves ([979139b](https://github.com/release-argus/Argus/commit/979139b3c07485197734031e7c5401fd89aa7500))

## [0.34.0](https://github.com/release-argus/Argus/compare/0.33.0...0.34.0) (2026-08-04)


### Features

* **ui:** add toolbar button to refresh all deployed versions ([#948](https://github.com/release-argus/Argus/issues/948)) ([e55b021](https://github.com/release-argus/Argus/commit/e55b021ccf9f3bb31fbf42559d1e6518c8c4d00f))
* **ui:** clickable ID and an Icon column in table view ([086819e](https://github.com/release-argus/Argus/commit/086819e7519305dd13a6bfb4908bab93df9c4deb))


### Bug Fixes

* **ui:** gate service-edit form editable state on data reset ([2688fef](https://github.com/release-argus/Argus/commit/2688fef0a699530b88dae289f021a57e9c94ac3b))
* **ui:** pick the fallback dashboard icon from the service lv-type ([7959073](https://github.com/release-argus/Argus/commit/7959073c4a9bae4280c98d4ec2b223578c723399))
* **ui:** restore resend-date tooltip id for aria-describedby ([2c953f4](https://github.com/release-argus/Argus/commit/2c953f4cf75774882df21f77bd8333aba91e2edd))
* **ws:** don't log routine tab-close/normal-close events as errors ([dc0e5fa](https://github.com/release-argus/Argus/commit/dc0e5faf059a52802a845f73376c31c5ce82b617))

## [0.33.0](https://github.com/release-argus/Argus/compare/0.32.0...0.33.0) (2026-07-29)


### Features

* **config:** create config file on first write if it doesn't exist ([#930](https://github.com/release-argus/Argus/issues/930)) ([28655b1](https://github.com/release-argus/Argus/commit/28655b182706f71bd18868e3cf5bbedce1f050b3))


### Bug Fixes

* **api:** reject a service create/edit with no `id` ([83742e5](https://github.com/release-argus/Argus/commit/83742e52a78de2b1bc86fffd0b6f06510658784c))
* **api:** require a unique name on each notify/webhook ([370948e](https://github.com/release-argus/Argus/commit/370948e0090103b5e0c973091957ead67dc04ede))
* **dv-manual:** apply the configured version on create/edit ([9ec1338](https://github.com/release-argus/Argus/commit/9ec133895a4c49ca90d45422eea07c4c7512c6c9))
* **dv-manual:** lock Version reads in `Copy` and `String` ([d5a6d66](https://github.com/release-argus/Argus/commit/d5a6d6652477d7250a93b99a622be721216827b9))
* **dv-manual:** persist version updates ([6be40d5](https://github.com/release-argus/Argus/commit/6be40d5395d81bdadb9842530287a962cdfd54a5))
* **latest_version:** migrate deprecated defaults before service decode ([0ee6b1d](https://github.com/release-argus/Argus/commit/0ee6b1dccfb27318f95f165fe91c4bd3c4d19b5e))
* **ui:** show the new version when reopening a service edit ([97f3fbb](https://github.com/release-argus/Argus/commit/97f3fbb6842a2ed927ac0e23a36704b19673bedd))
* **version-refresh:** error when overrides remove the lookup ([b8af95e](https://github.com/release-argus/Argus/commit/b8af95e9a9c410c2c8ad700beada9013899b54bf))
* **web:** announce every service edit, not just displayed changes ([0451e93](https://github.com/release-argus/Argus/commit/0451e9320230b8c3438593104b0749d8bd9ef559))

## [0.32.0](https://github.com/release-argus/Argus/compare/0.31.1...0.32.0) (2026-07-05)


### Features

* **config:** add read-only configuration mode ([5b464bb](https://github.com/release-argus/Argus/commit/5b464bbf152fa75b7d786ff1988c3bac3cd1b316))
* **ui:** add approve/skip actions for manual deployed_version services ([#920](https://github.com/release-argus/Argus/issues/920)) ([88878b6](https://github.com/release-argus/Argus/commit/88878b6c45e43f59e80518a256494c9fccba43f5))


### Bug Fixes

* **argus:** exit with error code when config fails to load ([879c2fd](https://github.com/release-argus/Argus/commit/879c2fd261a8558c7ae3f0daa3e13c2dc2f4eb7d))
* **lv-url:** deterministic sort for semver/non-semver versions ([4ee4e8a](https://github.com/release-argus/Argus/commit/4ee4e8a84e47a6e359832794f5889498d6342086))

## [0.31.1](https://github.com/release-argus/Argus/compare/0.31.0...0.31.1) (2026-07-02)


### Bug Fixes

* **config:** stop save corrupting configs not indented with 2 spaces ([#914](https://github.com/release-argus/Argus/issues/914)) ([c0dd0f8](https://github.com/release-argus/Argus/commit/c0dd0f8e9d226792626a239e9040c47c90191642))

## [0.31.0](https://github.com/release-argus/Argus/compare/0.30.0...0.31.0) (2026-07-02)


### Features

* **docker:** add Amazon ECR Public Gallery registry type ([#911](https://github.com/release-argus/Argus/issues/911)) ([0f9e132](https://github.com/release-argus/Argus/commit/0f9e1324c1b42600dc7b809470f4c87f12d86143))

## [0.30.0](https://github.com/release-argus/Argus/compare/0.29.4...0.30.0) (2026-07-01)


### Features

* **api:** include disabled_routes in /config response ([#906](https://github.com/release-argus/Argus/issues/906)) ([56cf1ea](https://github.com/release-argus/Argus/commit/56cf1ea23cb5afcdcee15fbdf7ee679cecf695c3))
* **config:** expose default latest_version/deployed_version type ([2d20627](https://github.com/release-argus/Argus/commit/2d2062712df98ba037ccaf027d5f06cfe55c9204))
* **notify:** adapt to shoutrrr v1.16.1 API changes ([1b8db9d](https://github.com/release-argus/Argus/commit/1b8db9d30b2f81849f1fad4b5a6857dd0715e130))
* **ui:** allow notify raw `shoutrrr` types ([#909](https://github.com/release-argus/Argus/issues/909)) ([07f92c5](https://github.com/release-argus/Argus/commit/07f92c54f8276c5b3851becde4a9a603b212ccf7))
* **ui:** error toast for failed service deletion ([#784](https://github.com/release-argus/Argus/issues/784)) ([76363a3](https://github.com/release-argus/Argus/commit/76363a3017686b5708e24f1d567ee4fbea84bf38))
* **web:** auth /ws via short-lived token when basic auth is enabled ([#889](https://github.com/release-argus/Argus/issues/889)) ([19be4f4](https://github.com/release-argus/Argus/commit/19be4f4ae6f9b5336f924594935719e4fae1b3a2))


### Bug Fixes

* **api:** serialise concurrent ops per service ([dc84d05](https://github.com/release-argus/Argus/commit/dc84d0526499fa303e994ff5c6ba67d6750fefc2))
* **dv-url:** check `target_header` regardless of status code ([#896](https://github.com/release-argus/Argus/issues/896)) ([955390e](https://github.com/release-argus/Argus/commit/955390ea48f966f2f59898d9bbf244c38fb842d4))
* **lv-github:** gate /tags fallback on use_prerelease/regex_content ([#892](https://github.com/release-argus/Argus/issues/892)) ([2d8f1f9](https://github.com/release-argus/Argus/commit/2d8f1f961bd334b7b5894745d358b50884299bdf))
* **lv-url:** keep url lookup headers across edits ([4e21b99](https://github.com/release-argus/Argus/commit/4e21b9983b86df46b8c0f29bff5209457d89bfed))
* **ui:** include 'old_index' on webhook edits for secret refs ([#887](https://github.com/release-argus/Argus/issues/887)) ([10738c7](https://github.com/release-argus/Argus/commit/10738c7ba9835e81c939353a6fd5448ec66030ae))
* **ui:** keep in-progress reorder when server order changes ([6be5184](https://github.com/release-argus/Argus/commit/6be5184c226addf8c1a74ea5b4a3e2bb18904938))
* **ui:** render FieldSet as a div to fix nested subgrid sizing ([148c82c](https://github.com/release-argus/Argus/commit/148c82cc4310fe7137aeae6b7c4a16a02a92ba2d))

## [0.29.4](https://github.com/release-argus/Argus/compare/0.29.3...0.29.4) (2026-03-31)


### Bug Fixes

* **metrics:** stop updates_available going negative  ([#840](https://github.com/release-argus/Argus/issues/840)) ([cb9333e](https://github.com/release-argus/Argus/commit/cb9333e295d1a69f47959e88ba2a3880779475fc))

## [0.29.3](https://github.com/release-argus/Argus/compare/0.29.2...0.29.3) (2026-01-28)


### Bug Fixes

* increase response body limit from 10 MiB to 50 MiB in queries ([#814](https://github.com/release-argus/Argus/issues/814)) ([7dc5afc](https://github.com/release-argus/Argus/commit/7dc5afc0f429004b3bb038b57abfb023f3081d72))

## [0.29.2](https://github.com/release-argus/Argus/compare/0.29.1...0.29.2) (2026-01-12)


### Bug Fixes

* **command:** use candidate version in `require.command` templates ([#796](https://github.com/release-argus/Argus/issues/796)) ([1e25ecf](https://github.com/release-argus/Argus/commit/1e25ecf2021228108e19a81fe1063d9e58868e9b))
* **ui:** ignore `<secret>` placeholder in string length validation ([#797](https://github.com/release-argus/Argus/issues/797)) ([4030861](https://github.com/release-argus/Argus/commit/403086142f8e4294cc290bfa05622d9b63d91388))

## [0.29.1](https://github.com/release-argus/Argus/compare/0.29.0...0.29.1) (2026-01-06)


### Bug Fixes

* **config:** prevent panic on deeply nested config options ([#783](https://github.com/release-argus/Argus/issues/783)) ([1df1adc](https://github.com/release-argus/Argus/commit/1df1adc461c3c192199fa904d9015075b1921aac))

## [0.29.0](https://github.com/release-argus/Argus/compare/0.28.3...0.29.0) (2025-12-28)


### Features

* **api:** extend counts endpoint with active/inactive counts and update_details ([#775](https://github.com/release-argus/Argus/issues/775)) ([7c11de5](https://github.com/release-argus/Argus/commit/7c11de50c2a83313ff5cb1113740935d6c67fb29))
* **core:** add context-based graceful shutdown on interrupt signals ([#766](https://github.com/release-argus/Argus/issues/766)) ([a6ee5a6](https://github.com/release-argus/Argus/commit/a6ee5a68791fd7dfe3aa03edd44b58fa50b49fe4))
* **latest-version:** url, support for `headers` ([#772](https://github.com/release-argus/Argus/issues/772)) ([664f24e](https://github.com/release-argus/Argus/commit/664f24e7028387703d76243676b797e6c3c153fd))
* **notify:** slack, add threadts support ([#722](https://github.com/release-argus/Argus/issues/722)) ([edd3ad8](https://github.com/release-argus/Argus/commit/edd3ad8ee46615967a51734c595ebe1c08349268))


### Bug Fixes

* **ui:** prevent duplicate query params in refresh URL ([#771](https://github.com/release-argus/Argus/issues/771)) ([6d7d7c3](https://github.com/release-argus/Argus/commit/6d7d7c36b2dd41f723f63aaf632ff875783169ac))

## [0.28.3](https://github.com/release-argus/Argus/compare/0.28.2...0.28.3) (2025-12-19)


### Bug Fixes

* **ui:** missing conversions of boolean to string in outgoing notify schemas ([#758](https://github.com/release-argus/Argus/issues/758)) ([f47f716](https://github.com/release-argus/Argus/commit/f47f716f79c29749009e41c01f696a21cb2bbcdd))

## [0.28.2](https://github.com/release-argus/Argus/compare/0.28.1...0.28.2) (2025-12-16)


### Bug Fixes

* **notify:** use `disabletls` instead of `disabletlsverification` for ntfy ([#750](https://github.com/release-argus/Argus/issues/750)) ([586965e](https://github.com/release-argus/Argus/commit/586965e59ad6f22e278c8ebdfce5ca0722d457ce))
* **ui:** missing boolean to string conv in outgoing notify schemas ([#752](https://github.com/release-argus/Argus/issues/752)) ([5cfe8b7](https://github.com/release-argus/Argus/commit/5cfe8b7d2f34a89ba6e386b7fd4da8556c68d09c))

## [0.28.1](https://github.com/release-argus/Argus/compare/0.28.0...0.28.1) (2025-12-14)


### Bug Fixes

* **ui:** carry old data to renamed service and replace order array ([#725](https://github.com/release-argus/Argus/issues/725)) ([4ee6e5c](https://github.com/release-argus/Argus/commit/4ee6e5ce25b15f5bb27b089807a64f93c0104f10))
* **ui:** show error toast instead of resetting order on failed save ([#727](https://github.com/release-argus/Argus/issues/727)) ([556abb8](https://github.com/release-argus/Argus/commit/556abb8ad01ae991fe7a4f5a655fa3976908e4bc))

## [0.28.0](https://github.com/release-argus/Argus/compare/0.27.0...0.28.0) (2025-12-13)


### Features

* **notify:** migrate from containrrr/shoutrrr to nicholas-fedor/shoutrrr ([#718](https://github.com/release-argus/Argus/issues/718)) ([7b7aaf6](https://github.com/release-argus/Argus/commit/7b7aaf6b536982c1c45e8be7459ceeed0c480fff))


### Bug Fixes

* **healthcheck:** clone default transport to avoid nil pointer deref ([#707](https://github.com/release-argus/Argus/issues/707)) ([5b6ff38](https://github.com/release-argus/Argus/commit/5b6ff3865e94edd02804529861f75653abd80342))
* **notify:** restore support for raw shoutrrr config ([#719](https://github.com/release-argus/Argus/issues/719)) ([d752a50](https://github.com/release-argus/Argus/commit/d752a508edf242b17ca01438a37d5f932471b5cc))
* **ui:** always convert notify fields to strings ([#712](https://github.com/release-argus/Argus/issues/712)) ([383c379](https://github.com/release-argus/Argus/commit/383c3793723b63e80fb6a843cacb856b163c63b4))
* **ui:** support notify.&lt;type&gt; with no explicit type field ([#704](https://github.com/release-argus/Argus/issues/704)) ([6f60f3a](https://github.com/release-argus/Argus/commit/6f60f3aa868e6ec05ee6af29b1eafde0c0129839))

## [0.27.0](https://github.com/release-argus/Argus/compare/0.26.3...0.27.0) (2025-12-09)


### Features

* **cli:** add environment variable hints to '-h' help output ([#695](https://github.com/release-argus/Argus/issues/695)) ([270d151](https://github.com/release-argus/Argus/commit/270d151e01fe2e8cb325801115204e5dff013670))
* **latest-version:** url, sort versions when semantic_versioning enabled ([#693](https://github.com/release-argus/Argus/issues/693)) ([cf82aa0](https://github.com/release-argus/Argus/commit/cf82aa0c893617bdc11c1fe0dba1c44481c23089))
* **templating:** add support for 'tags' array ([#700](https://github.com/release-argus/Argus/issues/700)) ([8083828](https://github.com/release-argus/Argus/commit/80838283a8f09743435138911bbc6fd2ad92661b))
* **ui:** migrate frontend from Bootstrap to shadcn + new features ([#690](https://github.com/release-argus/Argus/issues/690)) ([8ba9428](https://github.com/release-argus/Argus/commit/8ba9428b1acf9abe6320e349c8478b5ab6ec3c9b))
  *  Adds inclusive/exclusive tag filtering ([#452](https://github.com/release-argus/Argus/issues/452))
  *  Adds list defaults support to service create/edit (e.g. notify/webhook - services start with the defaults, and when all are removed, it resets to the default
  *  Adds border/bg to service being moved
* **ui:** table view ([#697](https://github.com/release-argus/Argus/issues/697)) ([4778c27](https://github.com/release-argus/Argus/commit/4778c2734e142388d78b9c31bc3291357fc7983b))


### Bug Fixes

* **latest-version,deployed-version,webhook:** respect proxy env vars in requests ([#699](https://github.com/release-argus/Argus/issues/699)) ([f5e1e14](https://github.com/release-argus/Argus/commit/f5e1e148c27476efbbc279faa6766292166291ce))
* **ui:** use route-prefix in api requests ([#694](https://github.com/release-argus/Argus/issues/694)) ([4a3669a](https://github.com/release-argus/Argus/commit/4a3669a2400ecaa1ce4f0b97817cd626db3fd808))

## [0.26.3](https://github.com/release-argus/Argus/compare/0.26.2...0.26.3) (2025-05-29)


### Bug Fixes

* **ui:** avoid errors cyclic crash and move version fetch error to state ([#590](https://github.com/release-argus/Argus/issues/590)) ([fff0c65](https://github.com/release-argus/Argus/commit/fff0c65bc2b25813b13a3b25492847993fd83209))

## [0.26.2](https://github.com/release-argus/Argus/compare/0.26.1...0.26.2) (2025-05-16)


### Bug Fixes

* **notify:** evaluate environment variables in params ([#580](https://github.com/release-argus/Argus/issues/580)) ([82af40a](https://github.com/release-argus/Argus/commit/82af40a18360a1ff05cdfa60606105be0d87e273))

## [0.26.1](https://github.com/release-argus/Argus/compare/0.26.0...v0.26.1) (2025-05-15)


### Bug Fixes

* **ui:** show error on first version refresh failure ([2e0479f](https://github.com/release-argus/Argus/commit/2e0479ff75fc4b86896bd1c1cd49354a5dba5c3c))
* **web:** default `Name` to `ID` when creating or editing a service ([58d1284](https://github.com/release-argus/Argus/commit/58d1284cd98713e9dcf28803fe5ce340430574ee))

## [0.26.0](https://github.com/release-argus/Argus/compare/0.25.0...0.26.0) (2025-05-10)


### Features

* **latest-version:** add pagination to GitHub release fetching ([03726ad](https://github.com/release-argus/Argus/commit/03726adf9af72c9668ab615471895c776d5ce794))


### Bug Fixes

* **version-refresh:** clear version errors after fetch ([e968847](https://github.com/release-argus/Argus/commit/e96884764e1cbdab9f41f049efaa5b33220a7b66))
* **version-refresh:** omit version from query keys ([ec8b3b2](https://github.com/release-argus/Argus/commit/ec8b3b2f2807029c0cb970eea4c2639d4a5b8d0e))

## [0.25.0](https://github.com/release-argus/Argus/compare/0.24.0...0.25.0) (2025-04-30)


### Features

* **config:** load environment variables from a `.env` file ([3006932](https://github.com/release-argus/Argus/commit/300693285a4b2ae7defde15fedda9c09655c88d3))
* **service:** cache ServiceInfo on Status for faster lookups ([ad5540a](https://github.com/release-argus/Argus/commit/ad5540a6272612f3eee7e24b968a347b5dc787b1))


### Bug Fixes

* **ui:** adjust padding logic for full-width columns ([ccab296](https://github.com/release-argus/Argus/commit/ccab2960e5f394b159353b2612ee46dddf092450))
* **ui:** adjust position padding on RegEx url_commands in service edit ([56c2a84](https://github.com/release-argus/Argus/commit/56c2a84b012f86f711c47b18db2cdc452c7e390e))
* **ui:** re-add error display for version fetch in VersionWithRefresh ([4a2fe33](https://github.com/release-argus/Argus/commit/4a2fe3319e4e3efe0009ea2468dbbe57bb025e54))

## [0.24.0](https://github.com/release-argus/Argus/compare/0.23.0...0.24.0) (2025-04-08)


### Features

* **ui:** move toolbar args to query params and parse templates with api ([a4e2e87](https://github.com/release-argus/Argus/commit/a4e2e87f6255814a7171bd95888f48b6b4d5334e))
* **ui:** re-arrange services ([faa7fc0](https://github.com/release-argus/Argus/commit/faa7fc0fe75aba7e92e0ddc455cd1b218264d0d4))

## [0.23.0](https://github.com/release-argus/Argus/compare/0.22.0...0.23.0) (2025-03-09)


### Features

* **ui:** add links to icon_url/web_url and visible lv/dv links on focus ([49a5b02](https://github.com/release-argus/Argus/commit/49a5b027c05016095a323404e7d725086d436431))


### Bug Fixes

* **ui:** improve deployed_version `manual` type input handling ([704c2cf](https://github.com/release-argus/Argus/commit/704c2cfcc450be606e1cf28fb6288dd41f810d89))

## [0.22.0](https://github.com/release-argus/Argus/compare/0.21.0...0.22.0) (2025-03-08)


### Features

* **deployed-version:** `target_header` to get version from resp header ([b99363f](https://github.com/release-argus/Argus/commit/b99363f1fd8ad94578ce58fc5a1dd66c1ced4e2f))
* **deployed-version:** add `manual` type ([3f402f6](https://github.com/release-argus/Argus/commit/3f402f62c87a60f8c8596f8bab277cb9121f1376))
* **ui:** disable search functionality for small select components ([1b9cc5a](https://github.com/release-argus/Argus/commit/1b9cc5a60449f6e2fb72a870904ee0c3c1f78589))


### Bug Fixes

* **ui:** only send deployed_version type with other values ([92d9c16](https://github.com/release-argus/Argus/commit/92d9c16b25e16c4e0570a799f39424112aeadbc9)), closes [#539](https://github.com/release-argus/Argus/issues/539)

### [0.21.0](https://github.com/release-argus/Argus/compare/0.20.0...0.21.0) (2025-02-08)


### Features

* **ui:** add arias to components for improved accessibility ([5f62563](https://github.com/release-argus/Argus/commit/5f6256341fa6be8dd1b0ac43f07687281ea7616c))


### Bug Fixes

* **log:** initialise before first use ([#529](https://github.com/release-argus/Argus/issues/529)) ([87d2fcb](https://github.com/release-argus/Argus/commit/87d2fcb0cffb85e4bc7d0203a1dbed59b68de14e)), closes [#528](https://github.com/release-argus/Argus/issues/528)
* **ui:** always give type on new service version refresh ([7f90e17](https://github.com/release-argus/Argus/commit/7f90e178718e83b8854e1896faeb94683a650569)), closes [#524](https://github.com/release-argus/Argus/issues/524)
* **ui:** improve version conversion logic for service edit ([3f15f89](https://github.com/release-argus/Argus/commit/3f15f89b697349a4a5341b2680e5aae8324d2868))

## [0.20.0](https://github.com/release-argus/Argus/compare/0.19.4...0.20.0) (2025-01-26)


### Features

* **ui:** service tags ([9a81e62](https://github.com/release-argus/Argus/commit/9a81e6213421f2d8ef10c4e1bd6e35df71b90632))


### Bug Fixes

* **ui:** ensure boolean options are always processed with strToBool ([dd13797](https://github.com/release-argus/Argus/commit/dd137978d9abe39373d191139ab87afb49df654a)), closes [#517](https://github.com/release-argus/Argus/issues/517)

### [0.19.4](https://github.com/release-argus/Argus/compare/0.19.3...0.19.4) (2025-01-18)


### Bug Fixes

* **docker:** remove hardcoded USER to restore custom UID/GID support ([#520](https://github.com/release-argus/Argus/issues/520)) ([799a5a6](https://github.com/release-argus/Argus/commit/799a5a60f04dd6d29119076e668e100bd54737e6))

### [0.19.3](https://github.com/release-argus/Argus/compare/0.19.2...0.19.3) (2025-01-15)


### Bug Fixes

* **ui:** handle null oldObj in deepDiff to prevent refresh failure ([#515](https://github.com/release-argus/Argus/issues/515)) ([757c716](https://github.com/release-argus/Argus/commit/757c716c8aaac3e75812e11a12346223f9995842))
* **ui:** have VersionWithRefresh depend on original data ([#516](https://github.com/release-argus/Argus/issues/516)) ([7d16750](https://github.com/release-argus/Argus/commit/7d1675010a33f277c8148a8ec1147ab066a0afbf))

### [0.19.2](https://github.com/release-argus/Argus/compare/0.19.1...0.19.2) (2025-01-14)


### Bug Fixes

* **notify:** support 'fromName' in SMTP messages ([#513](https://github.com/release-argus/Argus/issues/513)) ([e47c332](https://github.com/release-argus/Argus/commit/e47c332de69968cf3826bd5440d57c17c64c06ff))

### [0.19.1](https://github.com/release-argus/Argus/compare/0.18.0...0.19.1) (2025-01-14)


### Bug Fixes

* **config:** ignore comments when extracting order ([c3d0eed](https://github.com/release-argus/Argus/commit/c3d0eed71572a600d94cc3259b9aa20827587aee))

## [0.19.0](https://github.com/release-argus/Argus/compare/0.18.0...0.19.0) (2025-01-13)


### Features

* **api:** add `/api/v1/counts` endpoint - app stats ([8364209](https://github.com/release-argus/Argus/commit/836420996d5e906bde612b7eabedde28e426a708)), closes [#436](https://github.com/release-argus/Argus/issues/436)
    * service_count
    * updates_available
    * updates_skipped (still counts as available)
* **approvals:** add keyboard shortcuts for search and clear actions ([9336dfb](https://github.com/release-argus/Argus/commit/9336dfbd833c554b934c1576d917ca01d7c4ce85))
    * `/` to focus on the service filter bar.
    * `esc` whilst focused on that search bar to clear it and blur it.


### Bug Fixes

* **config:** handle commented out services ([#455](https://github.com/release-argus/Argus/issues/455)) ([d1b9e8c](https://github.com/release-argus/Argus/commit/d1b9e8cf27591407fc6bf595f50d13eb8ccec3ae))
* **deployed-version:** null semVer default comp ([70c0625](https://github.com/release-argus/Argus/commit/70c062522917f865b3ae04ec5bbdebf339ef8ba0))
* **docker:** add OCI header for GHCR ([#503](https://github.com/release-argus/Argus/issues/503)) ([94bc9db](https://github.com/release-argus/Argus/commit/94bc9dbc5c98868d3129b05e0b9c768ba128e177))
* **web:** ntfy, default fieldValues for actions ([#456](https://github.com/release-argus/Argus/issues/456)) ([280ebc1](https://github.com/release-argus/Argus/commit/280ebc17731b1db636723586b44cb49392a5c253))
* **web:** render icon/icon_link_to/web_url changes from websocket ([78a5656](https://github.com/release-argus/Argus/commit/78a5656ea7a90398e4083105b9b82a87ac6d74fe))

## [0.18.0](https://github.com/release-argus/Argus/compare/0.17.4...0.18.0) (2024-05-07)


### Features

* **deployed-version:** support for POST requests ([#398](https://github.com/release-argus/Argus/issues/398)) ([9504d7d](https://github.com/release-argus/Argus/commit/9504d7de5fd1429ed86b805dc9c9e3de299766af)), closes [#397](https://github.com/release-argus/Argus/issues/397)


### Bug Fixes

* **edit:** properly remove notify defaults that aren't overridden ([a49939d](https://github.com/release-argus/Argus/commit/a49939d52a64d8da50255e524a11290664fe80cf))

### [0.17.4](https://github.com/release-argus/Argus/compare/0.17.3...0.17.4) (2024-04-27)


### Bug Fixes

* **docker:** don't fail startup if chown fails ([80f2e61](https://github.com/release-argus/Argus/commit/80f2e61fa1526943884da76a9d28e742b8a3351e)), closes [#106](https://github.com/release-argus/Argus/issues/106)

### [0.17.3](https://github.com/release-argus/Argus/compare/0.17.0...0.17.3) (2024-04-23)


### Features

* **docker:** add curl ([#394](https://github.com/release-argus/Argus/issues/394)) ([1bc9041](https://github.com/release-argus/Argus/commit/1bc9041e4c7634468d39549b7e857a17e185de70))


### Bug Fixes

* **config,web:** disabled routes weren't taking into account `route_prefix` ([79213ca](https://github.com/release-argus/Argus/commit/79213ca322473a5c49cd058d0effc4044e71331c))
* **web:** show link for `deployed_version.url` ([bcbd835](https://github.com/release-argus/Argus/commit/bcbd835d0bd94e9323cff728337bca307192964d))

### [0.17.2](https://github.com/release-argus/Argus/compare/0.17.0...0.17.2) (2024-04-15)


### Bug Fixes

* **web:** show link for `deployed_version.url` ([bcbd835](https://github.com/release-argus/Argus/commit/bcbd835d0bd94e9323cff728337bca307192964d))

### [0.17.1](https://github.com/release-argus/Argus/compare/0.17.0...0.17.1) (2024-04-15)


### Bug Fixes

* **config,web:** disabled routes weren't taking into account `route_prefix` ([79213ca](https://github.com/release-argus/Argus/commit/79213ca322473a5c49cd058d0effc4044e71331c))

## [0.17.0](https://github.com/release-argus/Argus/compare/0.16.0...0.17.0) (2024-04-15)


### Features

* **config,web:** option to disable routes ([#384](https://github.com/release-argus/Argus/issues/384)) ([c2d1fdc](https://github.com/release-argus/Argus/commit/c2d1fdcaa7a8eda44f6b5d333ce5a3c83adda6d6))
    * `settings.web.disabled_routes: []`
* **web:** 'test notify' button on create/edit ([#379](https://github.com/release-argus/Argus/issues/379)) ([29a5fe0](https://github.com/release-argus/Argus/commit/29a5fe0e2dc97a6a8ff2bec9c6713f01b64cb1e1))
* **web:** clickable links for latest/deployed version url ([#385](https://github.com/release-argus/Argus/issues/385)) ([18ae353](https://github.com/release-argus/Argus/commit/18ae3533cdf67dc201907b4ad6cbdf99c1c6a0d3))

## [0.16.0](https://github.com/release-argus/Argus/compare/0.15.2...0.16.0) (2024-02-24)

New mascot! Thanks [@rexapex](https://github.com/rexapex)

### Features

* **config:** hash `web.basic_auth.(username|password)` locally ([#358](https://github.com/release-argus/Argus/issues/358)) ([1ed247b](https://github.com/release-argus/Argus/commit/1ed247be35ffc173a280abcb6526905da32eadc9))
* **config:** more env var support ([#367](https://github.com/release-argus/Argus/issues/367)) ([87d63d6](https://github.com/release-argus/Argus/commit/87d63d680bc4c5815452d479a0fe3dcd6ae2ab04))
* **config:** support env vars in some config vars ([#365](https://github.com/release-argus/Argus/pull/365)) ([c5d5532](https://github.com/release-argus/Argus/commit/c5d5532e2ed17ea59ab49b6e5195c1caa096c34e))
* **web:** custom favicon support ([#355](https://github.com/release-argus/Argus/pull/355)) ([007db66](https://github.com/release-argus/Argus/commit/007db662f31723aa6c31bf2db8f661f2258ef85e))

### [0.15.2](https://github.com/release-argus/Argus/compare/0.15.1...0.15.2) (2024-01-17)


### Bug Fixes

* **latest-version:** double check new releases ([9e319dd](https://github.com/release-argus/Argus/commit/9e319dd554166e4ffa847ae3784278de39610f8f))

### [0.15.1](https://github.com/release-argus/Argus/compare/0.15.0...0.15.1) (2024-01-13)


### Bug Fixes

* **web:** formcheck width on non-webkit browsers ([cf1d681](https://github.com/release-argus/Argus/commit/cf1d68153640dceafa8ece42b8f55a3a223ce2d2))

## [0.15.0](https://github.com/release-argus/Argus/compare/0.14.0...0.15.0) (2024-01-09)


### Features

* **deployed-version:** regex templating ([#347](https://github.com/release-argus/Argus/issues/347)) ([249379b](https://github.com/release-argus/Argus/commit/249379bbe250f88e2d69cf885c4926af26ed191a))

## [0.14.0](https://github.com/release-argus/Argus/compare/0.13.3...0.14.0) (2024-01-06)


### Features

* **latest-version:** regex templating ([1d374a0](https://github.com/release-argus/Argus/commit/1d374a01f920224d9cc22c2c5a8465d1a552d824))

### [0.13.3](https://github.com/release-argus/Argus/compare/0.13.2...0.13.3) (2023-09-12)


### Features

* **notify:** shoutrrr 'generic' webhook ([b01ada0](https://github.com/release-argus/Argus/commit/b01ada0a9cb77591ee7ec8f2f0f20cc3c1983eb3)), closes [#271](https://github.com/release-argus/Argus/issues/271)


### Bug Fixes

* **deployed-version:** req 2xx for version queries ([#310](https://github.com/release-argus/Argus/issues/310)) ([c2c70fc](https://github.com/release-argus/Argus/commit/c2c70fc830394a58948a467160559fa2aa91aa53))

### [0.13.2](https://github.com/release-argus/Argus/compare/0.13.1...0.13.2) (2023-07-19)


### Bug Fixes

* **metrics:** `latest_version_is_deployed` was cleared on first query ([10ebd35](https://github.com/release-argus/Argus/commit/10ebd35bc4a1e5172805230653596686be77739d))
    * metrics are reset, but this one wasn't re-created in that reset

    * could also sometimes have metrics for inactive services

    * `*_version_query_result_last` metric wasn't deleted with the service

### [0.13.1](https://github.com/release-argus/Argus/compare/0.13.0...0.13.1) (2023-07-19)


### Features

* **deployed-version:** support arrays in json filter ([0e0bdb1](https://github.com/release-argus/Argus/commit/0e0bdb10ac1a44fb56f2ea0d2a31b9e96a5be62d)), closes [#292](https://github.com/release-argus/Argus/issues/292)
    * e.g. `foo[0].version`
* **metrics:** add `latest_version_is_deployed` ([104d50d](https://github.com/release-argus/Argus/commit/104d50d43a0625a802ad3f4c9fac16e8da942d1f)), closes [#293](https://github.com/release-argus/Argus/issues/293)
    * merged `ack_waiting` into this
    * 0=no, 1=yes, 2=approved, 3=skipped

## [0.13.0](https://github.com/release-argus/Argus/compare/0.12.1...0.13.0) (2023-07-11)


### Features

* **service:** add /tags fallback to github services ([207e610](https://github.com/release-argus/Argus/commit/207e610793b4660811b51760418a24ed36720052)), closes [#275](https://github.com/release-argus/Argus/issues/275)
* **service:** default service notify/command/webhook ([08eb05f](https://github.com/release-argus/Argus/commit/08eb05ff7ecc6ceb235704eb9943a3ea2294b929))
* **service:** support leading v in versions (e.g. v1.2.3) ([bdab68d](https://github.com/release-argus/Argus/commit/bdab68daa9f085ae3b3fd617bd6b10ae52aa7d0f))
* **web:** lv url-commands, add regex index field ([#274](https://github.com/release-argus/Argus/issues/274)) ([7def08c](https://github.com/release-argus/Argus/commit/7def08c65be748fab603506e8d7e83cf1be1dab8))


### Bug Fixes

* **db:** switch to text for versions to keep trailing 0's ([7289ce9](https://github.com/release-argus/Argus/commit/7289ce9f5cb1aae0d658d2ec5c69b77f52daa4fe))
* **notify:** missing defaults for shoutrrr type ([4bdbf17](https://github.com/release-argus/Argus/commit/4bdbf172f220fb3706a9aaed66d89d2b46b94501))
* **web:** allow skip when command/webhook blocked by delay ([4436d38](https://github.com/release-argus/Argus/commit/4436d3828f1f4e89456ccea97a41b485bd9f1efb))
* **web:** compare previous `semantic_version` state in version refreshes ([3414a24](https://github.com/release-argus/Argus/commit/3414a2432487834c7bc1629448d182b665138eb3)), closes [#279](https://github.com/release-argus/Argus/issues/279)

### [0.12.1](https://github.com/release-argus/Argus/compare/0.12.0...0.12.1) (2023-06-19)


### Bug Fixes

* **web:** use the semantic_versioning bool on query ([#270](https://github.com/release-argus/Argus/issues/270)) ([fd4e2ae](https://github.com/release-argus/Argus/commit/fd4e2ae13ac52fe97bf5afbb1be79ca6344ca819))

### [0.12.0](https://github.com/release-argus/Argus/compare/0.11.1...0.12.0) (2023-06-01)


### Features

* **config:** set defaults with env vars ([4eca113](https://github.com/release-argus/Argus/commit/4eca113157b907fc121c55e2800e41678a2aa33f))
    * anything under defaults, e.g. **ARGUS_SERVICE_LATEST_VERSION_ACCESS_TOKEN** for `defaults.service.latest_version.access_token` in the YAML
    * anything under settings, e.g. **ARGUS_DATA_DATABASE_FILE** for `settings.data.database_file` in the YAML
* **config:** settings from env vars ([ee4d6bf](https://github.com/release-argus/Argus/commit/ee4d6bfbff6a3846ff4ec1613b6b589a9743a3a4))
    * e.g. ARGUS_DATA_DATABASE_FILE="foo.db" for `settings.data.database_file`
* **shoutrrr:** 0.7 support - bark/ntfy ([0fc85a8](https://github.com/release-argus/Argus/commit/0fc85a86ac8e645c1b6e5acdd52a3b7415a1f392)), closes [#235](https://github.com/release-argus/Argus/issues/235)
* **web:** editable services ([#226](https://github.com/release-argus/Argus/issues/226)) ([b5a1b8a](https://github.com/release-argus/Argus/commit/b5a1b8afaf970881201802634e7238f362442c58))


### Bug Fixes

* **docker:** allow periods in image name ([#248](https://github.com/release-argus/Argus/issues/248)) ([502c6a9](https://github.com/release-argus/Argus/commit/502c6a96281ea4299dcfbd86b324da507472bfc3))

### [0.11.1](https://github.com/release-argus/Argus/compare/0.11.0...0.11.1) (2023-01-13)


### Bug Fixes

* **notify:** don't login to matrix to verify (could run into a rate-limit) ([#198](https://github.com/release-argus/Argus/issues/198)) ([a15437d](https://github.com/release-argus/Argus/commit/a15437d62434300a3cf03aefd67a5ee9eb63e68b))
* **notify:** get access_token `password`s working for matrix ([#196](https://github.com/release-argus/Argus/issues/196)) ([74282d1](https://github.com/release-argus/Argus/commit/74282d1bdf6f6b7fc8179d02abe8ba0c6bc6d43c))
* **notify:** handle `#`s in matrix `params.rooms` ([#197](https://github.com/release-argus/Argus/issues/197)) ([81a2a72](https://github.com/release-argus/Argus/commit/81a2a72dc2405096b846c91daf9d88162511fd87))

## [0.11.0](https://github.com/release-argus/Argus/compare/0.10.3...0.11.0) (2022-11-18)


### Features

* **docker:** add `/api/v1/healthcheck` endpoint and binary ([589287a](https://github.com/release-argus/Argus/commit/589287a1d4ac27ee4f1d4931af59327e0246fc41))
* **service:** github, conditional requests ([#176](https://github.com/release-argus/Argus/issues/176)) ([cccab2b](https://github.com/release-argus/Argus/commit/cccab2bdb3ca0b0bfc5446a816cb07357806746a))


### Bug Fixes

* **webhook:** use `custom_headers` from main/defaults ([#174](https://github.com/release-argus/Argus/issues/174)) ([0ba4124](https://github.com/release-argus/Argus/commit/0ba412420bed4922978483ca5016f7abd4f89e41))

### [0.10.3](https://github.com/release-argus/Argus/compare/0.10.2...0.10.3) (2022-09-15)


### Bug Fixes

* **service:** use `Connection` header on HTTP requests ([#156](https://github.com/release-argus/Argus/issues/156)) ([6f46976](https://github.com/release-argus/Argus/commit/6f46976a58fe3d0a776d241d52facd97c9b09338))

### [0.10.2](https://github.com/release-argus/Argus/compare/0.10.1...0.10.2) (2022-09-06)


### Bug Fixes

* **service:** close latest/deployed version http connections ([#154](https://github.com/release-argus/Argus/issues/154)) ([739c7d8](https://github.com/release-argus/Argus/commit/739c7d84078a494c655dc85f7d8584fce76d0737))

### [0.10.1](https://github.com/release-argus/Argus/compare/0.10.0...0.10.1) (2022-08-24)


### Bug Fixes

* **require:** use auth for hub/quay Docker lookups ([#147](https://github.com/release-argus/Argus/issues/147)) ([d032dfb](https://github.com/release-argus/Argus/commit/d032dfba72fb9ef1bc5f34861a775c8c95b0efd3))

## [0.10.0](https://github.com/release-argus/Argus/compare/0.9.0...0.10.0) (2022-08-21)


### Features

* **log:** print tags that don't match the regex ([1bdfee3](https://github.com/release-argus/Argus/commit/1bdfee3031d349d2244dfc5d11ab271056e140df))
* **require:** command to accept/reject versions ([#144](https://github.com/release-argus/Argus/issues/144)) ([799c9fc](https://github.com/release-argus/Argus/commit/799c9fc1986af1da8ae537a2837a5735f9d94293))
* **require:** docker tags ([#143](https://github.com/release-argus/Argus/issues/143)) ([b575030](https://github.com/release-argus/Argus/commit/b575030efc59ac62ff85d0fca753cbc1ec788a08))

## [0.9.0](https://github.com/release-argus/Argus/compare/0.8.2...0.9.0) (2022-08-10)


### Features

* **config:** style reformat ([#135](https://github.com/release-argus/Argus/issues/135)) ([5830e1a](https://github.com/release-argus/Argus/commit/5830e1ad5d829863fc30368b396ce4e671bfd278))
* **config:** use both converted and unconverted `active` vars ([#139](https://github.com/release-argus/Argus/issues/139)) ([c01b8a8](https://github.com/release-argus/Argus/commit/c01b8a8a334dca239e9a6ac97ceb5143c6014919))
* **web:** basic auth ([#140](https://github.com/release-argus/Argus/issues/140)) ([85fd943](https://github.com/release-argus/Argus/commit/85fd94338db158a648cf72f045ccb8dd72047bad))


### Bug Fixes

* **config:** start save handler with config load ([#137](https://github.com/release-argus/Argus/issues/137)) ([0a9d866](https://github.com/release-argus/Argus/commit/0a9d866cdf0c45e0f8b33cec4ccb65029b7d3825))
* **errors:** include service name in webhook/notify error messages ([#138](https://github.com/release-argus/Argus/issues/138)) ([a8e303f](https://github.com/release-argus/Argus/commit/a8e303f6613e4de377b802490759ef25690acedb))

### [0.8.2](https://github.com/release-argus/Argus/compare/0.8.1...0.8.2) (2022-07-30)


### Bug Fixes

* **db:** can't insert new rows with an `UPDATE` ([#133](https://github.com/release-argus/Argus/issues/133)) ([934a845](https://github.com/release-argus/Argus/commit/934a845c400f6d6ca44190ffdf949523c1167919))

### [0.8.1](https://github.com/release-argus/Argus/compare/0.8.0...0.8.1) (2022-07-22)


### Bug Fixes

* **db:** only convert if there are services to convert ([1f0938f](https://github.com/release-argus/Argus/commit/1f0938ff72cc67c3a40fa99c6f595ac533dc83f8))
* **ui:** skip wasn't working for services with no commands/webhooks ([#127](https://github.com/release-argus/Argus/issues/127)) ([43ce3bf](https://github.com/release-argus/Argus/commit/43ce3bf4705aa41567ba921a34bbe1518c2553e4))

## [0.8.0](https://github.com/release-argus/Argus/compare/0.7.0...0.8.0) (2022-07-16)


### Features

* **notify:** jinja templating on params ([#101](https://github.com/release-argus/Argus/issues/101)) ([b1bf54e](https://github.com/release-argus/Argus/commit/b1bf54e52ce3c04a8812ca003c80814c243aa3fc))
* sqlite db for state - `data/argus.db` ([#113](https://github.com/release-argus/Argus/issues/113)) ([4502c6d](https://github.com/release-argus/Argus/commit/4502c6d39c9f545e0a7190c378fc3505b51bbd03))
* **ui:** allow resending of webhooks to update deployed version ([#110](https://github.com/release-argus/Argus/issues/110)) ([862cc97](https://github.com/release-argus/Argus/commit/862cc9774f715a6f2575c571b8b640d40ad67e59))


### Bug Fixes

* **notify:** crashed with notify in service, but none in notify global ([66a19fc](https://github.com/release-argus/Argus/commit/66a19fc087b1c4cf8b5659d5ee2d46b86be8d9ba))

## [0.7.0](https://github.com/release-argus/Argus/compare/0.6.0...0.7.0) (2022-06-22)


### Features

* **command:** apply version var templating to args ([5bf93b7](https://github.com/release-argus/Argus/commit/5bf93b7930978a4c65fe6fb3aaf57f4b9f0b7d56))
* **config:** `active` var to disable a service ([#88](https://github.com/release-argus/Argus/issues/88)) ([af756f4](https://github.com/release-argus/Argus/commit/af756f458cfbe9f379a96e338376d20c1702976c))
* **config:** `comment` var for services ([#90](https://github.com/release-argus/Argus/issues/90)) ([a6b68eb](https://github.com/release-argus/Argus/commit/a6b68eb72495f8ff450feba1b9cb2f47fe1523db))
* **ui:** icons can be links - `icon_link_to` ([#92](https://github.com/release-argus/Argus/issues/92)) ([8c3a9af](https://github.com/release-argus/Argus/commit/8c3a9af5c38a8ea3ce16fdf1c62ab0a730a16359))
* **webhook:** add `gitlab` type ([#95](https://github.com/release-argus/Argus/issues/95)) ([5a8ab55](https://github.com/release-argus/Argus/commit/5a8ab551e672f08e6a82fdcbd3e0d3bc8f498c0d))
* **webhook:** apply version var templating to custom headers + url ([e31f51b](https://github.com/release-argus/Argus/commit/e31f51bc9877a40101e74c9cb930f2adf9be564d))


### Bug Fixes

* **https:** verify cert/key exist ([a24e194](https://github.com/release-argus/Argus/commit/a24e1948020cadcc888c33a739c2a896213902b0)), closes [/github.com/release-argus/Argus/issues/84#issuecomment-1150016743](https://github.com/release-argus/Argus/issues/84/#issuecomment-1150016743)

## [0.6.0](https://github.com/release-argus/Argus/compare/0.5.1...0.6.0) (2022-06-04)


### Features

* **webhook:** support for custom headers ([#83](https://github.com/release-argus/Argus/issues/83)) ([4cc0a14](https://github.com/release-argus/Argus/commit/4cc0a14cb3ecc441e803b565b82c092b76302c06))

### [0.5.1](https://github.com/release-argus/Argus/compare/0.5.0...0.5.1) (2022-06-02)


### Bug Fixes

* **skips:** only update `approved_version` if commands/webhooks are with a deployed_version lookup ([6972734](https://github.com/release-argus/Argus/commit/69727342f8e01c052a08c3a73a1b38216f99d83a)), closes [/github.com/release-argus/Argus/issues/62#issuecomment-1144963060](https://github.com/release-argus/Argus/issues/62/#issuecomment-1144963060)

## [0.5.0](https://github.com/release-argus/Argus/compare/0.4.1...0.5.0) (2022-06-02)


### Features

* combine `regex` with `regex_submatch` ([47f5e72](https://github.com/release-argus/Argus/commit/47f5e72012ba52a60d1ae17b01345bef91f20572))
* improve help on toolbar ([e15aed9](https://github.com/release-argus/Argus/commit/e15aed9516ea890cdbe964094d10f64c84a4fd91))
* notify wasn't passing params down ([fc7201a](https://github.com/release-argus/Argus/commit/fc7201a6a6e7aed3bce492080a437a2fe78ba64a))
* open external links in a new tab ([26df3b3](https://github.com/release-argus/Argus/commit/26df3b3cc8f7de1d2c1a2c7e23bf9aa56f511a33))
* support for running os commands as a new release action ([#70](https://github.com/release-argus/Argus/issues/70)) ([c6a9e75](https://github.com/release-argus/Argus/commit/c6a9e75a8f804ece5b0dff65b00d90710edd66fc))
* Support for Telegram and lots more ([#63](https://github.com/release-argus/Argus/issues/63)) ([f1b9960](https://github.com/release-argus/Argus/commit/f1b996026e7b6d9f2f2c6ea929df7a3c52e5b944))
    * Includes Discord/Gotify/Slack/Telegram and many more, see https://containrrr.dev/shoutrrr/v0.5/services/overview/
* **saving:** empty `service.notify.name`s were removed ([#76](https://github.com/release-argus/Argus/issues/76)) ([a2471b0](https://github.com/release-argus/Argus/commit/a2471b02a0db1ffe0b1e086f51c4d50656b8bff6))
* **ui:** can skip releases for a `deployed_service` without webhooks ([#73](https://github.com/release-argus/Argus/issues/73)) ([cf2a816](https://github.com/release-argus/Argus/commit/cf2a816d22b9daef75dbae464831a4e1040396b2))
* **webhooks:** add option to allow invalid https certs ([#74](https://github.com/release-argus/Argus/issues/74)) ([e390882](https://github.com/release-argus/Argus/commit/e390882c7a3706b23d80cfddcee31ddcf2322ca0))


### Bug Fixes

* allow negative split `index` ([ab61399](https://github.com/release-argus/Argus/commit/ab613995654a5bbc7d3d7855105c1195bf59aed4))
* check that `latest_version`s are newer than `deployed_version` (and !=) ([75aad65](https://github.com/release-argus/Argus/commit/75aad65c6fb14b771c144c01ae2640e53ec3a22e))
* [75aad65](https://github.com/release-argus/Argus/commit/75aad65c6fb14b771c144c01ae2640e53ec3a22e) was checking too early ([fb109d1](https://github.com/release-argus/Argus/commit/fb109d1e792299a9563588eef2c00d900fb9d88b))
* ensure used webhooks have a `type` on startup ([3eda486](https://github.com/release-argus/Argus/commit/3eda486d55e18ef6a8a3d02bd58d251587b12833)), closes [/github.com/release-argus/Argus/issues/71#issuecomment-1139456015](https://github.com/release-argus/Argus/issues/71/#issuecomment-1139456015)
* ordering struggled with empty newlines ([9a1b4a1](https://github.com/release-argus/Argus/commit/9a1b4a1a26fe02791e77df4962fc2dce058dcc4f))
* properly convert `regex_submatch` to `regex` ([2fa3942](https://github.com/release-argus/Argus/commit/2fa3942af6678876c273f3c50c52bec6f5b27ffe))
* rename `current_version` to `deployed_version` ([#64](https://github.com/release-argus/Argus/issues/64)) ([0b3b1d5](https://github.com/release-argus/Argus/commit/0b3b1d568cf334765322a488a22d3a41467ae2ff))
* save sometimes copied a random blank line ([76da7b2](https://github.com/release-argus/Argus/commit/76da7b21459c59ae7f8eac1a2c43a6e1ff166b07))
* **notify:** was missing `shoutrrr:` from the url ([2e269df](https://github.com/release-argus/Argus/commit/2e269df39beb03363155681e57ea0feaf1df2096))
* **notify:** was requiring `email` instead of `smtp`. will use `smtp` now ([369dad8](https://github.com/release-argus/Argus/commit/369dad80a11df79682136efe368f64f9d6acf6a8))

### [0.4.1](https://github.com/release-argus/Argus/compare/0.4.0...0.4.1) (2022-05-16)


### Bug Fixes

* require `index` var for `regex` url_command ([#35](https://github.com/release-argus/Argus/issues/35)) ([bda54f4](https://github.com/release-argus/Argus/commit/bda54f491c8ffa3c63df346145692b8953e08217))

## [0.4.0](https://github.com/release-argus/Argus/compare/0.3.2...0.4.0) (2022-05-14)


### Features

* rename to argus ([f45388a](https://github.com/release-argus/Argus/commit/f45388a8a75a21e3c7f95bd842727739df7771e9))

### [0.3.2](https://github.com/release-argus/Argus/compare/0.3.1...0.3.2) (2022-05-06)


### Bug Fixes

* text when update available for deployed_service ([#28](https://github.com/release-argus/Argus/issues/28)) ([2f7143b](https://github.com/release-argus/Argus/commit/2f7143b5ab7f9047268638ed1b91e24dec1e5dc3))

### 0.3.1 (2022-05-03)


### Bug Fixes

* **refactor:** switch `Service.Status.*` away from pointers ([b579759](https://github.com/release-argus/Argus/commit/b57975925ba1df44889b62cad1bd4ce7eaa9a165))

## 0.3.0 (2022-05-03)


### Features

* `/api/v1/version` ([#19](https://github.com/release-argus/Argus/issues/19)) ([acd33ba](https://github.com/release-argus/Argus/commit/acd33ba08a9c8d3c18c390cdf6d48bb57f3628e1))
* **github-action**: Docker builds - [DockerHub](https://hub.docker.com/r/releaseargus/argus), [GHCR](https://github.com/release-argus/Argus/pkgs/container/argus), [Quay](https://quay.io/repository/argus-io/argus) ([#20](https://github.com/release-argus/Argus/pull/20)) ([6cd458c](https://github.com/release-argus/Argus/commit/6cd458c36a44856c82daefff36781032673b6272))
* **release**: compress web files in github action builds ([3d396c0](https://github.com/release-argus/Argus/commit/3d396c0e75528c45ebf924f83a0fc26c7788d234))


### Bug Fixes

* omit some undefined vars from `config.yml` ([70d049d](https://github.com/release-argus/Argus/commit/70d049daa37247e4199f1e85d3c4b7e30b356454))

### [0.2.1](https://github.com/release-argus/Argus/compare/0.2.0...0.2.1) (2022-05-01)


### Bug Fixes

* **ui:** `manifest.json` icon srcs ([563d062](https://github.com/release-argus/Argus/commit/563d062f4196391bab37900f5b1ced420052c487))

## [0.2.0](https://github.com/release-argus/Argus/compare/0.1.3...0.2.0) (2022-05-01)


### Features

* **query:** semver check `deployed_version` ([594442d](https://github.com/release-argus/Argus/commit/594442d7e2a19ce1c8d6d791b68ced61c0dad7ed))
* **ui:** add icon to show if monitoring deployed service ([07eb53a](https://github.com/release-argus/Argus/commit/07eb53afe404d4cf2280bbe6fa108007b2bb7fb8))


### Bug Fixes

* **config:** don't require global defaults for notifiers/webhook ([4b9751f](https://github.com/release-argus/Argus/commit/4b9751f6c1d09d1dae5d7600c56f4a9b0df964bf))
* correct gotify/webhook invalid config prints ([105c342](https://github.com/release-argus/Argus/commit/105c3423bd7692fe55a28d35eebd30a933f26989))
* default `current_version` to `latest_version` if undefined ([50b0408](https://github.com/release-argus/Argus/commit/50b04088f93ba53ed04bdda5d0e6c2e7bdbfe468))

### [0.1.3](https://github.com/release-argus/Argus/compare/0.1.2...0.1.3) (2022-04-29)


### Bug Fixes

* **config:** switch `listen-address` to `listen-host` ([478ff0e](https://github.com/release-argus/Argus/commit/478ff0ead7260b5577df504f38c50fa01acc4d09))
    * (`listen_address` -> `listen_host` as well)

### [0.1.2](https://github.com/release-argus/Argus/compare/0.1.1...0.1.2) (2022-04-29)


### Bug Fixes

* `UpdateLatestApproved` - handle `nil` webhooks ([1e43e73](https://github.com/release-argus/Argus/commit/1e43e73b4b12aa59c526974a3537d7286e64c17e))

### [0.1.1](https://github.com/release-argus/Argus/compare/0.1.0...0.1.1) (2022-04-25)


### Bug Fixes

* **build:** add `package-lock.json` to version bumps ([617b9e2](https://github.com/release-argus/Argus/commit/617b9e2c3e95d263f4147cfb8a6746b7c616c9f3))
* **ui:** icons could overflow ([#17](https://github.com/release-argus/Argus/issues/17)) ([e3897f4](https://github.com/release-argus/Argus/commit/e3897f419a59395d5c292d0c4e34dfa83e641f11))

## [0.1.0](https://github.com/release-argus/Argus/compare/0.0.1...0.1.0) (2022-04-23)


### Features

* **query:** support for retrieving `current_version` from a deployed service ([#12](https://github.com/release-argus/Argus/issues/12)) ([3ebf785](https://github.com/release-argus/Argus/commit/3ebf785f28595d6a57c4f297155cc4c26d9fe94b))

## [0.0.1](https://github.com/release-argus/Argus/compare/0.0.0...0.0.1) (2022-04-23)


### Bug Fixes

* **query:** sort github tag_names when semver ([#11](https://github.com/release-argus/Argus/issues/11)) ([c350c90](https://github.com/release-argus/Argus/commit/c350c90ad67d4a69912671a59200ed610e8b7ab2))

## 0.0.0 (2022-04-21)


### Features

* **initial-release:** [Release-Notifier](https://github.com/JosephKav/Release-Notifier) with WebUI. Has support for Gotify/Slack/WebHooks on new software releases being found. ([f349ede](https://github.com/release-argus/Argus/commit/f349edee99ef54c0f4057abdfb0955b63ee7ce5b))
