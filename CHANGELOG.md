# Changelog

# [0.151.0](https://github.com/goliatone/go-admin/compare/v0.150.0...v0.151.0) - (2027-01-02)


## Migration Notes

### Access To CMS Content

Hosts with the CMS feature should read this before they upgrade.

**Set `Config.PreviewSecret`.** It has no default any more, because the old one was part of the published source and anybody could sign a preview link with it. Use a long random text, for example the output of `openssl rand -hex 32`, and give every instance of a host the same one.

- Without a secret, the host signs its links with a random one. They end with every restart, and other instances refuse them. The host logs a warning at start, and the doctor check `admin.cms.wiring` reports `cms.preview_secret.missing`.
- `admin-preview-secret-change-me` counts as no secret, also if a host has set it itself.
- Links that were signed with the old default stop working. Ask for new ones in the admin.

**Page tree and blocks.** `GET /admin/api/content-tree` and `GET /admin/api/content/:id/blocks` used to answer everybody. They now need a sign-in and the `View` permission of the panel that manages the content type. Without such a panel, the panel `content` decides, and without either the answer is 404. Panels with an editorial binding refuse both. Scripts that read these addresses have to sign in.

**Preview links.** `GET /admin/api/panels/:panel/:id/preview` only signs links for people with the panel's `View` permission, and only for entries that exist in that panel. Panels with an editorial binding issue no links.

**Saving.** `PUT /admin/api/panels/:panel/:id` answers 404 for an entry of another content type. Before, it changed the entry. With go-cms, panels also answer 404 instead of 500 for an entry that does not exist.

### Sensitive Values In The Admin

Forms, detail pages and the JSON routes of panels no longer contain the stored values of sensitive fields, such as passwords and tokens. They say that a value is stored, and a save keeps it unless somebody enters a new one.

- Set `Config.ShowSensitiveValues` to show the values as before.
- Scripts that read them from the JSON routes of panels need this setting. Scripts that write can leave the values out. The key `_hidden` in an answer is reserved and never stored.

### Sensitive Values In Public Answers

Values of fields that a content type, a block definition or a panel marks as sensitive are no longer part of answers that people can read without signing in:

- the public content API and its preview links,
- the JSON that websites return for `?format=json` or `Accept: application/json`,
- the GraphQL delivery services.

Filters and search of the public API do not find these values either. Templates of websites still get them and decide what they show.

- Update go-admin and quickstart together. An older quickstart still delivers the values in the JSON of websites.
- A frontend that reads such a value from a public answer needs a route of the host for it, or a field that is not sensitive.
- If the CMS does not know the content type of an entry, a public answer leaves out every key that nothing describes, except the path. Register the content type to deliver them.
- Where reading the public API needs a sign-in, `Config.ShowSensitiveValues` shows the values there as well. It never changes the JSON of websites and the GraphQL delivery services.
- The blocks address of the admin hides the values too, and names them in `_hidden`. `Config.ShowSensitiveValues` shows them there.

`docs/GUIDE_CRUD.md` describes which fields are sensitive.

### Rich Text And Emptied Fields In Content Forms

**Rich text.** Text fields with the widget `wysiwyg`, `rich-text` or `rich_text` open in the editor of go-formgen, in entries, objects, rows and blocks. Until now, forms showed only their label. A stored text that the editor would shorten, for example one with pictures or tables, opens as HTML.

- Remove scripts of your own that start the editor in these forms. They would open such a text in the editor all the same, and the first change would drop what the editor does not know.
- In blocks of the library, browsers now ask for a required rich text that is empty, as for any other required text.
- Forms of a host's own generator need the script `assets/dist/formgen/rich_text.js`. See `docs/GUIDE_FORMGEN.md`.

**Emptied fields.** A number, date, menu or relation has no value once somebody has emptied it. Until now it was sent as `""`, and go-cms refused the whole entry.

- Repositories and editorial bindings receive `null` for such a field of a stored entry. In a new entry, and inside objects, rows and blocks, the key is missing.
- An emptied JSON field stores `{}`. A sensitive number or menu that somebody removes inside an object, a row or a block is gone instead of `null`.

### JSON Editor

go-admin now builds on go-formgen v0.35.2. Its JSON editor keeps broken JSON, says what is probably wrong and does not send the form. Until now it sent the text without a word, and the next change in the editor replaced it with `{}`.

- Tests that compare the page source of a form find `&#10;` in place of the line breaks in text areas.

## <!-- 30 -->📝 Other

- Read the templates only once in two new page tests

The tests for stored secrets and for broken JSON draw many whole pages, and
each of them read all templates again. With the race detector, that took
minutes. ([d81020d](https://github.com/goliatone/go-admin/commit/d81020d6cbeeb2c99b15c42569bc1684f88f1b37))  - (goliatone)
- Give the race tests of a package twenty minutes

Go stops the tests of a package after ten minutes. With the race detector,
quickstart needs about eight on GitHub and more than ten on a busy computer.
GO_RACE_TIMEOUT sets another limit. ([eba1331](https://github.com/goliatone/go-admin/commit/eba13311894f9b88a9d95911e15841c3fa97af3d))  - (goliatone)
- Split five functions that had too many branches for the linter

The linter for the whole repository, which runs on every push to main,
refuses functions with more than 15 branches. Move a part of each into a
function of its own: for lists without rows, for the definitions of an entry
with secrets, for values that do not fit their field, for the entry of a
preview link, and for the form of an editorial panel. Nothing changes in what
they do. ([74a8445](https://github.com/goliatone/go-admin/commit/74a84457bdcf65947347d976a36f19437ff9a472))  - (goliatone)
- Use go-formgen v0.35.2 so the JSON editor refuses broken JSON

The JSON editor of v0.35.1 sent broken JSON without a word and replaced it with {} at the next change. Now it keeps the text, names the mistake and does not send the form. Text areas keep their lines, and menus find stored numbers.
The quickstart README named an exception for v0.35.1, which the modules no longer allow. ([c700540](https://github.com/goliatone/go-admin/commit/c7005403434b4ee9338eb468f55221a3bc54fa20))  - (goliatone)
- Open rich text in its editor and let emptied fields be saved

Rich text fields showed only their label. They open in the editor now, also in rows and blocks, and as HTML if the editor would lose parts of the text. An emptied number, date, menu or relation has no value instead of an empty text, which go-cms refuses, and repositories get null for it. ([6e778eb](https://github.com/goliatone/go-admin/commit/6e778ebcef5503fe2bcaf400e4755184f203ab34))  - (goliatone)
- Leave sensitive values out of public answers and the JSON of websites

The public content API, preview links, the GraphQL delivery services and ?format=json no longer contain values of sensitive fields, whatever Config.ShowSensitiveValues says, and filters do not find them. Templates of websites get the whole entry as before. ([5b06bd0](https://github.com/goliatone/go-admin/commit/5b06bd0857ac9de97696c6229993287e06345818))  - (goliatone)
- Repair Enter, dragging and typed numbers in the block editor

Enter in a field of a library block saves the entry instead of losing what was typed, blocks can be moved with the mouse by their header, and typed numbers are stored as numbers. Browsers now ask for required fields in library blocks, too. ([1cefbf6](https://github.com/goliatone/go-admin/commit/1cefbf6bf7efcb46d99efdae69b34297b8ede12d))  - (goliatone)
- Hide stored sensitive values by default and keep what a form does not show

Forms, detail pages and the JSON routes of panels no longer contain stored passwords, tokens and other sensitive values. Set Config.ShowSensitiveValues to show them as before. A save keeps hidden values, keys that no definition lists, line breaks, time zones and stored choices, also in rows and blocks. ([3d6a940](https://github.com/goliatone/go-admin/commit/3d6a9407742bdd95188cb7220fec8dd05dd171e0))  - (goliatone)
- Require sign-in and rights before CMS content is shown or saved

The page tree and the blocks of an entry need a sign-in and the View permission of the panel. Preview links need the same and an existing entry, and Config.PreviewSecret has no default any more, so set it in every host with the CMS feature. A save refuses an entry of another content type, and unknown entries are 404 with go-cms. ([340fd3f](https://github.com/goliatone/go-admin/commit/340fd3f496ec40bad0222028924a90d94597ffca))  - (goliatone)
- Refuse broken JSON in content forms instead of storing it as text

Answer with the form, the typed text and the name of the field. Leave broken text that is already stored alone, and check role metadata and preferences too. ([bf7b7f3](https://github.com/goliatone/go-admin/commit/bf7b7f3f4ce8a06fad25891c3a58e64d0581f49e))  - (goliatone)
- Keep the content of blocks when a content form is saved

Open lists with items.oneOf in the block editor, keep blocks that have no definition, and edit the lists inside a block as rows. A save dropped their content before. ([4e3630f](https://github.com/goliatone/go-admin/commit/4e3630f1a9fa923b6f11f1f641f2885f25ab6382))  - (goliatone)

# [0.150.0](https://github.com/goliatone/go-admin/compare/v0.149.3...v0.150.0) - (2027-01-01)


New minor release: v0.150.0

## <!-- 13 -->📦 Bumps

- Bump version: v0.150.0 ([0bfd7d4](https://github.com/goliatone/go-admin/commit/0bfd7d48125cae0d45a017d121084fce29dc97f0))  - (goliatone)

## <!-- 29 -->👷 CI/CD

- Use request-local panel labels throughout Quickstart content pages

Apply the request locale to list, detail, bulk action and edit views. Exercise language isolation and list round trips while maintaining compatibility with the previous root module. ([791bb6f](https://github.com/goliatone/go-admin/commit/791bb6fbb1390c49b50899ca4d6af240ed3f0cb4))  - (goliatone)
- Localize panel schemas without sharing labels across requests

Copy panel fields, filters and options before translation. Expose LocalizedPanelSchema for host pages and preserve explicit form titles. ([0be4565](https://github.com/goliatone/go-admin/commit/0be456587a33e6ef90cf72e9cd1838662fd83db5))  - (goliatone)

## <!-- 30 -->📝 Other

- Keep untouched block values typed when saving or moving blocks

Read JSON controls as structured values, retain the original types of unchanged controls, and initialize editors for newly added blocks. Include regression tests and rebuilt browser assets. ([a7931b5](https://github.com/goliatone/go-admin/commit/a7931b5061541a260ca95b5b7cc021eea2d1debc))  - (goliatone)
- Preserve stored JSON objects and lists through form rendering and saves

Prepare JSON values on a copy for whole-field editors, preserve sensitive-field handling, and restore structured values submitted through Quickstart text controls. Expose the generator option through the admin facade and document custom generator setup. ([fe1eea0](https://github.com/goliatone/go-admin/commit/fe1eea0610928ec582124c53675012251df2d7b5))  - (goliatone)
- Render field titles and untyped lists and preserve stored gallery values

Prepare form labels and list editors on a schema copy. Submit each stored picture separately and make the media library visible when opened. Cover the rendered forms and browser assets. ([0594191](https://github.com/goliatone/go-admin/commit/05941910c31a07674c116a206b6b07dc63aeccce))  - (goliatone)

# [0.149.3](https://github.com/goliatone/go-admin/compare/v0.149.2...v0.149.3) - (2026-12-31)


New patch release: v0.149.3

## <!-- 13 -->📦 Bumps

- Bump version: v0.149.3 ([6dd8f40](https://github.com/goliatone/go-admin/commit/6dd8f408afdaffeee3fbaf3d96d13b20e733b1bd))  - (goliatone)

## <!-- 29 -->👷 CI/CD

- Isolate dynamic panel schema fields before merging request metadata

Deep-copy nested properties before merging fields so concurrent calls to Panel.Schema cannot update the stored content type. Exercise parallel schema creation and decoration. ([e01a53f](https://github.com/goliatone/go-admin/commit/e01a53f4dd41251cb38e79926a6110091ce02f5e))  - (goliatone)

## <!-- 30 -->📝 Other

- Prevent concurrent writes when Quickstart normalizes content entry forms

Copy nested maps and arrays before stripping read-only keywords from content type and panel schemas. Verify that parallel requests preserve both sources and return normalized forms. ([5633752](https://github.com/goliatone/go-admin/commit/563375219ea4aea6b7799ab7059a037cd8b5e60d))  - (goliatone)

# [0.149.2](https://github.com/goliatone/go-admin/compare/v0.149.1...v0.149.2) - (2026-12-31)


New patch release: v0.149.2

## <!-- 13 -->📦 Bumps

- Bump version: v0.149.2 ([a57096a](https://github.com/goliatone/go-admin/commit/a57096a79b6ebb6ca1b62de07650d38516e49778))  - (goliatone)

## <!-- 26 -->🔄 Update

- Update ESLint and TypeScript ESLint to resolve minimatch advisories

Pin compatible lint tools and refresh the development lockfile so all consumers use the patched glob matcher. Keep lint rules and the reviewed baseline unchanged. ([da1c1f3](https://github.com/goliatone/go-admin/commit/da1c1f30688a792e7d6ec561818e02418643e859))  - (goliatone)

## <!-- 29 -->👷 CI/CD

- Regenerate the admin facade and check facade changes in productization CI ([b31adf5](https://github.com/goliatone/go-admin/commit/b31adf5156aaef77988e4444a736661a7296460c))  - (goliatone)

## <!-- 30 -->📝 Other

- Install checksum-verified git-cliff for release workflow tests ([5f95a59](https://github.com/goliatone/go-admin/commit/5f95a5914043812647f012a4676d70a1641d70da))  - (goliatone)

# [0.149.1](https://github.com/goliatone/go-admin/compare/v0.149.0...v0.149.1) - (2026-12-31)


New patch release: v0.149.1

## <!-- 1 -->🐛 Bug Fixes

- Bug fixes and optimizations ([4962208](https://github.com/goliatone/go-admin/commit/49622086cd4d3eacbf251ca36d55dc3d22ddfdf3))  - (goliatone)
- Optimize assets and queries ([a310e88](https://github.com/goliatone/go-admin/commit/a310e88b96979dfcd7da4ebd762da8379905c04f))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.149.1 ([5f9e647](https://github.com/goliatone/go-admin/commit/5f9e647a4e6b6b8ad63354e753a94cb73c109f68))  - (goliatone)

## <!-- 17 -->➖ Remove

- Remove unused feature flag error bindings and their ESLint exceptions

Keep load and update failure handling intact and regenerate the distributed client and source map. ([40ce3ac](https://github.com/goliatone/go-admin/commit/40ce3acf79baa7a9a6d480f8eb87fa6f75b874be))  - (goliatone)

## <!-- 26 -->🔄 Update

- Update Go dependencies to resolve reachable security advisories

Upgrade x/net and kin-openapi in all three modules. Pin patched gobwas/ws in Quickstart and examples, and OpenTelemetry trace in examples for the additional paths reported by govulncheck. ([780e6cf](https://github.com/goliatone/go-admin/commit/780e6cf58e32a06c13170afbcb9a2ff0fb027f2b))  - (goliatone)

## <!-- 29 -->👷 CI/CD

- Check Fiber hosting capabilities and verify stream and listener cleanup

Use context-aware networking and close test resources explicitly through drain, startup and permission checks. ([5dca261](https://github.com/goliatone/go-admin/commit/5dca261dd6537ff824592e00d5e54f76b92f3c98))  - (goliatone)

## <!-- 30 -->📝 Other

- Validate RPC fixture payloads and propagate shutdown failures

Check response shapes, preserve the public RPC field names, and verify startup error identity and response cleanup across the Quickstart transports and example CLI. ([e2c7a32](https://github.com/goliatone/go-admin/commit/e2c7a322b1b3ffb048e7398efdfa2adf5c2027af))  - (goliatone)
- Isolate editorial form parsing, update actions and redirect handling

Check schema and navigation value types, preserve locale and update intent rules, and extract the shell fixture’s website handler. ([7d990b2](https://github.com/goliatone/go-admin/commit/7d990b2495ed40f4c41efa142c02742e1245ba77))  - (goliatone)
- Confine Quickstart publishing attempts and protect ZIP downloads

Use one rooted directory for lock and receipt operations. Check cleanup errors, preserve the binary attachment headers and cover symlink escapes. Separate authorization, draft planning and preview validation. ([e038691](https://github.com/goliatone/go-admin/commit/e038691314820d7149283a2e6a14acf414f92c37))  - (goliatone)
- Split publisher validation and surface activation and seal cleanup errors

Separate ZIP member bounds, publication policy, link checks and activation history checks. Preserve the raw ZIP date for deterministic replay and verify cleanup in tests. ([ee654bb](https://github.com/goliatone/go-admin/commit/ee654bbb09431ddeaa3ce98fb017159e93536773))  - (goliatone)
- Separate admin RPC readiness checks and validate cached preference reads

Keep route and permission diagnostics independent, check dispatch payloads and preserve request-scoped cache failure handling. Verify the original camelCase inputs in typed RPC tests. ([d5a99ea](https://github.com/goliatone/go-admin/commit/d5a99ea0c5c33a056b8345203e8aeed00dd1400d))  - (goliatone)
- Confine site publisher file access and bound archive member sizes

Open files relative to the publisher directories, verify file identity before reading and check ZIP lengths before signed conversion. Propagate lock cleanup errors and test the allowed directory boundary. ([92d77a4](https://github.com/goliatone/go-admin/commit/92d77a4c24bbc8324fb5c5d1e39fad1bb6097f65))  - (goliatone)
- Bound locale form requests with the integration test timeout

Allow cold template rendering under load while keeping Fiber timeout failures and all locale assertions enabled. ([90f2749](https://github.com/goliatone/go-admin/commit/90f2749beded050c17536e88e7299ce9b908c8ca))  - (goliatone)
- Include the required Iconoir shell and loader in the release isolation fixture ([3f7e636](https://github.com/goliatone/go-admin/commit/3f7e636357e9c0215c11b49b85fc73b00653b644))  - (goliatone)
- Recheck tracked release inputs with the same status probe used at preflight

Report the captured paths on drift and distinguish status failures from edits. Keep the independent HEAD and index checks. ([e4cae7f](https://github.com/goliatone/go-admin/commit/e4cae7ff37fba44d716ac3abd959474ffb903b7c))  - (goliatone)
- Enforce feature flag permissions and isolate scoped overrides

Resolve parent and dotted keys independently, distinguish inherited values and surface storage failures. Bind editor writes to a verified scope and lock controls through updates. Include the rebuilt client and regression coverage. ([1b186c9](https://github.com/goliatone/go-admin/commit/1b186c947e92ea04f9223e7cb633376b28d3747a))  - (goliatone)
- Refresh console fixtures for deferred chart and icon loading ([6f9a16b](https://github.com/goliatone/go-admin/commit/6f9a16b4d8c3cd4fd3c9b50fff0d09e931785ab3))  - (goliatone)
- Show unavailable dashboard widgets when providers return no data ([b2e9005](https://github.com/goliatone/go-admin/commit/b2e90051c859525c2d398505c486a87673966d5f))  - (goliatone)
- Authorize dashboard reads, count scoped activity and load only layout preferences ([8336c67](https://github.com/goliatone/go-admin/commit/8336c67212a8634d47a32771c60773c0748336e1))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update release ([79e463b](https://github.com/goliatone/go-admin/commit/79e463b974dccaf4bf7f8b5f853f811100d3283c))  - (goliatone)
- Update deps ([cf77b85](https://github.com/goliatone/go-admin/commit/cf77b85533ab2ec9a3c0d286351af73a772997b5))  - (goliatone)

# [0.149.0](https://github.com/goliatone/go-admin/compare/v0.148.0...v0.149.0) - (2026-12-29)


New minor release: v0.149.0

## <!-- 1 -->🐛 Bug Fixes

- Use go-cms v0.63.0 for complete publishing inventories ([08a44f8](https://github.com/goliatone/go-admin/commit/08a44f84720ff19d8431ad74c6f321c191555a21))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.149.0 ([3f736ec](https://github.com/goliatone/go-admin/commit/3f736eca02490f9169834c624efd0a8ded029d57))  - (goliatone)

# [0.148.0](https://github.com/goliatone/go-admin/compare/v0.147.0...v0.148.0) - (2026-12-29)


New minor release: v0.148.0

## <!-- 1 -->🐛 Bug Fixes

- Deps replace ([3aba237](https://github.com/goliatone/go-admin/commit/3aba2373595b315fe9c2f14c3aa1bd6dfdab69c4))  - (goliatone)
- Remove replace ([6e0c3c2](https://github.com/goliatone/go-admin/commit/6e0c3c2ca92142a8177c0b760e084fa6f9a0b561))  - (goliatone)
- Site publishing ([e7cde96](https://github.com/goliatone/go-admin/commit/e7cde961c78cc475f2edbc18a6560fa4212ed178))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.148.0 ([fd5d0a4](https://github.com/goliatone/go-admin/commit/fd5d0a4fc7a36cd11d058d6f2fbb94a1bedd28dd))  - (goliatone)

## <!-- 16 -->➕ Add

- Go site module ([488a348](https://github.com/goliatone/go-admin/commit/488a348fba70c68aad4811a3bd1f8bfa0ee08bd7))  - (goliatone)

# [0.147.0](https://github.com/goliatone/go-admin/compare/v0.146.1...v0.147.0) - (2026-12-26)


New minor release: v0.147.0

## <!-- 1 -->🐛 Bug Fixes

- **examples:** Handle Fiber shutdown before serving without masking startup errors ([7f4a5a8](https://github.com/goliatone/go-admin/commit/7f4a5a80470eef8063018d6807b6e033d5c0399f))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.147.0 ([f64eda8](https://github.com/goliatone/go-admin/commit/f64eda897521d9549e88a3f7f3c65a9d863dabb8))  - (goliatone)

## <!-- 30 -->📝 Other

- PR [#7](https://github.com/goliatone/go-admin/pull/7): go-services to v0.15.3 ([ee111cb](https://github.com/goliatone/go-admin/commit/ee111cb95fb0354b58807718742032856f930f3c))  - (goliatone)

## <!-- 4 -->⚡ Performance

- Encode matrix variants directly and check creation permissions ([b3768ec](https://github.com/goliatone/go-admin/commit/b3768ecc15ec9d609b24c9541c5b2a30b9992d07))  - (goliatone)
- Reduce translation matrix and readiness allocations ([7e8994d](https://github.com/goliatone/go-admin/commit/7e8994dd4d0e39b244fa407c19f27187fcdea60a))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Align verified Bun and consumer module versions ([2018383](https://github.com/goliatone/go-admin/commit/2018383da3381fe90ddf442ef5998804b0498276))  - (goliatone)
- **test:** Update Playwright for Chromium on Ubuntu 26.04 ([5929243](https://github.com/goliatone/go-admin/commit/5929243c4469e95996d6a4308ddc05f8e1452082))  - (goliatone)
- **deps:** Refresh audited client dependencies within existing ranges ([3472020](https://github.com/goliatone/go-admin/commit/3472020d43f3545edf76db4f21b6f08c3edbe8d5))  - (goliatone)
- **deps:** Upgrade go-services to v0.15.3 ([848d3f5](https://github.com/goliatone/go-admin/commit/848d3f5503fa188bba458cdc82d52c57f8fe4d89))  - (goliatone)

# [0.146.1](https://github.com/goliatone/go-admin/compare/v0.146.0...v0.146.1) - (2026-12-09)


New patch release: v0.146.1

## <!-- 1 -->🐛 Bug Fixes

- **templateview:** Preserve shared context during concurrent renders ([b988770](https://github.com/goliatone/go-admin/commit/b9887704313a490b7665f8ea8ad291775565b1fd))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.146.1 ([b53c017](https://github.com/goliatone/go-admin/commit/b53c01704ea44edd9536287fd369b1e4f6fe460a))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update deps ([0741341](https://github.com/goliatone/go-admin/commit/074134196af1934e49defdb1023bd6bc3f8fa67f))  - (goliatone)

# [0.146.0](https://github.com/goliatone/go-admin/compare/v0.145.1...v0.146.0) - (2026-11-15)


Release v0.146.0

## <!-- 13 -->📦 Bumps

- Bump version: v0.146.0 ([c15bf5d](https://github.com/goliatone/go-admin/commit/c15bf5d5659a0fa9fbebf353bdfb95aa1706e6f9))  - (goliatone)

## <!-- 16 -->➕ Add

- Better error handling ([072c250](https://github.com/goliatone/go-admin/commit/072c250484ce8b72de5b19553ab5f3d22d3d1e43))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update docs ([198f4e0](https://github.com/goliatone/go-admin/commit/198f4e06e5f52e2c246b2258889e58fdda830062))  - (goliatone)

# [0.145.1](https://github.com/goliatone/go-admin/compare/v0.145.0...v0.145.1) - (2026-11-11)


New patch release: v0.145.1

## <!-- 13 -->📦 Bumps

- Bump version: v0.145.1 ([e1558e4](https://github.com/goliatone/go-admin/commit/e1558e44a25d1ef9fc1e7a287b7df12da887d940))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update deps ([ccc8bd4](https://github.com/goliatone/go-admin/commit/ccc8bd41ae5a12f7df50dde94b914b02d5ff1e33))  - (goliatone)

# [0.145.0](https://github.com/goliatone/go-admin/compare/v0.144.1...v0.145.0) - (2026-11-11)


New minor release: v0.145.0

## <!-- 1 -->🐛 Bug Fixes

- Remove temp link ([228fbe1](https://github.com/goliatone/go-admin/commit/228fbe1fa133c8cc897d820f89ec2891a0d31d22))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.145.0 ([0f942d8](https://github.com/goliatone/go-admin/commit/0f942d8eccafd5defa54f9613d29e320fbc06689))  - (goliatone)

## <!-- 16 -->➕ Add

- Rpc expose and router init ([94411e0](https://github.com/goliatone/go-admin/commit/94411e00585f933388b4d1aac8a9ebd5304ea849))  - (goliatone)

# [0.144.1](https://github.com/goliatone/go-admin/compare/v0.144.0...v0.144.1) - (2026-11-10)


New patch release: v0.144.1

## <!-- 1 -->🐛 Bug Fixes

- Dry run and nested RPC calls ([528361e](https://github.com/goliatone/go-admin/commit/528361e1c939c317b7c0259ef56281433e7000f7))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.144.1 ([2a13f2a](https://github.com/goliatone/go-admin/commit/2a13f2ad733b0ab3d19fb220210ac9cc97b171d2))  - (goliatone)

# [0.144.0](https://github.com/goliatone/go-admin/compare/v0.143.0...v0.144.0) - (2026-11-10)


New minor release: v0.144.0

## <!-- 13 -->📦 Bumps

- Bump version: v0.144.0 ([b419b08](https://github.com/goliatone/go-admin/commit/b419b0876cf766c8341b9cf888abdced54f1bd31))  - (goliatone)

## <!-- 16 -->➕ Add

- Rpc typed commands ([3ceec76](https://github.com/goliatone/go-admin/commit/3ceec767959d91ffbaad812ad913a95e87a97a72))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update deps ([0dcd187](https://github.com/goliatone/go-admin/commit/0dcd1870de6f42072579847a439933d52d86cb8d))  - (goliatone)

# [0.143.0](https://github.com/goliatone/go-admin/compare/v0.142.3...v0.143.0) - (2026-11-10)


New minor release: v0.143.0

## <!-- 1 -->🐛 Bug Fixes

- Eslint baseline ([e1f4103](https://github.com/goliatone/go-admin/commit/e1f4103d495f4838f77a13cf9ec99f9e2bf9f356))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.143.0 ([f766b05](https://github.com/goliatone/go-admin/commit/f766b058676a605fd2e2204f175c60df56c254da))  - (goliatone)

## <!-- 16 -->➕ Add

- Error mapping for RPC ([c47858b](https://github.com/goliatone/go-admin/commit/c47858b8f72a177f2022627541aa9a8c83ca7e56))  - (goliatone)

# [0.142.3](https://github.com/goliatone/go-admin/compare/v0.142.2...v0.142.3) - (2026-10-31)


New patch release: v0.142.3

## <!-- 1 -->🐛 Bug Fixes

- Example code ([2d31d20](https://github.com/goliatone/go-admin/commit/2d31d20b81e078dcc616092aab352a3c96ae9ed8))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.142.3 ([91099b7](https://github.com/goliatone/go-admin/commit/91099b78e55acd5be1bd63fd75abf764d5ad19f6))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update deps ([f866f3a](https://github.com/goliatone/go-admin/commit/f866f3afeddeb9ca939d769406534cd2f3e44661))  - (goliatone)
- Update CI/CD ([84f8965](https://github.com/goliatone/go-admin/commit/84f89654b3fac105d6910ebccba5abe4f3ea1798))  - (goliatone)

# [0.142.2](https://github.com/goliatone/go-admin/compare/v0.142.1...v0.142.2) - (2026-10-30)


New patch release: v0.142.2

## <!-- 13 -->📦 Bumps

- Bump version: v0.142.2 ([6c12d72](https://github.com/goliatone/go-admin/commit/6c12d72b1b403f837993b2a86251aae819367177))  - (goliatone)

## <!-- 16 -->➕ Add

- Activity ingest API ([03ee621](https://github.com/goliatone/go-admin/commit/03ee6217ebc8649839169931d82d52057f27f285))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Fix activity ingestion and tests ([902cd29](https://github.com/goliatone/go-admin/commit/902cd29cb7f6cef877466bada215e66e8624765e))  - (goliatone)
- Update deps ([a985ab5](https://github.com/goliatone/go-admin/commit/a985ab56cf3a2c835912e983723ffc80d4e549b5))  - (goliatone)
- Update docs ([e1eb796](https://github.com/goliatone/go-admin/commit/e1eb796c6ea7a09facce83b630f2b14ba5e812cb))  - (goliatone)

# [0.142.1](https://github.com/goliatone/go-admin/compare/v0.142.0...v0.142.1) - (2026-10-29)


New patch release: v0.142.1

## <!-- 1 -->🐛 Bug Fixes

- Code quality ([eea30e3](https://github.com/goliatone/go-admin/commit/eea30e3e544034818d4b73a4c27697c39955cf23))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.142.1 ([920e7b8](https://github.com/goliatone/go-admin/commit/920e7b893df443d13db8eb5c49bac086cdd34012))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Code quality ([689bbc0](https://github.com/goliatone/go-admin/commit/689bbc007c079eafe9f00526bc396a819c171b48))  - (goliatone)
- Update deps ([8880e59](https://github.com/goliatone/go-admin/commit/8880e5959c6eb8e65fa2876f34ba9365a1d1d9ef))  - (goliatone)
- Update examples ([2e5ac8c](https://github.com/goliatone/go-admin/commit/2e5ac8cceaffe33229dce82b2b4bec67915fc347))  - (goliatone)

# [0.142.0](https://github.com/goliatone/go-admin/compare/v0.141.1...v0.142.0) - (2026-10-27)


New minor release: v0.142.0

## <!-- 1 -->🐛 Bug Fixes

- Tests ([0b27e91](https://github.com/goliatone/go-admin/commit/0b27e91226bfd2262daeb2b717d32c8881d1fd34))  - (goliatone)
- Tests and code quality ([7f04bbb](https://github.com/goliatone/go-admin/commit/7f04bbb907afd322b586514ef581926e9ce13651))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.142.0 ([66c523a](https://github.com/goliatone/go-admin/commit/66c523a46685fef938a87e96de5ba938985ea21e))  - (goliatone)

## <!-- 16 -->➕ Add

- Migrate to use fiber v3 ([46f47e8](https://github.com/goliatone/go-admin/commit/46f47e8cfbec6e0f8967bdda8bc4faaf9e79a172))  - (goliatone)
- Durable export adoption ([914a25c](https://github.com/goliatone/go-admin/commit/914a25c6d184aa8eadd17e7052c787bfcc0403e2))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update deps ([9647b1b](https://github.com/goliatone/go-admin/commit/9647b1bce5e54dd9379ee00b659903b8233bbdc2))  - (goliatone)
- Update gitignore ([ce8b828](https://github.com/goliatone/go-admin/commit/ce8b828ed117db936b2143d15e90f808ff27e7a8))  - (goliatone)
- Code quality ([2901695](https://github.com/goliatone/go-admin/commit/29016959c3e5ca8a70efa6341363ed6a66e9d3ff))  - (goliatone)
- Update tests ([25164f0](https://github.com/goliatone/go-admin/commit/25164f0351840440025c13094275d1740e7c9b50))  - (goliatone)
- Durable exports ([dfea10b](https://github.com/goliatone/go-admin/commit/dfea10bc44d2e8880cbedf5ef0e4da9215e8683a))  - (goliatone)

# [0.141.1](https://github.com/goliatone/go-admin/compare/v0.141.0...v0.141.1) - (2026-10-16)


New patch release: v0.141.1

## <!-- 1 -->🐛 Bug Fixes

- Durable exports and code quality ([afdc9fb](https://github.com/goliatone/go-admin/commit/afdc9fbfbfafcf57de86e6ed0b91f59ed33be135))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.141.1 ([e0e1d39](https://github.com/goliatone/go-admin/commit/e0e1d39a08d6a5cacb9887ecf93041072cc21432))  - (goliatone)

## <!-- 16 -->➕ Add

- Legacy durable export ([2208e75](https://github.com/goliatone/go-admin/commit/2208e751b3d94a74e91644a0883e5cc4a36d7018))  - (goliatone)

# [0.141.0](https://github.com/goliatone/go-admin/compare/v0.140.7...v0.141.0) - (2026-10-16)


New minor release: v0.141.0

## <!-- 13 -->📦 Bumps

- Bump version: v0.141.0 ([bb30870](https://github.com/goliatone/go-admin/commit/bb3087033ce832d81ad57044a368390be3d13353))  - (goliatone)

## <!-- 16 -->➕ Add

- Durable exports ([1abf791](https://github.com/goliatone/go-admin/commit/1abf791f235d9cdb213ac9171993008bf122714d))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update deps ([e5f67cd](https://github.com/goliatone/go-admin/commit/e5f67cd29aeda0bebcb5e352b630d56612512958))  - (goliatone)

# [0.140.7](https://github.com/goliatone/go-admin/compare/v0.140.6...v0.140.7) - (2026-10-15)


New patch release: v0.140.7

## <!-- 1 -->🐛 Bug Fixes

- Do not drop custom operators ([82e2601](https://github.com/goliatone/go-admin/commit/82e2601f74aff00a01939e79744be520161feff7))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.140.7 ([e923ef6](https://github.com/goliatone/go-admin/commit/e923ef6140e93c4b89ce01b7f5148b54a80395d2))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update tests ([3ea733f](https://github.com/goliatone/go-admin/commit/3ea733ff67eefcd44f8d11b4f42c438eff8828ee))  - (goliatone)
- Update deps ([0b367ab](https://github.com/goliatone/go-admin/commit/0b367ab505d4785a8fbff4c6b1e279cde2095add))  - (goliatone)
- Update docs and deps ([5b5efcf](https://github.com/goliatone/go-admin/commit/5b5efcfdf7779328cd0f3c1b50d4a6ebeebd1319))  - (goliatone)

# [0.140.6](https://github.com/goliatone/go-admin/compare/v0.140.5...v0.140.6) - (2026-10-12)


New patch release: v0.140.6

## <!-- 13 -->📦 Bumps

- Bump version: v0.140.6 ([19fbe3c](https://github.com/goliatone/go-admin/commit/19fbe3c9b14e630cd24e5798a8bbfdb086401274))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update deps ([696c95d](https://github.com/goliatone/go-admin/commit/696c95d670adf4f1dcb361a2d9488b3f8d6566a9))  - (goliatone)

# [0.140.5](https://github.com/goliatone/go-admin/compare/v0.140.4...v0.140.5) - (2026-10-12)


New patch release: v0.140.5

## <!-- 13 -->📦 Bumps

- Bump version: v0.140.5 ([9ff8256](https://github.com/goliatone/go-admin/commit/9ff82560d04aa2b5e5059b6a79ab0982724dcd89))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update deps ([47a0981](https://github.com/goliatone/go-admin/commit/47a09817b8ffc7b9b7b8663217ba6143fced82aa))  - (goliatone)

# [0.140.4](https://github.com/goliatone/go-admin/compare/v0.140.3...v0.140.4) - (2026-10-11)


New patch release: v0.140.4

## <!-- 13 -->📦 Bumps

- Bump version: v0.140.4 ([4ed62bf](https://github.com/goliatone/go-admin/commit/4ed62bffe4b61bd71e8c77f194bfac463cb94127))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update deps ([f2aaf63](https://github.com/goliatone/go-admin/commit/f2aaf63eb2b3fbbd1279aa83337a4d60bf79d654))  - (goliatone)

# [0.140.3](https://github.com/goliatone/go-admin/compare/v0.140.2...v0.140.3) - (2026-10-11)


New patch release: v0.140.3

## <!-- 13 -->📦 Bumps

- Bump version: v0.140.3 ([3761ab3](https://github.com/goliatone/go-admin/commit/3761ab30ad9e1dc34106ccc35fd5eb9c8572d558))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update deps ([78779e9](https://github.com/goliatone/go-admin/commit/78779e97e089f613035f77f2e3989f4993fc1596))  - (goliatone)

# [0.140.2](https://github.com/goliatone/go-admin/compare/v0.140.1...v0.140.2) - (2026-10-11)


New patch release: v0.140.2

## <!-- 13 -->📦 Bumps

- Bump version: v0.140.2 ([db49980](https://github.com/goliatone/go-admin/commit/db49980b39ff9564feefcf379c5df013caaa09a0))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update deps ([17736b7](https://github.com/goliatone/go-admin/commit/17736b78be8df0835d07621869f4bcc15aeff70f))  - (goliatone)

# [0.140.1](https://github.com/goliatone/go-admin/compare/v0.140.0...v0.140.1) - (2026-10-11)


New patch release: v0.140.1

## <!-- 13 -->📦 Bumps

- Bump version: v0.140.1 ([84e2667](https://github.com/goliatone/go-admin/commit/84e26679e203d46937d72968f9090d7351fa34be))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update deps ([6941581](https://github.com/goliatone/go-admin/commit/6941581abeb70ddf68bdf9106ac5dbaf970ea74d))  - (goliatone)

# [0.140.0](https://github.com/goliatone/go-admin/compare/v0.139.5...v0.140.0) - (2026-10-11)


New minor release: v0.140.0

## <!-- 13 -->📦 Bumps

- Bump version: v0.140.0 ([2c2d6a1](https://github.com/goliatone/go-admin/commit/2c2d6a155b70f3a832595db1e4ad3e3613e46d58))  - (goliatone)

## <!-- 16 -->➕ Add

- Settings adapter improvements ([bf8a216](https://github.com/goliatone/go-admin/commit/bf8a216b461efccc15573e452b8072631dd51ab6))  - (goliatone)

# [0.139.5](https://github.com/goliatone/go-admin/compare/v0.139.4...v0.139.5) - (2026-10-06)


New patch release: v0.139.5

## <!-- 1 -->🐛 Bug Fixes

- Tests ([651009d](https://github.com/goliatone/go-admin/commit/651009d014838a939fb480f7a3c474a1d1bf0d42))  - (goliatone)
- Update data snaphost ([467c747](https://github.com/goliatone/go-admin/commit/467c747ee181537a27ad25220e9a30bcdda80846))  - (goliatone)
- Data panels ([47b1e90](https://github.com/goliatone/go-admin/commit/47b1e902762b3b129fc678a5743a989bf512e5e5))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.139.5 ([c277e58](https://github.com/goliatone/go-admin/commit/c277e589963b65eb9cb00476c270203f5e33715f))  - (goliatone)

# [0.139.4](https://github.com/goliatone/go-admin/compare/v0.139.3...v0.139.4) - (2026-10-04)


New patch release: v0.139.4

## <!-- 1 -->🐛 Bug Fixes

- CI/CD setup. add: data module freshness ([a575f6f](https://github.com/goliatone/go-admin/commit/a575f6fa738b7affd8e94313590a16baaec07da0))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.139.4 ([7ab3fbe](https://github.com/goliatone/go-admin/commit/7ab3fbe3f4607ddcdc66c510bb026734ecad0c76))  - (goliatone)

# [0.139.3](https://github.com/goliatone/go-admin/compare/v0.139.2...v0.139.3) - (2026-10-04)


New patch release: v0.139.3

## <!-- 1 -->🐛 Bug Fixes

- Shared adapter to data examples ([729d10f](https://github.com/goliatone/go-admin/commit/729d10f837a02a22fc994c03f7ece7d845d23775))  - (goliatone)
- Code quality ([0af1673](https://github.com/goliatone/go-admin/commit/0af16737ecdd9adfb1a10601b1133a6a399c3a78))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.139.3 ([da1baed](https://github.com/goliatone/go-admin/commit/da1baede9f7eea35da991f0a0b90391b03485bb6))  - (goliatone)

## <!-- 16 -->➕ Add

- Console application preview ([5769808](https://github.com/goliatone/go-admin/commit/5769808190c6f612c39c6356e8a8530e4a1be003))  - (goliatone)
- Ocnsole application preview ([bc38cef](https://github.com/goliatone/go-admin/commit/bc38cef15f0ca773c7e099a27e3719283bef751a))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Code quality ([733ddac](https://github.com/goliatone/go-admin/commit/733ddacc0f550d97cfffcafc66be76077d7ae64e))  - (goliatone)

# [0.139.2](https://github.com/goliatone/go-admin/compare/v0.139.1...v0.139.2) - (2026-10-02)


New patch release: v0.139.2

## <!-- 13 -->📦 Bumps

- Bump version: v0.139.2 ([9787d8f](https://github.com/goliatone/go-admin/commit/9787d8ff47dd6b8aa1f3a74da4e657f6726357c8))  - (goliatone)

## <!-- 16 -->➕ Add

- Better data UI/UX ([3fa5f6b](https://github.com/goliatone/go-admin/commit/3fa5f6b65a680dfa92ff329903c61fa5c6f5e97c))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update gitignore ([08abe30](https://github.com/goliatone/go-admin/commit/08abe303010096f62829a09fb03c76fc31817930))  - (goliatone)
- Code quality ([6c13377](https://github.com/goliatone/go-admin/commit/6c133779b834ef312739b83fc759ce409fcdaa5e))  - (goliatone)

# [0.139.1](https://github.com/goliatone/go-admin/compare/v0.139.0...v0.139.1) - (2026-10-02)


New patch release: v0.139.1

## <!-- 1 -->🐛 Bug Fixes

- Example setup and data module path ([bc5fb1c](https://github.com/goliatone/go-admin/commit/bc5fb1c7f22cd0e899a8f409392dc0382edbae0a))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.139.1 ([5bdf514](https://github.com/goliatone/go-admin/commit/5bdf514ba27e85b8bf9ed099d591c87e9676432e))  - (goliatone)

## <!-- 16 -->➕ Add

- Data recovery support ([863040e](https://github.com/goliatone/go-admin/commit/863040e100aa85d0fe5ccbbffaab55866b3bd4b6))  - (goliatone)

# [0.139.0](https://github.com/goliatone/go-admin/compare/v0.138.2...v0.139.0) - (2026-10-02)


New minor release: v0.139.0

## <!-- 13 -->📦 Bumps

- Bump version: v0.139.0 ([eddf1da](https://github.com/goliatone/go-admin/commit/eddf1dafd690cc5dd7cb79a5dacd03a5a79a8a9f))  - (goliatone)

## <!-- 16 -->➕ Add

- Data panel and module ([8e9f97d](https://github.com/goliatone/go-admin/commit/8e9f97dc94e807cead669e1c8f0b576c896031c3))  - (goliatone)
- Debug console consolidation ([5b8463f](https://github.com/goliatone/go-admin/commit/5b8463fa962d3843fa9fb73adf0d893b95215d31))  - (goliatone)

# [0.138.2](https://github.com/goliatone/go-admin/compare/v0.138.1...v0.138.2) - (2026-09-30)


New patch release: v0.138.2

## <!-- 1 -->🐛 Bug Fixes

- Chart improvements ([8c0ce6c](https://github.com/goliatone/go-admin/commit/8c0ce6c12c20c27ac223726efa74439dd491a0b8))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.138.2 ([19b2fb4](https://github.com/goliatone/go-admin/commit/19b2fb472d831acd6b2be625a3f22b813b906e07))  - (goliatone)

## <!-- 16 -->➕ Add

- Better chart setup ([233cfe5](https://github.com/goliatone/go-admin/commit/233cfe50f8bb1f974fbeba68de7800fc54ffd230))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update deps ([29bfd21](https://github.com/goliatone/go-admin/commit/29bfd211e61855b28c19caddc68d92a6e9589336))  - (goliatone)

# [0.138.1](https://github.com/goliatone/go-admin/compare/v0.138.0...v0.138.1) - (2026-09-29)


New patch release: v0.138.1

## <!-- 13 -->📦 Bumps

- Bump version: v0.138.1 ([c0bb2f3](https://github.com/goliatone/go-admin/commit/c0bb2f32c092684f2fb22155dd361615e1652c04))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update deps ([7358611](https://github.com/goliatone/go-admin/commit/73586112a512c36f78b07b8f3bf19a60d5296737))  - (goliatone)

# [0.138.0](https://github.com/goliatone/go-admin/compare/v0.137.0...v0.138.0) - (2026-09-29)


New minor release: v0.138.0

## <!-- 13 -->📦 Bumps

- Bump version: v0.138.0 ([7f0db97](https://github.com/goliatone/go-admin/commit/7f0db97d14ce2a14c75b2edaa68001d9e4494d39))  - (goliatone)

## <!-- 16 -->➕ Add

- Activity timeline updates ([0aa994a](https://github.com/goliatone/go-admin/commit/0aa994a639073051269c261c6158010c659dc1e8))  - (goliatone)

# [0.137.0](https://github.com/goliatone/go-admin/compare/v0.136.0...v0.137.0) - (2026-09-28)


New minor release: v0.137.0

## <!-- 13 -->📦 Bumps

- Bump version: v0.137.0 ([0abb597](https://github.com/goliatone/go-admin/commit/0abb597c0fec89cfb0faf0758fde2272baa07ad4))  - (goliatone)

## <!-- 16 -->➕ Add

- Better enhanced actions and busy handler ([5ffdc48](https://github.com/goliatone/go-admin/commit/5ffdc48d8aaf2e168f3589fb4039acdd31bec997))  - (goliatone)

# [0.136.0](https://github.com/goliatone/go-admin/compare/v0.135.4...v0.136.0) - (2026-09-24)


New minor release: v0.136.0

## <!-- 13 -->📦 Bumps

- Bump version: v0.136.0 ([d73da42](https://github.com/goliatone/go-admin/commit/d73da42c619e2692afd7266c64ae8b0c35fe3bcb))  - (goliatone)

## <!-- 16 -->➕ Add

- Client style ([5dd319e](https://github.com/goliatone/go-admin/commit/5dd319e1694a63651ed16cffdfd85fbff9231efa))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Code quality ([fe7f24e](https://github.com/goliatone/go-admin/commit/fe7f24ee9e5ebf5160730c1c8a6f1315295e2449))  - (goliatone)
- Update deps ([a648af0](https://github.com/goliatone/go-admin/commit/a648af03318c896e992f99d6d2bd86472f777331))  - (goliatone)
- Update docs ([dc43ce4](https://github.com/goliatone/go-admin/commit/dc43ce4c3921578ec2e315360835ebfc252b0186))  - (goliatone)
- Update map ([f48b3bc](https://github.com/goliatone/go-admin/commit/f48b3bcae9284e674873c81e128224637bddcc00))  - (goliatone)

# [0.135.4](https://github.com/goliatone/go-admin/compare/v0.135.3...v0.135.4) - (2026-08-15)


New patch release: v0.135.4

## <!-- 1 -->🐛 Bug Fixes

- First access confirm override ([512eacd](https://github.com/goliatone/go-admin/commit/512eacd5872d0e396a67126c504871ca50d52ad9))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.135.4 ([796b528](https://github.com/goliatone/go-admin/commit/796b528a59f451110abd45691a6bc193119fc9f1))  - (goliatone)

# [0.135.3](https://github.com/goliatone/go-admin/compare/v0.135.2...v0.135.3) - (2026-08-15)


New patch release: v0.135.3

## <!-- 1 -->🐛 Bug Fixes

- Confirm removed ([537b5f8](https://github.com/goliatone/go-admin/commit/537b5f87079406663f954d303dd34d4fdb27c433))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.135.3 ([ce7d63b](https://github.com/goliatone/go-admin/commit/ce7d63bbb79f807de07928cacd247ee882839469))  - (goliatone)

# [0.135.2](https://github.com/goliatone/go-admin/compare/v0.135.1...v0.135.2) - (2026-08-13)


New patch release: v0.135.2

## <!-- 1 -->🐛 Bug Fixes

- User import schea, fail closed respones ([50000e8](https://github.com/goliatone/go-admin/commit/50000e8c6b3cc334c27c7c157df8bce6238e1210))  - (goliatone)
- Modal and legacy support ([3a4d4bd](https://github.com/goliatone/go-admin/commit/3a4d4bda98ea09c03bbd87acfb8b8ebbca35f462))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.135.2 ([c8bd354](https://github.com/goliatone/go-admin/commit/c8bd3547dd2b28cd70637e666f5139f58a2768f4))  - (goliatone)

# [0.135.1](https://github.com/goliatone/go-admin/compare/v0.135.0...v0.135.1) - (2026-08-13)


New patch release: v0.135.1

## <!-- 13 -->📦 Bumps

- Bump version: v0.135.1 ([0534127](https://github.com/goliatone/go-admin/commit/05341276bfc530e4b35a5d08cfd9504597a011f2))  - (goliatone)

## <!-- 16 -->➕ Add

- Bulk import UI/UX ([6963563](https://github.com/goliatone/go-admin/commit/6963563af4b298d2d4a8377d62f67ceebbaaff8b))  - (goliatone)

# [0.135.0](https://github.com/goliatone/go-admin/compare/v0.134.1...v0.135.0) - (2026-08-13)


New minor release: v0.135.0

## <!-- 13 -->📦 Bumps

- Bump version: v0.135.0 ([f7d2cce](https://github.com/goliatone/go-admin/commit/f7d2cce39040d56d7502bfb67cae4cdf95a7d006))  - (goliatone)

## <!-- 16 -->➕ Add

- Export bulk import components ([f869590](https://github.com/goliatone/go-admin/commit/f8695905b44d97d0a41ff8c09778f733c7fdc0e7))  - (goliatone)

# [0.134.1](https://github.com/goliatone/go-admin/compare/v0.134.0...v0.134.1) - (2026-08-13)


New patch release: v0.134.1

## <!-- 13 -->📦 Bumps

- Bump version: v0.134.1 ([e9af5bc](https://github.com/goliatone/go-admin/commit/e9af5bc84cd3250ebee303f72644763604f60fea))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update deps ([83ea0ae](https://github.com/goliatone/go-admin/commit/83ea0ae4e35556b1d6555073c1c5414fa263f836))  - (goliatone)

# [0.134.0](https://github.com/goliatone/go-admin/compare/v0.133.1...v0.134.0) - (2026-08-13)


New minor release: v0.134.0

## <!-- 1 -->🐛 Bug Fixes

- Budget size for fe lib ([63e13c5](https://github.com/goliatone/go-admin/commit/63e13c5eb285d6b9ee53de3fb4ce824dddbd249b))  - (goliatone)
- Injetable logger to fe code, use loger vs console ([578c6dc](https://github.com/goliatone/go-admin/commit/578c6dcd34bbfb5b85881ce4467566c95d147cd7))  - (goliatone)
- Linting ([75524d1](https://github.com/goliatone/go-admin/commit/75524d1ee90a078381426dc7a26ba5e96a7db39b))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.134.0 ([6ebf91d](https://github.com/goliatone/go-admin/commit/6ebf91d47e78da54925408db0f81f9f583e8c650))  - (goliatone)

## <!-- 16 -->➕ Add

- Theme selection from request ([85e9ba8](https://github.com/goliatone/go-admin/commit/85e9ba88185469144fd95143920e4dc958654eb0))  - (goliatone)
- Updated theme support ([1e4968b](https://github.com/goliatone/go-admin/commit/1e4968bd9b14347204d3ee741dc1f9ac14420c65))  - (goliatone)
- Customize form width ([9424f67](https://github.com/goliatone/go-admin/commit/9424f676cc2604ea28aa0b5315fb11862d241bea))  - (goliatone)
- Activity dynamic filters ([8147899](https://github.com/goliatone/go-admin/commit/81478995b644c2971c2c50b72150bea121c8dcac))  - (goliatone)

## <!-- 2 -->🚜 Refactor

- Consolidate helpers and primitives ([b9b0106](https://github.com/goliatone/go-admin/commit/b9b0106e8e5ed202ba979badca0a1288cb3b7dc0))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update deps ([58c5b27](https://github.com/goliatone/go-admin/commit/58c5b27735bc12285a9ec6d8d78b3ab92e462860))  - (goliatone)
- Lint client code ([03dbeb5](https://github.com/goliatone/go-admin/commit/03dbeb5c629d3e0723b2b9ef2847a07a2e825f65))  - (goliatone)

# [0.133.1](https://github.com/goliatone/go-admin/compare/v0.133.0...v0.133.1) - (2026-08-12)


New patch release: v0.133.1

## <!-- 13 -->📦 Bumps

- Bump version: v0.133.1 ([86423f3](https://github.com/goliatone/go-admin/commit/86423f34aa367058b531fac8041a2b4525db8856))  - (goliatone)

## <!-- 16 -->➕ Add

- Clickable entities in activity ([adae694](https://github.com/goliatone/go-admin/commit/adae694812f8d5331865f29da34a64b4e9df647b))  - (goliatone)

# [0.133.0](https://github.com/goliatone/go-admin/compare/v0.132.1...v0.133.0) - (2026-08-12)


New minor release: v0.133.0

## <!-- 13 -->📦 Bumps

- Bump version: v0.133.0 ([82b10a9](https://github.com/goliatone/go-admin/commit/82b10a9826120c1d9276f5b345a1275c41e9b638))  - (goliatone)

## <!-- 16 -->➕ Add

- Activity better display ([d7e4172](https://github.com/goliatone/go-admin/commit/d7e41724fdbdce4906274e47c83ca4b3928fda67))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update deps ([c4bb975](https://github.com/goliatone/go-admin/commit/c4bb9757daffbdf6af1a35c9a4ba1a0887db053f))  - (goliatone)
- Updated tests ([01d38b7](https://github.com/goliatone/go-admin/commit/01d38b711c962b16b6355472107ef5521a44dfb5))  - (goliatone)

# [0.132.1](https://github.com/goliatone/go-admin/compare/v0.132.0...v0.132.1) - (2026-08-11)


New patch release: v0.132.1

## <!-- 13 -->📦 Bumps

- Bump version: v0.132.1 ([48e5c30](https://github.com/goliatone/go-admin/commit/48e5c3089bc573e460b0a5f98f8ae808c893fb4d))  - (goliatone)

## <!-- 16 -->➕ Add

- Semantic pagination list, translation idempotency ([ba3f6cb](https://github.com/goliatone/go-admin/commit/ba3f6cbcbe62bcc9b611c64f8d6bee92b31b5713))  - (goliatone)

# [0.132.0](https://github.com/goliatone/go-admin/compare/v0.131.12...v0.132.0) - (2026-08-11)


New minor release: v0.132.0

## <!-- 1 -->🐛 Bug Fixes

- Error source ([6f5ea7e](https://github.com/goliatone/go-admin/commit/6f5ea7e8021a2ccf4487484dd84ddd9c4dbcb593))  - (goliatone)
- Cache miss data race ([6b39025](https://github.com/goliatone/go-admin/commit/6b39025af536602b94e51fa4733d254908dc6225))  - (goliatone)
- Focus ring, filter tokens, scopes ([6380e96](https://github.com/goliatone/go-admin/commit/6380e96fdd949c7e5f2e35fbcb11a882f8493ac5))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.132.0 ([4b4ce5d](https://github.com/goliatone/go-admin/commit/4b4ce5dbb3abf411c659fa92e4177bc6c38f72a4))  - (goliatone)

## <!-- 16 -->➕ Add

- Theme components and udpates ([a0df3d9](https://github.com/goliatone/go-admin/commit/a0df3d978b7fca46102a2589dbe38fa874d1aa1b))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Fix release ([6837fb4](https://github.com/goliatone/go-admin/commit/6837fb4b912c44b8124dfb5f05bf5b10e573dfca))  - (goliatone)

# [0.131.12](https://github.com/goliatone/go-admin/compare/v0.131.11...v0.131.12) - (2026-08-11)


New patch release: v0.131.12

## <!-- 13 -->📦 Bumps

- Bump version: v0.131.12 ([2d9c7b3](https://github.com/goliatone/go-admin/commit/2d9c7b3a76232529bbfce2cec9fbb64538905414))  - (goliatone)

## <!-- 16 -->➕ Add

- Better pagination and filter support ([ef1d66c](https://github.com/goliatone/go-admin/commit/ef1d66c590fa4060ca2d8e04c94fe2d44d424c95))  - (goliatone)

# [0.131.11](https://github.com/goliatone/go-admin/compare/v0.131.10...v0.131.11) - (2026-08-10)


New patch release: v0.131.11

## <!-- 13 -->📦 Bumps

- Bump version: v0.131.11 ([8b3feb2](https://github.com/goliatone/go-admin/commit/8b3feb205428ca190eabf109a84a448d5bb7ac39))  - (goliatone)

## <!-- 16 -->➕ Add

- Datatable filters and componentization ([e99a864](https://github.com/goliatone/go-admin/commit/e99a864cfad03e53111960b40ff46d0ae7e94c6e))  - (goliatone)

# [0.131.10](https://github.com/goliatone/go-admin/compare/v0.131.9...v0.131.10) - (2026-08-10)


New patch release: v0.131.10

## <!-- 1 -->🐛 Bug Fixes

- Admin partials use map in partial ([36461ec](https://github.com/goliatone/go-admin/commit/36461eceb642a36454a2ecd861f3678ce40e94c6))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.131.10 ([9b87b40](https://github.com/goliatone/go-admin/commit/9b87b400bce062dd1a8817d837bdd029c1ed4cd7))  - (goliatone)

## <!-- 16 -->➕ Add

- Error template ([214ad55](https://github.com/goliatone/go-admin/commit/214ad556f46d2459afcb6e1eec9a3b44eb5e2edf))  - (goliatone)
- Theme normalization and slots ([e999625](https://github.com/goliatone/go-admin/commit/e9996251b21d217edfd6e52e13ea11fbf8b3f942))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Code quality ([b0f8a1c](https://github.com/goliatone/go-admin/commit/b0f8a1ccfefa1eefab1a4925504783e29d5ac737))  - (goliatone)

# [0.131.9](https://github.com/goliatone/go-admin/compare/v0.131.8...v0.131.9) - (2026-08-09)


New patch release: v0.131.9

## <!-- 1 -->🐛 Bug Fixes

- Breadcrumb fix ([3a4ec9c](https://github.com/goliatone/go-admin/commit/3a4ec9cfc030de2719fbf505a5d56b43d3c1f847))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.131.9 ([94e3573](https://github.com/goliatone/go-admin/commit/94e35734566d589317b9b4a1ccd92ae1c3007029))  - (goliatone)

# [0.131.8](https://github.com/goliatone/go-admin/compare/v0.131.7...v0.131.8) - (2026-08-09)


New patch release: v0.131.8

## <!-- 1 -->🐛 Bug Fixes

- Modal and datagrid ([26e71bf](https://github.com/goliatone/go-admin/commit/26e71bf78f478a093196bc482d8b5cfe78e41bd9))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.131.8 ([7532120](https://github.com/goliatone/go-admin/commit/7532120848fcba789d049f80671914e07b3149c0))  - (goliatone)

# [0.131.7](https://github.com/goliatone/go-admin/compare/v0.131.6...v0.131.7) - (2026-08-09)


New patch release: v0.131.7

## <!-- 13 -->📦 Bumps

- Bump version: v0.131.7 ([8a0b2c3](https://github.com/goliatone/go-admin/commit/8a0b2c33d7995aafb1361040de6261f88b673a29))  - (goliatone)

## <!-- 16 -->➕ Add

- Modal component ([b627df9](https://github.com/goliatone/go-admin/commit/b627df9ee7dbbea5645dc24fe97cc9b9c74a8d22))  - (goliatone)

# [0.131.6](https://github.com/goliatone/go-admin/compare/v0.131.5...v0.131.6) - (2026-08-09)


New patch release: v0.131.6

## <!-- 1 -->🐛 Bug Fixes

- Pre auth protection and stale logouts ([6c10b77](https://github.com/goliatone/go-admin/commit/6c10b7799bae88bb0f2c64fef393eff19f09f584))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.131.6 ([71f14f7](https://github.com/goliatone/go-admin/commit/71f14f70a6dfebacf3e3dbaab58a60d37ed9a732))  - (goliatone)

# [0.131.5](https://github.com/goliatone/go-admin/compare/v0.131.4...v0.131.5) - (2026-08-09)


New patch release: v0.131.5

## <!-- 1 -->🐛 Bug Fixes

- Csrf expired token handling ([2135c85](https://github.com/goliatone/go-admin/commit/2135c8539c017ba5c1cc127749eb9c7b2062d18a))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.131.5 ([64e9ccf](https://github.com/goliatone/go-admin/commit/64e9ccf34a47f3a8976f726436605e6559a9e37d))  - (goliatone)

# [0.131.4](https://github.com/goliatone/go-admin/compare/v0.131.3...v0.131.4) - (2026-08-09)


New patch release: v0.131.4

## <!-- 1 -->🐛 Bug Fixes

- Sidebar state management ([8ce3182](https://github.com/goliatone/go-admin/commit/8ce318287e267dae9269f01a6da26a8aa6941723))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.131.4 ([7f2f8ea](https://github.com/goliatone/go-admin/commit/7f2f8ead0974b92296ef183b74b0a66a6766b375))  - (goliatone)

# [0.131.3](https://github.com/goliatone/go-admin/compare/v0.131.2...v0.131.3) - (2026-08-09)


New patch release: v0.131.3

## <!-- 1 -->🐛 Bug Fixes

- Sidebar flash ([b359c79](https://github.com/goliatone/go-admin/commit/b359c7923031fce989c0f2f85b263233d62d6c60))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.131.3 ([c5e40ff](https://github.com/goliatone/go-admin/commit/c5e40ff0419b96eae5915dc32278502d30d17c0f))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update deps ([dee8c43](https://github.com/goliatone/go-admin/commit/dee8c437160add092a7db355515083bf32f3b365))  - (goliatone)

# [0.131.2](https://github.com/goliatone/go-admin/compare/v0.131.1...v0.131.2) - (2026-08-09)


New patch release: v0.131.2

## <!-- 1 -->🐛 Bug Fixes

- Datagrid population and on state change handler ([d94107e](https://github.com/goliatone/go-admin/commit/d94107e1a6334bbeb6f2ea47376269262ddcfc91))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.131.2 ([819ed65](https://github.com/goliatone/go-admin/commit/819ed65f82d7ac1e902ff746698ac4d97e80428c))  - (goliatone)

# [0.131.1](https://github.com/goliatone/go-admin/compare/v0.131.0...v0.131.1) - (2026-08-09)


New patch release: v0.131.1

## <!-- 1 -->🐛 Bug Fixes

- Current user detail panel ([dfdccc1](https://github.com/goliatone/go-admin/commit/dfdccc11a59958f6d6560f3f06f87f27cbe19195))  - (goliatone)
- Datagrid handle empty action cells ([3d21e45](https://github.com/goliatone/go-admin/commit/3d21e455e21f4f7ff3f450f73d3a384d09c031f3))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.131.1 ([f0493f2](https://github.com/goliatone/go-admin/commit/f0493f2d26f3470dd507f0e7eefa618ba6aa59a3))  - (goliatone)

# [0.131.0](https://github.com/goliatone/go-admin/compare/v0.130.0...v0.131.0) - (2026-08-08)


New minor release: v0.131.0

## <!-- 1 -->🐛 Bug Fixes

- Form width ([60f205e](https://github.com/goliatone/go-admin/commit/60f205e75440191b559efe44c349c3bc51fbff83))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.131.0 ([46f2593](https://github.com/goliatone/go-admin/commit/46f259314865c647776b6a7107077a0adac5d1cc))  - (goliatone)

## <!-- 16 -->➕ Add

- Canonical mutations are now entry mode aware ([d1d6554](https://github.com/goliatone/go-admin/commit/d1d65545720aa95090159ba12c0510e0aa8380f1))  - (goliatone)

# [0.130.0](https://github.com/goliatone/go-admin/compare/v0.129.0...v0.130.0) - (2026-08-08)


New minor release: v0.130.0

## <!-- 13 -->📦 Bumps

- Bump version: v0.130.0 ([0e99287](https://github.com/goliatone/go-admin/commit/0e992879ae9fa3222f10ec27c82151ac90a95821))  - (goliatone)

## <!-- 16 -->➕ Add

- Panel capabilities handle optional bulk commands ([37b221d](https://github.com/goliatone/go-admin/commit/37b221d680a4690e46f1a221aeabd523aa434b8d))  - (goliatone)
- Notification handle permanent store ([5ed2c94](https://github.com/goliatone/go-admin/commit/5ed2c940d6941e609cff83ec8895635975e803ad))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Code quality ([9d0e14e](https://github.com/goliatone/go-admin/commit/9d0e14e7f64601a4d472e6e5cf7d29e2372969cc))  - (goliatone)

# [0.129.0](https://github.com/goliatone/go-admin/compare/v0.128.5...v0.129.0) - (2026-08-07)


New minor release: v0.129.0

## <!-- 13 -->📦 Bumps

- Bump version: v0.129.0 ([b46b8e6](https://github.com/goliatone/go-admin/commit/b46b8e67957ac3a6777c1f0acbb92517af133a3c))  - (goliatone)

## <!-- 16 -->➕ Add

- Notifications update and cache rendering updates ([22cf1f2](https://github.com/goliatone/go-admin/commit/22cf1f285319ca36cceebd2d794530fcbc4af4f8))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update tests ([5262c7c](https://github.com/goliatone/go-admin/commit/5262c7c2d50b3fd866ba9551e3f1f4b83ca6061f))  - (goliatone)
- Update deps ([baa962e](https://github.com/goliatone/go-admin/commit/baa962eb9a97b56ab6bd0d2f5bf9595e5aae86fe))  - (goliatone)

# [0.128.5](https://github.com/goliatone/go-admin/compare/v0.128.4...v0.128.5) - (2026-08-07)


New patch release: v0.128.5

## <!-- 13 -->📦 Bumps

- Bump version: v0.128.5 ([68b709d](https://github.com/goliatone/go-admin/commit/68b709dc68f94256c11da273b513fca8ee817ed2))  - (goliatone)

## <!-- 16 -->➕ Add

- Admin logo placement ([e43f5a6](https://github.com/goliatone/go-admin/commit/e43f5a681d261b13f62c2b42b185c3b668ffb2d2))  - (goliatone)

# [0.128.4](https://github.com/goliatone/go-admin/compare/v0.128.3...v0.128.4) - (2026-08-07)


New patch release: v0.128.4

## <!-- 1 -->🐛 Bug Fixes

- Client code ([00b558b](https://github.com/goliatone/go-admin/commit/00b558b1f987dd29a88917e47f4006304fb4ee87))  - (goliatone)
- Csrf rpc token and code quality ([f9f63b6](https://github.com/goliatone/go-admin/commit/f9f63b6978772fdf6c071bff42e1f2515d42cfd9))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.128.4 ([1a75d84](https://github.com/goliatone/go-admin/commit/1a75d84366135fa46eb5ed634732956862149222))  - (goliatone)

# [0.128.3](https://github.com/goliatone/go-admin/compare/v0.128.2...v0.128.3) - (2026-08-05)


New patch release: v0.128.3

## <!-- 1 -->🐛 Bug Fixes

- Data grid ([9884b59](https://github.com/goliatone/go-admin/commit/9884b5935818599d3d2ca17734abfbc6b96fce73))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.128.3 ([326c1b6](https://github.com/goliatone/go-admin/commit/326c1b6a1a669e3b9a04546f893e2e7385d071f0))  - (goliatone)

# [0.128.2](https://github.com/goliatone/go-admin/compare/v0.128.1...v0.128.2) - (2026-08-05)


New patch release: v0.128.2

## <!-- 1 -->🐛 Bug Fixes

- Datagrid menu positioning ([0d5754c](https://github.com/goliatone/go-admin/commit/0d5754c13cd74cada5eae8976adc001dbaa4b9c6))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.128.2 ([20e2087](https://github.com/goliatone/go-admin/commit/20e208753d8b6745564b885b272b1e72d2b60aef))  - (goliatone)

# [0.128.1](https://github.com/goliatone/go-admin/compare/v0.128.0...v0.128.1) - (2026-08-05)


New patch release: v0.128.1

## <!-- 1 -->🐛 Bug Fixes

- Code quality ([47784ac](https://github.com/goliatone/go-admin/commit/47784ac93b13c4cc33976180fc3228d4a7478019))  - (goliatone)
- Registration time validation ([8c4a653](https://github.com/goliatone/go-admin/commit/8c4a65359351714836f38964f71ceeda1597538d))  - (goliatone)
- Accept npm version ([75cc8a2](https://github.com/goliatone/go-admin/commit/75cc8a26469cb777966fb4cf2669691f57ebbb1e))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.128.1 ([108e2f0](https://github.com/goliatone/go-admin/commit/108e2f0b43a55ac114833cd8119fbedbc055c251))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update deps ([4ff256c](https://github.com/goliatone/go-admin/commit/4ff256cb5afc4ba54e9f06ab92997f5cd80a8ad2))  - (goliatone)

# [0.128.0](https://github.com/goliatone/go-admin/compare/v0.127.5...v0.128.0) - (2026-08-05)


New minor release: v0.128.0

## <!-- 13 -->📦 Bumps

- Bump version: v0.128.0 ([c915402](https://github.com/goliatone/go-admin/commit/c9154025226cfa3b7f5753bca92efdff349d9d27))  - (goliatone)

## <!-- 16 -->➕ Add

- Cache policy expiration mode ([0136142](https://github.com/goliatone/go-admin/commit/0136142d208971623469f8a139d30e8591962011))  - (goliatone)

# [0.127.5](https://github.com/goliatone/go-admin/compare/v0.127.4...v0.127.5) - (2026-08-04)


New patch release: v0.127.5

## <!-- 13 -->📦 Bumps

- Bump version: v0.127.5 ([ae64502](https://github.com/goliatone/go-admin/commit/ae645028b25529c5ecc117c9b11154b85c57011d))  - (goliatone)

## <!-- 16 -->➕ Add

- **css:** Ui improvements ([7ed601e](https://github.com/goliatone/go-admin/commit/7ed601e2d76de228d9e0ef0e04b5ab46b8b370f1))  - (goliatone)

# [0.127.4](https://github.com/goliatone/go-admin/compare/v0.127.3...v0.127.4) - (2026-08-04)


New patch release: v0.127.4

## <!-- 13 -->📦 Bumps

- Bump version: v0.127.4 ([93f0e99](https://github.com/goliatone/go-admin/commit/93f0e99dca835d033254f1936e84ebb9094b127e))  - (goliatone)

## <!-- 16 -->➕ Add

- Cache expose handler ([bac2c71](https://github.com/goliatone/go-admin/commit/bac2c71d8bc8a6f91cd1daff4a8030b67b6c7497))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Code quality ([9f5ead8](https://github.com/goliatone/go-admin/commit/9f5ead8904628964c2dbd7ef77eb3e6e5a071f45))  - (goliatone)
- Update release tools ([22df821](https://github.com/goliatone/go-admin/commit/22df821679a773ba7784da5321b8e1400c4adf52))  - (goliatone)

# [0.127.3](https://github.com/goliatone/go-admin/compare/v0.127.2...v0.127.3) - (2026-08-04)


New patch release: v0.127.3

## <!-- 1 -->🐛 Bug Fixes

- Cache site activation and debug stats ([9d1b2d7](https://github.com/goliatone/go-admin/commit/9d1b2d795572f6fb08a51df4c3a4375821775173))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.127.3 ([00248aa](https://github.com/goliatone/go-admin/commit/00248aa8abf7c2e423c6e64e9a81c49978542c8e))  - (goliatone)

## <!-- 16 -->➕ Add

- Add ([1dae858](https://github.com/goliatone/go-admin/commit/1dae85887dce8950a19af07373775abd7f4235ed))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Code quality ([ec4b02d](https://github.com/goliatone/go-admin/commit/ec4b02dcbcf48a05ddc1700c636322d2079befff))  - (goliatone)

# [0.127.2](https://github.com/goliatone/go-admin/compare/v0.127.1...v0.127.2) - (2026-08-04)


New patch release: v0.127.2

## <!-- 13 -->📦 Bumps

- Bump version: v0.127.2 ([1557fd1](https://github.com/goliatone/go-admin/commit/1557fd1b1e2480b853891f4e8323c557af12d77a))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update docs ([4168877](https://github.com/goliatone/go-admin/commit/4168877a679572f8636d3e794e649710550dcf75))  - (goliatone)
- Update deps ([c07564b](https://github.com/goliatone/go-admin/commit/c07564b4c6be64780645ccc6ddaeaf885a3f5a66))  - (goliatone)

# [0.127.1](https://github.com/goliatone/go-admin/compare/v0.127.0...v0.127.1) - (2026-08-04)


New patch release: v0.127.1

## <!-- 1 -->🐛 Bug Fixes

- Job error handling ([ff888d1](https://github.com/goliatone/go-admin/commit/ff888d1b3a58854c857d9eaa661bf6a1795d800c))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.127.1 ([762dd8a](https://github.com/goliatone/go-admin/commit/762dd8a773b7498e2bb938cda5803b2a885cacbe))  - (goliatone)

## <!-- 16 -->➕ Add

- Job error handler ([61c0558](https://github.com/goliatone/go-admin/commit/61c0558aa2968ba0a72035290686ca1451b33b8b))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update deps ([fec95d9](https://github.com/goliatone/go-admin/commit/fec95d9ce9f50c06ee413b9222f519c38844511c))  - (goliatone)

# [0.127.0](https://github.com/goliatone/go-admin/compare/v0.126.13...v0.127.0) - (2026-08-03)


New minor release: v0.127.0

## <!-- 13 -->📦 Bumps

- Bump version: v0.127.0 ([f1df014](https://github.com/goliatone/go-admin/commit/f1df014e64dcaafe49331bf27ca7994ac5e43990))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update examples ([ed2356e](https://github.com/goliatone/go-admin/commit/ed2356e1ceec38659ee10d049944bee7d7ce8a92))  - (goliatone)

# [0.126.13](https://github.com/goliatone/go-admin/compare/v0.126.12...v0.126.13) - (2026-08-03)


New patch release: v0.126.13

## <!-- 1 -->🐛 Bug Fixes

- Migrate deps ([d6f79ae](https://github.com/goliatone/go-admin/commit/d6f79ae40076dc0ba40ba4cae0388acd46403a68))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.126.13 ([aa68695](https://github.com/goliatone/go-admin/commit/aa68695de33087ca9f6305e7e4b3ef6b8116778e))  - (goliatone)

# [0.126.12](https://github.com/goliatone/go-admin/compare/v0.126.11...v0.126.12) - (2026-08-02)


New patch release: v0.126.12

## <!-- 1 -->🐛 Bug Fixes

- Check min node version ([4e7f517](https://github.com/goliatone/go-admin/commit/4e7f517e7dd8c384f8dd91dc8581f02b958e0a3b))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.126.12 ([0ef3f76](https://github.com/goliatone/go-admin/commit/0ef3f7629c70a2e8647903c6c68b09e7c2ea334f))  - (goliatone)

## <!-- 16 -->➕ Add

- Expose content entry helper and users module ([cdc9ce5](https://github.com/goliatone/go-admin/commit/cdc9ce510da79589ea062af8e2b294fe0616e0cd))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update tasks ([8dd2a29](https://github.com/goliatone/go-admin/commit/8dd2a297b1713645a59d7bf67af71e1c76978332))  - (goliatone)
- Update tests ([ce532f7](https://github.com/goliatone/go-admin/commit/ce532f7f7e4c318ab04234572110a1489e4e0351))  - (goliatone)

# [0.126.11](https://github.com/goliatone/go-admin/compare/v0.126.10...v0.126.11) - (2026-08-02)


New patch release: v0.126.11

## <!-- 13 -->📦 Bumps

- Bump version: v0.126.11 ([ae98beb](https://github.com/goliatone/go-admin/commit/ae98beb73ddb32c7a36272c81cb7a31347573c6f))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update examples ([b517fe7](https://github.com/goliatone/go-admin/commit/b517fe78b9ff4ea55ce6225cf56de54340879dee))  - (goliatone)

# [0.126.10](https://github.com/goliatone/go-admin/compare/v0.126.9...v0.126.10) - (2026-08-02)


New patch release: v0.126.10

## <!-- 13 -->📦 Bumps

- Bump version: v0.126.10 ([a0f885f](https://github.com/goliatone/go-admin/commit/a0f885f6d4e399a38be1c148182155bb1605d346))  - (goliatone)

## <!-- 16 -->➕ Add

- Template renderer helper ([d30f766](https://github.com/goliatone/go-admin/commit/d30f76603262ee7463cd7e9703972fbca5d1c240))  - (goliatone)
- Public client update ([012d22a](https://github.com/goliatone/go-admin/commit/012d22a8f7c6f2ecb710f8f95692e5751dfac73e))  - (goliatone)

# [0.126.9](https://github.com/goliatone/go-admin/compare/v0.126.8...v0.126.9) - (2026-08-02)


New patch release: v0.126.9

## <!-- 13 -->📦 Bumps

- Bump version: v0.126.9 ([1276882](https://github.com/goliatone/go-admin/commit/1276882fa3ccc9ba71a36fa82aedefc416460c80))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update examples ([56cd98a](https://github.com/goliatone/go-admin/commit/56cd98ae26d3f9faf26cd6f6937839cb353cfbdc))  - (goliatone)

# [0.126.8](https://github.com/goliatone/go-admin/compare/v0.126.7...v0.126.8) - (2026-08-02)


New patch release: v0.126.8

## <!-- 0 -->🚀 Features

- **tooling:** Add go-admin theme builder skill ([cbd8cff](https://github.com/goliatone/go-admin/commit/cbd8cff25a95f877e2b2603001ca81c3016ea837))  - (goliatone)

## <!-- 1 -->🐛 Bug Fixes

- Use proper auth key length ([8a1461a](https://github.com/goliatone/go-admin/commit/8a1461a25516275d0b4d75b681f02a1a0aa84b3e))  - (goliatone)
- **admin:** Harden command dispatch contracts ([5a271c3](https://github.com/goliatone/go-admin/commit/5a271c386a2db82be5e78bf0283b2ef4a51fa655))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.126.8 ([dfd53e2](https://github.com/goliatone/go-admin/commit/dfd53e2d07311d33c1e52e618cda2c6ca17369c7))  - (goliatone)

## <!-- 16 -->➕ Add

- Notification storage ([9d8dbe1](https://github.com/goliatone/go-admin/commit/9d8dbe1ae806d06198ff3ddc9920eccce676eb30))  - (goliatone)
- Command bus and command context upgrades ([7368fed](https://github.com/goliatone/go-admin/commit/7368fedf1f7833135437dcc25c356f01b08dc18f))  - (goliatone)
- Command bus options ([8918c8f](https://github.com/goliatone/go-admin/commit/8918c8fc7ff09f3c26a4b7f30abc2e012772e346))  - (goliatone)
- Command catalog and registration set ([faffa0f](https://github.com/goliatone/go-admin/commit/faffa0f2567f1a15b9ceec8ee6ab73a0cc5e5528))  - (goliatone)

## <!-- 2 -->🚜 Refactor

- **admin:** Modernize command bus helpers ([682954e](https://github.com/goliatone/go-admin/commit/682954eb0e31fa818ca9ae2d0c0c63dd3233ab6b))  - (goliatone)

## <!-- 29 -->👷 CI/CD

- Add repository verification workflows ([a4354e4](https://github.com/goliatone/go-admin/commit/a4354e4bf76b97bf7554cdf5a666c2e831560f5e))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Add repository agent guidance ([9c0b44f](https://github.com/goliatone/go-admin/commit/9c0b44f05a93f4b1047c5e2f7c89164a32092c21))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Code quality ([c9c9d55](https://github.com/goliatone/go-admin/commit/c9c9d55884d6bc692451c6a6ececbfbb687f6c3f))  - (goliatone)
- Update tests ([b6030a6](https://github.com/goliatone/go-admin/commit/b6030a6292d06f18ae9d373a9190865bb6cc3e96))  - (goliatone)
- **github:** Add pull request template ([a55cdf0](https://github.com/goliatone/go-admin/commit/a55cdf0703b41f877e9b8c288f55bed2ad949e53))  - (goliatone)
- **deps:** Update auth and notification modules ([e1aaf3d](https://github.com/goliatone/go-admin/commit/e1aaf3d2ea5e72e927cbc2eb7a0d9a08b64bcc4e))  - (goliatone)
- Update docs ([1d47f9c](https://github.com/goliatone/go-admin/commit/1d47f9c254ccf74ff62808e8e7122a27916766ce))  - (goliatone)

# [0.126.7](https://github.com/goliatone/go-admin/compare/v0.126.6...v0.126.7) - (2026-07-29)


New patch release: v0.126.7

## <!-- 1 -->🐛 Bug Fixes

- Admin panel auth ([940e1d8](https://github.com/goliatone/go-admin/commit/940e1d8fc03854a8a5657aeb150ad26ea3cc6ef4))  - (goliatone)
- Feature gate accessors ([b9d8e6e](https://github.com/goliatone/go-admin/commit/b9d8e6eb61fa4ac8556097b2f9b9dcc227d3d296))  - (goliatone)
- Dashboard provider registration ([cdc2b71](https://github.com/goliatone/go-admin/commit/cdc2b7142838fe044c940fa6364373ffb0ac6d5c))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.126.7 ([2788992](https://github.com/goliatone/go-admin/commit/2788992a9b152a2efcc1517ac3544e0e6c70ac53))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update deps ([7bd7fc0](https://github.com/goliatone/go-admin/commit/7bd7fc0d5487f1fb3dca2e722129a07143c0d516))  - (goliatone)

# [0.126.6](https://github.com/goliatone/go-admin/compare/v0.126.5...v0.126.6) - (2026-07-29)


New patch release: v0.126.6

## <!-- 1 -->🐛 Bug Fixes

- Preferences rendering ([cbf599f](https://github.com/goliatone/go-admin/commit/cbf599fe124f71c2e663166c0b98002d528b1d4c))  - (goliatone)
- Update assets ([1e5aacd](https://github.com/goliatone/go-admin/commit/1e5aacd0d2f68c1d5e7a3e5625ee53ee682ed8cc))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.126.6 ([f7973d1](https://github.com/goliatone/go-admin/commit/f7973d10d81aa965a568584f88f2a40cdb199799))  - (goliatone)

## <!-- 16 -->➕ Add

- Dashboard rendering path ([2b4a597](https://github.com/goliatone/go-admin/commit/2b4a597207aad89358368a0382c4115a2be8b586))  - (goliatone)
- Release check ([bf57ab0](https://github.com/goliatone/go-admin/commit/bf57ab0ec355a4928c9192d86dc468fc48e957d4))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update tests ([4b184d9](https://github.com/goliatone/go-admin/commit/4b184d99be87ca5efe7ca217be15ec93fa7b780d))  - (goliatone)

# [0.126.5](https://github.com/goliatone/go-admin/compare/v0.126.4...v0.126.5) - (2026-07-29)


New patch release: v0.126.5

## <!-- 13 -->📦 Bumps

- Bump version: v0.126.5 ([0eb8a3a](https://github.com/goliatone/go-admin/commit/0eb8a3a77c48136f59bca613913081e920fffe3d))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update deps ([b27b481](https://github.com/goliatone/go-admin/commit/b27b48117b59ea17003911caab2fda337ac41705))  - (goliatone)

# [0.126.4](https://github.com/goliatone/go-admin/compare/v0.126.3...v0.126.4) - (2026-07-29)


New patch release: v0.126.4

## <!-- 1 -->🐛 Bug Fixes

- Prefernces api inclusing ([bc41247](https://github.com/goliatone/go-admin/commit/bc412472feb81bf35f35b3e96efcd8dc6a7b2937))  - (goliatone)
- Asset resolver and inclusing ([91cdf85](https://github.com/goliatone/go-admin/commit/91cdf85020a030d28d4b645b30b4b0be7084fb57))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.126.4 ([2a5732c](https://github.com/goliatone/go-admin/commit/2a5732c1b2dbd604fd140497becbeca0bafa394c))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update deps ([c2c8c45](https://github.com/goliatone/go-admin/commit/c2c8c45a88edfee77da135bbaae3284576dac54f))  - (goliatone)
- Update tests ([f0d9382](https://github.com/goliatone/go-admin/commit/f0d9382cc73fbf90e242e7c8234425aa09b2a333))  - (goliatone)

# [0.126.3](https://github.com/goliatone/go-admin/compare/v0.126.2...v0.126.3) - (2026-07-29)


New patch release: v0.126.3

## <!-- 13 -->📦 Bumps

- Bump version: v0.126.3 ([2c64173](https://github.com/goliatone/go-admin/commit/2c64173ca0665f8114e054656de02f7105150975))  - (goliatone)

## <!-- 16 -->➕ Add

- Sidebar composition ([be3673d](https://github.com/goliatone/go-admin/commit/be3673d0c7c5f7d5d5010c13a5d3af113709c636))  - (goliatone)

# [0.126.2](https://github.com/goliatone/go-admin/compare/v0.126.1...v0.126.2) - (2026-07-29)


New patch release: v0.126.2

## <!-- 1 -->🐛 Bug Fixes

- Theme sidebar and style ([ce63fbd](https://github.com/goliatone/go-admin/commit/ce63fbde9dc3a331093436c9d31d6871d558542f))  - (goliatone)
- Asset management ([9cbbebb](https://github.com/goliatone/go-admin/commit/9cbbebb38523e28d7e0c7186b6d58bd0c85dc051))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.126.2 ([96a2e38](https://github.com/goliatone/go-admin/commit/96a2e38c78dd59c21d0605d48f69f1d81bb4b6a0))  - (goliatone)

## <!-- 16 -->➕ Add

- Vendor libraries ([a40de96](https://github.com/goliatone/go-admin/commit/a40de96f2607bbd12a129a0eac51ffbea2701a3c))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update tests ([be04b8a](https://github.com/goliatone/go-admin/commit/be04b8a060ad42c107886511bc401ed59cb74115))  - (goliatone)
- Update docs ([da5ac6c](https://github.com/goliatone/go-admin/commit/da5ac6c0175eacf1d3a9280475f43a9834f0b79b))  - (goliatone)

# [0.126.1](https://github.com/goliatone/go-admin/compare/v0.126.0...v0.126.1) - (2026-07-29)


New patch release: v0.126.1

## <!-- 1 -->🐛 Bug Fixes

- Include font heading in projection ([693e1d0](https://github.com/goliatone/go-admin/commit/693e1d054c48d13a0c61f6491b0a70907a30aed9))  - (goliatone)
- Menu build process ([4d97d45](https://github.com/goliatone/go-admin/commit/4d97d452c554f8b58886c28955d8bb922b129bdb))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.126.1 ([6b033a1](https://github.com/goliatone/go-admin/commit/6b033a19cb83cc9f04f170b7c8c7afcc8cd1e1ca))  - (goliatone)

## <!-- 16 -->➕ Add

- Hide search and external asset source ([0980276](https://github.com/goliatone/go-admin/commit/0980276d67f4842ce8e9b1b52da5cef27d82c3fb))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update deps ([3177492](https://github.com/goliatone/go-admin/commit/317749290e44ed8d707f04e7ad1b9a344442a672))  - (goliatone)
- Update tests ([fcea5ad](https://github.com/goliatone/go-admin/commit/fcea5ada6d32bea7d8d403e76ae4519ca501973b))  - (goliatone)

# [0.126.0](https://github.com/goliatone/go-admin/compare/v0.125.2...v0.126.0) - (2026-07-29)


New minor release: v0.126.0

## <!-- 13 -->📦 Bumps

- Bump version: v0.126.0 ([9b7fdce](https://github.com/goliatone/go-admin/commit/9b7fdce53148a49b111435185e0a0f4c04497284))  - (goliatone)

## <!-- 16 -->➕ Add

- Form theme suport ([5264f47](https://github.com/goliatone/go-admin/commit/5264f471b3570751b4e0ac45e60400c7dbbcbb63))  - (goliatone)
- Theme support for dashboard options ([c11bbb9](https://github.com/goliatone/go-admin/commit/c11bbb975eb6eb541f94adcbe4074bb7bfa4df65))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update deps ([95f0662](https://github.com/goliatone/go-admin/commit/95f0662c203c97459dc4043ca23b65707aa2e1fb))  - (goliatone)
- Update tests ([be662e2](https://github.com/goliatone/go-admin/commit/be662e28a1e7e7fa7db87a50865e6bc8f1f6c973))  - (goliatone)

# [0.125.2](https://github.com/goliatone/go-admin/compare/v0.125.1...v0.125.2) - (2026-07-29)


New patch release: v0.125.2

## <!-- 1 -->🐛 Bug Fixes

- Reconcile theme selection ([37bc15e](https://github.com/goliatone/go-admin/commit/37bc15ee9474a86a73369351b3e16bf0b177408e))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.125.2 ([35a0d36](https://github.com/goliatone/go-admin/commit/35a0d363259cc6933d8c0e16003d6550551ff737))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update docs ([d12a7ea](https://github.com/goliatone/go-admin/commit/d12a7ea0ec6a7278a850d95c858b8488fca3a7c4))  - (goliatone)
- Update tests ([af93346](https://github.com/goliatone/go-admin/commit/af93346bc06b3dc0dc429f80f3f0b97bab134a11))  - (goliatone)

# [0.125.1](https://github.com/goliatone/go-admin/compare/v0.125.0...v0.125.1) - (2026-07-29)


New patch release: v0.125.1

## <!-- 1 -->🐛 Bug Fixes

- Lifecycle handle incomplete tasks ([59911cf](https://github.com/goliatone/go-admin/commit/59911cf66e2f577baba47ccbfd95f564c19a938d))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.125.1 ([0057994](https://github.com/goliatone/go-admin/commit/0057994a3dcea7a4896b82dc3a3206887b16c5cc))  - (goliatone)

## <!-- 16 -->➕ Add

- Update admin-shell example ([87b995d](https://github.com/goliatone/go-admin/commit/87b995df68c73a11f935272b906e748e6bab5da2))  - (goliatone)
- Safe render merge strategy ([f60bdb6](https://github.com/goliatone/go-admin/commit/f60bdb6c9b9fd5753415819d0e7845936ea9a111))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update deps ([e77ae63](https://github.com/goliatone/go-admin/commit/e77ae631962d04501c970128c466ab337f90b6f4))  - (goliatone)
- Update tests ([967ada8](https://github.com/goliatone/go-admin/commit/967ada84e26ef5a5e04aba12aa846e0cb4b9f4b8))  - (goliatone)

# [0.125.0](https://github.com/goliatone/go-admin/compare/v0.124.1...v0.125.0) - (2026-07-28)


New minor release: v0.125.0

## <!-- 1 -->🐛 Bug Fixes

- Theme css selector ([4877a42](https://github.com/goliatone/go-admin/commit/4877a42543938e997a0db2f5ded950a344011374))  - (goliatone)
- Css tokens ([8aca3e3](https://github.com/goliatone/go-admin/commit/8aca3e33922c231a3a07435c6853d6a02a8d9cfa))  - (goliatone)
- Datagrid expose stable toolbar, filter, surface ([9a29dbd](https://github.com/goliatone/go-admin/commit/9a29dbd084660f24f58f9db976271a58d0bf2e79))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.125.0 ([06a2612](https://github.com/goliatone/go-admin/commit/06a26123badb7977e13d63e3bd11cf99225efef3))  - (goliatone)

## <!-- 16 -->➕ Add

- Better theme support ([10640cf](https://github.com/goliatone/go-admin/commit/10640cf38c77fc1dd0da81f6803f836539b64882))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update docs ([835417a](https://github.com/goliatone/go-admin/commit/835417a25a3fdf7f63f33cfaee1735e87626951c))  - (goliatone)
- Update examples ([21299a3](https://github.com/goliatone/go-admin/commit/21299a3d8074e5877aa905af2f0097dbc2c0cb14))  - (goliatone)
- Update deps ([3298cbe](https://github.com/goliatone/go-admin/commit/3298cbe3d90fb5a8bd33d8331a7cfb7b6f8e2817))  - (goliatone)
- Code quality ([2443568](https://github.com/goliatone/go-admin/commit/24435689067bcc0b4d96ab527b45bf174d4cb5ef))  - (goliatone)
- Update tests ([72cfc97](https://github.com/goliatone/go-admin/commit/72cfc97c9c5383bd9afd6c1330cd645db285f0e3))  - (goliatone)

# [0.124.1](https://github.com/goliatone/go-admin/compare/v0.124.0...v0.124.1) - (2026-07-27)


New patch release: v0.124.1

## <!-- 1 -->🐛 Bug Fixes

- Command runs panel show details ([60b319a](https://github.com/goliatone/go-admin/commit/60b319a5ab63a3c0adbde07152558eaa101a1ecf))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.124.1 ([6f196c5](https://github.com/goliatone/go-admin/commit/6f196c5494b4a2d8100aed004515a8bd9d8184d0))  - (goliatone)

# [0.124.0](https://github.com/goliatone/go-admin/compare/v0.123.1...v0.124.0) - (2026-07-27)


New minor release: v0.124.0

## <!-- 13 -->📦 Bumps

- Bump version: v0.124.0 ([57249b1](https://github.com/goliatone/go-admin/commit/57249b1fb20a148402f1b036bac4efc2d8b8c618))  - (goliatone)

## <!-- 16 -->➕ Add

- Command launcher and debug integration ([69907ad](https://github.com/goliatone/go-admin/commit/69907adfd6ee63700d00ab7c7e447784d57070c2))  - (goliatone)
- Command launcher updates ([21be16f](https://github.com/goliatone/go-admin/commit/21be16f04a994018b9bfa82a32e0b81d260c9058))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Code quality ([a34856f](https://github.com/goliatone/go-admin/commit/a34856f2fc69c19148d5c2effdb2880b14a4696c))  - (goliatone)
- Update docs ([f849f10](https://github.com/goliatone/go-admin/commit/f849f10a9a866c2fae096cbfff24be4bd58f625d))  - (goliatone)

# [0.123.1](https://github.com/goliatone/go-admin/compare/v0.123.0...v0.123.1) - (2026-07-24)


New patch release: v0.123.1

## <!-- 1 -->🐛 Bug Fixes

- Code quality ([37d793f](https://github.com/goliatone/go-admin/commit/37d793fd37e25c8d111581206a1cf8fad24783ec))  - (goliatone)
- Png validation and error handling ([2f29694](https://github.com/goliatone/go-admin/commit/2f29694ee0e89810ebe87c3b5ad263b0fce6f1c2))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.123.1 ([7ea9211](https://github.com/goliatone/go-admin/commit/7ea9211fe8832b5726a78b37060d73638635e4b2))  - (goliatone)

## <!-- 16 -->➕ Add

- Deterministic identity persona ([194f4d2](https://github.com/goliatone/go-admin/commit/194f4d2fe2d888b93c70311796f2060831cf9fdf))  - (goliatone)
- Deployment persona ([3a3dbb1](https://github.com/goliatone/go-admin/commit/3a3dbb1e6cf674e9f9c4f3be5a57a9a0a58abf5a))  - (goliatone)
- Deployment identity ([401fdf5](https://github.com/goliatone/go-admin/commit/401fdf5eef02aa7ec995ddd20c2b7152827103a0))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update tests ([ae1f5c7](https://github.com/goliatone/go-admin/commit/ae1f5c731e38497908508df6ef476701f709d5e8))  - (goliatone)
- Update testsg ([053171c](https://github.com/goliatone/go-admin/commit/053171ca94692619b274fbca20daa0f2e74518d9))  - (goliatone)
- Code quality ([c86e3ef](https://github.com/goliatone/go-admin/commit/c86e3ef63574dd053a2df5c733b171ee0dfe5db8))  - (goliatone)
- Update examples ([5da91a9](https://github.com/goliatone/go-admin/commit/5da91a9ea67420bd2340f570e9521ead103321ad))  - (goliatone)
- Update docs ([f166faa](https://github.com/goliatone/go-admin/commit/f166faac3399be4500893d9bb13da32491df02b0))  - (goliatone)

# [0.123.0](https://github.com/goliatone/go-admin/compare/v0.122.0...v0.123.0) - (2026-07-24)


New minor release: v0.123.0

## <!-- 13 -->📦 Bumps

- Bump version: v0.123.0 ([62e7f27](https://github.com/goliatone/go-admin/commit/62e7f27892fd6f253902cf449b523e6f83da189b))  - (goliatone)

## <!-- 16 -->➕ Add

- Debug console updates ([906467d](https://github.com/goliatone/go-admin/commit/906467d286029f1890e7889f1bf79cf639a50128))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update docs ([dddc6ee](https://github.com/goliatone/go-admin/commit/dddc6ee69a5b51e66a35a0d4ac1c5aedb9e02fe5))  - (goliatone)
- Update testsg ([07ad921](https://github.com/goliatone/go-admin/commit/07ad921701544e6b8dde96dc045f308d4c13cc97))  - (goliatone)

# [0.122.0](https://github.com/goliatone/go-admin/compare/v0.121.7...v0.122.0) - (2026-07-23)


New minor release: v0.122.0

## <!-- 1 -->🐛 Bug Fixes

- Test setup ([acbfffe](https://github.com/goliatone/go-admin/commit/acbfffe2b3e68ab24be250e1f7bb1eb5b90ec305))  - (goliatone)
- Code quality ([dd18706](https://github.com/goliatone/go-admin/commit/dd1870699d51f2817191a484dc036ef63cdccb24))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.122.0 ([83a102b](https://github.com/goliatone/go-admin/commit/83a102b4a73e19c209bcb5965835c225de794839))  - (goliatone)

## <!-- 16 -->➕ Add

- Menu construction flow ([fcbac51](https://github.com/goliatone/go-admin/commit/fcbac51328031ccad18b8579d1979bfecce12fe1))  - (goliatone)
- Debug panel for deployment id ([e3c7009](https://github.com/goliatone/go-admin/commit/e3c70099d8534abcb82534378050c27c37870ee2))  - (goliatone)
- Error presenter ([dfa4d6e](https://github.com/goliatone/go-admin/commit/dfa4d6e54ca7dcebd35e5e2b406e58f0d9fae232))  - (goliatone)
- Menu exists check ([6d2fdc5](https://github.com/goliatone/go-admin/commit/6d2fdc5d9279be7a46d5fe349d0501590525db75))  - (goliatone)
- Navigation helpers ([0740888](https://github.com/goliatone/go-admin/commit/0740888df63b2b01a083a2220c4a8726c8963e54))  - (goliatone)
- Debug toolbar deployment identity ([df380f1](https://github.com/goliatone/go-admin/commit/df380f1c24b1b9e410c3013ad79d5e9d8984bb01))  - (goliatone)
- Error presenter include app info and deployment identity ([9c0c004](https://github.com/goliatone/go-admin/commit/9c0c0048d175a73a3bcdf938df3863f16c193492))  - (goliatone)
- Deployment identity ([3f713f4](https://github.com/goliatone/go-admin/commit/3f713f4bcfea7ab043e0db79c44a4bdddb32d096))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update docs ([15470d7](https://github.com/goliatone/go-admin/commit/15470d760f277a3474617310fea3a94b56068344))  - (goliatone)
- Update examples ([188e171](https://github.com/goliatone/go-admin/commit/188e1713a57e3d63e6ae79433393545a6f4e088b))  - (goliatone)
- Update tests ([e0fdf46](https://github.com/goliatone/go-admin/commit/e0fdf46854f9febeff4f128990d5de3de180ba26))  - (goliatone)

# [0.121.7](https://github.com/goliatone/go-admin/compare/v0.121.6...v0.121.7) - (2026-07-23)


New patch release: v0.121.7

## <!-- 1 -->🐛 Bug Fixes

- Websocket connection management ([ff0b318](https://github.com/goliatone/go-admin/commit/ff0b31872f5ff7fe1ecbb93c10550cafd24a5769))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.121.7 ([b8f4c37](https://github.com/goliatone/go-admin/commit/b8f4c37c14bd3f7596a820a40d75966fcffba406))  - (goliatone)

## <!-- 16 -->➕ Add

- Subscribe collector update ([4abf5c5](https://github.com/goliatone/go-admin/commit/4abf5c5e45df3fc10af662bda0346de742ffeb2b))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update deps ([e89b391](https://github.com/goliatone/go-admin/commit/e89b3917362cded2340c9205d330b42fe3df9fe6))  - (goliatone)
- Update tests ([9674667](https://github.com/goliatone/go-admin/commit/96746670f1a3680646179af80a53dbb7f067eeee))  - (goliatone)

# [0.121.6](https://github.com/goliatone/go-admin/compare/v0.121.5...v0.121.6) - (2026-07-23)


New patch release: v0.121.6

## <!-- 1 -->🐛 Bug Fixes

- Websocket reconnect ([fb5e80c](https://github.com/goliatone/go-admin/commit/fb5e80c70936a936990d1b1d8a1b664a8bbd2525))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.121.6 ([34e51ba](https://github.com/goliatone/go-admin/commit/34e51bab15704dbe593914f23ed4df6eeb131b9d))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update tests ([7ffc026](https://github.com/goliatone/go-admin/commit/7ffc026777888dc6cd33871e8d0fade1b35600ee))  - (goliatone)

# [0.121.5](https://github.com/goliatone/go-admin/compare/v0.121.4...v0.121.5) - (2026-07-22)


New patch release: v0.121.5

## <!-- 13 -->📦 Bumps

- Bump version: v0.121.5 ([42cfd5b](https://github.com/goliatone/go-admin/commit/42cfd5b5a29c32bb068569bdd0a876ed89355c47))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update deps ([d8463fa](https://github.com/goliatone/go-admin/commit/d8463fa89c0fecf3762d37d5e44ff1dad1074c0f))  - (goliatone)
- Update error handler ([355d68c](https://github.com/goliatone/go-admin/commit/355d68ca13b6fdd5ec2e5f754e7134edc6af9172))  - (goliatone)
- Update tests ([0b30df6](https://github.com/goliatone/go-admin/commit/0b30df6051202a5d6c1b89b331e6f0d57dd40117))  - (goliatone)

# [0.121.4](https://github.com/goliatone/go-admin/compare/v0.121.3...v0.121.4) - (2026-07-22)


New patch release: v0.121.4

## <!-- 1 -->🐛 Bug Fixes

- Websocket handler ([7be2b72](https://github.com/goliatone/go-admin/commit/7be2b723b164b4034df07cd9a029b10cd73bd497))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.121.4 ([cebd8d2](https://github.com/goliatone/go-admin/commit/cebd8d28ea533c2aa9b91654fb7d7aa82ec18610))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update tasks ([a11d851](https://github.com/goliatone/go-admin/commit/a11d8514fb8923c94f234758d5e1849632899127))  - (goliatone)
- Update tests ([e8955ed](https://github.com/goliatone/go-admin/commit/e8955edcbcea5e066ff5dfbdc33b7bd3fb50c5cf))  - (goliatone)
- Update deps ([7bf7c1e](https://github.com/goliatone/go-admin/commit/7bf7c1e9b97b53d9452380fd8ecc4e880013ec54))  - (goliatone)

# [0.121.3](https://github.com/goliatone/go-admin/compare/v0.121.2...v0.121.3) - (2026-07-22)


New patch release: v0.121.3

## <!-- 1 -->🐛 Bug Fixes

- Release task ([0149818](https://github.com/goliatone/go-admin/commit/0149818c05f6eaea4592f451bbecfe36e17c0263))  - (goliatone)
- Inflgiht events ([1f3a4cd](https://github.com/goliatone/go-admin/commit/1f3a4cd8f8dcdbd72b2c3034fe6aee4398783b38))  - (goliatone)
- Command options URL ([ae20bfb](https://github.com/goliatone/go-admin/commit/ae20bfbfa5f1c9286b1ba25eb3952b0e6985bcbe))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.121.3 ([bc004e9](https://github.com/goliatone/go-admin/commit/bc004e90e461312779d39de959ee3bd2656b0e0e))  - (goliatone)

## <!-- 16 -->➕ Add

- Command run management ([7960e12](https://github.com/goliatone/go-admin/commit/7960e126c75a274a3385acb87efc36ab5a8831e5))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update tasks ([3d4f713](https://github.com/goliatone/go-admin/commit/3d4f713a54b81f8fe41c86c0babf0a081474c1c5))  - (goliatone)
- Update tests ([94e1507](https://github.com/goliatone/go-admin/commit/94e15076b50933b4eef07b51c7bef1dbaca1a215))  - (goliatone)
- Update deps ([192bd68](https://github.com/goliatone/go-admin/commit/192bd68f69c740833d51c0e01eecdb67d8fc7a1b))  - (goliatone)
- Udpate deps ([8adcd56](https://github.com/goliatone/go-admin/commit/8adcd56cdfd47a2282bbcc6c2695ff431ae2775e))  - (goliatone)
- Update test ([f1382f7](https://github.com/goliatone/go-admin/commit/f1382f74c643a7d8a6f8da27910cc47e859072d7))  - (goliatone)
- Update docs ([8182b4a](https://github.com/goliatone/go-admin/commit/8182b4a6ad94a944fb88de354c1b0275975221e9))  - (goliatone)

# [0.121.2](https://github.com/goliatone/go-admin/compare/v0.121.1...v0.121.2) - (2026-07-22)


New patch release: v0.121.2

## <!-- 1 -->🐛 Bug Fixes

- Handling of command options in url ([d0ce498](https://github.com/goliatone/go-admin/commit/d0ce498c90e41a1316a9b5c997223918997b9ff8))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.121.2 ([1f731fc](https://github.com/goliatone/go-admin/commit/1f731fc8f44de04fd0828360d4ebd2a072bdd41c))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update deps ([68f6a20](https://github.com/goliatone/go-admin/commit/68f6a2014e42ee57a5d0119af723f76b9a5bc8e5))  - (goliatone)
- Update test ([47343c1](https://github.com/goliatone/go-admin/commit/47343c1f3df505a906f17df7a058b88473d722bc))  - (goliatone)

# [0.121.1](https://github.com/goliatone/go-admin/compare/v0.121.0...v0.121.1) - (2026-07-22)


New patch release: v0.121.1

## <!-- 1 -->🐛 Bug Fixes

- Asset loading ([92ce58a](https://github.com/goliatone/go-admin/commit/92ce58ac322fcfbcfa8754f890b8db1fb431e715))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.121.1 ([183f794](https://github.com/goliatone/go-admin/commit/183f79443ec1063458c5bc95f316db6c211ac6de))  - (goliatone)

## <!-- 16 -->➕ Add

- Fix: debug layout dashboard layout ([b4770e4](https://github.com/goliatone/go-admin/commit/b4770e4c4549ad89deaab1e1ec2b89939aff6f7a))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update docs ([76bc1df](https://github.com/goliatone/go-admin/commit/76bc1dfd012183dc3eb2b437721279892bd6ddb8))  - (goliatone)
- Update test ([a2a8131](https://github.com/goliatone/go-admin/commit/a2a8131929380a3b4b82ece454d999df9a718f4b))  - (goliatone)

# [0.121.0](https://github.com/goliatone/go-admin/compare/v0.120.3...v0.121.0) - (2026-07-22)


New minor release: v0.121.0

## <!-- 13 -->📦 Bumps

- Bump version: v0.121.0 ([489eadc](https://github.com/goliatone/go-admin/commit/489eadced1e8bab21cdbe744f79cb0259aecd8bd))  - (goliatone)

## <!-- 16 -->➕ Add

- Debug collector panel snapshoot with context ([bf490d8](https://github.com/goliatone/go-admin/commit/bf490d84b42367d08c5f43fa6ae10fb371d562aa))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update test ([94994a7](https://github.com/goliatone/go-admin/commit/94994a7a98cdb2301f8ac3b8b515e5f919e1d2c8))  - (goliatone)

# [0.120.3](https://github.com/goliatone/go-admin/compare/v0.120.2...v0.120.3) - (2026-07-22)


New patch release: v0.120.3

## <!-- 13 -->📦 Bumps

- Bump version: v0.120.3 ([e79e49f](https://github.com/goliatone/go-admin/commit/e79e49f1edf9dbd877b8ad524c759dd4794f47a9))  - (goliatone)

## <!-- 16 -->➕ Add

- Dashboard assets management registration ([46b080a](https://github.com/goliatone/go-admin/commit/46b080a1fd5bbba22a34e32a8a9dd2df46430817))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update deps ([929dd72](https://github.com/goliatone/go-admin/commit/929dd7267e6003d84b1bcc277c1f9c9c2ff4c6ab))  - (goliatone)
- Update test ([075f651](https://github.com/goliatone/go-admin/commit/075f65116e5b2fcf450e3101237da1baf9cb1012))  - (goliatone)

# [0.120.2](https://github.com/goliatone/go-admin/compare/v0.120.1...v0.120.2) - (2026-07-22)


New patch release: v0.120.2

## <!-- 13 -->📦 Bumps

- Bump version: v0.120.2 ([5b9fb6a](https://github.com/goliatone/go-admin/commit/5b9fb6a849740dd2c788f05a8e602c4bc163287f))  - (goliatone)

## <!-- 16 -->➕ Add

- Register module contract ([8c3af2f](https://github.com/goliatone/go-admin/commit/8c3af2ff8705337b18ea8e3980410c1f6450f33c))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update docs ([dc94fd9](https://github.com/goliatone/go-admin/commit/dc94fd9affdceff7b7cb493b595f88aea5303824))  - (goliatone)
- Update deps ([382750c](https://github.com/goliatone/go-admin/commit/382750cb3e9903dfff8780ec3c86cc5adb4400e7))  - (goliatone)
- Update test ([52bdc1c](https://github.com/goliatone/go-admin/commit/52bdc1cd03d23dd154a94b71fbd65ed8a35a7616))  - (goliatone)

# [0.120.1](https://github.com/goliatone/go-admin/compare/v0.120.0...v0.120.1) - (2026-07-22)


New patch release: v0.120.1

## <!-- 1 -->🐛 Bug Fixes

- Resolve admin base path ([e53d311](https://github.com/goliatone/go-admin/commit/e53d31151e6568bc9e6c9bef812f259b43bd22fb))  - (goliatone)
- Named routes ([705c81c](https://github.com/goliatone/go-admin/commit/705c81c06a9db64394facb9a846f1b3f043eca96))  - (goliatone)
- Doctor checks for routes ([55ada75](https://github.com/goliatone/go-admin/commit/55ada755c05a7b1edcc2f81fa0397420d0e7a1f8))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.120.1 ([d8a76b6](https://github.com/goliatone/go-admin/commit/d8a76b6a22668f3ab116e0c540853a8275840ef1))  - (goliatone)

## <!-- 16 -->➕ Add

- Doctor checks for routes ([1b1ed08](https://github.com/goliatone/go-admin/commit/1b1ed08ac72836601556b7ff51a7064146f1da8b))  - (goliatone)
- Ui and api routes ([4f40ded](https://github.com/goliatone/go-admin/commit/4f40dedd7598c139f3cb38569de09d14997024cb))  - (goliatone)
- Named routes ([8eaaf1b](https://github.com/goliatone/go-admin/commit/8eaaf1beffcd35d8521f81b7ab9c5b7f1884fb32))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update deps ([2900caa](https://github.com/goliatone/go-admin/commit/2900caa00eace77d08c4db13d7ef7ac468648cc5))  - (goliatone)
- Update test ([3a4d634](https://github.com/goliatone/go-admin/commit/3a4d634b28db305be268a918e017bed68203eec5))  - (goliatone)

# [0.120.0](https://github.com/goliatone/go-admin/compare/v0.119.1...v0.120.0) - (2026-07-21)


New minor release: v0.120.0

## <!-- 13 -->📦 Bumps

- Bump version: v0.120.0 ([bc47a9f](https://github.com/goliatone/go-admin/commit/bc47a9f576b72820945a0d3bdb57a7bda938eb9d))  - (goliatone)

## <!-- 16 -->➕ Add

- Routing report for doctor ([eabfda2](https://github.com/goliatone/go-admin/commit/eabfda2901abde142eb45c810fb8229f2270af5f))  - (goliatone)
- Routing preserve prefixes ([fa709ea](https://github.com/goliatone/go-admin/commit/fa709ea58a15a59da68e9946840613243b8713a6))  - (goliatone)
- Expose command launcher action id ([2fafa9d](https://github.com/goliatone/go-admin/commit/2fafa9dc9810ea0f0764ffb9d7be6778cf281709))  - (goliatone)
- Router try replace with options ([703760c](https://github.com/goliatone/go-admin/commit/703760c1bbc359303a2d5ff72724466f074fb1c0))  - (goliatone)
- Doctor checks for routes ([44b53a1](https://github.com/goliatone/go-admin/commit/44b53a1a9990d392cdc8f05d49e2a1f8ccfd2860))  - (goliatone)
- Routing keep preserved prefixes ([3272997](https://github.com/goliatone/go-admin/commit/3272997ee2db6fa12f2328179adad44de42b22b7))  - (goliatone)
- Doctor navigation and shared panels ([c743361](https://github.com/goliatone/go-admin/commit/c7433616bbad265b260b148fecd836fca4954533))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update docs ([ab0c58d](https://github.com/goliatone/go-admin/commit/ab0c58d3ccfce87dedebf42a06ba100edffa9112))  - (goliatone)
- Update deps ([748b4cf](https://github.com/goliatone/go-admin/commit/748b4cf57189ecb8a0ff81fc2fde1132ef7585ea))  - (goliatone)
- Update tests ([b8503cf](https://github.com/goliatone/go-admin/commit/b8503cf2d5e6298ad4e94180d95a4e0b5ca52a21))  - (goliatone)

# [0.119.1](https://github.com/goliatone/go-admin/compare/v0.119.0...v0.119.1) - (2026-07-21)


New patch release: v0.119.1

## <!-- 13 -->📦 Bumps

- Bump version: v0.119.1 ([4a0ebbe](https://github.com/goliatone/go-admin/commit/4a0ebbe3a02617a39f2a2cd90982e3b81c682ff1))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update tests ([1e9f827](https://github.com/goliatone/go-admin/commit/1e9f8271d057e604c502c60c21f0b84028958c52))  - (goliatone)
- Update deps ([52d5535](https://github.com/goliatone/go-admin/commit/52d5535ae05b2d3544ccda253530f0a4c148e9aa))  - (goliatone)

# [0.119.0](https://github.com/goliatone/go-admin/compare/v0.118.3...v0.119.0) - (2026-07-21)


New minor release: v0.119.0

## <!-- 13 -->📦 Bumps

- Bump version: v0.119.0 ([c9e08df](https://github.com/goliatone/go-admin/commit/c9e08dfbab2f5b320092c445fbf0eda0566dd07e))  - (goliatone)

## <!-- 16 -->➕ Add

- Mount router helper ([51790bc](https://github.com/goliatone/go-admin/commit/51790bc034dde1323db8e2c086f4d45bf63dfaa9))  - (goliatone)
- Debug log panel improvements ([ec6a61b](https://github.com/goliatone/go-admin/commit/ec6a61ba0dba43020218682d2d7ce028a97bce63))  - (goliatone)
- Try replace route setup ([310335e](https://github.com/goliatone/go-admin/commit/310335e76ad7bf9706060fb834122d1505793728))  - (goliatone)
- Doctor route check ([39bfeb7](https://github.com/goliatone/go-admin/commit/39bfeb7a7f3ac95c309ee210d588c462782263f4))  - (goliatone)
- New debug log handler provider ([cff2273](https://github.com/goliatone/go-admin/commit/cff2273d5c22da3b30ec2a0213c70795f1f9ec61))  - (goliatone)
- Debug log normalizer ([9e95322](https://github.com/goliatone/go-admin/commit/9e95322a7057fa21cedf66222b5f1924c7737058))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update docs ([8ffbd4b](https://github.com/goliatone/go-admin/commit/8ffbd4b355f7640988b7d0349ec32930e9eeae31))  - (goliatone)
- Update tests ([b110ead](https://github.com/goliatone/go-admin/commit/b110eadf80f73b9f110369f8c1867f81d4c492fa))  - (goliatone)
- Update deps ([a31e856](https://github.com/goliatone/go-admin/commit/a31e8565b6bcab9e35fb4d493940a2c546876f9b))  - (goliatone)

# [0.118.3](https://github.com/goliatone/go-admin/compare/v0.118.2...v0.118.3) - (2026-07-21)


New patch release: v0.118.3

## <!-- 13 -->📦 Bumps

- Bump version: v0.118.3 ([816a26b](https://github.com/goliatone/go-admin/commit/816a26bd70b9c58429b129809a849abcbb381df2))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update deps ([281849d](https://github.com/goliatone/go-admin/commit/281849d7e0cdec0376d279acdde4d3eb8642c264))  - (goliatone)

# [0.118.2](https://github.com/goliatone/go-admin/compare/v0.118.1...v0.118.2) - (2026-07-21)


New patch release: v0.118.2

## <!-- 13 -->📦 Bumps

- Bump version: v0.118.2 ([130c432](https://github.com/goliatone/go-admin/commit/130c432a9e9d419c8094be4968998dd25f8afa45))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update deps ([4332b54](https://github.com/goliatone/go-admin/commit/4332b544f84f988d9421563e9cb604b3c2ddcfb5))  - (goliatone)

# [0.118.1](https://github.com/goliatone/go-admin/compare/v0.118.0...v0.118.1) - (2026-07-21)


New patch release: v0.118.1

## <!-- 13 -->📦 Bumps

- Bump version: v0.118.1 ([3716dd0](https://github.com/goliatone/go-admin/commit/3716dd030960e9c2253d78e857e69adb5c2dcc43))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update deps ([b5d5149](https://github.com/goliatone/go-admin/commit/b5d5149e9047530263ee19641ded7b698cd1d26b))  - (goliatone)
- Update examples ([c7fec88](https://github.com/goliatone/go-admin/commit/c7fec886e78d8b2194cd5089883611a453e13c82))  - (goliatone)

# [0.118.0](https://github.com/goliatone/go-admin/compare/v0.117.0...v0.118.0) - (2026-07-20)


New minor release: v0.118.0

## <!-- 13 -->📦 Bumps

- Bump version: v0.118.0 ([ad9fcb5](https://github.com/goliatone/go-admin/commit/ad9fcb5d4c379d9e867fc4b06b433abf6ed4fb8e))  - (goliatone)

## <!-- 16 -->➕ Add

- Search limits and grouping ([3da8ccb](https://github.com/goliatone/go-admin/commit/3da8ccbd3b2f4ce46a480fd5ba57d57c9e913c09))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update deps ([34491eb](https://github.com/goliatone/go-admin/commit/34491eb7f4d4431e8501c6e0f38a51abde1a86b5))  - (goliatone)

# [0.117.0](https://github.com/goliatone/go-admin/compare/v0.116.0...v0.117.0) - (2026-07-20)


New minor release: v0.117.0

## <!-- 13 -->📦 Bumps

- Bump version: v0.117.0 ([7b8552a](https://github.com/goliatone/go-admin/commit/7b8552a7f9f31c0b01f7e4f0568a53ec4951afc3))  - (goliatone)

## <!-- 16 -->➕ Add

- Search evidence, counts, filters and safety policies, candidate ceilings ([326f18e](https://github.com/goliatone/go-admin/commit/326f18e135a76330a320127826ec6cade747a612))  - (goliatone)
- Search policy validation ([91218fc](https://github.com/goliatone/go-admin/commit/91218fc1e497f82e4c2bbaa11efacd114b4b4b57))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update deps ([fa0f2d9](https://github.com/goliatone/go-admin/commit/fa0f2d9357f405822b5b87d3a4f903338580c03b))  - (goliatone)
- Update docs ([69a42ff](https://github.com/goliatone/go-admin/commit/69a42ff3d2eea86fdbc24b1e000257201e714bac))  - (goliatone)
- Update tests ([60abdc7](https://github.com/goliatone/go-admin/commit/60abdc7f491e516a2dfdeb5297d863972d00076d))  - (goliatone)

# [0.116.0](https://github.com/goliatone/go-admin/compare/v0.115.3...v0.116.0) - (2026-07-20)


New minor release: v0.116.0

## <!-- 1 -->🐛 Bug Fixes

- Maker output ([024a70c](https://github.com/goliatone/go-admin/commit/024a70c98c41085340a004a3a233c5561683035f))  - (goliatone)
- Error presenter and mapping ([5f94649](https://github.com/goliatone/go-admin/commit/5f94649e7b983b58f8cdfe33834c9ca218e64a84))  - (goliatone)
- Add default background ([6ca4f46](https://github.com/goliatone/go-admin/commit/6ca4f46f161d9381559d2d7e43a990fa352cfe3d))  - (goliatone)
- Command launcher formgen ([a31fb13](https://github.com/goliatone/go-admin/commit/a31fb134df87adab9f4711a550905e25e7065890))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.116.0 ([c91ef8e](https://github.com/goliatone/go-admin/commit/c91ef8eb9a1478cff215a66b8f0f60dc8525ef38))  - (goliatone)

## <!-- 16 -->➕ Add

- Action resolver for registry ([56d2ece](https://github.com/goliatone/go-admin/commit/56d2ecedff4207a0470a9584a459caf09e945bf5))  - (goliatone)
- Command registration in panel ([5a10096](https://github.com/goliatone/go-admin/commit/5a10096b8caa64977a6ed02536719f75a0d523ba))  - (goliatone)
- Debug panel command launcher ([559a0ad](https://github.com/goliatone/go-admin/commit/559a0adfeb3707453a762a756e325d10b56149c2))  - (goliatone)

## <!-- 30 -->📝 Other

- PR [#6](https://github.com/goliatone/go-admin/pull/6): launcher formgen ([fa9b1d1](https://github.com/goliatone/go-admin/commit/fa9b1d1a0ce08d4a9ea3347642d67fe30e44481c))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Code quality ([0d353dd](https://github.com/goliatone/go-admin/commit/0d353ddd9427c3d70f7d50cd37fdc553be8c0381))  - (goliatone)
- Update tests ([3917c40](https://github.com/goliatone/go-admin/commit/3917c40a520667d1c142b7c8f5f017fa259c3f18))  - (goliatone)
- Update deps ([5f81db3](https://github.com/goliatone/go-admin/commit/5f81db3b6e9c8d75bc38ed13be280c917300dd1b))  - (goliatone)
- Update examples ([dfe664b](https://github.com/goliatone/go-admin/commit/dfe664b59efe7b39c229b068c05291fa63d34f2c))  - (goliatone)
- Update docs ([f862847](https://github.com/goliatone/go-admin/commit/f862847d1a7e59f571c181e8d0ecd021ee6f10b4))  - (goliatone)

# [0.115.3](https://github.com/goliatone/go-admin/compare/v0.115.2...v0.115.3) - (2026-07-16)


New patch release: v0.115.3

## <!-- 1 -->🐛 Bug Fixes

- Check shutdown cycles ([92bb988](https://github.com/goliatone/go-admin/commit/92bb9886e23d3adf6fcb1d6c3a42b4b05b3d841c))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.115.3 ([cd3c92f](https://github.com/goliatone/go-admin/commit/cd3c92f2afc4a1a3d41a867adf040cd5ae61fac8))  - (goliatone)

## <!-- 16 -->➕ Add

- Check delivery provenance ([01a87f7](https://github.com/goliatone/go-admin/commit/01a87f79795ba2d95bb1f555fb4705b7e7902d95))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update deps ([87beae6](https://github.com/goliatone/go-admin/commit/87beae6d313555acca02d097c47d0c09546e5564))  - (goliatone)
- Update tests ([d18ff2b](https://github.com/goliatone/go-admin/commit/d18ff2ba590c820d2e73dd46db07bedb672b5c6f))  - (goliatone)

# [0.115.2](https://github.com/goliatone/go-admin/compare/v0.115.1...v0.115.2) - (2026-07-15)


New patch release: v0.115.2

## <!-- 13 -->📦 Bumps

- Bump version: v0.115.2 ([5eba37e](https://github.com/goliatone/go-admin/commit/5eba37e15bd3ebbc16f98e4e64949b521550a9f3))  - (goliatone)

## <!-- 16 -->➕ Add

- Explicit retryable shutdown semantics ([7db6273](https://github.com/goliatone/go-admin/commit/7db6273eeff6e4fba500e6b72394ec9a22e89795))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update deps ([d932246](https://github.com/goliatone/go-admin/commit/d9322461ad8814cad4ae2cfbd38840b7f0427779))  - (goliatone)

# [0.115.1](https://github.com/goliatone/go-admin/compare/v0.115.0...v0.115.1) - (2026-07-15)


New patch release: v0.115.1

## <!-- 1 -->🐛 Bug Fixes

- Conditional template update ([5ace492](https://github.com/goliatone/go-admin/commit/5ace4920f5309df606fd394dde9f2b8efcfdbda6))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.115.1 ([3a43265](https://github.com/goliatone/go-admin/commit/3a4326563dc18c53aeadcbda58157db118a8d2a2))  - (goliatone)

## <!-- 16 -->➕ Add

- Include provenance in template ([f15f718](https://github.com/goliatone/go-admin/commit/f15f71809d26abe98df8db780d270e84cbeed7fa))  - (goliatone)
- Background task to lifecycle ([0cb8a79](https://github.com/goliatone/go-admin/commit/0cb8a79505fbf374599d365f81fdf4d20859fd18))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Code quality ([7449723](https://github.com/goliatone/go-admin/commit/7449723b05bd2439837ac0490e542847df448338))  - (goliatone)
- Update deps ([ec1a5e1](https://github.com/goliatone/go-admin/commit/ec1a5e1589c18bec078d967fcc00973cbe66bdb1))  - (goliatone)
- Update tests ([446becd](https://github.com/goliatone/go-admin/commit/446becd4eb07eeb753f6d2b4921d157fa21dc5d4))  - (goliatone)

# [0.115.0](https://github.com/goliatone/go-admin/compare/v0.114.5...v0.115.0) - (2026-07-15)


New minor release: v0.115.0

## <!-- 13 -->📦 Bumps

- Bump version: v0.115.0 ([97705c9](https://github.com/goliatone/go-admin/commit/97705c9f7d2ef8c482db016e7610457c7e794bb0))  - (goliatone)

## <!-- 16 -->➕ Add

- Panic error handler ([769c77f](https://github.com/goliatone/go-admin/commit/769c77f362d90bdac98b53380c251f6de28f9a84))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update deps ([a73a185](https://github.com/goliatone/go-admin/commit/a73a185f72e6d196a263388b5027574ac8d91209))  - (goliatone)
- Update tests ([f147cbf](https://github.com/goliatone/go-admin/commit/f147cbfd0e30e3a298489ce63b10eeb705516f69))  - (goliatone)

# [0.114.5](https://github.com/goliatone/go-admin/compare/v0.114.4...v0.114.5) - (2026-07-15)


New patch release: v0.114.5

## <!-- 1 -->🐛 Bug Fixes

- Code quality ([f63ec05](https://github.com/goliatone/go-admin/commit/f63ec05e71c53a3de79388c25566fcc63a861b34))  - (goliatone)
- Render command fields ([522c65d](https://github.com/goliatone/go-admin/commit/522c65d977f3def660e26c10a89f8e1751ec8a65))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.114.5 ([8785946](https://github.com/goliatone/go-admin/commit/8785946462d4cf18225631c71f5990921e672078))  - (goliatone)

# [0.114.4](https://github.com/goliatone/go-admin/compare/v0.114.3...v0.114.4) - (2026-07-15)


New patch release: v0.114.4

## <!-- 13 -->📦 Bumps

- Bump version: v0.114.4 ([6266e55](https://github.com/goliatone/go-admin/commit/6266e555d91cdaed4134a4eaeb00f15a8e53082d))  - (goliatone)

## <!-- 16 -->➕ Add

- Debug panel command info include meta ([3e45017](https://github.com/goliatone/go-admin/commit/3e45017a97ee6a1e9769771531e98b27e490b633))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update docs ([1126970](https://github.com/goliatone/go-admin/commit/1126970486d6a0a54e702ab15dc74d27fd2af7ea))  - (goliatone)
- Update tests ([7e88974](https://github.com/goliatone/go-admin/commit/7e88974383a2e67fcb606630432d4f529f4ae1b7))  - (goliatone)

# [0.114.3](https://github.com/goliatone/go-admin/compare/v0.114.2...v0.114.3) - (2026-07-15)


New patch release: v0.114.3

## <!-- 1 -->🐛 Bug Fixes

- Debug transport middleware auth ([e08a567](https://github.com/goliatone/go-admin/commit/e08a56757e7e70bfcf2818ff7978c1022a38326e))  - (goliatone)
- Browser CSRF implementation ([c1f5476](https://github.com/goliatone/go-admin/commit/c1f54762405afb28b72dc7fc1586828b3cff5da9))  - (goliatone)
- Debug auth for command panel ([7345667](https://github.com/goliatone/go-admin/commit/7345667f412c43e8a70a85ff5311e15b9c9d7865))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.114.3 ([570b194](https://github.com/goliatone/go-admin/commit/570b194592965fe7e23ae2605cf9bcbe9e7772c4))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update tests ([5c446d2](https://github.com/goliatone/go-admin/commit/5c446d24209903b8a74ec858e25ce3c98d392533))  - (goliatone)

# [0.114.2](https://github.com/goliatone/go-admin/compare/v0.114.1...v0.114.2) - (2026-07-14)


New patch release: v0.114.2

## <!-- 1 -->🐛 Bug Fixes

- Error runtime and locale path support ([5cddb5e](https://github.com/goliatone/go-admin/commit/5cddb5ea6602f286d84915cec0932e959eeece03))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.114.2 ([16bc4ab](https://github.com/goliatone/go-admin/commit/16bc4ab2aa78d64196c10aa08e29770b4f35c278))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update tests ([082d016](https://github.com/goliatone/go-admin/commit/082d0166fbdac067056b3e014781917681c2ab9f))  - (goliatone)

# [0.114.1](https://github.com/goliatone/go-admin/compare/v0.114.0...v0.114.1) - (2026-07-14)


New patch release: v0.114.1

## <!-- 1 -->🐛 Bug Fixes

- Translation queue ([3cc631c](https://github.com/goliatone/go-admin/commit/3cc631cd318d157a1788699475388f1742b04268))  - (goliatone)
- Code quality ([df37072](https://github.com/goliatone/go-admin/commit/df37072a1c81c2ccaa67694c9c875dd88c3cd8f4))  - (goliatone)
- Update translation queue UI ([14d994c](https://github.com/goliatone/go-admin/commit/14d994cead5f378eb45bbeb14a7223d010be765c))  - (goliatone)
- Translation queue ui ([920ab5d](https://github.com/goliatone/go-admin/commit/920ab5dda3d2821ded614b7a51bf6294c2d21638))  - (goliatone)
- Parity translation queue ([b33716f](https://github.com/goliatone/go-admin/commit/b33716ffb793ffd583d3d65dc134d7304b1df4c4))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.114.1 ([db70d3d](https://github.com/goliatone/go-admin/commit/db70d3dfaa850e5782bbd19101af45a652e2da07))  - (goliatone)

## <!-- 16 -->➕ Add

- Update translation queue bindings ([2960312](https://github.com/goliatone/go-admin/commit/296031205d351f1e91ef3dc7006ea42f1c7cc1d6))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update tests ([5164a0f](https://github.com/goliatone/go-admin/commit/5164a0f8b2cf4a6d4f5ea04c1398eff934ec41a1))  - (goliatone)
- Udpate docs ([182510c](https://github.com/goliatone/go-admin/commit/182510ca3dad2f357b41ad01efe67e863eb31baa))  - (goliatone)
- Code quality ([1a7fb25](https://github.com/goliatone/go-admin/commit/1a7fb25887b794e78c8a62be3b77db690a9ce845))  - (goliatone)

# [0.114.0](https://github.com/goliatone/go-admin/compare/v0.113.13...v0.114.0) - (2026-07-13)


New minor release: v0.114.0

## <!-- 1 -->🐛 Bug Fixes

- Translation queue ui ([13abfa6](https://github.com/goliatone/go-admin/commit/13abfa64c5afc7d9d948f9b1a6fe5c5a19d4a8ad))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.114.0 ([e6fa6bc](https://github.com/goliatone/go-admin/commit/e6fa6bc40aff486557f8cb0ab4fb9a14366e1f34))  - (goliatone)

## <!-- 16 -->➕ Add

- Custom error pages and error handling ([2ef1293](https://github.com/goliatone/go-admin/commit/2ef129359c039e1ee925e8035126c02c9aab3021))  - (goliatone)
- Translation queue filters ([e0a529d](https://github.com/goliatone/go-admin/commit/e0a529dc4bb10d7dc46999f9088465fdebd65aeb))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update deps ([34b0b4d](https://github.com/goliatone/go-admin/commit/34b0b4d214cb5bd8bd3f533ea49de5f4f033ab01))  - (goliatone)
- Update tests ([f4d983f](https://github.com/goliatone/go-admin/commit/f4d983f63da508b55ae7c5a374faeaf7a7836ed6))  - (goliatone)
- Update docs ([3054e10](https://github.com/goliatone/go-admin/commit/3054e101e62d2323c6368ba17e253ce5c89f1994))  - (goliatone)

# [0.113.13](https://github.com/goliatone/go-admin/compare/v0.113.12...v0.113.13) - (2026-07-13)


New patch release: v0.113.13

## <!-- 13 -->📦 Bumps

- Bump version: v0.113.13 ([f8b097e](https://github.com/goliatone/go-admin/commit/f8b097e60ef5b70cf659651161decf9c09b29c82))  - (goliatone)

## <!-- 16 -->➕ Add

- Command result failure reporter ([cde4ce9](https://github.com/goliatone/go-admin/commit/cde4ce99465ce4b9d84e39c9e40767379fe2cf87))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update deps ([807b3e3](https://github.com/goliatone/go-admin/commit/807b3e34a0cc6527c42b2da0e97b127110f5ee30))  - (goliatone)
- Update tests ([db2eac4](https://github.com/goliatone/go-admin/commit/db2eac447139fdd37d6ae4f5534f0c7b0f616826))  - (goliatone)

# [0.113.12](https://github.com/goliatone/go-admin/compare/v0.113.11...v0.113.12) - (2026-07-13)


New patch release: v0.113.12

## <!-- 13 -->📦 Bumps

- Bump version: v0.113.12 ([7631363](https://github.com/goliatone/go-admin/commit/763136337a16e5cdc07ce62ff4eec4296daab828))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update deps ([cc9bac8](https://github.com/goliatone/go-admin/commit/cc9bac8ab79e3c4d79f1eda723cdb655557f5344))  - (goliatone)

# [0.113.11](https://github.com/goliatone/go-admin/compare/v0.113.10...v0.113.11) - (2026-07-13)


New patch release: v0.113.11

## <!-- 1 -->🐛 Bug Fixes

- Supoort content list option ([c85955b](https://github.com/goliatone/go-admin/commit/c85955b5dc70700412ddd5ba4d5759de3966582b))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.113.11 ([d785b82](https://github.com/goliatone/go-admin/commit/d785b8282a71aa364fb2a8628669d0dc2c57b16d))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Udpate deps ([158b3f8](https://github.com/goliatone/go-admin/commit/158b3f8571a2e7b9fe3b7d1e085d37d54f40b5e7))  - (goliatone)
- Update tests ([fcdce3e](https://github.com/goliatone/go-admin/commit/fcdce3ecdf7ce588bce0a4bcf1889c824e7e76f8))  - (goliatone)

# [0.113.10](https://github.com/goliatone/go-admin/compare/v0.113.9...v0.113.10) - (2026-07-13)


New patch release: v0.113.10

## <!-- 13 -->📦 Bumps

- Bump version: v0.113.10 ([7421aec](https://github.com/goliatone/go-admin/commit/7421aec8ba703fbc64d4900e7f4ae07a3bf48654))  - (goliatone)

## <!-- 16 -->➕ Add

- With family IDs ([18473c5](https://github.com/goliatone/go-admin/commit/18473c5f5336cc7298192c1cccda63173b7c5eef))  - (goliatone)
- Support content list option ([f953d40](https://github.com/goliatone/go-admin/commit/f953d40975c2902987ba6c30e694e540b09ebf12))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update deps ([c687ee0](https://github.com/goliatone/go-admin/commit/c687ee0bb906099cb59a43bc78aeefa5732abf32))  - (goliatone)
- Update tests ([2f3cf38](https://github.com/goliatone/go-admin/commit/2f3cf38e3f42ab611fe2361a678a2c7302ead705))  - (goliatone)

# [0.113.9](https://github.com/goliatone/go-admin/compare/v0.113.8...v0.113.9) - (2026-07-13)


New patch release: v0.113.9

## <!-- 13 -->📦 Bumps

- Bump version: v0.113.9 ([15ea382](https://github.com/goliatone/go-admin/commit/15ea3824d5466dc360d65eba805b4cea99a0975f))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update deps ([206a3db](https://github.com/goliatone/go-admin/commit/206a3dbbb64ff9f261dfcb008561748b0db4a876))  - (goliatone)

# [0.113.8](https://github.com/goliatone/go-admin/compare/v0.113.7...v0.113.8) - (2026-07-12)


New patch release: v0.113.8

## <!-- 13 -->📦 Bumps

- Bump version: v0.113.8 ([3a920cc](https://github.com/goliatone/go-admin/commit/3a920cc27f45267412fd0aa863a023aad82d22a4))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update deps ([44dff22](https://github.com/goliatone/go-admin/commit/44dff2269ba34f5e2c95a04d5974fc361777dc18))  - (goliatone)

# [0.113.7](https://github.com/goliatone/go-admin/compare/v0.113.6...v0.113.7) - (2026-07-11)


New patch release: v0.113.7

## <!-- 13 -->📦 Bumps

- Bump version: v0.113.7 ([1f33522](https://github.com/goliatone/go-admin/commit/1f33522033304ba91c261da95135fc08f71b649f))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update deps ([1f46187](https://github.com/goliatone/go-admin/commit/1f461879ee5015ec49694928b76c4c7145b1098a))  - (goliatone)

# [0.113.6](https://github.com/goliatone/go-admin/compare/v0.113.5...v0.113.6) - (2026-07-05)


New patch release: v0.113.6

## <!-- 13 -->📦 Bumps

- Bump version: v0.113.6 ([451ab8a](https://github.com/goliatone/go-admin/commit/451ab8acd1262cded0805755fab39777e3ac50a9))  - (goliatone)

## <!-- 16 -->➕ Add

- Select for translation queue ui ([4fdf192](https://github.com/goliatone/go-admin/commit/4fdf192db1e630bdea81f89a1384caca7f0d66cf))  - (goliatone)

# [0.113.5](https://github.com/goliatone/go-admin/compare/v0.113.4...v0.113.5) - (2026-07-05)


New patch release: v0.113.5

## <!-- 1 -->🐛 Bug Fixes

- Translation queue bindings ([fe090e7](https://github.com/goliatone/go-admin/commit/fe090e7fd2b4789a6483168f5674c3bc5a22b150))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.113.5 ([1776c2c](https://github.com/goliatone/go-admin/commit/1776c2ca07e8e55da72af66a1a49bf5633c1af55))  - (goliatone)

## <!-- 16 -->➕ Add

- Select for translation queue ui ([78ba4bb](https://github.com/goliatone/go-admin/commit/78ba4bbe1ff57b05a1c852b2db581a3e6a33bc5c))  - (goliatone)
- Autocomplete for queue filters ([e11c3e4](https://github.com/goliatone/go-admin/commit/e11c3e4702267dc5e895060b0be20f53552f3a03))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update examples ([1da51a4](https://github.com/goliatone/go-admin/commit/1da51a435a321e528c769b15cdd3516e901f5945))  - (goliatone)
- Update tests ([3dee947](https://github.com/goliatone/go-admin/commit/3dee947d72bc17e0d43011c2777cde04766c607f))  - (goliatone)

# [0.113.4](https://github.com/goliatone/go-admin/compare/v0.113.3...v0.113.4) - (2026-07-03)


New patch release: v0.113.4

## <!-- 13 -->📦 Bumps

- Bump version: v0.113.4 ([18addba](https://github.com/goliatone/go-admin/commit/18addbaf7bd163678755c861fc3bb7b849d2b213))  - (goliatone)

## <!-- 6 -->🧪 Testing

- Refresh translation shared contract snapshot ([1480f1a](https://github.com/goliatone/go-admin/commit/1480f1a56468e6ac1408265a0b4191bb0983f3aa))  - (goliatone)

# [0.113.3](https://github.com/goliatone/go-admin/compare/v0.113.2...v0.113.3) - (2026-07-03)


New patch release: v0.113.3

## <!-- 1 -->🐛 Bug Fixes

- Align translation queue SSR release parity ([887537c](https://github.com/goliatone/go-admin/commit/887537c294c763b0710bc5265588c020f2184738))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.113.3 ([b7baa2e](https://github.com/goliatone/go-admin/commit/b7baa2e5fc5dc07cd0b9a763a9e4de6a3e2853e6))  - (goliatone)

# [0.113.2](https://github.com/goliatone/go-admin/compare/v0.113.1...v0.113.2) - (2026-07-03)


New patch release: v0.113.2

## <!-- 1 -->🐛 Bug Fixes

- Keep queue bulk selection copy with active filters ([23f4a07](https://github.com/goliatone/go-admin/commit/23f4a074dcb35518010ba893491d8dc603644e83))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.113.2 ([92151c8](https://github.com/goliatone/go-admin/commit/92151c86cc08c75ef321491ccfc22cd29a0a1a9d))  - (goliatone)

# [0.113.1](https://github.com/goliatone/go-admin/compare/v0.113.0...v0.113.1) - (2026-07-03)


New patch release: v0.113.1

## <!-- 0 -->🚀 Features

- Add translation queue ssr release parity ([45d6ee7](https://github.com/goliatone/go-admin/commit/45d6ee7b4179bab572c0e8b09f18adf52d1cb2ad))  - (goliatone)

## <!-- 1 -->🐛 Bug Fixes

- Code quality ([52973d2](https://github.com/goliatone/go-admin/commit/52973d2c07d6fba4525195e9affd2c957aef2f48))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.113.1 ([e07ea12](https://github.com/goliatone/go-admin/commit/e07ea12c758d78545ea4c982819e8cec03b44415))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update tests ([85ddb84](https://github.com/goliatone/go-admin/commit/85ddb84e318db9885fd348023fe79dd8c660ee6c))  - (goliatone)

# [0.113.0](https://github.com/goliatone/go-admin/compare/v0.112.1...v0.113.0) - (2026-07-03)


New minor release: v0.113.0

## <!-- 1 -->🐛 Bug Fixes

- Build base path ([e23baeb](https://github.com/goliatone/go-admin/commit/e23baeb8174f942ddd9d0347079dfe21e50b9eb5))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.113.0 ([b95fe20](https://github.com/goliatone/go-admin/commit/b95fe2032bf7a260f981650b7061d45d6094b6e7))  - (goliatone)

## <!-- 16 -->➕ Add

- Preview handler use api ([6df8241](https://github.com/goliatone/go-admin/commit/6df82415194a3511e96c07838966b615d1320fbe))  - (goliatone)

# [0.112.1](https://github.com/goliatone/go-admin/compare/v0.112.0...v0.112.1) - (2026-07-02)


New patch release: v0.112.1

## <!-- 1 -->🐛 Bug Fixes

- Subpackages ([96bde7e](https://github.com/goliatone/go-admin/commit/96bde7e056ef07d7da93e18fd1ba9638098cdf19))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.112.1 ([ab3c449](https://github.com/goliatone/go-admin/commit/ab3c449f7c2d3a40f7b4361f4f61bc92b05f614a))  - (goliatone)

# [0.112.0](https://github.com/goliatone/go-admin/compare/v0.111.0...v0.112.0) - (2026-07-01)


New minor release: v0.112.0

## <!-- 1 -->🐛 Bug Fixes

- Modules packages ([5c30587](https://github.com/goliatone/go-admin/commit/5c30587e8dc32a08536a964732feeb2b3935e8f9))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.112.0 ([6dd6704](https://github.com/goliatone/go-admin/commit/6dd670462643787bd99094d9a951238af62bdea5))  - (goliatone)

# [0.111.0](https://github.com/goliatone/go-admin/compare/v0.110.1...v0.111.0) - (2026-07-01)


New minor release: v0.111.0

## <!-- 1 -->🐛 Bug Fixes

- Module menu item mangement ([6e112b8](https://github.com/goliatone/go-admin/commit/6e112b81cede3cd48c0ca454f4224f3f1c9194de))  - (goliatone)
- Expose panel authorizer for entry navigation ([bbcd43c](https://github.com/goliatone/go-admin/commit/bbcd43cef9b96dc1a873168953029a1fe95b49f1))  - (goliatone)
- Handle indexed content form paths ([5f9865d](https://github.com/goliatone/go-admin/commit/5f9865d48c8d38e68ebe0e23ca84bea209f31457))  - (goliatone)
- Harden menu reconciliation and entry navigation policy ([3593b9c](https://github.com/goliatone/go-admin/commit/3593b9c791c6fc071fad5c2f208d3d09d48c6bb1))  - (goliatone)
- Raw menu items ([196e39d](https://github.com/goliatone/go-admin/commit/196e39d2abffbf03aca71d7be207557bacc8e901))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.111.0 ([bb78c1f](https://github.com/goliatone/go-admin/commit/bb78c1fc38a2f4da055128d8b191f9d1b902fa77))  - (goliatone)

## <!-- 16 -->➕ Add

- Historical URL redirect handler ([8c1de3c](https://github.com/goliatone/go-admin/commit/8c1de3c0509f370ff66c5a758e86c5c93740ee90))  - (goliatone)
- Content entry navigation overrides ([c4d730e](https://github.com/goliatone/go-admin/commit/c4d730e05bb1c81abc60b3233f1d19cf8de73503))  - (goliatone)
- Menu coordination ([98e47b4](https://github.com/goliatone/go-admin/commit/98e47b4cd84c1ef3ca3429d6834ce62a76ab4791))  - (goliatone)
- Navigation reconcile report ([b26bb0b](https://github.com/goliatone/go-admin/commit/b26bb0b4741cf4404912288244564b9098cd1571))  - (goliatone)
- Update client code ([cdb9914](https://github.com/goliatone/go-admin/commit/cdb9914b683e114923e533cd263fb51e19cbe005))  - (goliatone)
- Navigation permission registry ([bf1bf56](https://github.com/goliatone/go-admin/commit/bf1bf56806061ba92fee5f12c56ceef187e639c7))  - (goliatone)
- Go-admin adapter to go-translation-ai ([bbed3bc](https://github.com/goliatone/go-admin/commit/bbed3bc38111010118e70a662100984d68697094))  - (goliatone)
- Permission registry ([edd4047](https://github.com/goliatone/go-admin/commit/edd40475ec480b465f6e8fa963403f31f58697fe))  - (goliatone)

## <!-- 2 -->🚜 Refactor

- Navigation, sync, and translation ai package ([79411de](https://github.com/goliatone/go-admin/commit/79411deb77f18e896f33c1585f4b9e5c3cef7dca))  - (goliatone)
- Make go-lifecycle pacakge ([c20051b](https://github.com/goliatone/go-admin/commit/c20051b88336715b2e703d8d83a1aec77f2b8871))  - (goliatone)
- Make go-sync a sub package ([3f90abd](https://github.com/goliatone/go-admin/commit/3f90abd2b06a7d4c7c96a466381b33b9e25a80e9))  - (goliatone)
- Make go-translation-ai a sub package ([a84241f](https://github.com/goliatone/go-admin/commit/a84241f8a79248e21009496d3361b7e4920c630b))  - (goliatone)

## <!-- 6 -->🧪 Testing

- Narrow quickstart shared helper for branch split ([b3dc4e0](https://github.com/goliatone/go-admin/commit/b3dc4e090badb90ecdc52ffe06e5b553a6ab6415))  - (goliatone)
- Add quickstart shared test helpers ([daeb850](https://github.com/goliatone/go-admin/commit/daeb85060a05a7c64280868c277a8638b9d62c7a))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update tests ([6abf58f](https://github.com/goliatone/go-admin/commit/6abf58fd7f98ddda89f278e6b62ed09891269053))  - (goliatone)
- Add temporary release notes tooling ([6eaa67c](https://github.com/goliatone/go-admin/commit/6eaa67ca75fe312dbe017bec349c4cdc92ece08b))  - (goliatone)
- Update docs ([bc93158](https://github.com/goliatone/go-admin/commit/bc9315836418537e81864b53851dda31b51e4294))  - (goliatone)
- Update examples ([700f7a5](https://github.com/goliatone/go-admin/commit/700f7a5f4246234ec46ba7e7a767447d2b7beefd))  - (goliatone)
- Update deps ([97f0d8e](https://github.com/goliatone/go-admin/commit/97f0d8efd5b5b3b7a54eedb5ab62b38e440c4aa3))  - (goliatone)

# [0.110.1](https://github.com/goliatone/go-admin/compare/v0.110.0...v0.110.1) - (2026-06-27)


New patch release: v0.110.1

## <!-- 13 -->📦 Bumps

- Bump version: v0.110.1 ([aaf5d9f](https://github.com/goliatone/go-admin/commit/aaf5d9f75ff9674305628cd4a2db860d0a8c209c))  - (goliatone)

## <!-- 16 -->➕ Add

- Menu seed transform ([959ab1d](https://github.com/goliatone/go-admin/commit/959ab1d6808fbcd6627b9c037380d4dc49caa811))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update docs ([564bfd4](https://github.com/goliatone/go-admin/commit/564bfd46dea9b6789223508b25b5c001f703a2b5))  - (goliatone)
- Update readme ([37f2dbb](https://github.com/goliatone/go-admin/commit/37f2dbb17165c6d7bb9bc9fdd5e5b395732059f7))  - (goliatone)
- Update tests ([748159a](https://github.com/goliatone/go-admin/commit/748159a5e7acd453737f3df817a4903bd85f93a3))  - (goliatone)

# [0.110.0](https://github.com/goliatone/go-admin/compare/v0.109.2...v0.110.0) - (2026-06-26)


New minor release: v0.110.0

## <!-- 1 -->🐛 Bug Fixes

- Add missing menu item id ([18d1ab5](https://github.com/goliatone/go-admin/commit/18d1ab598fce256a62d70662080d36a512e3ccaa))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.110.0 ([90bd548](https://github.com/goliatone/go-admin/commit/90bd5485540b5986b9498ae88ac37a90bd6e74b5))  - (goliatone)

## <!-- 16 -->➕ Add

- Transltaion editor ([18640e4](https://github.com/goliatone/go-admin/commit/18640e41b0bc6c803ec829168fcae5385196d1b2))  - (goliatone)
- App shell support ([bfa4d49](https://github.com/goliatone/go-admin/commit/bfa4d495986a2fdec9498ca73e50fbd443a320a7))  - (goliatone)
- Translator editor content navigation ([0289713](https://github.com/goliatone/go-admin/commit/028971317c1eda00c7ffac9d64d344a482825bb6))  - (goliatone)
- Client code for standard behaviors ([5b02f3d](https://github.com/goliatone/go-admin/commit/5b02f3dd5b8deead3065812c49f7d4c8d2d33fb1))  - (goliatone)
- Translation suggestion setup ([aa8c166](https://github.com/goliatone/go-admin/commit/aa8c166f279f5eee986a3ce393f5f11af752e2fc))  - (goliatone)
- Translation ui ([9560382](https://github.com/goliatone/go-admin/commit/9560382298650d51d2912ad6364c63ef1ee697ec))  - (goliatone)
- Type builder ui ([c835593](https://github.com/goliatone/go-admin/commit/c8355937705f37b4a2701bc6eb1ba4f733b4acf5))  - (goliatone)
- Translation suggestion support ([9608e21](https://github.com/goliatone/go-admin/commit/9608e21905c25c834e95ea40216ea1a47bfcee64))  - (goliatone)
- Command registration ([f820abc](https://github.com/goliatone/go-admin/commit/f820abc6ee3fe1fe5cdf4d016864124951f19306))  - (goliatone)
- Content type builder ui ([fa66003](https://github.com/goliatone/go-admin/commit/fa660032d06f42d64fbf08ce68ae8b6633a68c6e))  - (goliatone)
- Content type builder ([dfd67b9](https://github.com/goliatone/go-admin/commit/dfd67b922c5c541c45247ce84f7416dcc1bfcd48))  - (goliatone)
- Translation editor ([fd1f589](https://github.com/goliatone/go-admin/commit/fd1f5897bb857ecc89c3cafe90187d1300251fb1))  - (goliatone)
- Translation capabilities ([1468822](https://github.com/goliatone/go-admin/commit/146882240f0c19a19982e67ccc3d33d14a354f78))  - (goliatone)
- Translation suggestion integration ([5a3bce8](https://github.com/goliatone/go-admin/commit/5a3bce8a487dff2dd9cf0f7a93694daac9643bd7))  - (goliatone)
- Content builder client ([4f30e16](https://github.com/goliatone/go-admin/commit/4f30e16d1a701be98853cf372ba075fe809196d5))  - (goliatone)
- AI translation provider ([3a32fee](https://github.com/goliatone/go-admin/commit/3a32feeac5f39ec202799bff2ba992c0c433b4b2))  - (goliatone)
- Translation suggestion commands ([c4abb4d](https://github.com/goliatone/go-admin/commit/c4abb4d7425a4440a3fd081308fc37248b9c3dc7))  - (goliatone)
- Content editor and builder update ([6330720](https://github.com/goliatone/go-admin/commit/6330720d44c8854758d90adbb5a664d9bb936925))  - (goliatone)

## <!-- 2 -->🚜 Refactor

- Use go-dashboard app shell ([f4488c9](https://github.com/goliatone/go-admin/commit/f4488c9b6f5ca7450027d598c4d76cfebafe1165))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update docs ([ea7db38](https://github.com/goliatone/go-admin/commit/ea7db38d8d045f2e7617706cbf231a5131dfb5fa))  - (goliatone)
- Update assets ([d7daaa8](https://github.com/goliatone/go-admin/commit/d7daaa8ad2c5422a909c9f442f83a8f6870fabd9))  - (goliatone)
- Update tests ([cb023bb](https://github.com/goliatone/go-admin/commit/cb023bb3363507602460bc731b6783c9b65dd0c7))  - (goliatone)
- Update examples ([4250b48](https://github.com/goliatone/go-admin/commit/4250b4850a662828d467c6ba8fca5e7ddd4eb7a4))  - (goliatone)
- Udpate tests ([deca68b](https://github.com/goliatone/go-admin/commit/deca68b3855371ff782e97c7513a07e6b73788fc))  - (goliatone)

# [0.109.2](https://github.com/goliatone/go-admin/compare/v0.109.1...v0.109.2) - (2026-06-24)


New patch release: v0.109.2

## <!-- 1 -->🐛 Bug Fixes

- Merged translation choice ([0cbffbd](https://github.com/goliatone/go-admin/commit/0cbffbdbb724c7ce718a0a0cfa0c91e3da7b6871))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.109.2 ([cc33878](https://github.com/goliatone/go-admin/commit/cc33878e19a04d763cb935add4300fd8c08fc3d1))  - (goliatone)

# [0.109.1](https://github.com/goliatone/go-admin/compare/v0.109.0...v0.109.1) - (2026-06-24)


New patch release: v0.109.1

## <!-- 1 -->🐛 Bug Fixes

- Nested array handling and form actions ([25a18c1](https://github.com/goliatone/go-admin/commit/25a18c11f4c434d93eeea8158b71630b6f826d05))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.109.1 ([3e5c8f6](https://github.com/goliatone/go-admin/commit/3e5c8f605707bf9352451198da256878799bb2f9))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update docs ([5c924ad](https://github.com/goliatone/go-admin/commit/5c924ad022c64aa76b7ea24940ece811e9f377aa))  - (goliatone)

# [0.109.0](https://github.com/goliatone/go-admin/compare/v0.108.0...v0.109.0) - (2026-06-24)


New minor release: v0.109.0

## <!-- 13 -->📦 Bumps

- Bump version: v0.109.0 ([017f856](https://github.com/goliatone/go-admin/commit/017f8563e87d3982a3c96e1e7eaa2347a8665a1b))  - (goliatone)

## <!-- 16 -->➕ Add

- Content entry edit route ([8da74fd](https://github.com/goliatone/go-admin/commit/8da74fd0c6a07f5edb295a344a785d44108eec5e))  - (goliatone)

# [0.108.0](https://github.com/goliatone/go-admin/compare/v0.107.0...v0.108.0) - (2026-06-24)


New minor release: v0.108.0

## <!-- 13 -->📦 Bumps

- Bump version: v0.108.0 ([c748c17](https://github.com/goliatone/go-admin/commit/c748c17a34659641d5a4675ede030cf864bee16a))  - (goliatone)

## <!-- 16 -->➕ Add

- Content entry edit route ([f75df7a](https://github.com/goliatone/go-admin/commit/f75df7a37ae2dd881353a7a0a69df4b2830bbdae))  - (goliatone)
- Cms relationship actions ([3b8f1d6](https://github.com/goliatone/go-admin/commit/3b8f1d68d53a753ebff8b5c5fd459dad445211f3))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update docs ([954527a](https://github.com/goliatone/go-admin/commit/954527a4196671d9cf50547571ef03bb397500bb))  - (goliatone)

# [0.107.0](https://github.com/goliatone/go-admin/compare/v0.106.0...v0.107.0) - (2026-06-24)


New minor release: v0.107.0

## <!-- 13 -->📦 Bumps

- Bump version: v0.107.0 ([9ff5346](https://github.com/goliatone/go-admin/commit/9ff534689fa72e0a775c933a9ea90468f5a35b6e))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update deps ([9f17eb9](https://github.com/goliatone/go-admin/commit/9f17eb956b27a5656cd84c6fbadda25a5c6bb2dd))  - (goliatone)
- Update tests ([f889d3b](https://github.com/goliatone/go-admin/commit/f889d3b14f3a2305e12df2c91cafa6e6131e3a21))  - (goliatone)

# [0.106.0](https://github.com/goliatone/go-admin/compare/v0.105.3...v0.106.0) - (2026-06-23)


New minor release: v0.106.0

## <!-- 1 -->🐛 Bug Fixes

- Submit nested arrays in form ([f92df89](https://github.com/goliatone/go-admin/commit/f92df89b2cb8cdc7d5cd0ffd5681981361e2de50))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.106.0 ([c773100](https://github.com/goliatone/go-admin/commit/c7731002bf1c874164a922c0cbfd627c49bb63cd))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update tests ([8e2498d](https://github.com/goliatone/go-admin/commit/8e2498d77ccd39c6e7bbfe4615a6698f485a78ad))  - (goliatone)

# [0.105.3](https://github.com/goliatone/go-admin/compare/v0.105.2...v0.105.3) - (2026-06-22)


New patch release: v0.105.3

## <!-- 1 -->🐛 Bug Fixes

- Jserror collector ignore forgen superseded aborts ([2e812f1](https://github.com/goliatone/go-admin/commit/2e812f1fbad717f896f4b4cdc19b38d226e89f88))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.105.3 ([9190445](https://github.com/goliatone/go-admin/commit/9190445bf70dc3f9ddcfedabcbc55dd045c16604))  - (goliatone)

## <!-- 16 -->➕ Add

- Debug toolbar display better errros ([58d69a2](https://github.com/goliatone/go-admin/commit/58d69a29462b4c291f5fd6469f56a79213e2a3a8))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update deps ([6ad0765](https://github.com/goliatone/go-admin/commit/6ad076518158f13fc940fa238e5f58f4686693e8))  - (goliatone)

# [0.105.2](https://github.com/goliatone/go-admin/compare/v0.105.1...v0.105.2) - (2026-06-22)


New patch release: v0.105.2

## <!-- 13 -->📦 Bumps

- Bump version: v0.105.2 ([93eaf11](https://github.com/goliatone/go-admin/commit/93eaf11e7b345bb63a089ddcdad481dde1ebecce))  - (goliatone)

## <!-- 16 -->➕ Add

- Debug toolbar display better errros ([679ad43](https://github.com/goliatone/go-admin/commit/679ad439c5e54fc1266405972d825ec79022b466))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update deps ([d9a535d](https://github.com/goliatone/go-admin/commit/d9a535dbfb5fc9a8abcad9a31bfe13eeb40f0f6b))  - (goliatone)

# [0.105.1](https://github.com/goliatone/go-admin/compare/v0.105.0...v0.105.1) - (2026-06-22)


New patch release: v0.105.1

## <!-- 13 -->📦 Bumps

- Bump version: v0.105.1 ([4ae0949](https://github.com/goliatone/go-admin/commit/4ae0949759d2d39e5387343082156fba16444265))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update deps ([ffbeed6](https://github.com/goliatone/go-admin/commit/ffbeed666bc70facfcef35efe2c719f783e664ac))  - (goliatone)

# [0.105.0](https://github.com/goliatone/go-admin/compare/v0.104.0...v0.105.0) - (2026-06-22)


New minor release: v0.105.0

## <!-- 1 -->🐛 Bug Fixes

- Translation sync ([6db4523](https://github.com/goliatone/go-admin/commit/6db4523d83c5c2b54367b5a3b9e8a511ea05f8a2))  - (goliatone)
- Code quality ([c1c9b0b](https://github.com/goliatone/go-admin/commit/c1c9b0bca06403a6f1bba08471f36537c91fce8e))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.105.0 ([379ddcf](https://github.com/goliatone/go-admin/commit/379ddcf0d23920d564f76c7cc85c3c16a26204f9))  - (goliatone)

## <!-- 16 -->➕ Add

- Cms to content admin map ([b1d8159](https://github.com/goliatone/go-admin/commit/b1d8159b1542c52d4ce9efc51483c69e855c5bd6))  - (goliatone)
- Content list family id ([f448eb4](https://github.com/goliatone/go-admin/commit/f448eb44dc627262cab2d7144f198390c1da6c55))  - (goliatone)
- Sync family translation ([21edcf0](https://github.com/goliatone/go-admin/commit/21edcf0b5aa18dadfaad093f9b76bd64abbc8b68))  - (goliatone)
- Use go-query-bun to collect all query parsing ([69c2d3a](https://github.com/goliatone/go-admin/commit/69c2d3a27dccd59be76eb43992e136791af6778a))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update deps ([b799074](https://github.com/goliatone/go-admin/commit/b799074b1b61546993b5a36502e12de487915d1c))  - (goliatone)
- Update tests ([33f4505](https://github.com/goliatone/go-admin/commit/33f45057cd2f55fe7547936fe71549048999fe4d))  - (goliatone)

# [0.104.0](https://github.com/goliatone/go-admin/compare/v0.103.3...v0.104.0) - (2026-06-20)


New minor release: v0.104.0

## <!-- 1 -->🐛 Bug Fixes

- Task setup ([5a3f06a](https://github.com/goliatone/go-admin/commit/5a3f06a81d87a6818b66f137c54246f9a220ed18))  - (goliatone)
- Predicate normalization ([5808524](https://github.com/goliatone/go-admin/commit/58085249ff9aa3558da6848b552f72db646b96ad))  - (goliatone)
- Optimized CMS content read filters ([a76bad1](https://github.com/goliatone/go-admin/commit/a76bad120d5e405eb860b79a8f09d94b6032e13d))  - (goliatone)
- Error handle for content type family ([577b918](https://github.com/goliatone/go-admin/commit/577b918916e0296cb7cb4c846e83de84254acccd))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.104.0 ([44a7e08](https://github.com/goliatone/go-admin/commit/44a7e08d041fd1e495dd44f9afff2f3a4b4c7821))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update deps ([3a91882](https://github.com/goliatone/go-admin/commit/3a91882f99b623461cc66b297c386647d7f82cb4))  - (goliatone)
- Update tests ([c3ba1a5](https://github.com/goliatone/go-admin/commit/c3ba1a50058bfa0faa20f78ce219717082853f74))  - (goliatone)

# [0.103.3](https://github.com/goliatone/go-admin/compare/v0.103.2...v0.103.3) - (2026-06-19)


New patch release: v0.103.3

## <!-- 1 -->🐛 Bug Fixes

- Canonical content type record in read service ([5b8b394](https://github.com/goliatone/go-admin/commit/5b8b39470d977d1c9a887e47f69a816a647fdb6d))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.103.3 ([61eb741](https://github.com/goliatone/go-admin/commit/61eb74143f7c0605415ba5a09e3b28932b225786))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update tests ([4f24907](https://github.com/goliatone/go-admin/commit/4f24907503709a699b45edfe5c61fdb52c540823))  - (goliatone)

# [0.103.2](https://github.com/goliatone/go-admin/compare/v0.103.1...v0.103.2) - (2026-06-19)


New patch release: v0.103.2

## <!-- 1 -->🐛 Bug Fixes

- Content type matching ([2af6192](https://github.com/goliatone/go-admin/commit/2af6192a7f857d79a654c5d425eb5f884d6d2a81))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.103.2 ([1446a99](https://github.com/goliatone/go-admin/commit/1446a993b1f4b64d0dd81bcfe901f8f22030248a))  - (goliatone)

## <!-- 16 -->➕ Add

- Sync translation family ([ca01299](https://github.com/goliatone/go-admin/commit/ca012995a61d3ac3518afa86a1ce3596d6947ca0))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update tests ([bad8ca9](https://github.com/goliatone/go-admin/commit/bad8ca973690a70e4a76b5385208ea84b03bb9a6))  - (goliatone)

# [0.103.1](https://github.com/goliatone/go-admin/compare/v0.103.0...v0.103.1) - (2026-06-19)


New patch release: v0.103.1

## <!-- 1 -->🐛 Bug Fixes

- List translation families from read model ([39685e9](https://github.com/goliatone/go-admin/commit/39685e94967d4833c2f8687bbc41612c69bb2af9))  - (goliatone)
- Grouped family translations ([296f446](https://github.com/goliatone/go-admin/commit/296f4469e1db3d27ad2e54e17525daf9953aa832))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.103.1 ([a5ff148](https://github.com/goliatone/go-admin/commit/a5ff148144485b6628a4e256f9edaec3aa86a3bc))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update tests ([996f538](https://github.com/goliatone/go-admin/commit/996f5385ee4a8e304c2d922665e53847c04dd4a9))  - (goliatone)

# [0.103.0](https://github.com/goliatone/go-admin/compare/v0.102.0...v0.103.0) - (2026-06-19)


New minor release: v0.103.0

## <!-- 13 -->📦 Bumps

- Bump version: v0.103.0 ([5aaae12](https://github.com/goliatone/go-admin/commit/5aaae12ae478982b89b789b9408d06fdd107bc79))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update deps ([d0a5ff0](https://github.com/goliatone/go-admin/commit/d0a5ff024189078dd2fdd1ab87007fb64d4db428))  - (goliatone)
- Update tests ([43ad9e2](https://github.com/goliatone/go-admin/commit/43ad9e279ab21a2e16bf6b692cfef3e352d3ba07))  - (goliatone)

# [0.102.0](https://github.com/goliatone/go-admin/compare/v0.101.0...v0.102.0) - (2026-06-19)


New minor release: v0.102.0

## <!-- 1 -->🐛 Bug Fixes

- Use count-capable CMS content lists ([f5812c9](https://github.com/goliatone/go-admin/commit/f5812c9a0835e3456a9234d00a3e00b225dae89f))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.102.0 ([79ff2e5](https://github.com/goliatone/go-admin/commit/79ff2e51204ab8034792731b463e40a67bfd8a0f))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update tests ([21ae447](https://github.com/goliatone/go-admin/commit/21ae447b7c3ec0243d81eff0c5d2629d9297a55b))  - (goliatone)

# [0.101.0](https://github.com/goliatone/go-admin/compare/v0.100.3...v0.101.0) - (2026-06-19)


New minor release: v0.101.0

## <!-- 1 -->🐛 Bug Fixes

- Code quality ([2f7eb2a](https://github.com/goliatone/go-admin/commit/2f7eb2a8b50ad2d042f41f9032b9da2fa628a664))  - (goliatone)
- Use const instead of strings for field names ([d2c0237](https://github.com/goliatone/go-admin/commit/d2c0237c47727f3012b64c06869ec61382620818))  - (goliatone)
- Query names ([46cefd2](https://github.com/goliatone/go-admin/commit/46cefd28378197e67996b91ef57c1716246b2dd2))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.101.0 ([f2cb3af](https://github.com/goliatone/go-admin/commit/f2cb3af758db9df951658f6318d2ccb6baff916c))  - (goliatone)

## <!-- 2 -->🚜 Refactor

- Debug panel DOM rendering pipeling ([7805e79](https://github.com/goliatone/go-admin/commit/7805e79f4a56294631ad682d2149b56266c1725c))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update tests ([0ac5227](https://github.com/goliatone/go-admin/commit/0ac5227c8356df752f30d489bcc292a65cf3c316))  - (goliatone)

# [0.100.3](https://github.com/goliatone/go-admin/compare/v0.100.2...v0.100.3) - (2026-06-19)


New patch release: v0.100.3

## <!-- 13 -->📦 Bumps

- Bump version: v0.100.3 ([891a263](https://github.com/goliatone/go-admin/commit/891a263c1873dd14caf833df1f0dc496426febb4))  - (goliatone)

# [0.100.2](https://github.com/goliatone/go-admin/compare/v0.100.1...v0.100.2) - (2026-06-19)


New patch release: v0.100.2

## <!-- 13 -->📦 Bumps

- Bump version: v0.100.2 ([301e7af](https://github.com/goliatone/go-admin/commit/301e7aff2119464ed4ef6db2de306ff474eac598))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update deps ([1dd9f7f](https://github.com/goliatone/go-admin/commit/1dd9f7f5a581a7acfee4a812513b2e8662005104))  - (goliatone)

# [0.100.1](https://github.com/goliatone/go-admin/compare/v0.100.0...v0.100.1) - (2026-06-18)


New patch release: v0.100.1

## <!-- 13 -->📦 Bumps

- Bump version: v0.100.1 ([a3bd183](https://github.com/goliatone/go-admin/commit/a3bd1837bf048dd44c65e3c9b431c4a3073ecbd1))  - (goliatone)

## <!-- 16 -->➕ Add

- Better error display in command pannel ([ffcb61f](https://github.com/goliatone/go-admin/commit/ffcb61f52dc9f823d86e85c4d5e676261d3bf5b5))  - (goliatone)

# [0.100.0](https://github.com/goliatone/go-admin/compare/v0.99.0...v0.100.0) - (2026-06-18)


New minor release: v0.100.0

## <!-- 1 -->🐛 Bug Fixes

- Hidden actions not invoking stored handlers ([4e90961](https://github.com/goliatone/go-admin/commit/4e909610f416392ffa1ca07a50b95e447d35bf23))  - (goliatone)
- Debug collector dynamic handlers ([940b0cc](https://github.com/goliatone/go-admin/commit/940b0ccc3cd05cc03116e05f3fd2c83d59b5f270))  - (goliatone)
- Optimize queries ([afcd368](https://github.com/goliatone/go-admin/commit/afcd368865f08761bd27ea04d5faa99ffe4c25e2))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.100.0 ([5fd787e](https://github.com/goliatone/go-admin/commit/5fd787e10a46d322747a27e02193b05480015f4e))  - (goliatone)

## <!-- 16 -->➕ Add

- Command launcher UI layout ([2d49acc](https://github.com/goliatone/go-admin/commit/2d49acccaf46deb84d46b41522462247c40c6a17))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update tests ([16b1d9d](https://github.com/goliatone/go-admin/commit/16b1d9d9abc8956307575a6e6a668f8c6cdc1d2d))  - (goliatone)

# [0.99.0](https://github.com/goliatone/go-admin/compare/v0.98.0...v0.99.0) - (2026-06-18)


New minor release: v0.99.0

## <!-- 1 -->🐛 Bug Fixes

- Normalization of assignee ([0378a00](https://github.com/goliatone/go-admin/commit/0378a007e8551ad33a890da89ac312618ced48b3))  - (goliatone)
- Enhanced family fragments ([94e2496](https://github.com/goliatone/go-admin/commit/94e24965c638c9fde25f6c4f0b246bf0515879ec))  - (goliatone)
- Translation queue binding for selected user ([f380124](https://github.com/goliatone/go-admin/commit/f3801246680733289d80bc806fc18303fbb52e15))  - (goliatone)
- Command launcher debug panel ([40d004e](https://github.com/goliatone/go-admin/commit/40d004e313eaeeb9ee22ea480969268c714dc19c))  - (goliatone)
- Add hydrate meta to family detail, translation family form init ([48655bf](https://github.com/goliatone/go-admin/commit/48655bfeeb4104d92d0dc958ccb7297474c1f131))  - (goliatone)
- Select component template ([cf8660b](https://github.com/goliatone/go-admin/commit/cf8660b45b75f076a6fde8df875ebcd3d1ff7036))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.99.0 ([1d0974a](https://github.com/goliatone/go-admin/commit/1d0974a06ec416903e5a9162d92a523a165861b8))  - (goliatone)

## <!-- 16 -->➕ Add

- Command launcher UI updates ([ece25e2](https://github.com/goliatone/go-admin/commit/ece25e295745ced91ec1e5c666f76a32752a824e))  - (goliatone)
- Command launcher debug panel ([c8ce66c](https://github.com/goliatone/go-admin/commit/c8ce66cb911707c51cbf7022852f138f5dc588c0))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update tests ([65130b5](https://github.com/goliatone/go-admin/commit/65130b500221fc4801f434ee7f94bf2d472a09fd))  - (goliatone)
- Update deps ([26451d9](https://github.com/goliatone/go-admin/commit/26451d90428bda33dcd11971480f601639f90bc4))  - (goliatone)

# [0.98.0](https://github.com/goliatone/go-admin/compare/v0.97.2...v0.98.0) - (2026-06-18)


New minor release: v0.98.0

## <!-- 13 -->📦 Bumps

- Bump version: v0.98.0 ([86e1d58](https://github.com/goliatone/go-admin/commit/86e1d580d39b18ff6ecfe7703a4f25fed0b8b7fa))  - (goliatone)

## <!-- 16 -->➕ Add

- Debug command launcher ([6062cb4](https://github.com/goliatone/go-admin/commit/6062cb42ff191e0cf77d64242be741f585b3508a))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update docs ([d1a6a4b](https://github.com/goliatone/go-admin/commit/d1a6a4bbc81ff27a983ec9681b149de96026deed))  - (goliatone)
- Update deps ([ee232b6](https://github.com/goliatone/go-admin/commit/ee232b6aeb4f1270f13bcab2af458ebd2a75822a))  - (goliatone)
- Update tests ([c77f3ad](https://github.com/goliatone/go-admin/commit/c77f3ad6dd151af1eb2c4cb24f7d751fff960245))  - (goliatone)

# [0.97.2](https://github.com/goliatone/go-admin/compare/v0.97.1...v0.97.2) - (2026-06-18)


New patch release: v0.97.2

## <!-- 13 -->📦 Bumps

- Bump version: v0.97.2 ([90fac38](https://github.com/goliatone/go-admin/commit/90fac38a87446471507c92a37792a69249351a68))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update deps ([91336eb](https://github.com/goliatone/go-admin/commit/91336ebc16475678ad919b5b3aaabd5372a2c1e9))  - (goliatone)

# [0.97.1](https://github.com/goliatone/go-admin/compare/v0.97.0...v0.97.1) - (2026-06-18)


New patch release: v0.97.1

## <!-- 1 -->🐛 Bug Fixes

- Use CSRF for debug panel ([a99376a](https://github.com/goliatone/go-admin/commit/a99376aec92df7aa1b4a9f2806f6acf3f84cb5bd))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.97.1 ([024cff1](https://github.com/goliatone/go-admin/commit/024cff1d25d728d6f90767e1b9a5a86460226b14))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update linter versin ([1fc48a2](https://github.com/goliatone/go-admin/commit/1fc48a21c332b752e82ed19ba74f6a3669009725))  - (goliatone)

# [0.97.0](https://github.com/goliatone/go-admin/compare/v0.96.0...v0.97.0) - (2026-06-17)


New minor release: v0.97.0

## <!-- 13 -->📦 Bumps

- Bump version: v0.97.0 ([db88d91](https://github.com/goliatone/go-admin/commit/db88d9105597458f88febc05eb8d050cabc7577b))  - (goliatone)

## <!-- 16 -->➕ Add

- Command catalog and option provider ([454d816](https://github.com/goliatone/go-admin/commit/454d816f81d98b9487695dbe6164754f1e6cef22))  - (goliatone)
- Command launcher doctor enabled ([16f6ae4](https://github.com/goliatone/go-admin/commit/16f6ae47b9e96b7c94d472dd8825a24c3e126dad))  - (goliatone)
- Debug panel commands ([4caabd7](https://github.com/goliatone/go-admin/commit/4caabd7c36aecd46b82efb22f19acef0bc4bf1ca))  - (goliatone)
- Include command catalog and option provider ([1dbfd77](https://github.com/goliatone/go-admin/commit/1dbfd77502010863a0feefa2825fdf29a59f1312))  - (goliatone)
- Command launcher debug panel ([c8a2a4b](https://github.com/goliatone/go-admin/commit/c8a2a4be1f2fbabbeb953841c1a7a50900614d82))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update deps ([4a8fec1](https://github.com/goliatone/go-admin/commit/4a8fec1d1b752c337254357ac40bee71fc7ecf2a))  - (goliatone)
- Update tests ([bab1048](https://github.com/goliatone/go-admin/commit/bab10481f182162fa6712a96fcbecabdd6034258))  - (goliatone)

# [0.96.0](https://github.com/goliatone/go-admin/compare/v0.95.1...v0.96.0) - (2026-06-17)


New minor release: v0.96.0

## <!-- 1 -->🐛 Bug Fixes

- Loader submit flow ([ca80576](https://github.com/goliatone/go-admin/commit/ca80576dbd5591e854751dc4fac80221cca3e655))  - (goliatone)
- Navigation seeding ([82c7b8e](https://github.com/goliatone/go-admin/commit/82c7b8e80edaf6f5a8ae5958007a7f325f90d048))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.96.0 ([90f4bae](https://github.com/goliatone/go-admin/commit/90f4baeb017d9f7671a53f4039be9dc81ea39261))  - (goliatone)

## <!-- 16 -->➕ Add

- Preview entity type and content id meta ([fa89991](https://github.com/goliatone/go-admin/commit/fa89991ea99d72583ffa831a38bd56b7310b5352))  - (goliatone)
- Preview meta ([dd9e8e7](https://github.com/goliatone/go-admin/commit/dd9e8e74feb2aae94fc050848f91bfc1af46bc7c))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update tests ([9b37c38](https://github.com/goliatone/go-admin/commit/9b37c38fb8808180ac9b50caf19caa3125a84abf))  - (goliatone)
- Update deps ([8b3dce1](https://github.com/goliatone/go-admin/commit/8b3dce1499f3fdf6e1ad5b5e7d96bc52adfe5aa1))  - (goliatone)

# [0.95.1](https://github.com/goliatone/go-admin/compare/v0.95.0...v0.95.1) - (2026-06-17)


New patch release: v0.95.1

## <!-- 1 -->🐛 Bug Fixes

- Navigation build up ([ecb4f1f](https://github.com/goliatone/go-admin/commit/ecb4f1fea44949170c66b235da2087cff79c22f0))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.95.1 ([be47e70](https://github.com/goliatone/go-admin/commit/be47e701c763e9c8c3684a85a89bc4f016972d3a))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update deps ([8270323](https://github.com/goliatone/go-admin/commit/8270323defab8203d1f92e6d04979164670dff60))  - (goliatone)

# [0.95.0](https://github.com/goliatone/go-admin/compare/v0.94.3...v0.95.0) - (2026-06-17)


New minor release: v0.95.0

## <!-- 1 -->🐛 Bug Fixes

- Menu reconciliation ([45c49ac](https://github.com/goliatone/go-admin/commit/45c49ac5e26b5f97d5d205bb754655ef5923d229))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.95.0 ([50db61d](https://github.com/goliatone/go-admin/commit/50db61dadb4351ffc920e835880b7f85305e4bde))  - (goliatone)

## <!-- 16 -->➕ Add

- Login submit loader ([b72239b](https://github.com/goliatone/go-admin/commit/b72239b916b0bf6d4a705e27a3eafff2c5f21763))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update tests ([8529f0b](https://github.com/goliatone/go-admin/commit/8529f0b8552fabe1e85b0944c9c3458f942bb8c1))  - (goliatone)
- Update examples ([eaca002](https://github.com/goliatone/go-admin/commit/eaca002cf45073d1377ea1c253077adadbf9194e))  - (goliatone)

# [0.94.3](https://github.com/goliatone/go-admin/compare/v0.94.2...v0.94.3) - (2026-06-17)


New patch release: v0.94.3

## <!-- 13 -->📦 Bumps

- Bump version: v0.94.3 ([86958bc](https://github.com/goliatone/go-admin/commit/86958bc9797451310e07c70b12ffea8b8878ac7c))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update deps ([a3a25f6](https://github.com/goliatone/go-admin/commit/a3a25f6ed2d83cb83d74572630f5fdf26df64b3f))  - (goliatone)

# [0.94.2](https://github.com/goliatone/go-admin/compare/v0.94.1...v0.94.2) - (2026-06-17)


New patch release: v0.94.2

## <!-- 13 -->📦 Bumps

- Bump version: v0.94.2 ([262234e](https://github.com/goliatone/go-admin/commit/262234e93f1a6801e34d55b82e6a12fdd40904e0))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update deps ([7bef1d2](https://github.com/goliatone/go-admin/commit/7bef1d28b667e76fb6c4bce4959321d2bbc5d1c9))  - (goliatone)

# [0.94.1](https://github.com/goliatone/go-admin/compare/v0.94.0...v0.94.1) - (2026-06-17)


New patch release: v0.94.1

## <!-- 1 -->🐛 Bug Fixes

- Quickstart doctor chekcs ([2636757](https://github.com/goliatone/go-admin/commit/2636757159fa4d64587bae498ad5283a9f412d78))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.94.1 ([6d69838](https://github.com/goliatone/go-admin/commit/6d698381f34c40c5ef85553d9fb084424c2cd1e1))  - (goliatone)

# [0.94.0](https://github.com/goliatone/go-admin/compare/v0.93.2...v0.94.0) - (2026-06-16)


New minor release: v0.94.0

## <!-- 13 -->📦 Bumps

- Bump version: v0.94.0 ([21fc3fc](https://github.com/goliatone/go-admin/commit/21fc3fc0f9aff63d93e4161ead959d991fa6d170))  - (goliatone)

## <!-- 16 -->➕ Add

- Doctor checks ([533a322](https://github.com/goliatone/go-admin/commit/533a3225d1eb4a8f2929a5854e3c979540e6f9b3))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update tests ([948ee46](https://github.com/goliatone/go-admin/commit/948ee46d1da019d9032ebacb1efa13280c521901))  - (goliatone)

# [0.93.2](https://github.com/goliatone/go-admin/compare/v0.93.1...v0.93.2) - (2026-06-16)


New patch release: v0.93.2

## <!-- 13 -->📦 Bumps

- Bump version: v0.93.2 ([a1490b0](https://github.com/goliatone/go-admin/commit/a1490b05e77b6cda0be5ad52dd7fafe69c1a3274))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update deps ([0795421](https://github.com/goliatone/go-admin/commit/07954214ee6c9c74c9fd60c854d48ca7cb8e1f28))  - (goliatone)

# [0.93.1](https://github.com/goliatone/go-admin/compare/v0.93.0...v0.93.1) - (2026-06-16)


New patch release: v0.93.1

## <!-- 13 -->📦 Bumps

- Bump version: v0.93.1 ([64eb9a7](https://github.com/goliatone/go-admin/commit/64eb9a756c35db42562499e94bffd25637740676))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update deps ([0aa7ef0](https://github.com/goliatone/go-admin/commit/0aa7ef09c456dd9963edd79cfa1fe7adba5bcfd0))  - (goliatone)

# [0.93.0](https://github.com/goliatone/go-admin/compare/v0.92.0...v0.93.0) - (2026-06-16)


New minor release: v0.93.0

## <!-- 1 -->🐛 Bug Fixes

- Formgen update ([36c6893](https://github.com/goliatone/go-admin/commit/36c68937dda4e61ba6406f072ab68cc624546c50))  - (goliatone)
- Translation dashboard action menu ([3cd7615](https://github.com/goliatone/go-admin/commit/3cd7615b273f84e940e3d149b1dad63d1968671b))  - (goliatone)
- Icon assignment ([bfea68b](https://github.com/goliatone/go-admin/commit/bfea68b8e7260aab24457a894fc96085ab6477fa))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.93.0 ([bd7644a](https://github.com/goliatone/go-admin/commit/bd7644af15a3c57b4a2049be92c5bb83d1b531c2))  - (goliatone)

## <!-- 16 -->➕ Add

- Translation assignment action ([8f0dd02](https://github.com/goliatone/go-admin/commit/8f0dd02e50a09c25d005fcf5b47f0343d8008696))  - (goliatone)
- Debug panel updates ([2427ddf](https://github.com/goliatone/go-admin/commit/2427ddf5d834fd26c536f8e339a00e1ef3d52166))  - (goliatone)
- Translation families assignments ([8329aef](https://github.com/goliatone/go-admin/commit/8329aefd69c85a8ce5f12d10a87ea93b13f222c9))  - (goliatone)
- Ssr rendeing for translations ([eb43d95](https://github.com/goliatone/go-admin/commit/eb43d9556e8b9999161c359c7304b92867d58887))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update deps ([32a28ec](https://github.com/goliatone/go-admin/commit/32a28ec1cf37dec562b46d338477bdb069d68ee9))  - (goliatone)
- Update docs ([d94a456](https://github.com/goliatone/go-admin/commit/d94a45627fde252ef6e16d77e1dab904a063a59c))  - (goliatone)
- Update examples ([89640cd](https://github.com/goliatone/go-admin/commit/89640cd0bca65d8389f2ba5e785b9c31e810b9f6))  - (goliatone)
- Update tests ([27144d3](https://github.com/goliatone/go-admin/commit/27144d3a892ff468ac55b54a190c5bf2c9dddba6))  - (goliatone)

# [0.92.0](https://github.com/goliatone/go-admin/compare/v0.91.0...v0.92.0) - (2026-06-12)


New minor release: v0.92.0

## <!-- 1 -->🐛 Bug Fixes

- Code quality ([04d4265](https://github.com/goliatone/go-admin/commit/04d42655d8e5efea71727432d6137bd078fa931d))  - (goliatone)
- Permission check ([2df8edd](https://github.com/goliatone/go-admin/commit/2df8edd0cf9e88991dce87779a0414dff11ff0b6))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.92.0 ([c442317](https://github.com/goliatone/go-admin/commit/c4423174b23fcc37fc81ef77b8b4a3d7149a5c09))  - (goliatone)

## <!-- 16 -->➕ Add

- Translation SSR implementation ([539530a](https://github.com/goliatone/go-admin/commit/539530ab5e55f6cbdf4b521dc82bba6b3a69b746))  - (goliatone)
- Translation dashbaord ([ee34e6b](https://github.com/goliatone/go-admin/commit/ee34e6bad16233bb8410b1993765f0da9439a42a))  - (goliatone)
- Translation dashboard SSR implementation ([a7467a3](https://github.com/goliatone/go-admin/commit/a7467a30d99de0fcb534cf17f54f55464e2d1c5b))  - (goliatone)
- Ssr translation dashboard ([a6d0e77](https://github.com/goliatone/go-admin/commit/a6d0e77b8ac7f7a74e3642f66b76c969181c5243))  - (goliatone)
- Translation exchange ui config ([e52c2cc](https://github.com/goliatone/go-admin/commit/e52c2cc611182b2e8b3b8e62c06f68334497df1b))  - (goliatone)

## <!-- 2 -->🚜 Refactor

- Translation dashboard UI ([0597f9c](https://github.com/goliatone/go-admin/commit/0597f9c587d6c00177b7475884c0c1d8369385ff))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update tasks ([e1b0ea3](https://github.com/goliatone/go-admin/commit/e1b0ea3ed9b362cca408dfd19864058b2aef5eab))  - (goliatone)
- Update tests ([f0d6385](https://github.com/goliatone/go-admin/commit/f0d638524618b2cb449176ec14cf038791e0e732))  - (goliatone)
- Update deps ([21ad61f](https://github.com/goliatone/go-admin/commit/21ad61f213a82e34da8d06aba470ba9237090651))  - (goliatone)

# [0.91.0](https://github.com/goliatone/go-admin/compare/v0.90.0...v0.91.0) - (2026-06-12)

## <!-- 0 -->🚀 Features

- Add lifecycle runner package ([ba5e445](https://github.com/goliatone/go-admin/commit/ba5e4456015001082f3828823d8abec5863b0e2f))  - (goliatone)

## <!-- 1 -->🐛 Bug Fixes

- Icon id ([57ecec8](https://github.com/goliatone/go-admin/commit/57ecec8df9a465a5637d41aaab6d74bc0268ece9))  - (goliatone)

## <!-- 16 -->➕ Add

- Expose admin wild card and translation assignments ([b0241bb](https://github.com/goliatone/go-admin/commit/b0241bb7613b8b01ea83382bb3f41283054f5138))  - (goliatone)
- Translation assignment reviewr aggregate summary ([f65cf37](https://github.com/goliatone/go-admin/commit/f65cf3782bc50ecd55bcb1515bbe1b8645d039a1))  - (goliatone)
- Permission grant listed ([bccb0c1](https://github.com/goliatone/go-admin/commit/bccb0c16a3eb1ae2326ca2c0d6b7e48feca78f26))  - (goliatone)
- Permission debug panel ([6f8744b](https://github.com/goliatone/go-admin/commit/6f8744b7713b1973543105350ea293d808b3b7dd))  - (goliatone)
- Admin wildcard perm ([bd2fadd](https://github.com/goliatone/go-admin/commit/bd2fadd10950f07908d115db4022cf9368c99da4))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update examples ([4d3d5e3](https://github.com/goliatone/go-admin/commit/4d3d5e3f5e494787f636640476a4131119d45b54))  - (goliatone)
- Update docs ([37ffd15](https://github.com/goliatone/go-admin/commit/37ffd15c4c356147ec67f8db38242b22974beee8))  - (goliatone)
- Update tests ([14df837](https://github.com/goliatone/go-admin/commit/14df837aacaf9f53f9b67867d1d4d5e40b1ea797))  - (goliatone)

# [0.90.0](https://github.com/goliatone/go-admin/compare/v0.89.1...v0.90.0) - (2026-06-11)


New minor release: v0.90.0

## <!-- 1 -->🐛 Bug Fixes

- Code quality ([70a3e11](https://github.com/goliatone/go-admin/commit/70a3e115aade0d247c2f94183eca2ba580e99d43))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.90.0 ([f275da9](https://github.com/goliatone/go-admin/commit/f275da9e7ce8558f1a108d23e964549faf1cec1d))  - (goliatone)

## <!-- 16 -->➕ Add

- Navigation lifeccle and contract ([9dc3507](https://github.com/goliatone/go-admin/commit/9dc35072eaa6af515d40d626e39841a7d7942652))  - (goliatone)
- Navigatio route missing policy ([9cac4ae](https://github.com/goliatone/go-admin/commit/9cac4ae80be31393683425a9bdc5f9f6ca0be932))  - (goliatone)
- Navigation route missing policy ([65024df](https://github.com/goliatone/go-admin/commit/65024df40e688db686c1a82df9c768f522961520))  - (goliatone)
- Menu item management; ([a05fa5d](https://github.com/goliatone/go-admin/commit/a05fa5d585c067587cf67da842f6ec7c8a987128))  - (goliatone)
- Menu reconcile setup ([bfa5efa](https://github.com/goliatone/go-admin/commit/bfa5efa9a990c8c395d359143904a815f38fc492))  - (goliatone)
- Debug panel ui for commands ([07a441a](https://github.com/goliatone/go-admin/commit/07a441a6eb0cf86cfd28c72dee127a47049c497b))  - (goliatone)
- Module loader menu items handler ([73d2350](https://github.com/goliatone/go-admin/commit/73d23502bf080424173b62ea85bb6ab715d37cd9))  - (goliatone)
- Navigation contract and management ([8b3992b](https://github.com/goliatone/go-admin/commit/8b3992b92f87518b89d96234578c1cc07a433ed8))  - (goliatone)
- Menu management and building strategy ([e002809](https://github.com/goliatone/go-admin/commit/e002809749b69949bc2a58c3c008a665f1eaac47))  - (goliatone)

## <!-- 30 -->📝 Other

- PR [#5](https://github.com/goliatone/go-admin/pull/5): system overhaul ([8057c69](https://github.com/goliatone/go-admin/commit/8057c6923a17f6d211a80cdb53d1b067bbb8167f))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update tests ([1c70cd5](https://github.com/goliatone/go-admin/commit/1c70cd5c462ac479e573ecde90c2b73cb80f53fa))  - (goliatone)
- Update docs ([f20b951](https://github.com/goliatone/go-admin/commit/f20b9516a45149f6b42bd127ca00c2b77b1ae332))  - (goliatone)

# [0.89.1](https://github.com/goliatone/go-admin/compare/v0.89.0...v0.89.1) - (2026-06-10)


New patch release: v0.89.1

## <!-- 13 -->📦 Bumps

- Bump version: v0.89.1 ([c90c4ad](https://github.com/goliatone/go-admin/commit/c90c4ad74d483ba2e86469dbc4d8aabdca46d83a))  - (goliatone)

## <!-- 16 -->➕ Add

- Rpc command policy ([9e9743e](https://github.com/goliatone/go-admin/commit/9e9743e2d4a1846ae96638ca09465a71d575778a))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update docs ([f2ed8a5](https://github.com/goliatone/go-admin/commit/f2ed8a5fc97595e67b908c279c23db288cb6ff32))  - (goliatone)
- Update tests ([04826c2](https://github.com/goliatone/go-admin/commit/04826c2c47862404d3596549fb8545dc0e5d60db))  - (goliatone)

# [0.89.0](https://github.com/goliatone/go-admin/compare/v0.88.1...v0.89.0) - (2026-06-09)


New minor release: v0.89.0

## <!-- 13 -->📦 Bumps

- Bump version: v0.89.0 ([02c1998](https://github.com/goliatone/go-admin/commit/02c19985b4a7a6495caad4525ceb591967e2c941))  - (goliatone)

## <!-- 16 -->➕ Add

- Rpc command mode ([302ee46](https://github.com/goliatone/go-admin/commit/302ee464da4d39ec40c7773727ab54d43bdf0097))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update tests ([46b8af2](https://github.com/goliatone/go-admin/commit/46b8af26b3777b0c312220a70d26c2c3de08a362))  - (goliatone)
- Update docs ([00aed66](https://github.com/goliatone/go-admin/commit/00aed666ce1a7f7de343b260fca5ef5b7a389d6b))  - (goliatone)

# [0.88.1](https://github.com/goliatone/go-admin/compare/v0.88.0...v0.88.1) - (2026-06-09)


New patch release: v0.88.1

## <!-- 13 -->📦 Bumps

- Bump version: v0.88.1 ([5900c75](https://github.com/goliatone/go-admin/commit/5900c75e1d64f77492fb8cdebeb3338fa45b5881))  - (goliatone)

## <!-- 16 -->➕ Add

- Panel registration from context ([7ce83dc](https://github.com/goliatone/go-admin/commit/7ce83dc2743b5279bfce62b29757747308dbe68a))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update tests ([3a93109](https://github.com/goliatone/go-admin/commit/3a931096e4e891fd912284e09098a1a7b4c50b1f))  - (goliatone)

# [0.88.0](https://github.com/goliatone/go-admin/compare/v0.87.0...v0.88.0) - (2026-06-09)


New minor release: v0.88.0

## <!-- 1 -->🐛 Bug Fixes

- Code quality ([f99202a](https://github.com/goliatone/go-admin/commit/f99202a455956edea2036cfa4ea825a9be9a98e5))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.88.0 ([4ebfad0](https://github.com/goliatone/go-admin/commit/4ebfad01dbb656646895f04fc685b20de4fb8262))  - (goliatone)

## <!-- 16 -->➕ Add

- Panel definition with context ([e5a5c2e](https://github.com/goliatone/go-admin/commit/e5a5c2e352f1988da4d6ddfe8539895c4175377a))  - (goliatone)
- Rpc transport propagate outcome ([1013bbb](https://github.com/goliatone/go-admin/commit/1013bbb1ea49305dd65a70dc1ac76b16efa8a009))  - (goliatone)
- Debug toolbar ([fd2ed17](https://github.com/goliatone/go-admin/commit/fd2ed17ccb2fdc6a1218dc8958ed5831ef7dd54c))  - (goliatone)
- Registry panel action ([4ceec37](https://github.com/goliatone/go-admin/commit/4ceec373797878738220e20631462cf7de92bb03))  - (goliatone)
- Command bus return results ([3aea11d](https://github.com/goliatone/go-admin/commit/3aea11db08d66da7769fbfb578af67bd203676cd))  - (goliatone)
- Debug panels ([2ea50ca](https://github.com/goliatone/go-admin/commit/2ea50ca6249c522f6361febdc09d620eebfa76a5))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update deps ([c6330ed](https://github.com/goliatone/go-admin/commit/c6330edc2c66fb6180ef5e08bd0e4980f7cdb816))  - (goliatone)
- Update tests ([b9d3733](https://github.com/goliatone/go-admin/commit/b9d3733f75011b194e030eab7ebe1736e6ca5604))  - (goliatone)

# [0.87.0](https://github.com/goliatone/go-admin/compare/v0.86.1...v0.87.0) - (2026-06-09)


New minor release: v0.87.0

## <!-- 1 -->🐛 Bug Fixes

- Navigation sort menu items ([9ec5ea3](https://github.com/goliatone/go-admin/commit/9ec5ea32f3a244d70f55cb291fcbd8dee960b919))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.87.0 ([95c7a06](https://github.com/goliatone/go-admin/commit/95c7a06ccc4873bd38a74dd362194e2d920d55a3))  - (goliatone)

## <!-- 16 -->➕ Add

- Sort order key for menu seed ([b6dfb25](https://github.com/goliatone/go-admin/commit/b6dfb2540be13df5ae1b61dbe64ae5d7fdd0194d))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update docs ([58cc957](https://github.com/goliatone/go-admin/commit/58cc9579bddf8fefd372a308a20b0f09c08d9ad5))  - (goliatone)
- Update tests ([3ee7d7e](https://github.com/goliatone/go-admin/commit/3ee7d7e7d1b6c21cea97c00825b8082510b40368))  - (goliatone)

# [0.86.1](https://github.com/goliatone/go-admin/compare/v0.86.0...v0.86.1) - (2026-06-09)


New patch release: v0.86.1

## <!-- 13 -->📦 Bumps

- Bump version: v0.86.1 ([f300b4e](https://github.com/goliatone/go-admin/commit/f300b4eaa569981660b68e30de6dfa866153a801))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update deps ([08c83c9](https://github.com/goliatone/go-admin/commit/08c83c97ff6e6db3c915b48572f14c7a8f5f65b1))  - (goliatone)

# [0.86.0](https://github.com/goliatone/go-admin/compare/v0.85.1...v0.86.0) - (2026-06-09)


New minor release: v0.86.0

## <!-- 1 -->🐛 Bug Fixes

- Code quality ([6fd64a4](https://github.com/goliatone/go-admin/commit/6fd64a45175f14a19b6b0710d1848dc770c1087f))  - (goliatone)
- Assignee label display ([3e68633](https://github.com/goliatone/go-admin/commit/3e686331783c203eeac073f0378912fb7dc63c57))  - (goliatone)
- Preview url build use URL ([009e951](https://github.com/goliatone/go-admin/commit/009e9512ccc52ca30f09d3efe901417a811a6906))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.86.0 ([c1e8d36](https://github.com/goliatone/go-admin/commit/c1e8d36a02c7899ade2a860d33993200ba6a4230))  - (goliatone)

## <!-- 16 -->➕ Add

- Translation dashbaord use components ([4865181](https://github.com/goliatone/go-admin/commit/4865181384be8f98efe94e3b070a55cf529cf6f3))  - (goliatone)
- Partial refactoring for UI modules ([2035235](https://github.com/goliatone/go-admin/commit/2035235904a44ce7bb6fafd3af48c14c59190621))  - (goliatone)
- Partials and UI components ([08550c9](https://github.com/goliatone/go-admin/commit/08550c928d34686805b88fb5a072cccfbcec9b5f))  - (goliatone)
- Template header partial and translation module UI updates ([d6791ab](https://github.com/goliatone/go-admin/commit/d6791ab3a6738b9bc305d97d10a1a6c402281acc))  - (goliatone)
- Enhanced actons ([c8dd891](https://github.com/goliatone/go-admin/commit/c8dd891c77c4e7e6fabde372c67d21012c454e4e))  - (goliatone)
- Family dashboard updates ([348323c](https://github.com/goliatone/go-admin/commit/348323c02aab86cd30d01399754c0f4022c3bf1b))  - (goliatone)
- Enhanced action negotiation ([56957e5](https://github.com/goliatone/go-admin/commit/56957e5ff8ac416137c4eaaaa1583b1b2521c584))  - (goliatone)
- Metric cards and other components ([bc2db69](https://github.com/goliatone/go-admin/commit/bc2db6981710f3e7fa18b958f91c22badea4a9ff))  - (goliatone)
- Migration for assigned_at ([a4f33c0](https://github.com/goliatone/go-admin/commit/a4f33c02a712bf7c11c17f860d39ba4b90f25adf))  - (goliatone)
- Translation assignment activity log ([a7580db](https://github.com/goliatone/go-admin/commit/a7580dbb18918482dae702125d8aa5dba24251ba))  - (goliatone)
- Enhanced action ([561ff14](https://github.com/goliatone/go-admin/commit/561ff144708c13b897ee25e7884b5fc645da6114))  - (goliatone)
- Enhanced mutation ([5449a70](https://github.com/goliatone/go-admin/commit/5449a703e146615e0d4c82b36bc8bae5f7321d1e))  - (goliatone)
- Enhanced family fragments ([066c372](https://github.com/goliatone/go-admin/commit/066c372c194344dde6eb74f88252df61c2a08df3))  - (goliatone)
- Translation family assignment command ([1473c74](https://github.com/goliatone/go-admin/commit/1473c744c3f9912b889783b25f55ddda581dba33))  - (goliatone)
- Enhanced actions nd better translation setup ([f40b986](https://github.com/goliatone/go-admin/commit/f40b986de31ebf50a43ffbaf4a8892f545097d27))  - (goliatone)
- Assigned_at to translations ([83b3594](https://github.com/goliatone/go-admin/commit/83b35941b96d041f65fb255b9ec731e1dab10315))  - (goliatone)
- Translation family editor updates ([7d3cbd9](https://github.com/goliatone/go-admin/commit/7d3cbd9a44063f9427ded61d7fce069f5ccd5223))  - (goliatone)
- Action menu component ([1fa3ed3](https://github.com/goliatone/go-admin/commit/1fa3ed32e4c979496cbaaff90563ed501e29effd))  - (goliatone)
- Translation dashboard ui ([e458390](https://github.com/goliatone/go-admin/commit/e458390f804959bfe8acb1519e0567a0ce7870ac))  - (goliatone)
- Translation dashboard updates ([2139310](https://github.com/goliatone/go-admin/commit/2139310ac3be4b5cd5a2844816b24255cf226479))  - (goliatone)
- Admin translation ssr presenter ([5024f8d](https://github.com/goliatone/go-admin/commit/5024f8d6b9f91533010467f5d16392286d6420fc))  - (goliatone)
- Use templates for families dashboard ([47b45f8](https://github.com/goliatone/go-admin/commit/47b45f81f75c6a35de5c12edc39e55e90b341568))  - (goliatone)
- Update translation assignment ([a7e75c1](https://github.com/goliatone/go-admin/commit/a7e75c1ab72c9b0d17e7e205e0088dfa2c4a6dbe))  - (goliatone)
- Translation family assign widget ([4c5cb74](https://github.com/goliatone/go-admin/commit/4c5cb7468e93db450ee23b6d185ff75af7510f4c))  - (goliatone)
- Assignment management ([dcccb41](https://github.com/goliatone/go-admin/commit/dcccb413142a749d2954b23c78f930abd4322d15))  - (goliatone)
- Preview policy hanndler ([e0d34e8](https://github.com/goliatone/go-admin/commit/e0d34e8945d80acc3fc017e8379827994ff0daa8))  - (goliatone)
- Translator editor preview ([b1a2eb0](https://github.com/goliatone/go-admin/commit/b1a2eb07b1f7788d446397dd8cebb027c6cd7a2c))  - (goliatone)
- Translation family UI improvements ([8300185](https://github.com/goliatone/go-admin/commit/83001851a02826c4c6412e936b71b80bd6e61ddd))  - (goliatone)
- Assigment editor udpates ([6efec9c](https://github.com/goliatone/go-admin/commit/6efec9c255b84114eb5ded25068b28dafc183f70))  - (goliatone)
- Translation editor improve UI ([59e265d](https://github.com/goliatone/go-admin/commit/59e265d528c8035972bef300f7b75505666842f7))  - (goliatone)
- Copy source in translation setup ([2bf29ec](https://github.com/goliatone/go-admin/commit/2bf29ec7da79e13b966813b65e4d198e36d7534c))  - (goliatone)
- Translation store make family id authoritative ([e69b6ff](https://github.com/goliatone/go-admin/commit/e69b6ff466fe9cab8a46cb86db87987e3375f141))  - (goliatone)
- Translation queue preview ([c84dbe4](https://github.com/goliatone/go-admin/commit/c84dbe4281609b159f5e8ebe68752ff8207c8c54))  - (goliatone)
- Translation assigments preview capability ([46593db](https://github.com/goliatone/go-admin/commit/46593db8cba4c5621633c264941d0a57a4d31715))  - (goliatone)

## <!-- 2 -->🚜 Refactor

- Translation dashboard and other views ([f45b9b5](https://github.com/goliatone/go-admin/commit/f45b9b5f4e90fe45c7311de8b1704b0760983784))  - (goliatone)
- Translation ui ([b3dc61f](https://github.com/goliatone/go-admin/commit/b3dc61ff08db498531927afd799442918838ee03))  - (goliatone)

## <!-- 22 -->🚧 WIP

- Translation dashboard ssr ([f49e733](https://github.com/goliatone/go-admin/commit/f49e73313976b07c574fa2d72a996edf63c1ab1f))  - (goliatone)

## <!-- 30 -->📝 Other

- PR [#4](https://github.com/goliatone/go-admin/pull/4): dashboard SSR ([43dc70c](https://github.com/goliatone/go-admin/commit/43dc70c122632318bbe95e468a4fa0348cb8da0b))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update tests ([6d8d15b](https://github.com/goliatone/go-admin/commit/6d8d15bde750ff4e5af5cff0afc05cd46c41e787))  - (goliatone)
- Update tasks ([0855a38](https://github.com/goliatone/go-admin/commit/0855a38e40d0be36cb08737821fa01c71d328b14))  - (goliatone)
- Update deps ([7a31141](https://github.com/goliatone/go-admin/commit/7a31141842b09163f34e5c3043af759181060ed1))  - (goliatone)
- Update docs ([900bc6c](https://github.com/goliatone/go-admin/commit/900bc6cb558f6e0b5c98318953a0e501b33c05a5))  - (goliatone)
- Update examples ([a51fb08](https://github.com/goliatone/go-admin/commit/a51fb084936c8238ff8f61478be2e89bc0475a69))  - (goliatone)

# [0.85.1](https://github.com/goliatone/go-admin/compare/v0.85.0...v0.85.1) - (2026-06-04)


New patch release: v0.85.1

## <!-- 13 -->📦 Bumps

- Bump version: v0.85.1 ([cffdd09](https://github.com/goliatone/go-admin/commit/cffdd09e927f1398765b81c9b0eaf542a16eb73d))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update deps ([3d3f731](https://github.com/goliatone/go-admin/commit/3d3f731104e2faf2adb45dab6e2c26a3e245209e))  - (goliatone)
- Update tests ([a3efbea](https://github.com/goliatone/go-admin/commit/a3efbeaea0d77a4ab857374b90c5e7c1e8ffad46))  - (goliatone)

# [0.85.0](https://github.com/goliatone/go-admin/compare/v0.84.0...v0.85.0) - (2026-06-04)


New minor release: v0.85.0

## <!-- 1 -->🐛 Bug Fixes

- Code quality ([a5772ba](https://github.com/goliatone/go-admin/commit/a5772bab6fb8fc15499252311db76537dbc12a16))  - (goliatone)
- Content editor ([56a82c2](https://github.com/goliatone/go-admin/commit/56a82c2171a2dd150d3ab89f8e28c869ea1d054d))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.85.0 ([874069f](https://github.com/goliatone/go-admin/commit/874069f4520a7ecae871a116275c7f309bab00c0))  - (goliatone)

## <!-- 16 -->➕ Add

- Menu provider ([6a543f2](https://github.com/goliatone/go-admin/commit/6a543f256a95f6e8efffa1201586675804aaf355))  - (goliatone)
- Menu persistence manager ([cf1f181](https://github.com/goliatone/go-admin/commit/cf1f1814661ebc697eb326b4115b057a1c47487e))  - (goliatone)
- Raw menu items ([fab962b](https://github.com/goliatone/go-admin/commit/fab962b25ac805cce5c50e6aeccaa15095adced9))  - (goliatone)
- Support for navigation rendering of disabled items ([53724c5](https://github.com/goliatone/go-admin/commit/53724c56effb1bb8bddd2ae3034138fb448ceb6e))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update tests ([0e0b3fa](https://github.com/goliatone/go-admin/commit/0e0b3fa60119c701e4d9b0484709680f333de93e))  - (goliatone)
- Update examples ([fc94e6c](https://github.com/goliatone/go-admin/commit/fc94e6c692ccbeff911aa3bf7e60321dbafcee97))  - (goliatone)
- Update dockerfile with go version ([edd70f9](https://github.com/goliatone/go-admin/commit/edd70f9d18d790b590aeb4e3ed2f8022ebf83791))  - (goliatone)

# [0.84.0](https://github.com/goliatone/go-admin/compare/v0.83.0...v0.84.0) - (2026-06-03)


New minor release: v0.84.0

## <!-- 1 -->🐛 Bug Fixes

- Editor handling of meta translation fields ([e573bd2](https://github.com/goliatone/go-admin/commit/e573bd295c86d3698fbf75c050beae1d37885204))  - (goliatone)
- Code quality ([fda9286](https://github.com/goliatone/go-admin/commit/fda9286c6aa2543d7b05a12379b3cb2d891e923b))  - (goliatone)
- Remove legacy fallback ([9674a4f](https://github.com/goliatone/go-admin/commit/9674a4f10c1a8e9295221f7673d7e2c37d58651e))  - (goliatone)
- Remove reflection ([748688a](https://github.com/goliatone/go-admin/commit/748688a22fedc897cfbcaa1b2f8d8d2040337bf6))  - (goliatone)
- Expose interfaces ([4cb856e](https://github.com/goliatone/go-admin/commit/4cb856ef80bc966a4bb2e056556ddcbf1a8e76dc))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.84.0 ([a6a7f2c](https://github.com/goliatone/go-admin/commit/a6a7f2c0e8cfbc4be2a29bc4ac4fc65cec4bfa36))  - (goliatone)

## <!-- 16 -->➕ Add

- Translation family policy error ([d3f552e](https://github.com/goliatone/go-admin/commit/d3f552eba19b99deaac637964cd55dfabddd5f58))  - (goliatone)
- Aling cms page integration ([ceea4c9](https://github.com/goliatone/go-admin/commit/ceea4c98043c8b65d49e8283e4c6ea1f82653e0e))  - (goliatone)
- Translation policy ([715c4f5](https://github.com/goliatone/go-admin/commit/715c4f53e75ef63359fa46fdb5de58f4aeb375fc))  - (goliatone)
- Sync clien tprefix ([ec9ab3c](https://github.com/goliatone/go-admin/commit/ec9ab3c7cbda73de4e9fd4a3e773883a483568e9))  - (goliatone)
- Translation family bindings ([e5a32c7](https://github.com/goliatone/go-admin/commit/e5a32c7e3617a5658c7fc05f06d102f8d0a4e2db))  - (goliatone)
- Translation runs to doctor ([e78a2cd](https://github.com/goliatone/go-admin/commit/e78a2cd2f4b9557468db1f7fbf4086a44efe5bf7))  - (goliatone)
- Translation matrix, queue, and dashboard updates ([3e8e1d2](https://github.com/goliatone/go-admin/commit/3e8e1d2a6ece1e9c352489996ee17cda8df05458))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update deps ([bbd2e20](https://github.com/goliatone/go-admin/commit/bbd2e20fbaa32efc4695a3541dd87ec0791ee0d5))  - (goliatone)
- Update tests ([7df98f6](https://github.com/goliatone/go-admin/commit/7df98f6c59e8682d62ce7c88adc945b3cdd1cb1a))  - (goliatone)
- Update examples ([e9b6443](https://github.com/goliatone/go-admin/commit/e9b644365b97be02e3a20dc4f1fcab4fb881b9b7))  - (goliatone)
- Update docs ([0ba2223](https://github.com/goliatone/go-admin/commit/0ba22239b82d3f7f452c141c89d76ebb98a0486e))  - (goliatone)

# [0.83.0](https://github.com/goliatone/go-admin/compare/v0.82.1...v0.83.0) - (2026-06-02)


New minor release: v0.83.0

## <!-- 0 -->🚀 Features

- **translation:** Add data-action-group attributes and defensive filterSummary handling ([2ef55d5](https://github.com/goliatone/go-admin/commit/2ef55d53bff079902abc40f00e5983550c6b123e))  - (goliatone)

## <!-- 1 -->🐛 Bug Fixes

- Code quality ([c633acd](https://github.com/goliatone/go-admin/commit/c633acdcf2a7591f4f9e145ea6cead8aab988ac4))  - (goliatone)
- Fix translation editor ([1582d75](https://github.com/goliatone/go-admin/commit/1582d75d2e2d495e0da5086c6e761c1def025f1a))  - (goliatone)
- Menu and navigation registration ([e41cc7f](https://github.com/goliatone/go-admin/commit/e41cc7f1c8276c87316966364d5dfc1daf35d222))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.83.0 ([8c49018](https://github.com/goliatone/go-admin/commit/8c4901878cb2bc10d52d40dbea8f211c0e98bd60))  - (goliatone)

## <!-- 16 -->➕ Add

- Translation draft sync ([8f626de](https://github.com/goliatone/go-admin/commit/8f626de8f423d449caae2133a0f438005408b6ca))  - (goliatone)
- Translator ui updates ([729b263](https://github.com/goliatone/go-admin/commit/729b2634a376dd2f1563c5d14c19f5553f739f7b))  - (goliatone)
- Translation family sync ([0fe233f](https://github.com/goliatone/go-admin/commit/0fe233fd18593f53bd4c8fe64cb275671fd57763))  - (goliatone)
- Row version to translation service ([91ea596](https://github.com/goliatone/go-admin/commit/91ea59642fb25ebf06f91482fc8c1edd231fcd1e))  - (goliatone)
- Translation queue ux improvements ([a719183](https://github.com/goliatone/go-admin/commit/a719183a6b2ed29b16761af6096610fd0e487c33))  - (goliatone)
- Expose query and other keys ([751f6f7](https://github.com/goliatone/go-admin/commit/751f6f708836569f8bd0ce1d2f99c86ba9f68d21))  - (goliatone)
- Translations families ([5dfa68a](https://github.com/goliatone/go-admin/commit/5dfa68aa6117255771fbb4cddcca177b6bb3aa81))  - (goliatone)
- Scope management ([d489925](https://github.com/goliatone/go-admin/commit/d4899259c5135dd786cd5537af695274458ccd1f))  - (goliatone)
- Translations family views ([46be206](https://github.com/goliatone/go-admin/commit/46be2063c826e0e93cc3a7340a58e5b4f73eda1f))  - (goliatone)
- Family blockers scoped identity ([a253a07](https://github.com/goliatone/go-admin/commit/a253a07e0cb99560422952b92e78a2fbf08cb17c))  - (goliatone)
- Translation families views ([da9d131](https://github.com/goliatone/go-admin/commit/da9d1311cdee76ca57783a9b2709241bad28a354))  - (goliatone)
- Scope drift docter ([63765f7](https://github.com/goliatone/go-admin/commit/63765f70f56c582a3609880bf862cd3b12bf2cbb))  - (goliatone)
- Admin scope policy ([5a2ef49](https://github.com/goliatone/go-admin/commit/5a2ef49bea32586bc2ff3d0c9c648195806fea50))  - (goliatone)
- Translation dashboard UX ([1d7011b](https://github.com/goliatone/go-admin/commit/1d7011b5afe0be10031b298059f32b768444937a))  - (goliatone)
- Navigation seeding and building ([0f57ec7](https://github.com/goliatone/go-admin/commit/0f57ec7ac7dc39ec06a9119860b9813114acb8cb))  - (goliatone)
- Translation editor refinements ([d27f60e](https://github.com/goliatone/go-admin/commit/d27f60e2ec996a20ffc0a61d371434b555255bd9))  - (goliatone)
- Menu reconcile helper ([cdf0e1a](https://github.com/goliatone/go-admin/commit/cdf0e1a6db54afbdc4d283a354cd2321d394b8f5))  - (goliatone)
- Translations dashboard updates ([9daaee5](https://github.com/goliatone/go-admin/commit/9daaee5436e717482332c2f2a5695f559a5d55d3))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update tests ([1b6b5c2](https://github.com/goliatone/go-admin/commit/1b6b5c20b2b50617983f9040133cd9accfb231ce))  - (goliatone)
- Update deps ([fdc8915](https://github.com/goliatone/go-admin/commit/fdc891504347ce887aa7108ee4a51228ab3eb6d9))  - (goliatone)
- Update examples ([d894599](https://github.com/goliatone/go-admin/commit/d894599a746ecc1aefe7a1b5e5fa30ec2962a8a0))  - (goliatone)
- Update docs ([d46d807](https://github.com/goliatone/go-admin/commit/d46d807b8c9e6857dc682a63f0293a7333202ec7))  - (goliatone)
- Update linter setup ([67d212a](https://github.com/goliatone/go-admin/commit/67d212a27e61f22cbb1c01cd3b3f29c7df0855ab))  - (goliatone)
- Update readme ([79f37e1](https://github.com/goliatone/go-admin/commit/79f37e183d17399c0c5fe2deebec5b4f37ac17b8))  - (goliatone)

# [0.82.1](https://github.com/goliatone/go-admin/compare/v0.82.0...v0.82.1) - (2026-06-01)


New patch release: v0.82.1

## <!-- 13 -->📦 Bumps

- Bump version: v0.82.1 ([9efbf05](https://github.com/goliatone/go-admin/commit/9efbf055e7552126ee505346ff3c652426685666))  - (goliatone)

## <!-- 16 -->➕ Add

- Translation bulk filter selection ([6ef542b](https://github.com/goliatone/go-admin/commit/6ef542b8a9c871b9621df98fd87f4d3370696bac))  - (goliatone)
- Translation dashboard ([63cc5be](https://github.com/goliatone/go-admin/commit/63cc5be70310a961951667557185292b4a7f189f))  - (goliatone)
- Translation assigment repository and translation queue ([59c2fc6](https://github.com/goliatone/go-admin/commit/59c2fc69e303353b0e61874985c767e1e0bd77c8))  - (goliatone)
- Translation assigment filters and endpoints ([1b05713](https://github.com/goliatone/go-admin/commit/1b05713dcacc87bd7854573e6c8654c22ee56f0d))  - (goliatone)
- Sso tempalte ([62243da](https://github.com/goliatone/go-admin/commit/62243da9dd3c4b42011ad1dbd0c176bc585505f3))  - (goliatone)
- Bul snapshot for translations ([6bbe65e](https://github.com/goliatone/go-admin/commit/6bbe65ec6043c5e3d2c13398c79d906e2f4a0ea8))  - (goliatone)
- Updated translation dashbaord ([2a08111](https://github.com/goliatone/go-admin/commit/2a08111a87c4c6a14f36517935aa8213bffe2fb8))  - (goliatone)
- Sso templates ([822b8e3](https://github.com/goliatone/go-admin/commit/822b8e3b68803ef77542527072e88bc3ef9a3f4c))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update docs ([63a1f18](https://github.com/goliatone/go-admin/commit/63a1f18fe6532a5242c9086210663c8272c1dd4b))  - (goliatone)
- Update tests ([796bc0b](https://github.com/goliatone/go-admin/commit/796bc0b0b1e51078cb11f569db8fa1c20eada86a))  - (goliatone)
- Update tasks ([942161d](https://github.com/goliatone/go-admin/commit/942161d5603cad8cfff75af483989778728bcc15))  - (goliatone)
- Update deps ([2c305b1](https://github.com/goliatone/go-admin/commit/2c305b1683e20235317326eb9c62ec589c40251f))  - (goliatone)

# [0.82.0](https://github.com/goliatone/go-admin/compare/v0.81.1...v0.82.0) - (2026-05-31)


New minor release: v0.82.0

## <!-- 1 -->🐛 Bug Fixes

- Content lookup ([bf0a830](https://github.com/goliatone/go-admin/commit/bf0a830777d8c9a8a193e3a9ca21b378ede91025))  - (goliatone)
- Translation loading perf ([1150951](https://github.com/goliatone/go-admin/commit/115095124b6bd2def6b5d30e3a45112ad011288c))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.82.0 ([87b3498](https://github.com/goliatone/go-admin/commit/87b3498d62178d1ab45829b133a0721375958cdd))  - (goliatone)

## <!-- 16 -->➕ Add

- Resolve menu with options ([0a3d1fd](https://github.com/goliatone/go-admin/commit/0a3d1fd64facad39ea4ab3c3e03b529bd72749e4))  - (goliatone)
- Navigation menu item permissions ([4b764c3](https://github.com/goliatone/go-admin/commit/4b764c32216a079304e086df960332cc8e17affd))  - (goliatone)
- Translation exchange config ([965182c](https://github.com/goliatone/go-admin/commit/965182c8ed7bb07b04e7c0dbfb55e0d725232102))  - (goliatone)
- Translation exchange configuration ([446a71a](https://github.com/goliatone/go-admin/commit/446a71a439a3e4a35311b14c90fc3d67d395e1e9))  - (goliatone)
- Translation exchange ui config and validation ([ab081da](https://github.com/goliatone/go-admin/commit/ab081da8220709d5c2918b2627ddcef82dcdf354))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update tests ([4b39d93](https://github.com/goliatone/go-admin/commit/4b39d93effd22bf863d6a29a4e056e2b068f68b4))  - (goliatone)
- Update docs ([1f8d982](https://github.com/goliatone/go-admin/commit/1f8d9826dc1551d433fe4c45d7ff873149377d1c))  - (goliatone)
- Update examples ([afd299f](https://github.com/goliatone/go-admin/commit/afd299f8bf56794edbe788eb31721b80f0b828d7))  - (goliatone)

# [0.81.1](https://github.com/goliatone/go-admin/compare/v0.81.0...v0.81.1) - (2026-05-30)


New patch release: v0.81.1

## <!-- 1 -->🐛 Bug Fixes

- Code quality ([cb9da96](https://github.com/goliatone/go-admin/commit/cb9da9636ef8b66e9081d1917376ee0a41dd40b1))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.81.1 ([de790a3](https://github.com/goliatone/go-admin/commit/de790a397a4cd24025408e87c0a50855f30d8fe4))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.81.0 ([5bb6fb8](https://github.com/goliatone/go-admin/commit/5bb6fb8d632ae41b409d86ba8d23dedd171ba613))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update tasks ([3f57caf](https://github.com/goliatone/go-admin/commit/3f57cafc82cf5cfe4b921e9b7297bbd21758fabc))  - (goliatone)
- Udpate tests ([daa820c](https://github.com/goliatone/go-admin/commit/daa820c871fe495fe0da5bf76d322e3e49ebf7b4))  - (goliatone)

# [0.81.0](https://github.com/goliatone/go-admin/compare/v0.80.0...v0.81.0) - (2026-05-30)


New minor release: v0.81.0

## <!-- 13 -->📦 Bumps

- Bump version: v0.81.0 ([2057141](https://github.com/goliatone/go-admin/commit/2057141bffb32a9687dec39937d88fb721ef1110))  - (goliatone)

## <!-- 16 -->➕ Add

- Site loading performance improvements ([d87431c](https://github.com/goliatone/go-admin/commit/d87431c6faf094e0ed5f797ff99e66eccc36c391))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.80.0 ([5d574d3](https://github.com/goliatone/go-admin/commit/5d574d38edcd89c3576665f261cb7a52b7573961))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Udpate tests ([a4d4055](https://github.com/goliatone/go-admin/commit/a4d4055dee67ec4f48287ea79e9834ba0dde7e3f))  - (goliatone)

# [0.80.0](https://github.com/goliatone/go-admin/compare/v0.79.1...v0.80.0) - (2026-05-29)


New minor release: v0.80.0

## <!-- 1 -->🐛 Bug Fixes

- Translation dashboard ux ([58beb68](https://github.com/goliatone/go-admin/commit/58beb68d46ca48a2c9619f90213f63bf79569a88))  - (goliatone)
- Translation queue ([7298e28](https://github.com/goliatone/go-admin/commit/7298e282d5a30cc0a59a9de49eed041ae1bbdcbc))  - (goliatone)
- Code quality ([bc45b3b](https://github.com/goliatone/go-admin/commit/bc45b3b0a97d08ff962c5db5be3642639c12d85e))  - (goliatone)
- Translation assignment repo performance ([2353199](https://github.com/goliatone/go-admin/commit/2353199e3ed3920e89de9d93ae2a4cbe109c9900))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.80.0 ([e9e2901](https://github.com/goliatone/go-admin/commit/e9e29017e47a4a8adb950a43744f454754dd3659))  - (goliatone)

## <!-- 16 -->➕ Add

- Translation dashboard and queue updates ([de1526c](https://github.com/goliatone/go-admin/commit/de1526c5a6b47967df21daa693178503c19e0d88))  - (goliatone)
- Translation performance fixes ([c6cde27](https://github.com/goliatone/go-admin/commit/c6cde27566214ccc3937963609b828fb3ae98cb5))  - (goliatone)
- Translation editor memory ([728e0b2](https://github.com/goliatone/go-admin/commit/728e0b2d399a9dc7d5348c003249038029c7101e))  - (goliatone)
- Translation dashboard updates ([5cb9067](https://github.com/goliatone/go-admin/commit/5cb9067196641a2ea97ac6896cd979a039a5db4e))  - (goliatone)
- Translation assignment objects for dashboard ([5e8da45](https://github.com/goliatone/go-admin/commit/5e8da450eceedc9d3ad31403f516a1302a82c7ac))  - (goliatone)
- Bulk translation bindings ([546e064](https://github.com/goliatone/go-admin/commit/546e0646eb19fc185ff6ba760b42e727eea18d17))  - (goliatone)
- Translation family sync ([e3df8d3](https://github.com/goliatone/go-admin/commit/e3df8d330b1ce78dd1f36ec6dee440ffe50d7465))  - (goliatone)
- Source locale as translation requirement ([153f3d3](https://github.com/goliatone/go-admin/commit/153f3d380b6f95fda3b7a30a09f365bf5082f150))  - (goliatone)
- Family blocker service ([61b3d5d](https://github.com/goliatone/go-admin/commit/61b3d5d5efb712f3b476664db447fc8427428c4c))  - (goliatone)
- Improvements for translation UX dashboard ([853f958](https://github.com/goliatone/go-admin/commit/853f958137806d73fc9e907a903d673866873355))  - (goliatone)
- Translation performance indexes ([8d143d4](https://github.com/goliatone/go-admin/commit/8d143d40aea3dc43a8b19cd6640d55f8734bcb10))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.79.1 ([460d278](https://github.com/goliatone/go-admin/commit/460d278b1c1d7ae129bcc39455e81370b4666e51))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Code quality ([4581f4c](https://github.com/goliatone/go-admin/commit/4581f4c8b521c1268326128b9c5bfb713cf6a9d8))  - (goliatone)
- Update gitignore ([67f232e](https://github.com/goliatone/go-admin/commit/67f232efee4453413cc023b667e87f5139f26978))  - (goliatone)
- Udpate tests ([2bf0557](https://github.com/goliatone/go-admin/commit/2bf055771e9858131e3f10557b25522a67aaed5d))  - (goliatone)
- Update tests ([6e82d74](https://github.com/goliatone/go-admin/commit/6e82d74326b2ad4df06c9c106799a16f31f8fab6))  - (goliatone)
- Update docs ([e53ce68](https://github.com/goliatone/go-admin/commit/e53ce689080a20fba733ec89d15ab81d93799a9e))  - (goliatone)

# [0.79.1](https://github.com/goliatone/go-admin/compare/v0.79.0...v0.79.1) - (2026-05-29)


New patch release: v0.79.1

## <!-- 13 -->📦 Bumps

- Bump version: v0.79.1 ([f5024bd](https://github.com/goliatone/go-admin/commit/f5024bd3bdea85735334930892f3c9f5fd1f6190))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.79.0 ([284fc1c](https://github.com/goliatone/go-admin/commit/284fc1c32b4864265844d31db699cc46a5b8087b))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update deps ([9fdc216](https://github.com/goliatone/go-admin/commit/9fdc216a7be2cd5bedfae9a8058d0c3a31c16179))  - (goliatone)

# [0.79.0](https://github.com/goliatone/go-admin/compare/v0.78.0...v0.79.0) - (2026-05-29)


New minor release: v0.79.0

## <!-- 1 -->🐛 Bug Fixes

- Error handler ([4ab31b5](https://github.com/goliatone/go-admin/commit/4ab31b550ade75ef9c7e254f3a053e3c64fcc40c))  - (goliatone)
- Code quality ([4755790](https://github.com/goliatone/go-admin/commit/4755790679634439ed82431e5b89f569888b87d5))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.79.0 ([25fdeb4](https://github.com/goliatone/go-admin/commit/25fdeb4cdacdfdc829ea73c368f2185c157dd523))  - (goliatone)

## <!-- 16 -->➕ Add

- Feature flag module include descriptions ([a141d83](https://github.com/goliatone/go-admin/commit/a141d8363cb9e60a6e57a6418e951d41fc263e90))  - (goliatone)
- Permissions const ([8f6e083](https://github.com/goliatone/go-admin/commit/8f6e083c58cdc6668d38801788b5c0090eaa4fe3))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.78.0 ([75d0649](https://github.com/goliatone/go-admin/commit/75d0649fc175bf99341ec338457b47ce1ece9e44))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update tests ([7fbdf6f](https://github.com/goliatone/go-admin/commit/7fbdf6f4ef79a259ca26c03edbc0dafb7fc74367))  - (goliatone)

# [0.78.0](https://github.com/goliatone/go-admin/compare/v0.77.2...v0.78.0) - (2026-05-26)


New minor release: v0.78.0

## <!-- 1 -->🐛 Bug Fixes

- Code quality ([81019a3](https://github.com/goliatone/go-admin/commit/81019a3063ca328193781359e544d7e6cbce8208))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.78.0 ([52eaf12](https://github.com/goliatone/go-admin/commit/52eaf12f0267fa98dd5d1a8a8b00f7b8fcf999e9))  - (goliatone)

## <!-- 16 -->➕ Add

- Migrations for variants ([2276315](https://github.com/goliatone/go-admin/commit/2276315891656ceec41fa12619e987a038abc0c3))  - (goliatone)
- Variant id to translation ([be1705f](https://github.com/goliatone/go-admin/commit/be1705f3a2c4bb2296c1d61be18df3f6b57dd6fa))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.77.2 ([f8c3298](https://github.com/goliatone/go-admin/commit/f8c32981eb510a2550122f99364479fee2c4e0c5))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update tests ([60942be](https://github.com/goliatone/go-admin/commit/60942be09975ba50af36fecd08e0e6ad0a8f251d))  - (goliatone)

# [0.77.2](https://github.com/goliatone/go-admin/compare/v0.77.1...v0.77.2) - (2026-05-26)


New patch release: v0.77.2

## <!-- 1 -->🐛 Bug Fixes

- Translation family store ([7f52998](https://github.com/goliatone/go-admin/commit/7f52998f10352680eed41be0dfc6025938afc464))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.77.2 ([2c34a51](https://github.com/goliatone/go-admin/commit/2c34a51f5977a9f3c87116daa9e6b9c81288f4aa))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.77.1 ([3681cef](https://github.com/goliatone/go-admin/commit/3681cef6c70a6c4f99521946f30e24cf214dac0f))  - (goliatone)

# [0.77.1](https://github.com/goliatone/go-admin/compare/v0.77.0...v0.77.1) - (2026-05-26)


New patch release: v0.77.1

## <!-- 1 -->🐛 Bug Fixes

- Go-cms metadata ([5756f21](https://github.com/goliatone/go-admin/commit/5756f21ee7ac03ac5ef70d8df1843d3f7c2a31e5))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.77.1 ([0948a8a](https://github.com/goliatone/go-admin/commit/0948a8af7adb684f8189570609b46ec4289b0752))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.77.0 ([79915ff](https://github.com/goliatone/go-admin/commit/79915ffd795a7ab7f65d3fae0e357ecc2d187070))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update deps ([1228982](https://github.com/goliatone/go-admin/commit/12289824d1ab3c60900f3220202169df27b48334))  - (goliatone)
- Update examples ([074abdd](https://github.com/goliatone/go-admin/commit/074abddc2c5753140ea1fa0f7b48de4bcbe9cdfb))  - (goliatone)
- Update tests ([4de58a3](https://github.com/goliatone/go-admin/commit/4de58a3d964ca70669e4433f5835ad2e2bbc82fa))  - (goliatone)

# [0.77.0](https://github.com/goliatone/go-admin/compare/v0.76.2...v0.77.0) - (2026-05-26)


New minor release: v0.77.0

## <!-- 1 -->🐛 Bug Fixes

- Cms adaper get family id from meta ([df10093](https://github.com/goliatone/go-admin/commit/df100932d953579b78c73a44bc48efa7e2ec7dce))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.77.0 ([9e455ff](https://github.com/goliatone/go-admin/commit/9e455ff702b4639c8f450faf931e936504b5211c))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.76.2 ([815b6fe](https://github.com/goliatone/go-admin/commit/815b6fef1f2d03a944a6c83eb9fc511558c88fd7))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update deps ([79acbc9](https://github.com/goliatone/go-admin/commit/79acbc9a2a8f5981f26352e23dc371ea1387b9cc))  - (goliatone)

# [0.76.2](https://github.com/goliatone/go-admin/compare/v0.76.1...v0.76.2) - (2026-05-26)


New patch release: v0.76.2

## <!-- 1 -->🐛 Bug Fixes

- Translation family setup ([4af9b9d](https://github.com/goliatone/go-admin/commit/4af9b9d0a3c760f71c533a0a45358b9039c06190))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.76.2 ([41b86cd](https://github.com/goliatone/go-admin/commit/41b86cdaf3432253e27c6deb965801219757848a))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.76.1 ([bccaf7f](https://github.com/goliatone/go-admin/commit/bccaf7fca118cb88da5e217087a63030275048c4))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update docs ([2098e19](https://github.com/goliatone/go-admin/commit/2098e192667c74cae7119b6ec05025570bd6d3b2))  - (goliatone)

# [0.76.1](https://github.com/goliatone/go-admin/compare/v0.76.0...v0.76.1) - (2026-05-26)


New patch release: v0.76.1

## <!-- 1 -->🐛 Bug Fixes

- Translation family setup ([3ad5625](https://github.com/goliatone/go-admin/commit/3ad56257461e22f8866f16727ee9a0f287b5d5ce))  - (goliatone)
- Redirect on auth failure ([02fca3f](https://github.com/goliatone/go-admin/commit/02fca3fea9a8d4c65c6749228f1c65a734bdd1d0))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.76.1 ([84516f2](https://github.com/goliatone/go-admin/commit/84516f28c4681c1becfe391b44d100ee1bd9c6fb))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.76.0 ([565f6fb](https://github.com/goliatone/go-admin/commit/565f6fb7c58c622f900f681ee4a4275900b9d9d9))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update examples ([0a3ca31](https://github.com/goliatone/go-admin/commit/0a3ca31cca56360d577bef07d51606219a0048a0))  - (goliatone)
- Update tests ([611bc76](https://github.com/goliatone/go-admin/commit/611bc766e8e9835a00e9883d7de3790fb18c3c02))  - (goliatone)

# [0.76.0](https://github.com/goliatone/go-admin/compare/v0.75.1...v0.76.0) - (2026-05-26)


New minor release: v0.76.0

## <!-- 1 -->🐛 Bug Fixes

- Check for nil logout auth ([7426b54](https://github.com/goliatone/go-admin/commit/7426b54850691025c532bee8df486a8d6d77f5f4))  - (goliatone)
- CSRF logout issue ([ec19466](https://github.com/goliatone/go-admin/commit/ec1946678cce7423442f488f975d213e080c5c38))  - (goliatone)
- Debug transport route registration ([410935c](https://github.com/goliatone/go-admin/commit/410935c7d40c3c2018786a9bcde0d4d02b55b692))  - (goliatone)
- Translation family binding ([05309ee](https://github.com/goliatone/go-admin/commit/05309ee7b1e1ddfb5a20803ecee0beafc44739d7))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.76.0 ([10a0e04](https://github.com/goliatone/go-admin/commit/10a0e040a2bd0361ece44a8be59465d52bea0007))  - (goliatone)

## <!-- 16 -->➕ Add

- Translation family bindings ([ba61271](https://github.com/goliatone/go-admin/commit/ba6127118e7adbfb54c3658a76895a3b29d2008c))  - (goliatone)
- Translation family sync rpc ([4ee6e0b](https://github.com/goliatone/go-admin/commit/4ee6e0bb4409dafe012593d5ea7b4ff3feb4bf95))  - (goliatone)
- Sync recovery syncable prop ([50da043](https://github.com/goliatone/go-admin/commit/50da0437e45ddb1ceaf0d4f3e72e7818044857b1))  - (goliatone)
- Translation permission include admin.translation.sync ([76478e0](https://github.com/goliatone/go-admin/commit/76478e0d6d7ce4d998b788677bc080089a5de1a1))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.75.1 ([c172122](https://github.com/goliatone/go-admin/commit/c1721225179f0626821cbb83459a79e2a3536604))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update tests ([da0868b](https://github.com/goliatone/go-admin/commit/da0868b87074e3dbd0ea00f478a08a0cc5b2b6b5))  - (goliatone)
- Code quality ([60bde92](https://github.com/goliatone/go-admin/commit/60bde92582abd1903e5b5e3b506ce38ee1f18279))  - (goliatone)
- Update examples ([b692d96](https://github.com/goliatone/go-admin/commit/b692d961818c08df9355e4b123991d5a326c34fe))  - (goliatone)

# [0.75.1](https://github.com/goliatone/go-admin/compare/v0.75.0...v0.75.1) - (2026-05-25)


New patch release: v0.75.1

## <!-- 1 -->🐛 Bug Fixes

- Save preferences for debug panels ([9b260b9](https://github.com/goliatone/go-admin/commit/9b260b9c70853cc6a9477538df17037db3db92b9))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.75.1 ([7352fd6](https://github.com/goliatone/go-admin/commit/7352fd6950cc9e4c127d91f2f4c29cfd3213f8f9))  - (goliatone)

## <!-- 16 -->➕ Add

- Save debug module user preferences ([a029d78](https://github.com/goliatone/go-admin/commit/a029d78e5dd2c95778e082d3f03c81abbf4a81c6))  - (goliatone)
- Icons for debug panels ([23ba162](https://github.com/goliatone/go-admin/commit/23ba1628685f8f68c726f9dd396e408657e74fe4))  - (goliatone)
- Make tabs in debug panel sortable ([ff271cd](https://github.com/goliatone/go-admin/commit/ff271cd9cc2bf624edcb3ff07fbb07f9fb215709))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.75.0 ([ce940a9](https://github.com/goliatone/go-admin/commit/ce940a98bb8e1c43f35eb99315f4df24d8bffd66))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update docs ([fb47f2e](https://github.com/goliatone/go-admin/commit/fb47f2e5e3e400d3ae2407a2da941483e0e6c091))  - (goliatone)
- Update tests ([2207c8d](https://github.com/goliatone/go-admin/commit/2207c8dff8beeb0baf7736898a65dc4eb649478f))  - (goliatone)

# [0.75.0](https://github.com/goliatone/go-admin/compare/v0.74.0...v0.75.0) - (2026-05-25)


New minor release: v0.75.0

## <!-- 1 -->🐛 Bug Fixes

- Code quality ([e6f8664](https://github.com/goliatone/go-admin/commit/e6f86644f9254b12a15c03f73d8bee5402187e55))  - (goliatone)
- Worfklow runtime migrations ([56260d9](https://github.com/goliatone/go-admin/commit/56260d9fce99a011611e3c5c31a30a3ddd9fc4cc))  - (goliatone)
- Migration translation set ([5199eec](https://github.com/goliatone/go-admin/commit/5199eec45588078c224ade61706cdd39143c2031))  - (goliatone)
- Content capabilities use contst ([f6e9ca5](https://github.com/goliatone/go-admin/commit/f6e9ca56f45e5da28a5d4faf77382be1f6230d5e))  - (goliatone)
- Migration setup ([b06201e](https://github.com/goliatone/go-admin/commit/b06201ed4442ddac4d7c17abe61b508af7c25f4f))  - (goliatone)
- Dynamic panel factory ([da990a6](https://github.com/goliatone/go-admin/commit/da990a625185113fe12a7202e2447e597b9ea976))  - (goliatone)
- Centralize route miss clean up ([2dbfffa](https://github.com/goliatone/go-admin/commit/2dbfffa11a09eecce770cf2b48983a3fc62bf8da))  - (goliatone)
- Fiber route error handler ([eedb4a2](https://github.com/goliatone/go-admin/commit/eedb4a23d797bc080478d6f30dd7df7398dd6a99))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.75.0 ([b551c81](https://github.com/goliatone/go-admin/commit/b551c81b364f27b5fbf4ad0e61c083f6c35434f5))  - (goliatone)

## <!-- 16 -->➕ Add

- Expose content capabilities ([da9b8b8](https://github.com/goliatone/go-admin/commit/da9b8b8623f9f12a4ed13e9b0ac98d452880955e))  - (goliatone)
- Migrations for exchange and flow admin ([695674c](https://github.com/goliatone/go-admin/commit/695674cca8e269c93abb6784aac89778109f4142))  - (goliatone)

## <!-- 2 -->🚜 Refactor

- Capabilit strings remove multi spellings ([faf6fdc](https://github.com/goliatone/go-admin/commit/faf6fdc1d07a5cd493beffbe49a5904da3fddedb))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.74.0 ([7779e98](https://github.com/goliatone/go-admin/commit/7779e9808c6857a6b5a5f82448b335c43430d912))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Code quality ([852ea90](https://github.com/goliatone/go-admin/commit/852ea906b5e3feb60c8159627e08a31e972fc62c))  - (goliatone)
- Update tests ([0fe83ff](https://github.com/goliatone/go-admin/commit/0fe83ff5d022f491d2e31647818c7e2092a6d511))  - (goliatone)

# [0.74.0](https://github.com/goliatone/go-admin/compare/v0.73.1...v0.74.0) - (2026-05-25)


New minor release: v0.74.0

## <!-- 1 -->🐛 Bug Fixes

- Toolbar scroller tabs ([31ccce3](https://github.com/goliatone/go-admin/commit/31ccce3c06e5c014119b59d44256c2e09dd14a26))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.74.0 ([f6fac31](https://github.com/goliatone/go-admin/commit/f6fac314d01b12b0b7045e32f1b42de8e6a8bd8f))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.73.1 ([562a603](https://github.com/goliatone/go-admin/commit/562a6036da327391b88a87f876c59e4c24040ece))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update readme ([f829b61](https://github.com/goliatone/go-admin/commit/f829b6193d5d033da4a0778078533e77f050086f))  - (goliatone)
- Update docs ([3ff65ba](https://github.com/goliatone/go-admin/commit/3ff65bab8cc6b341b50d10b7e0897fb594212f97))  - (goliatone)
- Update deps ([27f6ee9](https://github.com/goliatone/go-admin/commit/27f6ee9bd30900195e0b3e2d134badb77c275857))  - (goliatone)

# [0.73.1](https://github.com/goliatone/go-admin/compare/v0.73.0...v0.73.1) - (2026-05-23)


New patch release: v0.73.1

## <!-- 13 -->📦 Bumps

- Bump version: v0.73.1 ([a55de15](https://github.com/goliatone/go-admin/commit/a55de15ff3f291baa49fb97126d3b74291bd6899))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.73.0 ([caffe25](https://github.com/goliatone/go-admin/commit/caffe25dce8c13066663e494e34f75534a4c1b18))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update deps ([8a54827](https://github.com/goliatone/go-admin/commit/8a54827f097d7d094f99bc018bb6daba6c75dabc))  - (goliatone)

# [0.73.0](https://github.com/goliatone/go-admin/compare/v0.72.1...v0.73.0) - (2026-05-23)


New minor release: v0.73.0

## <!-- 13 -->📦 Bumps

- Bump version: v0.73.0 ([390ae5b](https://github.com/goliatone/go-admin/commit/390ae5b946d3d46211cd600e4ba6b388f3f9af95))  - (goliatone)

## <!-- 16 -->➕ Add

- Error handle stacks relative to app ([aa58939](https://github.com/goliatone/go-admin/commit/aa5893978f54a6065b819c51152dc1c32f7228a7))  - (goliatone)
- Content entry routes errors ([eb98c78](https://github.com/goliatone/go-admin/commit/eb98c7868561b9335f03bb7fff1e1c0b02e47c3d))  - (goliatone)
- Route errors boot ([46fc16d](https://github.com/goliatone/go-admin/commit/46fc16de76c5e5819e8916bcafb5194b68538340))  - (goliatone)
- Quickstart doctor checks for user scope ([03d1b6f](https://github.com/goliatone/go-admin/commit/03d1b6f464f8ad4863a64718de092795400fd492))  - (goliatone)
- User scope management helper ([328edf0](https://github.com/goliatone/go-admin/commit/328edf0777d1e64cdc1ea917c6e9d7ae8d75c615))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.72.1 ([f321699](https://github.com/goliatone/go-admin/commit/f321699e6314e17564353db90b6b44b41c5454ba))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update tests ([ad97c3a](https://github.com/goliatone/go-admin/commit/ad97c3a2d050c22d605d08c2004e1df5cbf9df52))  - (goliatone)
- Udpate tests ([079a7ec](https://github.com/goliatone/go-admin/commit/079a7ece98f09576e652a5563bcb949cad2542e0))  - (goliatone)
- Update docs ([00ff4ce](https://github.com/goliatone/go-admin/commit/00ff4ceff5434d743851cd584a0d01a216db27c3))  - (goliatone)
- Update gitignore ([bfd0572](https://github.com/goliatone/go-admin/commit/bfd05721b918b0fcaf2dad11c90d7f50d53e71c4))  - (goliatone)
- Update examples ([006cf48](https://github.com/goliatone/go-admin/commit/006cf4867f397e35c1b5d3305a09009fa3d0c38c))  - (goliatone)

# [0.72.1](https://github.com/goliatone/go-admin/compare/v0.72.0...v0.72.1) - (2026-05-15)


New patch release: v0.72.1

## <!-- 1 -->🐛 Bug Fixes

- Icon sizing ([58a44a4](https://github.com/goliatone/go-admin/commit/58a44a48998e440c606d02cdca01e88d143833c1))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.72.1 ([d23987f](https://github.com/goliatone/go-admin/commit/d23987f18f9ef62d31bd154d9b3b5b34ffe124d5))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.72.0 ([fe38a18](https://github.com/goliatone/go-admin/commit/fe38a183d537a73cf49cc62f5ce45ac382ff979f))  - (goliatone)

# [0.72.0](https://github.com/goliatone/go-admin/compare/v0.71.0...v0.72.0) - (2026-05-15)


New minor release: v0.72.0

## <!-- 13 -->📦 Bumps

- Bump version: v0.72.0 ([f58b468](https://github.com/goliatone/go-admin/commit/f58b468b5d66c16eddd2ff7cbef34c4c0694f79c))  - (goliatone)

## <!-- 16 -->➕ Add

- Updated dashboard widget ([f690221](https://github.com/goliatone/go-admin/commit/f6902210c635c9dd750d1d2b7864ff2bdfb2dbf4))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.71.0 ([c789e7f](https://github.com/goliatone/go-admin/commit/c789e7f9523c743d5690038136afe30054349a89))  - (goliatone)

# [0.71.0](https://github.com/goliatone/go-admin/compare/v0.70.0...v0.71.0) - (2026-05-15)


New minor release: v0.71.0

## <!-- 13 -->📦 Bumps

- Bump version: v0.71.0 ([a25ec06](https://github.com/goliatone/go-admin/commit/a25ec0687f52c015762f4e9e75d54151a86e0f67))  - (goliatone)

## <!-- 16 -->➕ Add

- Better debug panel UI ([d7bb6e7](https://github.com/goliatone/go-admin/commit/d7bb6e79662a07eb606bb4751b30b71a2c151fb7))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.70.0 ([9b318c3](https://github.com/goliatone/go-admin/commit/9b318c3f3faa9076cac564690e367a503271f4b1))  - (goliatone)

# [0.70.0](https://github.com/goliatone/go-admin/compare/v0.69.0...v0.70.0) - (2026-05-15)


New minor release: v0.70.0

## <!-- 1 -->🐛 Bug Fixes

- Expose marker meta ([1fa84d7](https://github.com/goliatone/go-admin/commit/1fa84d76e8eb251674ccbddcbc76d4f421277bbe))  - (goliatone)
- Toolbar fallback, action result masking, version management ([6584990](https://github.com/goliatone/go-admin/commit/658499074b0762ebf5bd5ccb4389e894e6d9d303))  - (goliatone)
- Debug panel payload clone ([f92d888](https://github.com/goliatone/go-admin/commit/f92d888e74befe141ae34c095b78783fb00074d6))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.70.0 ([99820c1](https://github.com/goliatone/go-admin/commit/99820c1a92836f97e41010ca20b319708ab6a107))  - (goliatone)

## <!-- 16 -->➕ Add

- Mask url key params ([baad1ec](https://github.com/goliatone/go-admin/commit/baad1ec9760b4d9b6f7890e54aa4c1be0562aba2))  - (goliatone)
- Debug collector state tracking ([b13ea3e](https://github.com/goliatone/go-admin/commit/b13ea3e35051c74867ab8c2a2666d13527aa9f2e))  - (goliatone)
- Debug panels keep state ([ce23058](https://github.com/goliatone/go-admin/commit/ce23058295e42de78fff72826891c921aabc2d06))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.69.0 ([7a8607c](https://github.com/goliatone/go-admin/commit/7a8607ce5a61e9ac8ca81a7d62b620e49b92ff98))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update tests ([aeb531d](https://github.com/goliatone/go-admin/commit/aeb531dd22ea978c356ce3ea97c45c640e01f954))  - (goliatone)

# [0.69.0](https://github.com/goliatone/go-admin/compare/v0.68.0...v0.69.0) - (2026-05-15)


New minor release: v0.69.0

## <!-- 1 -->🐛 Bug Fixes

- Code quality ([9d9392f](https://github.com/goliatone/go-admin/commit/9d9392f267ca6efcbfdf15806720e6761c4ab8ed))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.69.0 ([26e88f2](https://github.com/goliatone/go-admin/commit/26e88f2a9bb5ec82b3f92dbfaf354b5a14a0373d))  - (goliatone)

## <!-- 16 -->➕ Add

- Cache render panels ([c86b4bf](https://github.com/goliatone/go-admin/commit/c86b4bf6d7cc2a20a2406204428fb8db3323d1fb))  - (goliatone)
- Debug panel assets ([ee4735d](https://github.com/goliatone/go-admin/commit/ee4735d4f78b0b857700c389867d901c780ec9a4))  - (goliatone)
- Debug panel registry ([8654985](https://github.com/goliatone/go-admin/commit/86549858698c119de39f48937cff17aac80be027))  - (goliatone)
- Expose panel actions endpoint ([237f9e6](https://github.com/goliatone/go-admin/commit/237f9e61abd60793c7b816dfe6697f8b50d8321c))  - (goliatone)
- Debug collection and panel registry update ([22d8188](https://github.com/goliatone/go-admin/commit/22d8188e466fcbc6855927793a45d703bd030fb6))  - (goliatone)
- Site render cache management ([4d5329d](https://github.com/goliatone/go-admin/commit/4d5329de2d6f6d0b12e5490334deb890627db9aa))  - (goliatone)
- Expose debug panel ui ([010638e](https://github.com/goliatone/go-admin/commit/010638efa0e420b9452c2328b47f9752a8c395a6))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.68.0 ([b853235](https://github.com/goliatone/go-admin/commit/b8532352b5ef83fa60cccfea09bdca9f02059960))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update tests ([bbdfdb0](https://github.com/goliatone/go-admin/commit/bbdfdb0c6ac2df62f6075840b6166555df174b48))  - (goliatone)
- Update docs ([731ffae](https://github.com/goliatone/go-admin/commit/731ffae7a76cc87ac0dc1e8e48b540f66465653a))  - (goliatone)
- Update deps ([d44b842](https://github.com/goliatone/go-admin/commit/d44b84246864265879e35a61cd07092e0ecc1563))  - (goliatone)

# [0.68.0](https://github.com/goliatone/go-admin/compare/v0.67.0...v0.68.0) - (2026-05-15)


New minor release: v0.68.0

## <!-- 13 -->📦 Bumps

- Bump version: v0.68.0 ([5e383ce](https://github.com/goliatone/go-admin/commit/5e383ce3137b678240b35a09c3ef04bc2b22cab5))  - (goliatone)

## <!-- 16 -->➕ Add

- Cache render panel ([59b9f07](https://github.com/goliatone/go-admin/commit/59b9f075d924fa20586d5075608d866c98ff0a1f))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.67.0 ([d51390b](https://github.com/goliatone/go-admin/commit/d51390bcace430ae89db41c0c317e7a651566f6b))  - (goliatone)

# [0.67.0](https://github.com/goliatone/go-admin/compare/v0.66.0...v0.67.0) - (2026-05-14)


New minor release: v0.67.0

## <!-- 13 -->📦 Bumps

- Bump version: v0.67.0 ([8dba948](https://github.com/goliatone/go-admin/commit/8dba94828cf56d9104b5f039f51655a94e49710c))  - (goliatone)

## <!-- 16 -->➕ Add

- Per runtime SWR revalidation, and fixed other issues ([1e9b7ba](https://github.com/goliatone/go-admin/commit/1e9b7baa499ec9999f19a32ab0f698f0b892614a))  - (goliatone)
- Implement TTL and SWR for cache ([d1a96a1](https://github.com/goliatone/go-admin/commit/d1a96a15caf51fc5376180527003254390a15d79))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.66.0 ([586114a](https://github.com/goliatone/go-admin/commit/586114af1bf6cf0868cdc0bfa191194bfeb20536))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update readme ([b48081f](https://github.com/goliatone/go-admin/commit/b48081f6e4c041e3cf5d6e7cda95ac79174897f8))  - (goliatone)

# [0.66.0](https://github.com/goliatone/go-admin/compare/v0.65.2...v0.66.0) - (2026-05-14)


New minor release: v0.66.0

## <!-- 1 -->🐛 Bug Fixes

- Code quality ([b16249a](https://github.com/goliatone/go-admin/commit/b16249a972a53231e8c6a011cb4717f9c5bbfd90))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.66.0 ([67cc52a](https://github.com/goliatone/go-admin/commit/67cc52abe62d8905a0f0b90105d1cfe5af17be66))  - (goliatone)

## <!-- 16 -->➕ Add

- Updated cache to use go-router primitives ([fda27ac](https://github.com/goliatone/go-admin/commit/fda27aca56db6e5d7866630f6038acef033c7585))  - (goliatone)
- Render cache implementation ([71659fd](https://github.com/goliatone/go-admin/commit/71659fdae26e56b35993224e55da50c8198734f2))  - (goliatone)
- Delivery runtime flow with state ([5ce3128](https://github.com/goliatone/go-admin/commit/5ce3128a47e247e5633a9d01c387e64bea3f8bc4))  - (goliatone)
- Site context cookie mutation ([ad3ebbb](https://github.com/goliatone/go-admin/commit/ad3ebbb5d6b8e7334668d7ab2af67f30fa689038))  - (goliatone)
- Authenticate request from context ([27a1211](https://github.com/goliatone/go-admin/commit/27a121120d86d0ea8d02074249954d562c27cd8b))  - (goliatone)
- Site render cache ([063beb8](https://github.com/goliatone/go-admin/commit/063beb8cbfad167f4ebcf0cba5a90db1dcde5a68))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.65.2 ([f256240](https://github.com/goliatone/go-admin/commit/f256240a47b286ce88a3111c4317a2a47341daa2))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update docs ([f69bd42](https://github.com/goliatone/go-admin/commit/f69bd422c6f4364e555ac9d96706461d6493304e))  - (goliatone)
- Update tests ([0cadb8f](https://github.com/goliatone/go-admin/commit/0cadb8ff6c36681de961a29b049528a0d72f1080))  - (goliatone)
- Code quality ([7e9d4c3](https://github.com/goliatone/go-admin/commit/7e9d4c313c2c38bde33f03e3c116757040161d82))  - (goliatone)
- Update deps ([abd2b3b](https://github.com/goliatone/go-admin/commit/abd2b3b69791baa1889c7deb7f205b6e789abff1))  - (goliatone)
- Update readme ([707735f](https://github.com/goliatone/go-admin/commit/707735fbfba0f5f99adb8f2fa87208ecaef27c0e))  - (goliatone)

# [0.65.2](https://github.com/goliatone/go-admin/compare/v0.65.1...v0.65.2) - (2026-05-13)


New patch release: v0.65.2

## <!-- 13 -->📦 Bumps

- Bump version: v0.65.2 ([8b2ed2d](https://github.com/goliatone/go-admin/commit/8b2ed2d13bf9f4269986b604d2a6d5980017b8e6))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.65.1 ([cced1fb](https://github.com/goliatone/go-admin/commit/cced1fb8f223a564ae8e0910a4dd91dd3553d15f))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update readme ([beef980](https://github.com/goliatone/go-admin/commit/beef980eddfd90cb0355117eb1141b9c7f5a5d4b))  - (goliatone)
- Update deps ([cd78bbf](https://github.com/goliatone/go-admin/commit/cd78bbfacde04445cfc952ba96643d5ba19dbcc2))  - (goliatone)

# [0.65.1](https://github.com/goliatone/go-admin/compare/v0.65.0...v0.65.1) - (2026-05-13)


New patch release: v0.65.1

## <!-- 13 -->📦 Bumps

- Bump version: v0.65.1 ([e1adc5b](https://github.com/goliatone/go-admin/commit/e1adc5bb24d97554d9186c6abe15ec845ac9581d))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.65.0 ([84788e0](https://github.com/goliatone/go-admin/commit/84788e058e52a8806d171e34c4e490233471e651))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update deps ([014b0cd](https://github.com/goliatone/go-admin/commit/014b0cd29573d0cd65889cbdfa72ceb0ebd810be))  - (goliatone)

# [0.65.0](https://github.com/goliatone/go-admin/compare/v0.64.0...v0.65.0) - (2026-05-13)


New minor release: v0.65.0

## <!-- 13 -->📦 Bumps

- Bump version: v0.65.0 ([bdcb7b3](https://github.com/goliatone/go-admin/commit/bdcb7b3685e0baab03c80f1f9f37fb1f3215ef38))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.64.0 ([9604519](https://github.com/goliatone/go-admin/commit/9604519df643a5fe8e96c01c27aa8deb285f8871))  - (goliatone)

# [0.64.0](https://github.com/goliatone/go-admin/compare/v0.63.0...v0.64.0) - (2026-05-13)


New minor release: v0.64.0

## <!-- 1 -->🐛 Bug Fixes

- Module services use migration config ([d6fda09](https://github.com/goliatone/go-admin/commit/d6fda097dc509fe34a58f2008cca02d281b25b95))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.64.0 ([a49e2cb](https://github.com/goliatone/go-admin/commit/a49e2cbda289353ab02af9f0085522b0cce65901))  - (goliatone)

## <!-- 16 -->➕ Add

- Migration services ([27c30f2](https://github.com/goliatone/go-admin/commit/27c30f27a35046148f99b2f26365366d3c1cb35d))  - (goliatone)
- Source and order for services migration ([d6a58b2](https://github.com/goliatone/go-admin/commit/d6a58b26f1cc5d8bde614785d66681241407feaa))  - (goliatone)
- Services schema ([ffdcafb](https://github.com/goliatone/go-admin/commit/ffdcafb607114ddfc61d94a4903f3c5b2c21edde))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.63.0 ([fc26013](https://github.com/goliatone/go-admin/commit/fc26013d18c75d30f56636b8612c40681d9b79e9))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update tests ([1893011](https://github.com/goliatone/go-admin/commit/18930112316787560eff0ac518cf103f2e375762))  - (goliatone)
- Update examples ([6087204](https://github.com/goliatone/go-admin/commit/608720458d77b754f03a7291b67af2bbb2295eb0))  - (goliatone)
- Update docs ([3b3d2bc](https://github.com/goliatone/go-admin/commit/3b3d2bc7cff37a9ad910a049d349f646d4a564c8))  - (goliatone)
- Update tasks ([4d1dd47](https://github.com/goliatone/go-admin/commit/4d1dd478b80760b1d016c819905c92696d37812a))  - (goliatone)
- Code quality ([8641073](https://github.com/goliatone/go-admin/commit/864107337b9694a019c8d6f2d70af99eb0a99e6c))  - (goliatone)
- Update deps ([59f666a](https://github.com/goliatone/go-admin/commit/59f666ae2a82a170e0bd5c05da4d4f5b5d6cca1f))  - (goliatone)
- Update linter setup ([2509991](https://github.com/goliatone/go-admin/commit/25099915a91a5b6c294816b5333b22aa5b613df3))  - (goliatone)

# [0.63.0](https://github.com/goliatone/go-admin/compare/v0.62.0...v0.63.0) - (2026-05-12)


New minor release: v0.63.0

## <!-- 1 -->🐛 Bug Fixes

- Media poster handling ([8f1d79e](https://github.com/goliatone/go-admin/commit/8f1d79e7bcef458fdc50d3c8866a05204bafb1b2))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.63.0 ([ba443f7](https://github.com/goliatone/go-admin/commit/ba443f78f1bb2f3f5987862caaf565fd031592c3))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.62.0 ([4f97f00](https://github.com/goliatone/go-admin/commit/4f97f005050bbff7d5f78a4f6c2b05fca1263275))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update deps ([7e8ac90](https://github.com/goliatone/go-admin/commit/7e8ac905ee557043d3d98b12371d887e760af770))  - (goliatone)

# [0.62.0](https://github.com/goliatone/go-admin/compare/v0.61.0...v0.62.0) - (2026-05-08)


New minor release: v0.62.0

## <!-- 1 -->🐛 Bug Fixes

- Media delivery urls with options ([7eace4b](https://github.com/goliatone/go-admin/commit/7eace4b34d154c1c52c414f6e1ccaf0647cac75c))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.62.0 ([3483f7a](https://github.com/goliatone/go-admin/commit/3483f7a1428f92aa5e895d5c47903bc3c6615083))  - (goliatone)

## <!-- 16 -->➕ Add

- Media delivery implementation ([fb4cfc7](https://github.com/goliatone/go-admin/commit/fb4cfc7431e8a5912f9d5085a08e5f72c9ea158f))  - (goliatone)
- Media asset url management ([e65b8f2](https://github.com/goliatone/go-admin/commit/e65b8f202ae4994500d79414775d9db4de4417f0))  - (goliatone)
- Media module handle exposing media assets ([4a230c7](https://github.com/goliatone/go-admin/commit/4a230c7703ed4ae7a7eecb6cc60aaf487aec4fec))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.61.0 ([58fe1ba](https://github.com/goliatone/go-admin/commit/58fe1ba876a524fbef80abe7ae8438d8c114076c))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Code quality ([ed9ad79](https://github.com/goliatone/go-admin/commit/ed9ad7960af2e22b98c98f902b921f4973e2bdaf))  - (goliatone)
- Update docs ([40673ed](https://github.com/goliatone/go-admin/commit/40673edae54d75a82094dfadfbd701e8ccd1e819))  - (goliatone)
- Update tests ([128569d](https://github.com/goliatone/go-admin/commit/128569d289bc8ba078ed4597420b1404ddde192a))  - (goliatone)

# [0.61.0](https://github.com/goliatone/go-admin/compare/v0.60.0...v0.61.0) - (2026-05-06)


New minor release: v0.61.0

## <!-- 1 -->🐛 Bug Fixes

- Media preview setup ([89814c5](https://github.com/goliatone/go-admin/commit/89814c562e7bfb0048419f7e9947874c8fd9b64f))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.61.0 ([27fb108](https://github.com/goliatone/go-admin/commit/27fb108702c3380bbe8ca54d104bc074cac4e9f2))  - (goliatone)

## <!-- 16 -->➕ Add

- Media library configuration ([f4c1229](https://github.com/goliatone/go-admin/commit/f4c12292dab57e9c0032a04d964ecde6e74c617a))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.60.0 ([5e7eaea](https://github.com/goliatone/go-admin/commit/5e7eaeab138527f6dea8974df192e9c5b8f7b3bd))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update examples ([5f40ec2](https://github.com/goliatone/go-admin/commit/5f40ec29533b96b6ec6a9d6a6bf88aa537a39ea7))  - (goliatone)
- Update changelog ([1931e76](https://github.com/goliatone/go-admin/commit/1931e76b61c5ba97488b0a187c84ac217c1fad2d))  - (goliatone)
- Update docs ([7503b7b](https://github.com/goliatone/go-admin/commit/7503b7bdea03adbbf9a245f56a66647713fb5115))  - (goliatone)
- Update tests ([156c831](https://github.com/goliatone/go-admin/commit/156c831c16c245b96767510798e4d7b33beff50e))  - (goliatone)

# [0.60.0](https://github.com/goliatone/go-admin/compare/v0.59.0...v0.60.0) - (2026-05-04)


New minor release: v0.60.0

## <!-- 1 -->🐛 Bug Fixes

- Media package controls ([579153b](https://github.com/goliatone/go-admin/commit/579153b1663fc6467c44a8ed41fc7402912eda94))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.60.0 ([5b4b01a](https://github.com/goliatone/go-admin/commit/5b4b01a8fcd2134965f44ba7d22afa8fca441867))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.59.0 ([f837805](https://github.com/goliatone/go-admin/commit/f837805ba11bdb9c3b681d24304d6c863069447c))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update deps ([95fe89d](https://github.com/goliatone/go-admin/commit/95fe89d30a7d883c2f80eac00f78bf87a17fb229))  - (goliatone)

# [0.59.0](https://github.com/goliatone/go-admin/compare/v0.58.0...v0.59.0) - (2026-05-03)


New minor release: v0.59.0

## <!-- 13 -->📦 Bumps

- Bump version: v0.59.0 ([d4c4664](https://github.com/goliatone/go-admin/commit/d4c4664b3991f3792df9e4ed7852332e97c7338f))  - (goliatone)

## <!-- 16 -->➕ Add

- Quickstart content ([288d222](https://github.com/goliatone/go-admin/commit/288d222d9501b585ceb21ad08eef359177f43530))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.58.0 ([b93d7e6](https://github.com/goliatone/go-admin/commit/b93d7e6a3ab0754df1c93d13cbd3d93894d1114e))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update deps ([c71561f](https://github.com/goliatone/go-admin/commit/c71561fc9b01d1b62de7145d3977c3d5611ef5d9))  - (goliatone)
- Update tests ([fc3605f](https://github.com/goliatone/go-admin/commit/fc3605fb6a6d281d8d2c191ffa1eeb40d3d316ed))  - (goliatone)

# [0.58.0](https://github.com/goliatone/go-admin/compare/v0.57.0...v0.58.0) - (2026-04-24)


New minor release: v0.58.0

## <!-- 13 -->📦 Bumps

- Bump version: v0.58.0 ([864288f](https://github.com/goliatone/go-admin/commit/864288f3b8238a3d7f1cf445f1a6dd1e5cc50abf))  - (goliatone)

## <!-- 16 -->➕ Add

- Protected app setup ([37f4e89](https://github.com/goliatone/go-admin/commit/37f4e89a9a7f9f7cc97560114d21883a083ea6a3))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.57.0 ([a470001](https://github.com/goliatone/go-admin/commit/a4700016a8d6773fe360c86c7ab8be06ffbe0175))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update docs ([412c439](https://github.com/goliatone/go-admin/commit/412c4395b2f7678f6ac9da1b732a397c8ab7c423))  - (goliatone)
- Update examples ([ac94ad6](https://github.com/goliatone/go-admin/commit/ac94ad6cafe9a232871f761b12bb3cb2032b44f6))  - (goliatone)
- Update test ([1b9e3c2](https://github.com/goliatone/go-admin/commit/1b9e3c28557acfafe072a266c6fe46caf1f77c87))  - (goliatone)
- Code quality ([7201b8f](https://github.com/goliatone/go-admin/commit/7201b8f2d703130a497fd063977076ccb20fe021))  - (goliatone)

# [0.57.0](https://github.com/goliatone/go-admin/compare/v0.56.0...v0.57.0) - (2026-04-23)


New minor release: v0.57.0

## <!-- 13 -->📦 Bumps

- Bump version: v0.57.0 ([f084de1](https://github.com/goliatone/go-admin/commit/f084de172d445dfdf6a9f6c9ccc73916617e44fe))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.56.0 ([57d760a](https://github.com/goliatone/go-admin/commit/57d760a0de7771496aa39b5a5a46eabf4b5e8421))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update examples ([4551a71](https://github.com/goliatone/go-admin/commit/4551a71003b0cace60cfd9a598c0de25a2ef9488))  - (goliatone)

# [0.56.0](https://github.com/goliatone/go-admin/compare/v0.55.0...v0.56.0) - (2026-04-23)


New minor release: v0.56.0

## <!-- 13 -->📦 Bumps

- Bump version: v0.56.0 ([502d96b](https://github.com/goliatone/go-admin/commit/502d96b7bf45241472063f7d1434d1476db38ced))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.55.0 ([3b0dcc1](https://github.com/goliatone/go-admin/commit/3b0dcc1afb16b6737de6e2d2e120d6edac54597f))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Code quality ([55552b2](https://github.com/goliatone/go-admin/commit/55552b29a57d4fb061b06a410d5ce5860e275996))  - (goliatone)
- Update examples ([89e129e](https://github.com/goliatone/go-admin/commit/89e129eaab7d2f7a28757145e17ab944d8feba8b))  - (goliatone)
- Update deps ([e2e531b](https://github.com/goliatone/go-admin/commit/e2e531b6eb892d88ce8de4a3be603f2c2c967a3d))  - (goliatone)

# [0.55.0](https://github.com/goliatone/go-admin/compare/v0.54.0...v0.55.0) - (2026-04-23)


New minor release: v0.55.0

## <!-- 13 -->📦 Bumps

- Bump version: v0.55.0 ([d17d006](https://github.com/goliatone/go-admin/commit/d17d00692485bc27a6db92db2857f41402ca1a79))  - (goliatone)

## <!-- 16 -->➕ Add

- Temporary password gate ([2dca902](https://github.com/goliatone/go-admin/commit/2dca9027c7956385d6b4fe33b4b496db9071e5bb))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.54.0 ([b494328](https://github.com/goliatone/go-admin/commit/b494328a54dd3f7078ea17e7b7a18f40775c4581))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update deps ([1e8c4b5](https://github.com/goliatone/go-admin/commit/1e8c4b516ba18f78c420056d9bfafee0ce10b751))  - (goliatone)
- Update tasks ([ff6842c](https://github.com/goliatone/go-admin/commit/ff6842ce0484fc34ad876f2782e489557e9f51fb))  - (goliatone)
- Update readme ([50483a9](https://github.com/goliatone/go-admin/commit/50483a933fd4ef362bb236e3061460dd7be01b77))  - (goliatone)
- Update test ([4b94ea9](https://github.com/goliatone/go-admin/commit/4b94ea9c3e8258ce9ae3f43d996fb5aceb10b11c))  - (goliatone)

# [0.54.0](https://github.com/goliatone/go-admin/compare/v0.53.1...v0.54.0) - (2026-04-22)


New minor release: v0.54.0

## <!-- 1 -->🐛 Bug Fixes

- Grid client handling of fetch and columns ([5b00b41](https://github.com/goliatone/go-admin/commit/5b00b4177365d388aeb4dc84d5046fa04b4835ec))  - (goliatone)
- Check for empty options ([90caed1](https://github.com/goliatone/go-admin/commit/90caed12e1d8b6e46fbb445b4b4a0d37aa677b65))  - (goliatone)
- Add render_datagrid_shell to list base so datagrid shell renders ([5a6463b](https://github.com/goliatone/go-admin/commit/5a6463bc0ef672e9704654e8cb1c588ef8a17d05))  - (goliatone)
- Datagrid fetch spam ([494cef3](https://github.com/goliatone/go-admin/commit/494cef31d2be65c6a1d1bda3591227c4f4924326))  - (goliatone)
- Locale variant list contract ([f8a9cd0](https://github.com/goliatone/go-admin/commit/f8a9cd0a88edd1c793de3c286c1fada3522e66b0))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.54.0 ([5e46cd9](https://github.com/goliatone/go-admin/commit/5e46cd9d2bc608d26322238cefacb9c2b01990b2))  - (goliatone)

## <!-- 16 -->➕ Add

- Content list type id ([63f79d4](https://github.com/goliatone/go-admin/commit/63f79d49b74a295cefc5cffdc6bc3d83155de99b))  - (goliatone)
- Content type id to list options ([15e4c11](https://github.com/goliatone/go-admin/commit/15e4c1121aa53f2236129f812a89065a5f63c959))  - (goliatone)
- Content list prefix option ([7bc7a64](https://github.com/goliatone/go-admin/commit/7bc7a6491301b436e253eb8700fa3c8b4c4cf2b3))  - (goliatone)
- Cms block definition channel ([0e5ecfa](https://github.com/goliatone/go-admin/commit/0e5ecfae8af33e2dce4da04cc9ad986de63adb26))  - (goliatone)
- Stub helpers for resolvers ([3c62456](https://github.com/goliatone/go-admin/commit/3c62456fed0c4707385a96307fca15d3fa9064c5))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.53.1 ([e2e4c15](https://github.com/goliatone/go-admin/commit/e2e4c15f807cfcb216621f6a2df2d10bc704f35c))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update test ([3f1e99f](https://github.com/goliatone/go-admin/commit/3f1e99f03edbd81d3fbb4d369fa1745b4c7b118b))  - (goliatone)
- Code quality ([fac8c49](https://github.com/goliatone/go-admin/commit/fac8c4905780b272d9054e0dd287e3fd7d50d625))  - (goliatone)
- Update examples ([1a6db99](https://github.com/goliatone/go-admin/commit/1a6db99b8d6e8878020cf81c6d9b205aa7523272))  - (goliatone)

# [0.53.1](https://github.com/goliatone/go-admin/compare/v0.53.0...v0.53.1) - (2026-04-22)


New patch release: v0.53.1

## <!-- 1 -->🐛 Bug Fixes

- Db query hook treat sql no rows as a warning ([142278a](https://github.com/goliatone/go-admin/commit/142278ac91e37c6c1c7017069acdf39f8475913b))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.53.1 ([9c0478d](https://github.com/goliatone/go-admin/commit/9c0478d2131ddab5521943ba1d4797dac5ba2d14))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.53.0 ([721c9fc](https://github.com/goliatone/go-admin/commit/721c9fcd4213a01adc3bce34fb9027ece93d5b54))  - (goliatone)

# [0.53.0](https://github.com/goliatone/go-admin/compare/v0.52.3...v0.53.0) - (2026-04-22)


New minor release: v0.53.0

## <!-- 13 -->📦 Bumps

- Bump version: v0.53.0 ([7ded838](https://github.com/goliatone/go-admin/commit/7ded838759179956bdbc78b4d662d48add333823))  - (goliatone)

## <!-- 16 -->➕ Add

- Media picker component ([55b034c](https://github.com/goliatone/go-admin/commit/55b034c2927ccd2f4dec2df6acab7e9be0eace25))  - (goliatone)
- Media picker hint management ([c823ee5](https://github.com/goliatone/go-admin/commit/c823ee555cc855cf2a8c0cc763f20a50a7d999c5))  - (goliatone)
- Media schema hints ([7e390b1](https://github.com/goliatone/go-admin/commit/7e390b18f880fe58a738724bb59b4752aa5d3f02))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.52.3 ([ea57062](https://github.com/goliatone/go-admin/commit/ea570628b23abf742d61170e91943f75a75660d5))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update examples ([59a7fee](https://github.com/goliatone/go-admin/commit/59a7fee22a4b4da1bcd3d8f937a97cb7a1032d99))  - (goliatone)
- Update test ([53b39f1](https://github.com/goliatone/go-admin/commit/53b39f175599f5c2b1ecec3f94ba5698df02cc68))  - (goliatone)

# [0.52.3](https://github.com/goliatone/go-admin/compare/v0.52.2...v0.52.3) - (2026-04-18)


New patch release: v0.52.3

## <!-- 13 -->📦 Bumps

- Bump version: v0.52.3 ([cb4ea61](https://github.com/goliatone/go-admin/commit/cb4ea612ff998f06d8837cf08ca55327819d14ef))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.52.2 ([62d5afb](https://github.com/goliatone/go-admin/commit/62d5afb3b5d10288fe7949988a50f0245d95a705))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update deps ([37bcd6f](https://github.com/goliatone/go-admin/commit/37bcd6f365f448fee6ce026012b4faa2dc45c797))  - (goliatone)

# [0.52.2](https://github.com/goliatone/go-admin/compare/v0.52.1...v0.52.2) - (2026-04-18)


New patch release: v0.52.2

## <!-- 13 -->📦 Bumps

- Bump version: v0.52.2 ([0abbc2e](https://github.com/goliatone/go-admin/commit/0abbc2e52c3c7d4cfda7d642d74d87ef221c108f))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.52.1 ([c0f2f53](https://github.com/goliatone/go-admin/commit/c0f2f53ae50e04f14a42346db6308b6d568900a2))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update deps ([0a07a95](https://github.com/goliatone/go-admin/commit/0a07a9575d53d9411cf7ded583d2453a03a6911f))  - (goliatone)

# [0.52.1](https://github.com/goliatone/go-admin/compare/v0.52.0...v0.52.1) - (2026-04-17)


New patch release: v0.52.1

## <!-- 13 -->📦 Bumps

- Bump version: v0.52.1 ([3699b00](https://github.com/goliatone/go-admin/commit/3699b0023facb10e24f3b610a7361107646a25a5))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.52.0 ([a9dc9d4](https://github.com/goliatone/go-admin/commit/a9dc9d483a6a84049e9f671d0c1f3719394e7e2d))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update deps ([6083046](https://github.com/goliatone/go-admin/commit/60830461034daa120e602a3025551f2b8c865234))  - (goliatone)

# [0.52.0](https://github.com/goliatone/go-admin/compare/v0.51.0...v0.52.0) - (2026-04-17)


New minor release: v0.52.0

## <!-- 1 -->🐛 Bug Fixes

- Theme assets and assets include config values ([8136fcc](https://github.com/goliatone/go-admin/commit/8136fcc672b7816f5f1aac86471e6f162a6a9050))  - (goliatone)
- Auth resolved assets ([9206cd4](https://github.com/goliatone/go-admin/commit/9206cd43152018f6ba63ab1342b93233e6bb5f14))  - (goliatone)
- Handle empty assets in theme ([59830fd](https://github.com/goliatone/go-admin/commit/59830fdda7aa90ff30e89204e3d05adc766a4c91))  - (goliatone)
- Code quality ([f21942d](https://github.com/goliatone/go-admin/commit/f21942d6a4d6679834ddcdd67bdc2c75769288a8))  - (goliatone)
- Address media module and code quality ([71dcbd0](https://github.com/goliatone/go-admin/commit/71dcbd023c4089525c20fc4b4fe64e6ebc871c6c))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.52.0 ([abc0013](https://github.com/goliatone/go-admin/commit/abc00137009d6696715db84aa2c190f06c944e08))  - (goliatone)

## <!-- 16 -->➕ Add

- Fallback locale to widget ([9ee0e29](https://github.com/goliatone/go-admin/commit/9ee0e29da8f3cbb8b6065eb2dfcbf02708b12247))  - (goliatone)
- Widget locale support ([f637622](https://github.com/goliatone/go-admin/commit/f637622b7cca23d404605a48d9fc54eb192132bc))  - (goliatone)
- Admin localize public menu ([83d2ac7](https://github.com/goliatone/go-admin/commit/83d2ac7d4ed2409ad07008d67114358bbcdc7a81))  - (goliatone)
- Go search exposed; ([bca8225](https://github.com/goliatone/go-admin/commit/bca8225b6a461e38753ba319b168c8afcbb9d78a))  - (goliatone)
- Search bundle facade ([c24d5d9](https://github.com/goliatone/go-admin/commit/c24d5d925dd30b3ba62a8d23c993825e2cf916d1))  - (goliatone)
- Navigation projection translation ([70b87e2](https://github.com/goliatone/go-admin/commit/70b87e211686532e477d26f08b6c10048b4cbc25))  - (goliatone)
- Template translate function ([59f3c3c](https://github.com/goliatone/go-admin/commit/59f3c3c6bc7654acd9b505067292b568d6e15f40))  - (goliatone)
- View translator helper ([a08aa80](https://github.com/goliatone/go-admin/commit/a08aa806ac1a7d014972e3e6f7e224529dec9461))  - (goliatone)
- Template translation helpers ([b28da47](https://github.com/goliatone/go-admin/commit/b28da477d6879cb06c85518a4392d9e920e869ef))  - (goliatone)
- Menu localization handler ([73599d0](https://github.com/goliatone/go-admin/commit/73599d0b69138168af4cb1c066b01601af55a65c))  - (goliatone)
- Side theme hardening ([74b4c45](https://github.com/goliatone/go-admin/commit/74b4c4516a777fb9fca84a9737de6ef207fa7dd5))  - (goliatone)
- Theme selector tokens for sidebar ([59d27aa](https://github.com/goliatone/go-admin/commit/59d27aaaa5af94642528e9f1c1ed5250602903b9))  - (goliatone)
- Theme assets URL handler ([321df3d](https://github.com/goliatone/go-admin/commit/321df3d8d0a40dffa6b95ff2798e83d9315ea4b1))  - (goliatone)
- Media runtime assets ([52d6bc0](https://github.com/goliatone/go-admin/commit/52d6bc045dc7a093bcd2af94f87dabe750c864f9))  - (goliatone)

## <!-- 22 -->🚧 WIP

- Linting for code quality ([d7f6248](https://github.com/goliatone/go-admin/commit/d7f6248fc6eeb2d2316822a2bfb33752dba13122))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.51.0 ([73ff56c](https://github.com/goliatone/go-admin/commit/73ff56c858b86dd20b26d5b70e9fbad84a5b2310))  - (goliatone)

## <!-- 30 -->📝 Other

- Merge default url kit routes ([9ef5e39](https://github.com/goliatone/go-admin/commit/9ef5e3984ca2022f076d40da96250409c63f922a))  - (goliatone)
- Remove LogoURL and FaviconURL ([d8a620c](https://github.com/goliatone/go-admin/commit/d8a620c6601c2d87883a93b9542ebc1167d8d683))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Udpate docs ([881eaed](https://github.com/goliatone/go-admin/commit/881eaedba0f3cb3da589beed9f5d14880e082016))  - (goliatone)
- Code quality ([c1225d6](https://github.com/goliatone/go-admin/commit/c1225d64fbc90e8f3c5ff3d9a05d4072b12b1a86))  - (goliatone)
- Update tests ([a9f81af](https://github.com/goliatone/go-admin/commit/a9f81afd46a97921d18b6aa484790cf7271bb2a7))  - (goliatone)
- Update deps ([c746110](https://github.com/goliatone/go-admin/commit/c746110e64ee9e7b9279a70f2e2cb20aa806f8ba))  - (goliatone)
- Udpate tests ([0c7b744](https://github.com/goliatone/go-admin/commit/0c7b7447a005be07c5a15b031320f9331a1b2074))  - (goliatone)
- Update docs ([7fbb8d1](https://github.com/goliatone/go-admin/commit/7fbb8d126e673ef1a87edce10101f2189c3ac1eb))  - (goliatone)
- Update examples ([39fd9be](https://github.com/goliatone/go-admin/commit/39fd9bebc55f7b490093c1f84501d70c82e36450))  - (goliatone)

# [0.51.0](https://github.com/goliatone/go-admin/compare/v0.50.0...v0.51.0) - (2026-04-15)


New minor release: v0.51.0

## <!-- 1 -->🐛 Bug Fixes

- Code issues ([7e64471](https://github.com/goliatone/go-admin/commit/7e6447160f9a4af180697c4fcd64212b4460a670))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.51.0 ([ce608b1](https://github.com/goliatone/go-admin/commit/ce608b114280c46e028414016bb1cd710ce8d1bf))  - (goliatone)

## <!-- 16 -->➕ Add

- Hot schema migration, activity integration for media ([66dc874](https://github.com/goliatone/go-admin/commit/66dc874196f38dfa8fa745c80952f7ec8ebf3854))  - (goliatone)
- Schema, picker, gallery productization ([f0b956b](https://github.com/goliatone/go-admin/commit/f0b956bec4ece91fb5a1369b50a7431b126eabf1))  - (goliatone)
- Media module config, auth, routing updates ([9f8e16a](https://github.com/goliatone/go-admin/commit/9f8e16ae959d0b688ca072d3ad469bc7d97820ed))  - (goliatone)
- Admin debug toolbar inject optoins ([8b79f8b](https://github.com/goliatone/go-admin/commit/8b79f8b86bb1ca6d590d32cef663752e91809b7f))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.50.0 ([b4486fc](https://github.com/goliatone/go-admin/commit/b4486fc7e73edbd70487d7b7ba009c0892c85308))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Fix code ([02bc7e0](https://github.com/goliatone/go-admin/commit/02bc7e0a71f4aa0f7e98296c96b9040a6db65258))  - (goliatone)
- Update deps ([8cee0e5](https://github.com/goliatone/go-admin/commit/8cee0e55d066f4a21c32b449d0bc9aab20ab34d4))  - (goliatone)
- Fix linting and quality of code issues ([f12ff62](https://github.com/goliatone/go-admin/commit/f12ff6209cdf3dd7d71109b5f46bfe3147c865a7))  - (goliatone)
- Update tests ([5f1d7e4](https://github.com/goliatone/go-admin/commit/5f1d7e49d913ebfe2c4ddb7eb691e61451282e7a))  - (goliatone)

# [0.50.0](https://github.com/goliatone/go-admin/compare/v0.49.0...v0.50.0) - (2026-04-15)


New minor release: v0.50.0

## <!-- 1 -->🐛 Bug Fixes

- Theme selector reuse registed selector ([d68a28c](https://github.com/goliatone/go-admin/commit/d68a28c18899fadc4447a5025f06521ae8e16375))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.50.0 ([7c1933f](https://github.com/goliatone/go-admin/commit/7c1933f931ccadffce12140a27e6c8684c94a310))  - (goliatone)

## <!-- 16 -->➕ Add

- Centralize asset management ([96320fd](https://github.com/goliatone/go-admin/commit/96320fd6987342a16d0cb9d1f81d2bb2f40c87bf))  - (goliatone)
- Overlay theme selections ([871eae9](https://github.com/goliatone/go-admin/commit/871eae9016349535111cdb87ca6849179a54165f))  - (goliatone)
- Support config token override ([1360b5e](https://github.com/goliatone/go-admin/commit/1360b5edc426c696fa158a9efa9a9a5795d2b353))  - (goliatone)
- Auth ui redirect customization ([2d91dd3](https://github.com/goliatone/go-admin/commit/2d91dd315ab8a9643909f1d64074207b10b7334a))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.49.0 ([21d0f65](https://github.com/goliatone/go-admin/commit/21d0f654319f39aa2f045df00e35f3574355f37f))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update tests ([7351f8e](https://github.com/goliatone/go-admin/commit/7351f8e015cc8a8284b09720c42de116edd8d968))  - (goliatone)

# [0.49.0](https://github.com/goliatone/go-admin/compare/v0.48.0...v0.49.0) - (2026-04-14)


New minor release: v0.49.0

## <!-- 1 -->🐛 Bug Fixes

- Static prefix config ([6903029](https://github.com/goliatone/go-admin/commit/69030296c0e11ac77ab10c328aecac194b4236bd))  - (goliatone)
- Websocket surface in host router ([299e214](https://github.com/goliatone/go-admin/commit/299e2140a28fe7a70c7244184c9c5d90b08d8d88))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.49.0 ([e952583](https://github.com/goliatone/go-admin/commit/e952583c37f9be69c34e4374ced724e5d23510f1))  - (goliatone)

## <!-- 16 -->➕ Add

- Site reserved prefixes ([4f68f86](https://github.com/goliatone/go-admin/commit/4f68f86e797fa093854e0b4b50cb63380c7ad681))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.48.0 ([46406a1](https://github.com/goliatone/go-admin/commit/46406a15a1ba6a9c01ffb52c3f9b4e563b7de9e6))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update examples ([a3f3ba8](https://github.com/goliatone/go-admin/commit/a3f3ba864a39ced120064738526f07e3418b9461))  - (goliatone)
- Update tests ([6760d85](https://github.com/goliatone/go-admin/commit/6760d853cafe1eea63dde6b692ee9dea85f2c9c4))  - (goliatone)

# [0.48.0](https://github.com/goliatone/go-admin/compare/v0.47.0...v0.48.0) - (2026-04-14)


New minor release: v0.48.0

## <!-- 1 -->🐛 Bug Fixes

- Websocket same origin validation ([8bafe8f](https://github.com/goliatone/go-admin/commit/8bafe8fe730f52ad754668a90bd976cc263757ca))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.48.0 ([5d69652](https://github.com/goliatone/go-admin/commit/5d696525e6438d683f5f4ec546f881e9c2896cda))  - (goliatone)

## <!-- 16 -->➕ Add

- Auth debug ws assets ([e82dd03](https://github.com/goliatone/go-admin/commit/e82dd03b59dfecacfce61272a556c7793b19530b))  - (goliatone)
- Site reserved prefixes ([489f991](https://github.com/goliatone/go-admin/commit/489f9919273e4f080ca83311e8ddde1f213f957a))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.47.0 ([0a57831](https://github.com/goliatone/go-admin/commit/0a578316cd7935c648554d937761c01bdbb675fc))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update tests ([90a5652](https://github.com/goliatone/go-admin/commit/90a5652627ed87d9332ac761734b63b396237878))  - (goliatone)
- Update deps ([9620e43](https://github.com/goliatone/go-admin/commit/9620e43e8c1ec8ffc539b78dba25006c40738139))  - (goliatone)

# [0.47.0](https://github.com/goliatone/go-admin/compare/v0.46.0...v0.47.0) - (2026-04-14)


New minor release: v0.47.0

## <!-- 1 -->🐛 Bug Fixes

- Content type builder to handle block library picker schema ([6ee2d34](https://github.com/goliatone/go-admin/commit/6ee2d345d4f8c6b4a73dec31dfeb53460a05b9b1))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.47.0 ([a1cc048](https://github.com/goliatone/go-admin/commit/a1cc048e7c884752f22b1c87ae384aaa803bf57b))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.46.0 ([fdf402c](https://github.com/goliatone/go-admin/commit/fdf402c76c4ac2361a9ab7f820ae9bbcc4df4f3c))  - (goliatone)

# [0.46.0](https://github.com/goliatone/go-admin/compare/v0.45.0...v0.46.0) - (2026-04-13)


New minor release: v0.46.0

## <!-- 1 -->🐛 Bug Fixes

- Cms adapter content read translation metadata ([1438163](https://github.com/goliatone/go-admin/commit/1438163a609625bf96bd21a76e5980489945ab1d))  - (goliatone)
- Resolve admin locale catalog ([a0afbca](https://github.com/goliatone/go-admin/commit/a0afbcaa08016d46ddc1b59ce810d27d694cfc81))  - (goliatone)
- Reset locale code ([48e496c](https://github.com/goliatone/go-admin/commit/48e496c4a5e030a4d5f8ebf04107c52c39c467a4))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.46.0 ([15ce670](https://github.com/goliatone/go-admin/commit/15ce67033782e0698d246104d5f1010be0853c13))  - (goliatone)

## <!-- 16 -->➕ Add

- Cms translation grouping ([d25bc0f](https://github.com/goliatone/go-admin/commit/d25bc0f1e9d14b6450867dbd28c6028d339b4d6e))  - (goliatone)
- Route key in translation metadata ([2c1fe1f](https://github.com/goliatone/go-admin/commit/2c1fe1f4141db0fe096927f9d39d65c8a3613600))  - (goliatone)
- Cms resolve content type ([b4f0eae](https://github.com/goliatone/go-admin/commit/b4f0eae209ebcde75e263340fb66731c7f02916a))  - (goliatone)
- Cms capability unwrap ([e75abba](https://github.com/goliatone/go-admin/commit/e75abbabb7d6b424bd8738d1ffefe328671a73a0))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.45.0 ([7494e61](https://github.com/goliatone/go-admin/commit/7494e6196d4a22e120b6249959eae1fae1a736b4))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update deps ([681d9e2](https://github.com/goliatone/go-admin/commit/681d9e23570d00e7febea7d2e27531f9678e26a3))  - (goliatone)
- Update tests ([6da05c2](https://github.com/goliatone/go-admin/commit/6da05c2ee0eb2f3f93ed6bb57bffe2e43b37d588))  - (goliatone)

# [0.45.0](https://github.com/goliatone/go-admin/compare/v0.44.0...v0.45.0) - (2026-04-12)


New minor release: v0.45.0

## <!-- 1 -->🐛 Bug Fixes

- Resolve list requested locale ([ce77646](https://github.com/goliatone/go-admin/commit/ce7764611a22d567f1652c633ec91a0f041f3128))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.45.0 ([63bb2f7](https://github.com/goliatone/go-admin/commit/63bb2f7a665cf3d8c47dd28661bc33f84ed51675))  - (goliatone)

## <!-- 16 -->➕ Add

- Locale filter in cms admin ([6ffc320](https://github.com/goliatone/go-admin/commit/6ffc320c5cade7700929675a72a4a73cebe9b656))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.44.0 ([c57a7f0](https://github.com/goliatone/go-admin/commit/c57a7f02531854126a90326017bceaabdaf6b87f))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update tests ([e50ec5d](https://github.com/goliatone/go-admin/commit/e50ec5dc579d49dd9e9278bdf64fd7cdd005c5d5))  - (goliatone)

# [0.44.0](https://github.com/goliatone/go-admin/compare/v0.43.0...v0.44.0) - (2026-04-12)


New minor release: v0.44.0

## <!-- 1 -->🐛 Bug Fixes

- Translation family from context ([f1a19d6](https://github.com/goliatone/go-admin/commit/f1a19d6b8e5eaac8049b7806c8219bbe8c74fca0))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.44.0 ([96da527](https://github.com/goliatone/go-admin/commit/96da5277e5a465acea039dc26bb5338f99d5824c))  - (goliatone)

## <!-- 16 -->➕ Add

- Translation context ([e54b748](https://github.com/goliatone/go-admin/commit/e54b7485d0098cf056ac0f11e7f26954f77c6579))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.43.0 ([f04c9e2](https://github.com/goliatone/go-admin/commit/f04c9e2d9fc75af3ed172169c8d175ba9e592313))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update docs ([b2cdfdc](https://github.com/goliatone/go-admin/commit/b2cdfdca1069b0e6f486af11a61541702c65962f))  - (goliatone)

# [0.43.0](https://github.com/goliatone/go-admin/compare/v0.42.0...v0.43.0) - (2026-04-12)


New minor release: v0.43.0

## <!-- 1 -->🐛 Bug Fixes

- Admin translation grouping ([3b4c1fc](https://github.com/goliatone/go-admin/commit/3b4c1fcbf1ebf60b7cefd9f1346d048842d86cd2))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.43.0 ([ba38e29](https://github.com/goliatone/go-admin/commit/ba38e299d141b68312db3f84c88033a3c29c6fd2))  - (goliatone)

## <!-- 16 -->➕ Add

- New go cms page reader ([a34294c](https://github.com/goliatone/go-admin/commit/a34294cc7f94c9d6ad37a4199f9d36722866bb7a))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.42.0 ([36c7987](https://github.com/goliatone/go-admin/commit/36c7987dadf65507583d919d41fdad8b7e029cf1))  - (goliatone)

# [0.42.0](https://github.com/goliatone/go-admin/compare/v0.41.0...v0.42.0) - (2026-04-12)


New minor release: v0.42.0

## <!-- 1 -->🐛 Bug Fixes

- Repo translation grouping ([5831ead](https://github.com/goliatone/go-admin/commit/5831eadd7423f05c0da94b8da20a35af2d096634))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.42.0 ([888989f](https://github.com/goliatone/go-admin/commit/888989fe84860c4d55ac2e4af3566228730e2ac5))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.41.0 ([f2f9770](https://github.com/goliatone/go-admin/commit/f2f97700c82bd3dbb9d8abeb9e88aa7ae53453bd))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Udpate tests ([9f0b804](https://github.com/goliatone/go-admin/commit/9f0b8047c60fff9782917878a4e20ec6879a5d3b))  - (goliatone)
- Update tests ([d0819b3](https://github.com/goliatone/go-admin/commit/d0819b3d2bbbf5576a1dc60b47783da316dbf931))  - (goliatone)

# [0.41.0](https://github.com/goliatone/go-admin/compare/v0.40.0...v0.41.0) - (2026-04-12)


New minor release: v0.41.0

## <!-- 13 -->📦 Bumps

- Bump version: v0.41.0 ([d10b757](https://github.com/goliatone/go-admin/commit/d10b757fd412384f898071bd414024892a1e8bb3))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.40.0 ([d5ca148](https://github.com/goliatone/go-admin/commit/d5ca148a7de54c076663ba83ad84a48c5301bd3f))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update deps ([83dff77](https://github.com/goliatone/go-admin/commit/83dff778723f2a84173cf098fba54a3f36f69618))  - (goliatone)

# [0.40.0](https://github.com/goliatone/go-admin/compare/v0.39.0...v0.40.0) - (2026-04-12)


New minor release: v0.40.0

## <!-- 1 -->🐛 Bug Fixes

- Config resolution flow ([75f1a57](https://github.com/goliatone/go-admin/commit/75f1a5734503f163d2f236525ecad2e35d5f10cd))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.40.0 ([7cf2499](https://github.com/goliatone/go-admin/commit/7cf2499a1222dc6f538bef0468148ac8d84efef0))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.39.0 ([4172925](https://github.com/goliatone/go-admin/commit/4172925966856ed5694d2c02276be5cd2e268724))  - (goliatone)

# [0.39.0](https://github.com/goliatone/go-admin/compare/v0.38.0...v0.39.0) - (2026-04-12)


New minor release: v0.39.0

## <!-- 1 -->🐛 Bug Fixes

- Locale switcher ([6c5c546](https://github.com/goliatone/go-admin/commit/6c5c54649e36d07f6ac24ac445c6ffe39a01c507))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.39.0 ([47ded3c](https://github.com/goliatone/go-admin/commit/47ded3c4a27e3a3da2a4dae77390efc5f64e36f4))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.38.0 ([ab33787](https://github.com/goliatone/go-admin/commit/ab3378766b48e6ffc3be51569110cd3eaf970791))  - (goliatone)

# [0.38.0](https://github.com/goliatone/go-admin/compare/v0.37.0...v0.38.0) - (2026-04-12)


New minor release: v0.38.0

## <!-- 13 -->📦 Bumps

- Bump version: v0.38.0 ([059939a](https://github.com/goliatone/go-admin/commit/059939a536d89c2d1ab5253584d9f1977d042d93))  - (goliatone)

## <!-- 16 -->➕ Add

- Canonical quickstart routes ([45a9f78](https://github.com/goliatone/go-admin/commit/45a9f78257ee72e403c9bc0429eef35f6052c2ec))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.37.0 ([b0dafb2](https://github.com/goliatone/go-admin/commit/b0dafb27ccf61aed83c87e9a798e5007cb128400))  - (goliatone)

# [0.37.0](https://github.com/goliatone/go-admin/compare/v0.36.0...v0.37.0) - (2026-04-12)


New minor release: v0.37.0

## <!-- 13 -->📦 Bumps

- Bump version: v0.37.0 ([413ed90](https://github.com/goliatone/go-admin/commit/413ed90a98709f769f8530bc5fdd5d0f20eb1cd2))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.36.0 ([bfd1111](https://github.com/goliatone/go-admin/commit/bfd1111255b2e647841ef2abaeda4970938d29e5))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Fix deps ([b4aea11](https://github.com/goliatone/go-admin/commit/b4aea11ed8e0d8902886d1c727d5a3acb8bc4509))  - (goliatone)

# [0.36.0](https://github.com/goliatone/go-admin/compare/v0.35.0...v0.36.0) - (2026-04-12)


New minor release: v0.36.0

## <!-- 1 -->🐛 Bug Fixes

- Cms lifecycle deadlock ([21ac274](https://github.com/goliatone/go-admin/commit/21ac27440ff33e4391b2b6c3e4d852094252f206))  - (goliatone)
- Data race ([463dd6d](https://github.com/goliatone/go-admin/commit/463dd6dcad3fbfedfa8bea406c40202bf035030f))  - (goliatone)
- Preserve all value sin cms content to cms page ([140304c](https://github.com/goliatone/go-admin/commit/140304c779718bd6c3b4b3c516d966f3ac0e3073))  - (goliatone)
- Remove phase from file names ([859a56c](https://github.com/goliatone/go-admin/commit/859a56cf245c467107df3493bc3c491a3c59edaf))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.36.0 ([7fe4219](https://github.com/goliatone/go-admin/commit/7fe421908462f1a3e362515aa481ad1652703d50))  - (goliatone)

## <!-- 16 -->➕ Add

- Registration panel cycle ([ccd1882](https://github.com/goliatone/go-admin/commit/ccd1882d70dbb54213fe163f6e8f3cf22a517913))  - (goliatone)
- Updated boot context ([b22cea1](https://github.com/goliatone/go-admin/commit/b22cea1c0e6dba0d1c1a49204007fdd9cef29de0))  - (goliatone)
- Panel registration flow ([846bb1c](https://github.com/goliatone/go-admin/commit/846bb1ca86378c951191f70abb38b89a0a7c579e))  - (goliatone)
- Page support routing key ([ee1e214](https://github.com/goliatone/go-admin/commit/ee1e214bd0925d2aedcdba8c99030eda1cdb0dac))  - (goliatone)
- Upsert panels ([b7fd48f](https://github.com/goliatone/go-admin/commit/b7fd48f8e9178a4c0508953ca85c662d07de4ba5))  - (goliatone)
- Unregister search adapter b key ([9dacc36](https://github.com/goliatone/go-admin/commit/9dacc361c551e17bd98a7757c7d2d15ff0840cf8))  - (goliatone)
- Normalize panel actions for schema ([82ef7cc](https://github.com/goliatone/go-admin/commit/82ef7cc46ed0cd518f1bbdd8862218d4a16875cf))  - (goliatone)
- Repository updates for routing and content ([25191d7](https://github.com/goliatone/go-admin/commit/25191d740ab091b57fbc8d62428c6fdb491e8877))  - (goliatone)
- Admin translation handling ([b99304e](https://github.com/goliatone/go-admin/commit/b99304eb3f07e693553331b06feff08627e9d062))  - (goliatone)
- Cms content wiring ([1b8a416](https://github.com/goliatone/go-admin/commit/1b8a416bcb7704f8362810ce60ae829ec260aa82))  - (goliatone)
- Theme update facace ([7320738](https://github.com/goliatone/go-admin/commit/7320738ecfda259f0af67a3b7fbf9edd72cf4b20))  - (goliatone)
- Key form support ([0551556](https://github.com/goliatone/go-admin/commit/0551556cd9048970151a440106a408cf956894f3))  - (goliatone)
- Locale path migration ([cba7d3e](https://github.com/goliatone/go-admin/commit/cba7d3eb2c574406c29506e492d8099f35fa31c7))  - (goliatone)
- Quickstart site registration handling ([5afc6b6](https://github.com/goliatone/go-admin/commit/5afc6b63eff4f0fd28c7f7c5512507e682c1aa75))  - (goliatone)
- Reconcile route/panel/content registration ([d434e08](https://github.com/goliatone/go-admin/commit/d434e08a91e18792e40a48fcb632bf4a7a263914))  - (goliatone)
- Dynamic cms lifecycle ([69df462](https://github.com/goliatone/go-admin/commit/69df462c3f63df59841fa3f7a9202affe4ff7a6f))  - (goliatone)
- Support routing groups ([5ee7971](https://github.com/goliatone/go-admin/commit/5ee79710b853e8da713359d85ec60ab62296e2b1))  - (goliatone)
- Support routing groups with sectioned error handling ([e9e09a0](https://github.com/goliatone/go-admin/commit/e9e09a006930708283b2193cc3255e7b6aa1d10c))  - (goliatone)
- New routing handling with different locales ([03469aa](https://github.com/goliatone/go-admin/commit/03469aae107c2ca96f4b720e490ae2e92dc9777d))  - (goliatone)
- Fiber owned 404 handler ([ee28a1a](https://github.com/goliatone/go-admin/commit/ee28a1afa089c7016eb1d22a7f5b1053d35098c2))  - (goliatone)
- Admin routing testdata ([aaf15c8](https://github.com/goliatone/go-admin/commit/aaf15c8541e1770a85287c427a1c9164f3de34c1))  - (goliatone)
- Quickstart host router ([6611bad](https://github.com/goliatone/go-admin/commit/6611bad9b6895b1d81936ca2379d90b821a67ebc))  - (goliatone)
- Route domain for quickstart ([1b85cef](https://github.com/goliatone/go-admin/commit/1b85cef87013f745479727df00e4e17d779d3ae3))  - (goliatone)
- Handle routing isolation per mount ([52f9f2e](https://github.com/goliatone/go-admin/commit/52f9f2e329c75f45067331d502b0dd9c2abf52cb))  - (goliatone)
- Templates setup ([b52386c](https://github.com/goliatone/go-admin/commit/b52386cb2e6a5e9c7ab82d601e8c8b1c651548f9))  - (goliatone)
- Site update theme support ([35cbf5e](https://github.com/goliatone/go-admin/commit/35cbf5ee282b96de23b7c5aac57bdf72d45d554e))  - (goliatone)
- Update tests ([c89c22d](https://github.com/goliatone/go-admin/commit/c89c22d2e4149b4dd231421a09732040ea760d0d))  - (goliatone)

## <!-- 2 -->🚜 Refactor

- Site navigation and localization handling ([970c220](https://github.com/goliatone/go-admin/commit/970c220499b9d28d149b2714228de008c7f3b851))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.35.0 ([1c46f65](https://github.com/goliatone/go-admin/commit/1c46f65b19784716be8d36aa2c96c80d2707a0e2))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Fix code ([f6a1a9b](https://github.com/goliatone/go-admin/commit/f6a1a9b35b9f98bd2f736d8ff2011796b46d7468))  - (goliatone)
- Update tests ([9df5bf2](https://github.com/goliatone/go-admin/commit/9df5bf27fd81438bfa6bb57500f6bba1fe11d7ce))  - (goliatone)
- Update examples ([942ebce](https://github.com/goliatone/go-admin/commit/942ebce469832a6776127c8ea7f2c4ee466ac1e1))  - (goliatone)
- Update docs ([41231dc](https://github.com/goliatone/go-admin/commit/41231dcd47fcd058df758fbc964787551c85457d))  - (goliatone)

# [0.35.0](https://github.com/goliatone/go-admin/compare/v0.34.0...v0.35.0) - (2026-04-08)


New minor release: v0.35.0

## <!-- 1 -->🐛 Bug Fixes

- Dashboard rendering widgets ([5b8e98d](https://github.com/goliatone/go-admin/commit/5b8e98ddef6c6737f69f8818fc622c216ca40868))  - (goliatone)
- Built asset include all libs ([944e195](https://github.com/goliatone/go-admin/commit/944e195d06d632c90a148bb2473274f0c1911f5a))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.35.0 ([a80ec78](https://github.com/goliatone/go-admin/commit/a80ec78e156ba1f9d633fbf605123bcf6780304c))  - (goliatone)

## <!-- 16 -->➕ Add

- Dashboard diagnostic definition ([33ce6a1](https://github.com/goliatone/go-admin/commit/33ce6a1aa065ecd0b9bb1ceb13427a644e19d888))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.34.0 ([5822206](https://github.com/goliatone/go-admin/commit/5822206607fb96ef13fdbee50e487cbd6b58910b))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update tests ([d2a90e3](https://github.com/goliatone/go-admin/commit/d2a90e395025d2c14ef88ee5a92cce3875baa935))  - (goliatone)

# [0.34.0](https://github.com/goliatone/go-admin/compare/v0.33.0...v0.34.0) - (2026-04-07)


New minor release: v0.34.0

## <!-- 13 -->📦 Bumps

- Bump version: v0.34.0 ([e647a9f](https://github.com/goliatone/go-admin/commit/e647a9ff6a1d5104990c0b768b4838b1312af323))  - (goliatone)

## <!-- 16 -->➕ Add

- Boot dash bindings ([40b7d0f](https://github.com/goliatone/go-admin/commit/40b7d0f1ebc800c16ca25c40349c7b837232d13d))  - (goliatone)
- Dashboard page helpers ([b2b19a0](https://github.com/goliatone/go-admin/commit/b2b19a0926f176fadf63d6e7fd9974ff773be4f7))  - (goliatone)

## <!-- 2 -->🚜 Refactor

- Dashboard rendering use new setup ([ca885a5](https://github.com/goliatone/go-admin/commit/ca885a59088ca1edd57c7a88d7e49c0b3d8a6151))  - (goliatone)
- Dashboard build up using typed structs ([e6b7dc4](https://github.com/goliatone/go-admin/commit/e6b7dc42b47fd147c4bf6c6dc2d790bd1b549006))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.33.0 ([295f95f](https://github.com/goliatone/go-admin/commit/295f95f7c39441aedea5b602f50aba9a93d9ce85))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update deps ([345beb9](https://github.com/goliatone/go-admin/commit/345beb9b91c870af0e936cc79de33b382db48d59))  - (goliatone)
- Update tests ([8691436](https://github.com/goliatone/go-admin/commit/86914369bf3618ae655953c3d85150819fa586b1))  - (goliatone)
- Update examples ([24c302c](https://github.com/goliatone/go-admin/commit/24c302c193708028555e094a7fc7699ed551e49a))  - (goliatone)

# [0.33.0](https://github.com/goliatone/go-admin/compare/v0.32.0...v0.33.0) - (2026-04-06)


New minor release: v0.33.0

## <!-- 1 -->🐛 Bug Fixes

- CSRF token handling for api calls from browser client ([7633772](https://github.com/goliatone/go-admin/commit/7633772e1b0068b0971c176b56189da7273394a6))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.33.0 ([0d66c8f](https://github.com/goliatone/go-admin/commit/0d66c8fadd64c66e7db4a9643160da23a448ebb0))  - (goliatone)

## <!-- 16 -->➕ Add

- Updated pacakge facace ([60b2b25](https://github.com/goliatone/go-admin/commit/60b2b25ae9dd05ba54768adee8fb384f2449b5e0))  - (goliatone)

## <!-- 2 -->🚜 Refactor

- Simplify code. fix: security issues ([05a679f](https://github.com/goliatone/go-admin/commit/05a679f4f550284ca1df0eb38595f67bf249096c))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.32.0 ([502df89](https://github.com/goliatone/go-admin/commit/502df8964cc350bacb33382552f71576a7200750))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Fix code ([18b78a9](https://github.com/goliatone/go-admin/commit/18b78a9b920e533f54849e54859869d24d94f633))  - (goliatone)
- Update CI setup ([8392bbc](https://github.com/goliatone/go-admin/commit/8392bbcd214d9d88e04ca983192097bfb1cb4bdf))  - (goliatone)
- Update docs ([56d3f23](https://github.com/goliatone/go-admin/commit/56d3f233e712df5b78f07f2cc46f426185340667))  - (goliatone)
- Update deps ([4b572f4](https://github.com/goliatone/go-admin/commit/4b572f48a611b775c004f9ed55618487e5a19da9))  - (goliatone)

# [0.32.0](https://github.com/goliatone/go-admin/compare/v0.31.0...v0.32.0) - (2026-04-01)


New minor release: v0.32.0

## <!-- 1 -->🐛 Bug Fixes

- Seed registration ([75371fd](https://github.com/goliatone/go-admin/commit/75371fd3f79a462c13461eab38a912ce3a6a0f9f))  - (goliatone)
- Error meta ([f67f83b](https://github.com/goliatone/go-admin/commit/f67f83b19296e05571b6b141db77c4724c1f6b36))  - (goliatone)
- Require authorizer ([13ddb71](https://github.com/goliatone/go-admin/commit/13ddb71bd78fabc461216b63f454cfbc6a7025af))  - (goliatone)
- Better CSRF implementation ([440ef8c](https://github.com/goliatone/go-admin/commit/440ef8c7007f625bc46bb3bb2df7163c34b6fecb))  - (goliatone)
- Use logger ([a994170](https://github.com/goliatone/go-admin/commit/a994170541e1914358bc8f1e5c93d3311dd0353c))  - (goliatone)
- Use string split seq ([f1c86b3](https://github.com/goliatone/go-admin/commit/f1c86b34991b7da51638b1aa0cacf0ad3d82f3ef))  - (goliatone)
- Auth redirect resolver ([370232a](https://github.com/goliatone/go-admin/commit/370232a89de0a5cbe284b0e930f907ed1992b865))  - (goliatone)
- CSRF in translation exchange ([424ff50](https://github.com/goliatone/go-admin/commit/424ff5030fc1ff90e5e66c9e5a3591a90a1de2a5))  - (goliatone)
- Translation exchange handle failing job ([087bebe](https://github.com/goliatone/go-admin/commit/087bebe75761904a113f929566d81396cb3bdb14))  - (goliatone)
- SiteViewProfileOverrideAllowed check ([19f886b](https://github.com/goliatone/go-admin/commit/19f886b6cbe4ea7c52a65e68e2c2922df185232e))  - (goliatone)
- Handle errors properly ([c8e1a54](https://github.com/goliatone/go-admin/commit/c8e1a54fa7329546af4d0f782f7552a9bec8a261))  - (goliatone)
- Data race in dashboard wiring ([38e8d03](https://github.com/goliatone/go-admin/commit/38e8d032199e122835b348c0373b18cb16c0ec6c))  - (goliatone)
- Admin user role management ([6787af0](https://github.com/goliatone/go-admin/commit/6787af0dfb11cbc1a731e0da03d658b2be597846))  - (goliatone)
- Init hooks run after running ooks ([11d7b52](https://github.com/goliatone/go-admin/commit/11d7b5289b757d7c9f39eda670b32eea0942d418))  - (goliatone)
- Bind workflow error handling ([d7d94e6](https://github.com/goliatone/go-admin/commit/d7d94e64058d8d4f6812cdd9b907faa1f08cb7ce))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.32.0 ([b49ff29](https://github.com/goliatone/go-admin/commit/b49ff292116edc9103ed5addaba4cf3ec8ffe89b))  - (goliatone)

## <!-- 16 -->➕ Add

- Translation runtime ([f75ec8c](https://github.com/goliatone/go-admin/commit/f75ec8c7f52161e109ac305b2df24fbd927401b9))  - (goliatone)
- Activity feature gates ([74d541c](https://github.com/goliatone/go-admin/commit/74d541c59e1e190b591ff911c8b9c647f16e6448))  - (goliatone)
- Debug perms ([be25053](https://github.com/goliatone/go-admin/commit/be250530fca20aaa8879534b303a2627f84e145b))  - (goliatone)
- Command registry initializer ([201f109](https://github.com/goliatone/go-admin/commit/201f109c27adb3636af745a407d3a4200d3bf510))  - (goliatone)
- Admin permission policy ([78397c7](https://github.com/goliatone/go-admin/commit/78397c71c87468f571cb54a53c613d286041257f))  - (goliatone)
- Internal url util ([0d8be28](https://github.com/goliatone/go-admin/commit/0d8be281371508e2630d652b9d125328671de94a))  - (goliatone)
- Staging router ([9a863b1](https://github.com/goliatone/go-admin/commit/9a863b15f7be783855a963b9e0bb51c1c419d730))  - (goliatone)
- Use golangci-lint ([781419f](https://github.com/goliatone/go-admin/commit/781419fe7f33abd6253eeac96c87ec3e5a943918))  - (goliatone)

## <!-- 2 -->🚜 Refactor

- Simplify code. fix: security issues ([d8bc54e](https://github.com/goliatone/go-admin/commit/d8bc54e967cb40473fc5487936709065e6f9cf45))  - (goliatone)
- Simplify code ([b04a642](https://github.com/goliatone/go-admin/commit/b04a6426a7dc6d88d60d1ca0af3ce5ca335cd0b5))  - (goliatone)
- Remove printf ([f77688c](https://github.com/goliatone/go-admin/commit/f77688c41ce6874cd8869acf4107fbbccb25f054))  - (goliatone)
- Remove runtime start from translation exchange ([2c69162](https://github.com/goliatone/go-admin/commit/2c6916238023f0e92dbd14ace32a1f80eb0ddcce))  - (goliatone)
- Frontend code ([8202d42](https://github.com/goliatone/go-admin/commit/8202d42a41a50c950c138ff6bb920680d542bd6b))  - (goliatone)
- Client code simplifiation ([296fe43](https://github.com/goliatone/go-admin/commit/296fe434ddee3e640f58c142bcd6d04a9cfdf9bd))  - (goliatone)
- Code quality improvements ([4f533c3](https://github.com/goliatone/go-admin/commit/4f533c3bf3b9c184e706275e5aa9de112711a943))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.31.0 ([605c6f6](https://github.com/goliatone/go-admin/commit/605c6f6d54cce86a8cca0495a0b164d77e365b43))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update tests ([e65135b](https://github.com/goliatone/go-admin/commit/e65135bf3a24f5d54735862b333f6502ef2add4a))  - (goliatone)
- Fix code ([d7dc950](https://github.com/goliatone/go-admin/commit/d7dc950fbebc45746551c59ad33bddbe342ed68e))  - (goliatone)
- Update deps ([dbb7045](https://github.com/goliatone/go-admin/commit/dbb7045abb0a9e1a56679c305f1d4a63ac891d9b))  - (goliatone)
- Update docs ([2ae38ff](https://github.com/goliatone/go-admin/commit/2ae38ff686e73acf2f113764f2cead00fb24c824))  - (goliatone)
- Ignore staging cnofig file ([23d9b12](https://github.com/goliatone/go-admin/commit/23d9b12c5c89017a1c34a02b9ff4c1b503bbe32d))  - (goliatone)
- Update examples ([ecb1b48](https://github.com/goliatone/go-admin/commit/ecb1b48dd54319dae06d1a42d3d1e4d66e3a37a3))  - (goliatone)
- Udpate tests ([8d3bc6d](https://github.com/goliatone/go-admin/commit/8d3bc6d1bbf802ce3cf6ad73b967a394ae5b25f3))  - (goliatone)
- Update validation tasks ([f725374](https://github.com/goliatone/go-admin/commit/f725374fe544b7485c4479757318e828a2422244))  - (goliatone)
- Udpate docs ([a8154f3](https://github.com/goliatone/go-admin/commit/a8154f3805b7391c19e5aad5afbf143cbbae8613))  - (goliatone)

# [0.31.0](https://github.com/goliatone/go-admin/compare/v0.30.0...v0.31.0) - (2026-03-25)


New minor release: v0.31.0

## <!-- 1 -->🐛 Bug Fixes

- Inject csrf token ([d1cd43d](https://github.com/goliatone/go-admin/commit/d1cd43d7696cf2b007ed710ad0047ee85773a97d))  - (goliatone)
- Move register canonical content entry routes before others ([c0570d8](https://github.com/goliatone/go-admin/commit/c0570d8d6e71daf9d7237328f0c3fe5df7ff4fa6))  - (goliatone)
- Use protected route from go-auth ([17e4f78](https://github.com/goliatone/go-admin/commit/17e4f7829984ed3c7c4d724b4eb54fd8daff4f5d))  - (goliatone)
- Indject CSRF field to form ([c38ea07](https://github.com/goliatone/go-admin/commit/c38ea07f7c4e0ce822fb326b1a3e2e22d25f8214))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.31.0 ([416ad6f](https://github.com/goliatone/go-admin/commit/416ad6fb99c85cbc36bfdcc862c6c13880223268))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.30.0 ([9e0f666](https://github.com/goliatone/go-admin/commit/9e0f66694e8f4698a723971dc33ff8c80b05e646))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update deploy setup ([bc3ee1c](https://github.com/goliatone/go-admin/commit/bc3ee1c65ab949919726d3e390e24f1af43986ce))  - (goliatone)
- Update tests ([52ea287](https://github.com/goliatone/go-admin/commit/52ea28708e632e0276c2695f899e3498744e994d))  - (goliatone)
- Update docs ([3083a9b](https://github.com/goliatone/go-admin/commit/3083a9b90d7972dd294735a79d06f4c0c9542691))  - (goliatone)
- Update example ([f649bee](https://github.com/goliatone/go-admin/commit/f649bee4894f6e44d2bb29b895e678e1631af95a))  - (goliatone)

# [0.30.0](https://github.com/goliatone/go-admin/compare/v0.29.0...v0.30.0) - (2026-03-25)


New minor release: v0.30.0

## <!-- 1 -->🐛 Bug Fixes

- Static asset setup ([ad396d5](https://github.com/goliatone/go-admin/commit/ad396d5b97e6df95f2740b022384b3d6e6ed0860))  - (goliatone)
- Template logo override ([cc3968f](https://github.com/goliatone/go-admin/commit/cc3968fd3942be4241df1c771cb292493827ae47))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.30.0 ([3abc481](https://github.com/goliatone/go-admin/commit/3abc481a2b5c52b7caba17a18891e011d66a3ad8))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.29.0 ([35320da](https://github.com/goliatone/go-admin/commit/35320da616d0fee010b203fef297347472c29ea1))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update tests ([1dbb67d](https://github.com/goliatone/go-admin/commit/1dbb67d329f557302235accb37d6e8d9f75055e4))  - (goliatone)

# [0.29.0](https://github.com/goliatone/go-admin/compare/v0.28.0...v0.29.0) - (2026-03-24)


New minor release: v0.29.0

## <!-- 1 -->🐛 Bug Fixes

- CSRF token middleware use ([c87dbb9](https://github.com/goliatone/go-admin/commit/c87dbb924ef9e9bd53a8e512b2deb7ff61b42479))  - (goliatone)
- Asset building to pass test ([12ee1d2](https://github.com/goliatone/go-admin/commit/12ee1d2ddcc085af87bf2701f6e637c5831e6787))  - (goliatone)
- Route auth use protected browse func ([8f6a99a](https://github.com/goliatone/go-admin/commit/8f6a99a3d7fc454d4652b0edd7b40f147d2ab6ee))  - (goliatone)
- Missing preferences build dist ([3957bb9](https://github.com/goliatone/go-admin/commit/3957bb952c53aa4e7e09cd712495e13dbf6b15e3))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.29.0 ([acbbad9](https://github.com/goliatone/go-admin/commit/acbbad9cb850a3180951c8c13764a274ba36610b))  - (goliatone)

## <!-- 16 -->➕ Add

- Quickstart use CSRF token ([96fb16b](https://github.com/goliatone/go-admin/commit/96fb16b611bf8422f074aeb80a356390a37b1982))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.28.0 ([e80e2fa](https://github.com/goliatone/go-admin/commit/e80e2fa6e84a7f2e2cff75554820f265fdaf0f24))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update tests ([01b10cf](https://github.com/goliatone/go-admin/commit/01b10cf22e7f24f6dfe100b0b239813944d9c388))  - (goliatone)
- Update tasks ([c244358](https://github.com/goliatone/go-admin/commit/c2443582e85468606ca06c7e008e7e4f469122e2))  - (goliatone)

# [0.28.0](https://github.com/goliatone/go-admin/compare/v0.27.1...v0.28.0) - (2026-03-24)


New minor release: v0.28.0

## <!-- 1 -->🐛 Bug Fixes

- Use protected route setup ([746c2b6](https://github.com/goliatone/go-admin/commit/746c2b62938c4fd4044356f4690cb65b20d3efc9))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.28.0 ([e1576d3](https://github.com/goliatone/go-admin/commit/e1576d37e931697dba53b02a190f44634edba2aa))  - (goliatone)

## <!-- 16 -->➕ Add

- Better navigation wiring and CSRF token handling ([a3d8216](https://github.com/goliatone/go-admin/commit/a3d82161c33b6533ef071617df48d19afeb94591))  - (goliatone)
- Integreate CSRF token with login setup ([431359f](https://github.com/goliatone/go-admin/commit/431359f1ad49b8fb1a338ab99337007b547c60ce))  - (goliatone)
- Support new router cookie setup ([3e86380](https://github.com/goliatone/go-admin/commit/3e863801bcff7202b13a2690a24fc78327761572))  - (goliatone)
- HasProvider to dashboard ([c54d86a](https://github.com/goliatone/go-admin/commit/c54d86abb16b5c049e846db2e61c16aeac7d0428))  - (goliatone)

## <!-- 2 -->🚜 Refactor

- Resolve protected routes wiring ([b8c5e92](https://github.com/goliatone/go-admin/commit/b8c5e9224463e48ba96617c67ef77b2083934ff3))  - (goliatone)
- Widget default registration ([dcbc22f](https://github.com/goliatone/go-admin/commit/dcbc22fac92d1fce7b2e3f39ed0c9094a4bea804))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.27.1 ([9c8027c](https://github.com/goliatone/go-admin/commit/9c8027c28b0eac995000a5f1f7229e8e107cdb60))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update example ([2390758](https://github.com/goliatone/go-admin/commit/2390758129f09037e3cd2c6f71e5390d727f2cf1))  - (goliatone)
- Update tests ([8eb4076](https://github.com/goliatone/go-admin/commit/8eb4076a5b90354090b686b75b205741ef8c08ec))  - (goliatone)
- Update deps ([560e757](https://github.com/goliatone/go-admin/commit/560e757810a3fc94d0cd6689c96d5fcfcb382378))  - (goliatone)

# [0.27.1](https://github.com/goliatone/go-admin/compare/v0.27.0...v0.27.1) - (2026-03-24)


New patch release: v0.27.1

## <!-- 13 -->📦 Bumps

- Bump version: v0.27.1 ([45133a7](https://github.com/goliatone/go-admin/commit/45133a75d6feab874954ffc229b99ffc751723fa))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.27.0 ([c3ba509](https://github.com/goliatone/go-admin/commit/c3ba50912c0f6e03e918aa4b75ff1346c1e5f805))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update deps ([60f1274](https://github.com/goliatone/go-admin/commit/60f127485548db1348179a34a0c0338c072f6ff5))  - (goliatone)

# [0.27.0](https://github.com/goliatone/go-admin/compare/v0.26.0...v0.27.0) - (2026-03-24)


New minor release: v0.27.0

## <!-- 1 -->🐛 Bug Fixes

- Udpate templates to use adminURL ([967a88f](https://github.com/goliatone/go-admin/commit/967a88f4d81f302a474dc8a5855b6a0d9bc5329f))  - (goliatone)
- Export structs with json tags ([2306606](https://github.com/goliatone/go-admin/commit/23066061d341245ffdfa7d1a6d48adc969cf6af3))  - (goliatone)
- Typo ([946b2ed](https://github.com/goliatone/go-admin/commit/946b2ed473dfada9cec51dc3fea7d62b9f20887a))  - (goliatone)
- Logic to check draft perms ([9861218](https://github.com/goliatone/go-admin/commit/98612184946aa3af62706c1144714d5e8a6c3ff7))  - (goliatone)
- Remove in memory translation repo ([f028b98](https://github.com/goliatone/go-admin/commit/f028b989c9fbc70b90f7eaf60aec77a501a2cad8))  - (goliatone)
- Update code format ([92c6ebb](https://github.com/goliatone/go-admin/commit/92c6ebb943e2878a364ba12e9ec16e870f01c406))  - (goliatone)
- Workflow runtime ([fd96f3c](https://github.com/goliatone/go-admin/commit/fd96f3c50f50864cbc883a7577d7d9689ec830a7))  - (goliatone)
- Ui routes for exchange ([2b9aa88](https://github.com/goliatone/go-admin/commit/2b9aa887c5f6123ff8b4a27cf11c3d10f969a0a7))  - (goliatone)
- Update tools ([0316880](https://github.com/goliatone/go-admin/commit/03168807d4a27c0c52224c0719420295cc224691))  - (goliatone)
- Recovery commit replay ([086c490](https://github.com/goliatone/go-admin/commit/086c4909482da7cbdcb9d9f415ab6184d90bb20b))  - (goliatone)
- Data race and sync issues ([b1f05ed](https://github.com/goliatone/go-admin/commit/b1f05edfb95fb00040abdeafaca74b2fd3792b6f))  - (goliatone)
- Add route new api ([7b16e18](https://github.com/goliatone/go-admin/commit/7b16e18d313e9f60e08ec8b00b14b8de9ff59813))  - (goliatone)
- Rpc transport hooks ([34eff30](https://github.com/goliatone/go-admin/commit/34eff3010b6405b25ef075e7ce6087553d60a876))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.27.0 ([44323dc](https://github.com/goliatone/go-admin/commit/44323dc11ff715ac12d3e4d821eb27512367a3dc))  - (goliatone)

## <!-- 16 -->➕ Add

- Debug view ([a7579c1](https://github.com/goliatone/go-admin/commit/a7579c17db9619ae34fba320fbbfac0682a2e614))  - (goliatone)
- Ops infra ([4ba50b9](https://github.com/goliatone/go-admin/commit/4ba50b917d89787342fb86ae32e9199edc4e3492))  - (goliatone)
- Tools for code quality ([8deec35](https://github.com/goliatone/go-admin/commit/8deec352a8739352ddf2415eed630e1562e8ec9f))  - (goliatone)
- Quickstart site shared helpers ([e54a17b](https://github.com/goliatone/go-admin/commit/e54a17b2d9b3011835280d01bf5186834560e330))  - (goliatone)
- Route registration helpers ([33f5342](https://github.com/goliatone/go-admin/commit/33f5342f0d9b609939ed89ff4154b467e73c9180))  - (goliatone)
- Admin path helpers ([39092eb](https://github.com/goliatone/go-admin/commit/39092ebb56e8ede8e80e918b9b71ecd1dff631a3))  - (goliatone)
- Admin rpc transport use go-router setup ([96d9097](https://github.com/goliatone/go-admin/commit/96d9097189935b535751b89a870b40e686b43b24))  - (goliatone)
- Search work to include dedicated package ([380716a](https://github.com/goliatone/go-admin/commit/380716ac2d8425dfc711894a80bbe9261b9ba075))  - (goliatone)
- Upload helper ([aceebdd](https://github.com/goliatone/go-admin/commit/aceebdd98f7dd23d5b574969116b59a6a349cbee))  - (goliatone)
- Is loopback peer helper ([a4a9645](https://github.com/goliatone/go-admin/commit/a4a9645c8e1986770d61cedbaf3ca3b808dd1869))  - (goliatone)
- Storage bundle helper ([32406fd](https://github.com/goliatone/go-admin/commit/32406fd2eb1a53dcacb6d6b7a958c7aa58635b56))  - (goliatone)
- Admin boot seq ([946bde0](https://github.com/goliatone/go-admin/commit/946bde0856fbe823790ca640cdc5a25f417951df))  - (goliatone)
- Breadcrumpt feature ([9b21dd6](https://github.com/goliatone/go-admin/commit/9b21dd601ad3b127c08d9f00183fb0c91f3232be))  - (goliatone)
- Translation family configuration ([221fe27](https://github.com/goliatone/go-admin/commit/221fe2709cc543b7303e5699e457e4cfd5ab73e8))  - (goliatone)
- Translation fow migrations ([659754e](https://github.com/goliatone/go-admin/commit/659754eca858dbc118a7cae66cf9b050eeee9175))  - (goliatone)
- Translation runtime refactoring ([85e420f](https://github.com/goliatone/go-admin/commit/85e420f6424d1bff2d0a1781f0b686a47399a7cf))  - (goliatone)
- Translation flow migrations ([2618298](https://github.com/goliatone/go-admin/commit/26182985b33120430f654c7d51df01a4bed9960f))  - (goliatone)
- Update translation assignment and family management ([8e26563](https://github.com/goliatone/go-admin/commit/8e265633db6e67b79ed21814a4d5b7e0eee5f7e4))  - (goliatone)
- Ignore tenant assets ([b4d6921](https://github.com/goliatone/go-admin/commit/b4d6921cc1418adf2e25a4703544968da0f2d37d))  - (goliatone)
- Content entry routes query detail ([4abcac0](https://github.com/goliatone/go-admin/commit/4abcac0af12eb0f327498cb1c0145ae39baceab5))  - (goliatone)
- Content entry route from schema ([639620f](https://github.com/goliatone/go-admin/commit/639620fbbadaabaa9f983de96f20f539dfb08812))  - (goliatone)
- Content entry route translation handler ([afb78d7](https://github.com/goliatone/go-admin/commit/afb78d74963eec6e59f87053a67253d556ea1041))  - (goliatone)
- Translation datagrid integrated with current flow ([bc9a8f5](https://github.com/goliatone/go-admin/commit/bc9a8f516a3c00c092cea923433ee92a3f7063bd))  - (goliatone)
- Action scope row ([7147672](https://github.com/goliatone/go-admin/commit/714767237b056cf62a6e3888ccedf1deb559fe95))  - (goliatone)
- Translation datagrid records ([0efb088](https://github.com/goliatone/go-admin/commit/0efb0885450d6eda724d89abe1eb3a3b1a175afe))  - (goliatone)
- Translation family support ([9301264](https://github.com/goliatone/go-admin/commit/93012647371b941e62503967efda21af5c95b7f3))  - (goliatone)
- Client ui ([227268b](https://github.com/goliatone/go-admin/commit/227268b684f04af8a9b3780a83c7d032827c15a8))  - (goliatone)
- Update translation datagrid contracts ([22429a5](https://github.com/goliatone/go-admin/commit/22429a556e4fa9f58d3982a3ec6e862c472e8de6))  - (goliatone)
- Fix inline ([e0944c5](https://github.com/goliatone/go-admin/commit/e0944c599f47bbc2fe1d65d6aab0327052b44420))  - (goliatone)
- New translation flows ([e41640d](https://github.com/goliatone/go-admin/commit/e41640d6c14ec74d96721ac73d9fbb30c58cb86c))  - (goliatone)
- Resolve callback urls ([2beb228](https://github.com/goliatone/go-admin/commit/2beb228319e43ccfa6520f72b4cf946d4edaa516))  - (goliatone)
- Translations exhange ([b3f9928](https://github.com/goliatone/go-admin/commit/b3f99280eea158741e1f84c0feb0d6adb90c68bf))  - (goliatone)
- Update translations service ([386a548](https://github.com/goliatone/go-admin/commit/386a548f53e13aab364a064d8399b96edaf18320))  - (goliatone)
- Translation exchange runtime ([e124bc2](https://github.com/goliatone/go-admin/commit/e124bc25da2bfdee5a6c8d1f42e9ba02eeb20f95))  - (goliatone)
- Ui placement dashboard ([8df8f23](https://github.com/goliatone/go-admin/commit/8df8f23b37f64944c34b6d56bff46f1b9d2674ef))  - (goliatone)
- Update client code ([e8a1e7d](https://github.com/goliatone/go-admin/commit/e8a1e7d1564a3bc589a60499e39c376831709a07))  - (goliatone)
- Migrations for translation exchange ([3375384](https://github.com/goliatone/go-admin/commit/3375384adccce55b8d27eec99cb66670dceaa089))  - (goliatone)
- Bulk action state ([6a9be0e](https://github.com/goliatone/go-admin/commit/6a9be0ee162906eea7dad4b098bb70c4cd3f6c02))  - (goliatone)
- Action diagnostics ([8a7301f](https://github.com/goliatone/go-admin/commit/8a7301f92c8fc8c0c5985184a28223416e58b463))  - (goliatone)
- Translation exchange updates ([7c1c432](https://github.com/goliatone/go-admin/commit/7c1c43229d0c96424a0cf0e4874e0de61e6a185e))  - (goliatone)
- Translation assets ([f7ccade](https://github.com/goliatone/go-admin/commit/f7ccadede33c3af77880396770b3a6f33b333200))  - (goliatone)
- New actions flow, and sync primitives ([2eece7d](https://github.com/goliatone/go-admin/commit/2eece7db43927191b7b89d667ad7fc03e91823c0))  - (goliatone)
- Admin system transport adapter ([f20f120](https://github.com/goliatone/go-admin/commit/f20f1207e5bdcd61c2952d8d9cb9f74f490b2c13))  - (goliatone)
- Dashboard areas ([4638f8a](https://github.com/goliatone/go-admin/commit/4638f8a3935b93ce9abc5a0c1981bb24fa4e4131))  - (goliatone)
- Guard effects implementation ([716e46d](https://github.com/goliatone/go-admin/commit/716e46d2bd753485e85b29c63faf60a43a8cf759))  - (goliatone)
- Admin action contract and flow ([85b7668](https://github.com/goliatone/go-admin/commit/85b7668f8b493bb0169b95836bb398794ccfd607))  - (goliatone)
- Refactor translation ui ([965c121](https://github.com/goliatone/go-admin/commit/965c121ac8684d0e8d1ffe64ebd8a650b3be9abd))  - (goliatone)
- Translations services ([30afc92](https://github.com/goliatone/go-admin/commit/30afc92003f6dd831ecc834231652de079b49549))  - (goliatone)
- Guarded effects package ([15bd036](https://github.com/goliatone/go-admin/commit/15bd03603bf1296c4f50abcd67d5cdbe3b0aaff3))  - (goliatone)
- Action response ([4ca30c3](https://github.com/goliatone/go-admin/commit/4ca30c3b555702b596c91b15ea488b5d935906b7))  - (goliatone)
- Sync request identity ([487179e](https://github.com/goliatone/go-admin/commit/487179ea9c3bf3b058fec3bcf735d522dd0b8734))  - (goliatone)
- Sync recover commit implementation ([036164d](https://github.com/goliatone/go-admin/commit/036164d419253ba66b2e2bf6c871f6ca3386ff6e))  - (goliatone)
- Translation matrix and dashboard implementation ([32fbb4b](https://github.com/goliatone/go-admin/commit/32fbb4b965b2b313f52f87561d6877359d5db454))  - (goliatone)
- Test and translation ui ([31f01a0](https://github.com/goliatone/go-admin/commit/31f01a024a17b9305c18caad0402f04304af1aa9))  - (goliatone)
- Migrations for example ([765f028](https://github.com/goliatone/go-admin/commit/765f028e615f3237f3b104e4e5d4ec7d9e108929))  - (goliatone)
- Sync implementation ([74b1272](https://github.com/goliatone/go-admin/commit/74b1272b5a382deee4d07147343a15411ef9ed5c))  - (goliatone)
- Default admin features with translation ([4e2e41b](https://github.com/goliatone/go-admin/commit/4e2e41b5142a5183f50f341876d658c9d9b309f3))  - (goliatone)
- Translation workflow ([e947d72](https://github.com/goliatone/go-admin/commit/e947d72e4f7985a7485a20318cc904dc863b92c6))  - (goliatone)
- Udpate go-sync package ([3e9cd0c](https://github.com/goliatone/go-admin/commit/3e9cd0caf8c2389558446c151fa83eb09d0d7cd1))  - (goliatone)
- Translation work ([79a05c6](https://github.com/goliatone/go-admin/commit/79a05c62b3dddde8d329dcbdb2f4d8d3bce3517d))  - (goliatone)
- Register translation routes ([8cb29ba](https://github.com/goliatone/go-admin/commit/8cb29baef38ac22ad00500fbde1fbaff1bd2925a))  - (goliatone)
- Work scope error mapping ([df4de51](https://github.com/goliatone/go-admin/commit/df4de510fecf5afcff76d36ba19bd26c16558bdc))  - (goliatone)
- New error codes for translations ([0c252cd](https://github.com/goliatone/go-admin/commit/0c252cdc10a847df2836fc3dad345a13cb554c2a))  - (goliatone)
- Implement transltaion types ([bb08baa](https://github.com/goliatone/go-admin/commit/bb08baaf45f548debab07995eef33fd9667f6e40))  - (goliatone)
- Input meta tracking ([417d55a](https://github.com/goliatone/go-admin/commit/417d55aea74d8de881af423fef159e33877de52d))  - (goliatone)
- Updated translation contracts ([a867301](https://github.com/goliatone/go-admin/commit/a86730185679cee4badb653dcf9a234081e488fd))  - (goliatone)
- Boot translation families ([471217c](https://github.com/goliatone/go-admin/commit/471217ce2af52168c90ccde202f2e1ad52d82127))  - (goliatone)
- Placement editor ([6ba79a1](https://github.com/goliatone/go-admin/commit/6ba79a1885e4e9fa9066b53fccaffa78bfae0ab9))  - (goliatone)
- Translator editor binging ([87824d0](https://github.com/goliatone/go-admin/commit/87824d03f714685802064c62e5e6ce893516fe8b))  - (goliatone)
- Translator editor route ([d85a454](https://github.com/goliatone/go-admin/commit/d85a454b3c650b48a02e09be285c8fc776fce281))  - (goliatone)
- Migration grups ([542a7d3](https://github.com/goliatone/go-admin/commit/542a7d31ac46c1c105a3a07aa4eb3d40458f1030))  - (goliatone)
- Testdata for translation ([8a09ea4](https://github.com/goliatone/go-admin/commit/8a09ea417f98053c7a361921822fc4add9efa432))  - (goliatone)
- Translation queue url handling ([6b5a6de](https://github.com/goliatone/go-admin/commit/6b5a6de60bff4a198a15067c1a2a0a3de00957fb))  - (goliatone)
- Translation policy config ([b56ce9b](https://github.com/goliatone/go-admin/commit/b56ce9b0343eca4b6f702fa01b80beb7ba7b59f8))  - (goliatone)
- Translation policy ([7d689cf](https://github.com/goliatone/go-admin/commit/7d689cf063b19ad3bfd6af206d3eb5abee4fe578))  - (goliatone)
- Translation family url ([28e3219](https://github.com/goliatone/go-admin/commit/28e3219a75318240454768f924625ef0e0b67510))  - (goliatone)
- Url helpers string handling ([a2f5349](https://github.com/goliatone/go-admin/commit/a2f534938624d9692f02b558fcac46ec7615a117))  - (goliatone)
- New translation flow ([e8d4c6e](https://github.com/goliatone/go-admin/commit/e8d4c6e4297b84ef47f0f0f074916fbcf216bc95))  - (goliatone)
- Translation service test data ([73ce32f](https://github.com/goliatone/go-admin/commit/73ce32fc050dac44388c4aa1e1055749d148b219))  - (goliatone)
- Client setup ([324a44b](https://github.com/goliatone/go-admin/commit/324a44b8433b0ffc5daa12b38d7277f70165da30))  - (goliatone)
- Conntent entry routes ([e9668fb](https://github.com/goliatone/go-admin/commit/e9668fb8b815f2e149b6be34f0cd719239279ac2))  - (goliatone)
- Step translation families boot ([a68f312](https://github.com/goliatone/go-admin/commit/a68f312ec0ce55da5bcbb1f969edc37fe546d928))  - (goliatone)
- Value helpers ([55bd8a8](https://github.com/goliatone/go-admin/commit/55bd8a81449cd2dbc89c917f752ad63a6eb8adae))  - (goliatone)
- Translation binding family ([1f57114](https://github.com/goliatone/go-admin/commit/1f57114fc4c08f57a4aca09dab2602508bfe6bb5))  - (goliatone)
- Translation testing ([c3a9380](https://github.com/goliatone/go-admin/commit/c3a9380645b69e5535e645f710b52ff0be5640ac))  - (goliatone)
- Translation ui ([db4dc23](https://github.com/goliatone/go-admin/commit/db4dc235fbb64f614d731f1c0a556c444d32fb54))  - (goliatone)
- Translations module ([3d4cffa](https://github.com/goliatone/go-admin/commit/3d4cffaec54fbbe66ae97ac32ea9b1f1266a5017))  - (goliatone)
- Routing module ([67eee62](https://github.com/goliatone/go-admin/commit/67eee6207042ebc265c186174ae031c395a7ee4d))  - (goliatone)
- Admin routing package ([05cdcba](https://github.com/goliatone/go-admin/commit/05cdcbaa4b00446467ff7908ce1e06737c0f21fd))  - (goliatone)
- Translation module rework ([0caf07c](https://github.com/goliatone/go-admin/commit/0caf07c3f711bac506b01d8b8b76f45f09e1b06d))  - (goliatone)
- Migrations sql ([0c39d42](https://github.com/goliatone/go-admin/commit/0c39d4240f5032961b70ec666cefe7561601a2ad))  - (goliatone)
- New job id handling ([f99fc9c](https://github.com/goliatone/go-admin/commit/f99fc9cd9e2c26039a91b2d7de74a84b928519d8))  - (goliatone)
- Workflow authoring ([bd937b5](https://github.com/goliatone/go-admin/commit/bd937b50a550b01644839f43d80926343ce83724))  - (goliatone)
- Flow errors ([93b344a](https://github.com/goliatone/go-admin/commit/93b344a04877981dd33c5a54c711fcce6623fd48))  - (goliatone)
- Unregister workflow in cms ([24a75d9](https://github.com/goliatone/go-admin/commit/24a75d9e4f982bfaf3af66298ce6c5012be2c083))  - (goliatone)
- Admin rpc transport ([39245fb](https://github.com/goliatone/go-admin/commit/39245fb44aaed2411f3a331cbcc54e0c2b14420f))  - (goliatone)
- Repository workflow authoring ([9e5caf6](https://github.com/goliatone/go-admin/commit/9e5caf682693df39b9820a689de4efcd943698cf))  - (goliatone)
- Rpc transport ([6c9da67](https://github.com/goliatone/go-admin/commit/6c9da676c3a28d4d45f5bf85085d4425da96c6fc))  - (goliatone)
- Migrations for workflow authoring ([ea3fa73](https://github.com/goliatone/go-admin/commit/ea3fa734437f1c5d8e500d240476793ddb0bee87))  - (goliatone)
- Expose RPC server ([b0e32f8](https://github.com/goliatone/go-admin/commit/b0e32f8338ae536c0cca73013dde3bf89f3e5727))  - (goliatone)
- Rpc authenticator ([6d6e6cc](https://github.com/goliatone/go-admin/commit/6d6e6ccb341deff5bf70a368b46aef3afde40c04))  - (goliatone)
- Site router ([bd88642](https://github.com/goliatone/go-admin/commit/bd88642cf16e0aa7fb6355262a705b94cd9ffd0a))  - (goliatone)
- Content routes ([bacda13](https://github.com/goliatone/go-admin/commit/bacda1383c64e95008b554bed7c5dd1c5dd27310))  - (goliatone)
- Command bus names ([10b3f4c](https://github.com/goliatone/go-admin/commit/10b3f4c7a200ecea1068c859c395f4b08318bb27))  - (goliatone)
- Integrate command RPC ([d798776](https://github.com/goliatone/go-admin/commit/d798776a2c77fbff7e6b311e47fd38491ebd5b36))  - (goliatone)
- Udpated router interfaces ([08cc608](https://github.com/goliatone/go-admin/commit/08cc60829e5a96eda26b84a097fad54beefcaa89))  - (goliatone)
- Command routing ([84df32d](https://github.com/goliatone/go-admin/commit/84df32d0cb146f30e0266f1ad1d65c21204a5677))  - (goliatone)
- Update notifications setup ([dc02112](https://github.com/goliatone/go-admin/commit/dc02112416962353c46ddb8ecb7d6998a50b26bf))  - (goliatone)
- Command config with defaults ([d9e93f7](https://github.com/goliatone/go-admin/commit/d9e93f766c117e7575fbd94f518aa36c768f5263))  - (goliatone)
- Command config ([0e61db4](https://github.com/goliatone/go-admin/commit/0e61db4d0ffbed38efbd2f48945c7daccbe4ce28))  - (goliatone)
- Integrate command bus and queue command ([4b0d560](https://github.com/goliatone/go-admin/commit/4b0d56003a6d189191c02268c6b0bfc5b541a0fb))  - (goliatone)
- Admin command execution policy ([c41fba7](https://github.com/goliatone/go-admin/commit/c41fba7e734399049260804ac7410cc363353189))  - (goliatone)
- Cleint scripts ([a44ef73](https://github.com/goliatone/go-admin/commit/a44ef735c82a6e10db61fe93592f5b7ff6755f70))  - (goliatone)
- Default actions for panel ([4008edf](https://github.com/goliatone/go-admin/commit/4008edf60e8f6c4093a58190284cd5eea315349f))  - (goliatone)
- Context with hooks ([67b6c17](https://github.com/goliatone/go-admin/commit/67b6c17e91dbc2c400088fc3040496b78cb4d6fe))  - (goliatone)
- Debug request resolver ([8aba4fc](https://github.com/goliatone/go-admin/commit/8aba4fcb9c86ce3d42744d1290152af43467f34d))  - (goliatone)
- Updated resources ([2f88451](https://github.com/goliatone/go-admin/commit/2f884517a5676b3ee8f45272c7fc532dc1af1ffa))  - (goliatone)
- UP to context ([530b82b](https://github.com/goliatone/go-admin/commit/530b82befcd74c1e3576450d7c9aa823c1f72b38))  - (goliatone)
- Udpate migration service ([fe6ae6f](https://github.com/goliatone/go-admin/commit/fe6ae6ff43a4796d29e582e6a75dd8f45de42089))  - (goliatone)
- Udpated quickstart content entry bulk actions ([029f3b3](https://github.com/goliatone/go-admin/commit/029f3b3ee8c27dd9659dc425be3db8866b0a7e1e))  - (goliatone)
- Esign ip service and data migration ([97d7f9c](https://github.com/goliatone/go-admin/commit/97d7f9c853cb95b876fafb5ec42c08405ff7743b))  - (goliatone)
- Client assset test ([7ec349d](https://github.com/goliatone/go-admin/commit/7ec349dcc37dd44a7a1b654fdc1e1093e73b50e6))  - (goliatone)
- Quickstart migration and sql pipeline ([0501878](https://github.com/goliatone/go-admin/commit/0501878693ffa66af00bcebdb6283fd8061e414f))  - (goliatone)
- Refactored agreement form ([1d5a19a](https://github.com/goliatone/go-admin/commit/1d5a19a39ffc3b255df57cf5adf0bd855deb4ea9))  - (goliatone)
- Migration to use sql flow ([094be6e](https://github.com/goliatone/go-admin/commit/094be6eadf6e628ce1f75d19368ec212272008b2))  - (goliatone)
- Config for demo ([b458312](https://github.com/goliatone/go-admin/commit/b45831202012fd17de26600b64247fda3294dabf))  - (goliatone)
- Update signature flow ([c418588](https://github.com/goliatone/go-admin/commit/c4185886fac3e0e29ac5d327a1b302a560a64113))  - (goliatone)

## <!-- 2 -->🚜 Refactor

- Clean up our code ([1aaaf3b](https://github.com/goliatone/go-admin/commit/1aaaf3bec9e81f5c3d79ec40bd8735a5fa106bed))  - (goliatone)
- Consolidate code ([71f8136](https://github.com/goliatone/go-admin/commit/71f8136a8245f54c87d03c273ad620dbb3e4ebba))  - (goliatone)
- Search mechanics ([bb158c1](https://github.com/goliatone/go-admin/commit/bb158c19d624c1eaaeac803066ba8b6ec23b8ae4))  - (goliatone)
- Expose structs with json tags ([9e12a2d](https://github.com/goliatone/go-admin/commit/9e12a2d4781fb29fbb730a733a125d542c3b5dc9))  - (goliatone)
- Remove migration compat layer for family_id ([57349d6](https://github.com/goliatone/go-admin/commit/57349d63f4dea3ade255b4a3843130c643219eaf))  - (goliatone)
- Content type uses family_id for languages ([7fd098f](https://github.com/goliatone/go-admin/commit/7fd098fbc7320b7aa749a3eca9d969ab39e86c15))  - (goliatone)
- Navigaiton helpers ([d6f746a](https://github.com/goliatone/go-admin/commit/d6f746a6c9bdc349105e18c7d748ae66add40175))  - (goliatone)
- UI placement strategy ([6e167b2](https://github.com/goliatone/go-admin/commit/6e167b2c42ea64de75492106859fa0d421fd7005))  - (goliatone)
- Remove legacy code ([bbf71c8](https://github.com/goliatone/go-admin/commit/bbf71c8f432f89e4744fb590ce9665ba12419334))  - (goliatone)
- Module use routing report ([fc83388](https://github.com/goliatone/go-admin/commit/fc83388d6eec365c04219b29a2228814348c3a80))  - (goliatone)
- Client setup ([fb87518](https://github.com/goliatone/go-admin/commit/fb87518cd927ff3d13f5eca5531df203eb6eca12))  - (goliatone)
- Workflow routes out of boot ([d88d181](https://github.com/goliatone/go-admin/commit/d88d181e74c25ade37d5a7df13bbe95d99491314))  - (goliatone)
- Use register patch admin routes ([d4a4c2e](https://github.com/goliatone/go-admin/commit/d4a4c2ee757daa9a8a5b008f851da5bd69542e57))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.26.0 ([5eb9c1f](https://github.com/goliatone/go-admin/commit/5eb9c1f73c828651e7c198feae5bfa4c0d8dedc1))  - (goliatone)

## <!-- 30 -->📝 Other

- Remove meta key ([536f40c](https://github.com/goliatone/go-admin/commit/536f40cd13d963c60c468797ad66736e44ce2341))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update tests ([26b6bb3](https://github.com/goliatone/go-admin/commit/26b6bb37e13104c095af97b21641d1079bce3e3d))  - (goliatone)
- Update example ([e04204f](https://github.com/goliatone/go-admin/commit/e04204f089ef0f36b96a5de024818f13716d1d2d))  - (goliatone)
- Fix code ([06eb582](https://github.com/goliatone/go-admin/commit/06eb58200c98de9a47d8b707178081d890361d18))  - (goliatone)
- Update go tool tasks ([bc940ca](https://github.com/goliatone/go-admin/commit/bc940ca768e8ed75cb1ae540235b3aee3905036a))  - (goliatone)
- Update examples ([a3fa4a8](https://github.com/goliatone/go-admin/commit/a3fa4a8f5e3739ab875cf6a6a6413595df1ac446))  - (goliatone)
- Update deps ([a813e15](https://github.com/goliatone/go-admin/commit/a813e158c6b025f6710d869e2dacd7c88d1cf5ad))  - (goliatone)
- Update docs ([0b57500](https://github.com/goliatone/go-admin/commit/0b57500b37de39a730962f1a4ce5cdb2d5394780))  - (goliatone)
- Udpate example ([b765293](https://github.com/goliatone/go-admin/commit/b765293f382c32b9190f3610a2351b5d50c622d7))  - (goliatone)
- Clean up files ([78925bd](https://github.com/goliatone/go-admin/commit/78925bdfb478ed7b3890e7142161f1b4d2cbe996))  - (goliatone)
- Clean up naming files ([df751b1](https://github.com/goliatone/go-admin/commit/df751b18b06c80805aa560a7c04427fb4e1ae099))  - (goliatone)
- Udpate tests ([4edae7c](https://github.com/goliatone/go-admin/commit/4edae7cf54436ddb06e109b8ad37d5ca6bddc526))  - (goliatone)
- Update tasks ([2c3cff3](https://github.com/goliatone/go-admin/commit/2c3cff3ad7d1f1da9a3176865b573f1f23504bc3))  - (goliatone)
- Udpate docs ([bec0e22](https://github.com/goliatone/go-admin/commit/bec0e22adcef0ceef5ff9d3a56671c1028090e97))  - (goliatone)
- Update gitignore ([ef023db](https://github.com/goliatone/go-admin/commit/ef023db82eec1ed39bf4de9c1aac6b4d7b60a34b))  - (goliatone)
- Update readme ([a7244ac](https://github.com/goliatone/go-admin/commit/a7244acfd14ab0c11fe3bc436578f48254a1b9e5))  - (goliatone)
- Udpate deps ([7401f91](https://github.com/goliatone/go-admin/commit/7401f913554039881660fbc75519ed464941565b))  - (goliatone)

# [0.26.0](https://github.com/goliatone/go-admin/compare/v0.25.0...v0.26.0) - (2026-03-04)


New minor release: v0.26.0

## <!-- 1 -->🐛 Bug Fixes

- Content channel should use custom key ([c50adc8](https://github.com/goliatone/go-admin/commit/c50adc805ac066f4fb5365e37a178537a953793e))  - (goliatone)
- Client tests ([b71a4ac](https://github.com/goliatone/go-admin/commit/b71a4ac0a8d6ec833b7e3da53b5c342bc0680b7e))  - (goliatone)
- Localization for menus and content ([e64c35a](https://github.com/goliatone/go-admin/commit/e64c35a03503e19b699b26837689a51ecce80235))  - (goliatone)
- Update base template content ([89c1b85](https://github.com/goliatone/go-admin/commit/89c1b853b979e4013ed7bf9b328effef8867baed))  - (goliatone)
- Page content fallback ([e32a1b0](https://github.com/goliatone/go-admin/commit/e32a1b0cd3a7e71abe226b4868546f0362db5a95))  - (goliatone)
- Localized url fallback and runtime content channel ([03249b5](https://github.com/goliatone/go-admin/commit/03249b5a67a84f1f21b72191e688a9f57d151062))  - (goliatone)
- Incrase header size in fiber ([cd2c85b](https://github.com/goliatone/go-admin/commit/cd2c85b87bad9fdf76e736fc612c4b3695bdda2c))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.26.0 ([e35a210](https://github.com/goliatone/go-admin/commit/e35a210667232467bd91c457f31f061411cff8ec))  - (goliatone)

## <!-- 16 -->➕ Add

- Migrations for users ([c17b81f](https://github.com/goliatone/go-admin/commit/c17b81f483e713d5638cb60a972cbff8da462c01))  - (goliatone)
- Update migrations ([4f06db7](https://github.com/goliatone/go-admin/commit/4f06db771fa86b090120b8daff144ffedb510631))  - (goliatone)
- Content channel query ([a48c52c](https://github.com/goliatone/go-admin/commit/a48c52c0910f492c00cfd7bd1caa7841d65ef09f))  - (goliatone)
- Refactor localized navigation ([a77cdf1](https://github.com/goliatone/go-admin/commit/a77cdf1c301bd12d764264090a7e844ea17e0fc6))  - (goliatone)
- Content from env ([fdc8395](https://github.com/goliatone/go-admin/commit/fdc8395a48a279a2831a03fb9b310b7d5ed5ddee))  - (goliatone)
- Locale helpers ([d04028a](https://github.com/goliatone/go-admin/commit/d04028ae9ec9fca80476a4f61ebb704f4c5ad7a0))  - (goliatone)
- Updated error classifiers ([dad587c](https://github.com/goliatone/go-admin/commit/dad587c0f41e46e3cd3e2f5dd36244fccbb2a09c))  - (goliatone)
- Extract content path ([a4c33ab](https://github.com/goliatone/go-admin/commit/a4c33abde21761829c58c1b7f89b28e1d9c6fe15))  - (goliatone)
- Template site helpers ([de4353c](https://github.com/goliatone/go-admin/commit/de4353c849a2f52a29d4f9da571a821aac9a8da3))  - (goliatone)
- Menu builder, and error pages ([e587dce](https://github.com/goliatone/go-admin/commit/e587dcecc15cfed4be605e8c86f43a91fa895648))  - (goliatone)
- Quickstart site templates and loaders ([321786b](https://github.com/goliatone/go-admin/commit/321786b89913f17b68b74f54c841348081ec633e))  - (goliatone)
- Update site preview ([1f6219f](https://github.com/goliatone/go-admin/commit/1f6219fbbba8034f713a45efcea3b60551979a4f))  - (goliatone)
- Content routes for navigation and capabilities ([5691c86](https://github.com/goliatone/go-admin/commit/5691c864316c904fbe2af56ed1bc7a6db413b2f4))  - (goliatone)
- Fields to admin list contract ([aa494b0](https://github.com/goliatone/go-admin/commit/aa494b0f024f929c6321c690c8c6e7cf4c9fdc30))  - (goliatone)
- Urls for menu and menu managements ([b2dd29a](https://github.com/goliatone/go-admin/commit/b2dd29aa235ae17a9cc80d96a14437142d4a7682))  - (goliatone)
- Menu builder and menu items ([8903513](https://github.com/goliatone/go-admin/commit/8903513710650df4a9755e91f4cde0924c3b0c63))  - (goliatone)
- Quickstart sie ([30b5af0](https://github.com/goliatone/go-admin/commit/30b5af046e9e0fcbeef53f04d0d5841ea73eb500))  - (goliatone)
- Menu builder and cms pages ([9c5fa6c](https://github.com/goliatone/go-admin/commit/9c5fa6c3c826e7b4543b553e0184518851538573))  - (goliatone)
- Admin content navigation ([a11c97a](https://github.com/goliatone/go-admin/commit/a11c97a42bd74ded6147ff6197473145a690a702))  - (goliatone)
- Templates for site content ([3260254](https://github.com/goliatone/go-admin/commit/32602548d7269ea9b00d2ea937a433b30580f985))  - (goliatone)
- Build support for public site management ([b3badd9](https://github.com/goliatone/go-admin/commit/b3badd986b2bdef3abd3671a35e179cf1bd274a9))  - (goliatone)
- Support CMS menu entities ([792eb84](https://github.com/goliatone/go-admin/commit/792eb840130dcbe8b64109361239d3a54b6ec9e8))  - (goliatone)
- Udpated repository cms to handle menus ([7617714](https://github.com/goliatone/go-admin/commit/76177145f01e6e1c807dbe62f5cb415aae74b247))  - (goliatone)
- Site functionality ([fb6745b](https://github.com/goliatone/go-admin/commit/fb6745bb787421d38bd8677186db8d93066e4d6e))  - (goliatone)
- New menu builder func ([cd37107](https://github.com/goliatone/go-admin/commit/cd37107f33a4f00bd85435c58e7057c9abdf1829))  - (goliatone)
- Content type capabilities ([4edcb40](https://github.com/goliatone/go-admin/commit/4edcb40e380a5059cf9398a49a8f4a431876dc51))  - (goliatone)
- Expose FSM workflow engine ([a42248c](https://github.com/goliatone/go-admin/commit/a42248c936ecca178642e062fb2b5d3296c7106c))  - (goliatone)
- Integrate flow machine with cms ([dc9190f](https://github.com/goliatone/go-admin/commit/dc9190fb77f1e1b16585a8356217c5088becfa79))  - (goliatone)
- New error mapping ([c10ef40](https://github.com/goliatone/go-admin/commit/c10ef408456884d48cbe75a2d28c978269ce437d))  - (goliatone)
- Machine ID to panel ([9d34161](https://github.com/goliatone/go-admin/commit/9d34161beaaf920188de95a08ba3fde0d8d99c39))  - (goliatone)
- Correlation IDs to context ([9676f1e](https://github.com/goliatone/go-admin/commit/9676f1e7d59247a18002e31ca3ad4e01048f8de4))  - (goliatone)
- Integrate workflow and activity in admin ([b642ed7](https://github.com/goliatone/go-admin/commit/b642ed796fff8482790f14da9fa7d4c162357a2d))  - (goliatone)
- Integrate activity with fsm ([ef11abb](https://github.com/goliatone/go-admin/commit/ef11abb5f4e01962b753bc8f10641ff9fa5aaa12))  - (goliatone)
- Workflot fsm ([b16d733](https://github.com/goliatone/go-admin/commit/b16d73361eb2ceada761d7c2c6d7f931c706e189))  - (goliatone)
- Session claims to raduce scope ([f4c1c03](https://github.com/goliatone/go-admin/commit/f4c1c032c04761ae93026ef2fe81b65c22454fed))  - (goliatone)
- Track request IP ([d7f531c](https://github.com/goliatone/go-admin/commit/d7f531cadc89621c74fb41bd8fd533271d7a002c))  - (goliatone)
- Update toast manager ([b5f88a2](https://github.com/goliatone/go-admin/commit/b5f88a2fa211cf30db275f98b545b6f521bd1711))  - (goliatone)

## <!-- 2 -->🚜 Refactor

- Rename content type environment to channel ([bea4100](https://github.com/goliatone/go-admin/commit/bea4100a374186795dcf4e824475707b76831bdf))  - (goliatone)
- Remove old legacy code ([47a7545](https://github.com/goliatone/go-admin/commit/47a75452b595d53e0b8a3928abffac0b02c4a0fa))  - (goliatone)
- Remove use of os.Getenv from package code ([2b4f33c](https://github.com/goliatone/go-admin/commit/2b4f33c5c7afbd222ae4b8ad9e902817d5a77e92))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.25.0 ([7bc697b](https://github.com/goliatone/go-admin/commit/7bc697b25d9c0dfeb4baed190d0828d41474114d))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Udpate docs ([fb0efe4](https://github.com/goliatone/go-admin/commit/fb0efe4291767118520711d68194ee7d2bd691a7))  - (goliatone)
- Update deps ([48b9052](https://github.com/goliatone/go-admin/commit/48b90523d5aabad2906a2bd907471eb475f43bcf))  - (goliatone)
- Update tests ([923f967](https://github.com/goliatone/go-admin/commit/923f967607f1ff9013ce6e3f8a6192f3ea31de19))  - (goliatone)
- Update examples ([0dfc904](https://github.com/goliatone/go-admin/commit/0dfc90469b1e1a85ca9f2f039338df8a20fb5aba))  - (goliatone)
- Udpate example ([c9dd0aa](https://github.com/goliatone/go-admin/commit/c9dd0aaad47b4328fa84b433dcabf28700bc5736))  - (goliatone)
- Update docs ([2cfa5a0](https://github.com/goliatone/go-admin/commit/2cfa5a02cc743e3671f58122dd9dddb739e5e91b))  - (goliatone)
- Update test ([37397ab](https://github.com/goliatone/go-admin/commit/37397ab58bf17b4c42ff9c81e19b527a1d3a52ce))  - (goliatone)
- Update format ([01c72e9](https://github.com/goliatone/go-admin/commit/01c72e964c3e514cf64dddf51debb00de34dbdf8))  - (goliatone)
- Update readme ([61ffeb3](https://github.com/goliatone/go-admin/commit/61ffeb3cd6a7e0bec6ab03cef2cf6371a96c4d3f))  - (goliatone)
- Udpate tests ([c234599](https://github.com/goliatone/go-admin/commit/c234599ff091a72328259dd24b1015e90a567743))  - (goliatone)

# [0.25.0](https://github.com/goliatone/go-admin/compare/v0.24.0...v0.25.0) - (2026-02-20)


New minor release: v0.25.0

## <!-- 1 -->🐛 Bug Fixes

- Merge panel action context ([db13902](https://github.com/goliatone/go-admin/commit/db13902a0bd780278888d0ba1ddb454025e72a7e))  - (goliatone)
- Env management in cms blocks ([ca2b841](https://github.com/goliatone/go-admin/commit/ca2b8410f7c7f31ead581234a838fdf7cf518195))  - (goliatone)
- Compact perms in session ([b754a68](https://github.com/goliatone/go-admin/commit/b754a687eaa349857983cc502653ee7b8263d520))  - (goliatone)
- Render routes using serializer ([088c662](https://github.com/goliatone/go-admin/commit/088c6620c24460b9e422ed5346bf5b9e6f914402))  - (goliatone)
- Render debug module using template view ([d0c8250](https://github.com/goliatone/go-admin/commit/d0c8250eba262a5c905c5b57dadbccda52dc8fac))  - (goliatone)
- Perms cache to prevent query amplification ([9d07222](https://github.com/goliatone/go-admin/commit/9d0722257791d47ad4e0d00f9fce6f6fa4d51e5e))  - (goliatone)
- Error messages ([4baf454](https://github.com/goliatone/go-admin/commit/4baf454c5a69e2e4e8f22297a391f26885345c60))  - (goliatone)
- Auth session setup to preven max length header error ([db96084](https://github.com/goliatone/go-admin/commit/db960848cfbecc24aa2d8a6c586ce370d58abfa7))  - (goliatone)
- Update how we loop and find block items ([d13bf43](https://github.com/goliatone/go-admin/commit/d13bf43ada12ef7e4394bec5cda8d31787bd0665))  - (goliatone)
- Explicit error ahndler and rendering ([63dd25b](https://github.com/goliatone/go-admin/commit/63dd25b8ccc721928e15a38617f609df7c1e23cc))  - (goliatone)
- Environment handling in selector ([59f4bd7](https://github.com/goliatone/go-admin/commit/59f4bd7445d4e04e42fd0c2999eae75f84c7f92e))  - (goliatone)
- Settings menu item registration ([83b48f3](https://github.com/goliatone/go-admin/commit/83b48f31183ee8e520bdf4f7c52e521d959581bb))  - (goliatone)
- Translation readiness ([4e3ad07](https://github.com/goliatone/go-admin/commit/4e3ad07a62f614cbf243a83b00b8ff942b5ca50d))  - (goliatone)
- Translation wiring ([257fd04](https://github.com/goliatone/go-admin/commit/257fd04604a80bbf5a057b520513f2527aa39948))  - (goliatone)
- Gate errors ([8d34306](https://github.com/goliatone/go-admin/commit/8d34306dca31816772ae88aa94dc5005294d5b78))  - (goliatone)
- Sync translation queue for panel ([cae2ea1](https://github.com/goliatone/go-admin/commit/cae2ea1f1c42bc1c8911bf4e66c95ad28bef1943))  - (goliatone)
- Aling UI routes with capabilities and falgs ([bca095e](https://github.com/goliatone/go-admin/commit/bca095e1644bc1801b8fa8d218a4eedaa9bacc73))  - (goliatone)
- Boot bindings for translations ([e3c919e](https://github.com/goliatone/go-admin/commit/e3c919e9d4d2c1b144d2ecc7f97af5f9df2ae982))  - (goliatone)
- Translation UI wiring ([95eab9b](https://github.com/goliatone/go-admin/commit/95eab9baf62f5dbb617aa512f975bad375f64e64))  - (goliatone)
- Include req context in ui feature context ([ec65647](https://github.com/goliatone/go-admin/commit/ec65647cd0c104ba4aaa5aafe97dbbf8022d3249))  - (goliatone)
- Translation capabilities wiring ([d58251e](https://github.com/goliatone/go-admin/commit/d58251ee35e1f0a34fbbf8dad7ec286d448a10a5))  - (goliatone)
- Translation ui ([d4341e3](https://github.com/goliatone/go-admin/commit/d4341e3107bf28c658fdb99a20272f92e4ce5944))  - (goliatone)
- Datatable translation integration ([52d3f8e](https://github.com/goliatone/go-admin/commit/52d3f8e2598917bb2b05039b68c2058e0354fc62))  - (goliatone)
- Disable tpl debug by default ([ea1f8fc](https://github.com/goliatone/go-admin/commit/ea1f8fc117d54e1b547c8351209b0be309866148))  - (goliatone)
- Coordinate system for preview ([0ae4d64](https://github.com/goliatone/go-admin/commit/0ae4d649b98f8f5f5b577f9388f5cc0357baee75))  - (goliatone)
- Parsing for content ([27bbc64](https://github.com/goliatone/go-admin/commit/27bbc64c9c950882fb0b914edd091e2b2b3e1b1d))  - (goliatone)
- Menu item prevent double parent ([66cd533](https://github.com/goliatone/go-admin/commit/66cd53352aeda98df28399c318337bdaf687779a))  - (goliatone)
- Update cms adapter ([84a1a72](https://github.com/goliatone/go-admin/commit/84a1a726bfecc36d8f097b179beb98f177830448))  - (goliatone)
- Persistence CMS error ([4397650](https://github.com/goliatone/go-admin/commit/4397650015629950623fc7e2a77b5835be407470))  - (goliatone)
- Add default content parent perms ([a1d78be](https://github.com/goliatone/go-admin/commit/a1d78beaf72bebccde8bfa6e7d5cba850283c612))  - (goliatone)
- Include ui feature context ([0cebf7e](https://github.com/goliatone/go-admin/commit/0cebf7e8100dc47523598fd8f55da9f118c2b473))  - (goliatone)
- Check for bulk user import before binding ([f664b5b](https://github.com/goliatone/go-admin/commit/f664b5bf90593b0f886957fe6fc07de56f2b8f13))  - (goliatone)
- Content type builder include env in routes ([d076aab](https://github.com/goliatone/go-admin/commit/d076aab6bac522f37dfb3924e5f76e8bf9680d0b))  - (goliatone)
- Agreemtn ([71b1108](https://github.com/goliatone/go-admin/commit/71b1108bb7e28f17a77db34deb2c642b287ca8a3))  - (goliatone)
- Content type routes ([1b43cc2](https://github.com/goliatone/go-admin/commit/1b43cc2fe3b5c9ff194e04f63b6658d2b4fefdf7))  - (goliatone)
- Biuld seed menu ([b73b33d](https://github.com/goliatone/go-admin/commit/b73b33d0926091babcc9faed80e0070b41bcb205))  - (goliatone)
- Include asset_base_path to view context ([7e66e14](https://github.com/goliatone/go-admin/commit/7e66e144168dac0be5613479a1ad5b9494c0ff40))  - (goliatone)
- Check for command bus enabled ([7d8ae3b](https://github.com/goliatone/go-admin/commit/7d8ae3b5cf626434f8671e22566e25e467f6d9dc))  - (goliatone)
- Implement route shadowing guard for dev ([c6d60b6](https://github.com/goliatone/go-admin/commit/c6d60b637bfa2d7b27e61c435b6a473ae5e749a3))  - (goliatone)
- Quickstart error fiber handler ([97fa4c0](https://github.com/goliatone/go-admin/commit/97fa4c096d7a418d193319cb43f9fed99b6f3615))  - (goliatone)
- Remove unused code ([4d80bd9](https://github.com/goliatone/go-admin/commit/4d80bd912e4bfadbae5f1352e0d584e79e5b6995))  - (goliatone)
- Use asset base path ([994c891](https://github.com/goliatone/go-admin/commit/994c891ab3ca9285d4eab70d0f2c124ff9506b11))  - (goliatone)
- Include and wire activity and preview features ([b1e30f1](https://github.com/goliatone/go-admin/commit/b1e30f1caeb8eac751f38d418e54d7a64bc68335))  - (goliatone)
- Better error codes ([bf5b130](https://github.com/goliatone/go-admin/commit/bf5b13087f35d4347bcbe4f22a572ed99063d40a))  - (goliatone)
- Prevent empty session info by adding fallback handler ([a9a617d](https://github.com/goliatone/go-admin/commit/a9a617d8afde958ee0d5abbff574466dc105805a))  - (goliatone)
- Support canonical top fields ([4f552ca](https://github.com/goliatone/go-admin/commit/4f552ca45320fd0449fe1bbc079a254ceaace3c4))  - (goliatone)
- Content route check for templates before click ([3a37c72](https://github.com/goliatone/go-admin/commit/3a37c72973a9bb9901c171198225a0791753cdf9))  - (goliatone)
- Remove merge fields from repo ([e2202d8](https://github.com/goliatone/go-admin/commit/e2202d81b829b52695ab375fd21a9b31244d22be))  - (goliatone)
- Handle fiber error and provide proper error code ([55a8386](https://github.com/goliatone/go-admin/commit/55a838699d4f621314343e2cc43ab69cba72d92f))  - (goliatone)
- Boot transition workflow handler ([9b10a61](https://github.com/goliatone/go-admin/commit/9b10a6196bbedf813d108d47052f9143ae8a1006))  - (goliatone)
- Clean up ([1f71dc5](https://github.com/goliatone/go-admin/commit/1f71dc58881a26a1cd3decda09425a1f2d7144b5))  - (goliatone)
- Content filtering wiring ([cfda1e2](https://github.com/goliatone/go-admin/commit/cfda1e26a7bc3ce9a4c46bec1a6dfca5f255b1da))  - (goliatone)
- Get user id from actor in preferences ([a3b5540](https://github.com/goliatone/go-admin/commit/a3b5540acf7a282915edf5b6174fa42c07df483a))  - (goliatone)
- Role handling in user record ([4573aa1](https://github.com/goliatone/go-admin/commit/4573aa1bdd6cdf51b69ece4689a8eae50f0ca3cf))  - (goliatone)
- Include payload, errors and other meta in bulk action ([1c62bcb](https://github.com/goliatone/go-admin/commit/1c62bcbf799e174f838afc2b5606bca6dfb4db58))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.25.0 ([d496d13](https://github.com/goliatone/go-admin/commit/d496d13b8155a24ced6b10306e99f47d43cc1392))  - (goliatone)

## <!-- 16 -->➕ Add

- Content list include translation setup ([582b573](https://github.com/goliatone/go-admin/commit/582b573dc77be60bf3d5e5e3ce0ea70000917c6b))  - (goliatone)
- User roles ([ab9c6de](https://github.com/goliatone/go-admin/commit/ab9c6de7b2bec41e5a822c47503d3404026630a8))  - (goliatone)
- Payload for matrix setup ([67b412b](https://github.com/goliatone/go-admin/commit/67b412b0ab0741e00b632e9f6f1d96b16876ee43))  - (goliatone)
- Udpated routes ([b71ea59](https://github.com/goliatone/go-admin/commit/b71ea591d9ca9ce09977ff217b8896376d7c5128))  - (goliatone)
- Permission matrix form gen component ([9b1c26c](https://github.com/goliatone/go-admin/commit/9b1c26cc4a33457c169d504bacfc3c935ad1ce7d))  - (goliatone)
- Translation binding queue ([60332ee](https://github.com/goliatone/go-admin/commit/60332eec73d4107920107607e9c5a930c648b55c))  - (goliatone)
- Translation queue updates ([48fc412](https://github.com/goliatone/go-admin/commit/48fc41200f754231daf3ca44483a8f334825fa3f))  - (goliatone)
- Formgen updates for translation and content ([b8f371d](https://github.com/goliatone/go-admin/commit/b8f371d13507b119e609891b6132ca9cccc7056c))  - (goliatone)
- Internal widget codes ([55f8c10](https://github.com/goliatone/go-admin/commit/55f8c100b79bcbc81c1c4087aa127cea66239638))  - (goliatone)
- Widget codes ([77d3c72](https://github.com/goliatone/go-admin/commit/77d3c7298e410bb315c017f8f9c3059f43c2f6ad))  - (goliatone)
- Template view helper ([cac2f0e](https://github.com/goliatone/go-admin/commit/cac2f0e7d5afb64a79889e1d7c26890de607eae1))  - (goliatone)
- Content type diagnostic for Doctor ([7f2547c](https://github.com/goliatone/go-admin/commit/7f2547c2213855f76392cb258e4c24c6a550a55f))  - (goliatone)
- Update facade to expose tpyes ([38de930](https://github.com/goliatone/go-admin/commit/38de9302670e113ff0a530aad68fafe6f5883129))  - (goliatone)
- Template render helper ([bbd6988](https://github.com/goliatone/go-admin/commit/bbd6988bd55fbdbd14b106fe6debb22a9c62b4fb))  - (goliatone)
- Service api workflow ([6812de3](https://github.com/goliatone/go-admin/commit/6812de374b66534465c762075a6cd113749e3f3a))  - (goliatone)
- Update templates to use SSR and hydration flow ([cd1a88d](https://github.com/goliatone/go-admin/commit/cd1a88dc6531c75b50e904dcf7034a9dc23d614c))  - (goliatone)
- Doctor panel and doctor helper ([63acd3a](https://github.com/goliatone/go-admin/commit/63acd3a5af516435fc9a20dfdfab89985f65a218))  - (goliatone)
- Content type builder ([a434ac6](https://github.com/goliatone/go-admin/commit/a434ac65f6eb3443162aad2c7d89396942af4ea1))  - (goliatone)
- Doctor panel ([03b9df7](https://github.com/goliatone/go-admin/commit/03b9df7b9a1b90a83e2d02df29f91b760cdff1ce))  - (goliatone)
- Cms env repository handle cases ([73c1e57](https://github.com/goliatone/go-admin/commit/73c1e57e250fee5af3a219862b669f5664d51ff8))  - (goliatone)
- Generate facade vs manual update ([041e8b4](https://github.com/goliatone/go-admin/commit/041e8b4cec7927e72b8d59e50121ca085fe8c671))  - (goliatone)
- Internal primite helpers ([f6aebaf](https://github.com/goliatone/go-admin/commit/f6aebafd843c8fbae9665cbe39c24855160d5a7c))  - (goliatone)
- Make menu collapsible ([8bd9b79](https://github.com/goliatone/go-admin/commit/8bd9b79bbb104798e8800f04597d3957f561c972))  - (goliatone)
- Resolve admin preference api ([546800c](https://github.com/goliatone/go-admin/commit/546800c4e8dadfc15d8b990dda14b0cb6eb7376e))  - (goliatone)
- State management for datable ([e4f94a0](https://github.com/goliatone/go-admin/commit/e4f94a03c53c4349576b1d6f67143de572ba114e))  - (goliatone)
- State management store ([0bc4fc2](https://github.com/goliatone/go-admin/commit/0bc4fc2985f0764f410ccd64e3051578b9c2998e))  - (goliatone)
- Translation readiness wiring ([b8a1301](https://github.com/goliatone/go-admin/commit/b8a130194e4b9aae39d1901ca3d00dcaa0a8fff4))  - (goliatone)
- Tools module ([e32aaa2](https://github.com/goliatone/go-admin/commit/e32aaa2e209153532cca4280a4cdfe795602dfe9))  - (goliatone)
- Maange translations in cms repo ([39bbd4b](https://github.com/goliatone/go-admin/commit/39bbd4b1508554a58206ba4fb412a6d599487e54))  - (goliatone)
- Updated client code ([6552c5c](https://github.com/goliatone/go-admin/commit/6552c5cf0680ac2db5dc72502388307cb583c7bf))  - (goliatone)
- Module registration for translation ([e551206](https://github.com/goliatone/go-admin/commit/e551206e3c5eb175a85f3e840b02b9f8f61e4489))  - (goliatone)
- Canonical policy for translation ([d8c4d28](https://github.com/goliatone/go-admin/commit/d8c4d28003f6d914a5365ee997d4530620cf767d))  - (goliatone)
- Validation run of translation setup ([740f2d2](https://github.com/goliatone/go-admin/commit/740f2d27fce3d8e3ae39cc7a71c400416114ffd6))  - (goliatone)
- Translation capabilities handling ([364ea10](https://github.com/goliatone/go-admin/commit/364ea10b129c45975649849c390aee08ad890684))  - (goliatone)
- Mangae disable nav items ([6290024](https://github.com/goliatone/go-admin/commit/62900247cb5e77ca96593eff8f9b04bebf8af7f8))  - (goliatone)
- Api URL helpers ([18a4140](https://github.com/goliatone/go-admin/commit/18a4140da52ff5508478a9f2a7d0dcdc7c029c68))  - (goliatone)
- Translation wiring setup ([9f0c83e](https://github.com/goliatone/go-admin/commit/9f0c83e6a5c90afbac876149cbe8fcbcd986de09))  - (goliatone)
- Translation module exposure ([490fc43](https://github.com/goliatone/go-admin/commit/490fc43309c03b10f1f1ab785e74ee7b32c73ef7))  - (goliatone)
- Updated datatable features ([31d1019](https://github.com/goliatone/go-admin/commit/31d1019dd43260f51c4b3924663d5eea29b29c0a))  - (goliatone)
- Update client setup ([93623df](https://github.com/goliatone/go-admin/commit/93623dfdb4dcb1e16ba167bb8540467455ab0161))  - (goliatone)
- Translation UI ([38ac445](https://github.com/goliatone/go-admin/commit/38ac445d37555db739adbc9b18d7dac18b89b702))  - (goliatone)
- Wire translation UI ([cf7ad89](https://github.com/goliatone/go-admin/commit/cf7ad8966d6df5d5e5474d1b0b11198ebe67ec47))  - (goliatone)
- Content translation UX routes ([5000a92](https://github.com/goliatone/go-admin/commit/5000a92e15c260f7e6610c48805f26b5dfaff925))  - (goliatone)
- Register translation dashboard ([b47c814](https://github.com/goliatone/go-admin/commit/b47c81464af2f05ab083fe8be793a1e5a54e8018))  - (goliatone)
- View capabilities ([373d915](https://github.com/goliatone/go-admin/commit/373d9151990bf0739ab55907aed0d59776ee7b4d))  - (goliatone)
- Register translation UI routes ([acd331c](https://github.com/goliatone/go-admin/commit/acd331c58c25ab77284da45e9e8f41eb890a45b7))  - (goliatone)
- Missing translation dashboard ([ab45fd0](https://github.com/goliatone/go-admin/commit/ab45fd0b3aad2a5cabc42184b903c7d81e599349))  - (goliatone)
- Translation bindings ([669410c](https://github.com/goliatone/go-admin/commit/669410cec1d51219d17b7129c0fb37262beb35f8))  - (goliatone)
- Client translation code ([0fb4b62](https://github.com/goliatone/go-admin/commit/0fb4b62db4b559eec0eda51303dd9f3472f95a7b))  - (goliatone)
- Translation urls ([ffdda62](https://github.com/goliatone/go-admin/commit/ffdda62054adc79d75df1d7708ee551ce0880431))  - (goliatone)
- Translation capabilites in context ([a2e6af6](https://github.com/goliatone/go-admin/commit/a2e6af613600148de6bfc18984eb4397cef470bb))  - (goliatone)
- Update boot sequence ([678bfce](https://github.com/goliatone/go-admin/commit/678bfce46c7d1ec2cc558b94bb193182ea0401e2))  - (goliatone)
- Translation exchange support new flow ([d0cfd51](https://github.com/goliatone/go-admin/commit/d0cfd515c5581b201d13dc278b14e50db0112695))  - (goliatone)
- Transition error mapping ([fc7a6c1](https://github.com/goliatone/go-admin/commit/fc7a6c11d43e95ee27aca5643bb9366bae5c8493))  - (goliatone)
- Auto save conflict error ([e166fd2](https://github.com/goliatone/go-admin/commit/e166fd262cfb531ba0f244e937fcc9e322ec6101))  - (goliatone)
- Add action boot setup ([6af04f5](https://github.com/goliatone/go-admin/commit/6af04f58c944b43fcfffc1bf322abe5441398a3d))  - (goliatone)
- Boot translation queue ([bf608bc](https://github.com/goliatone/go-admin/commit/bf608bc04f74e7581c59a6e9aecaf501fabb1cd8))  - (goliatone)
- Action disable reason code feature disabled ([f0761c5](https://github.com/goliatone/go-admin/commit/f0761c5dea11dcfa6e62cf65a1ef36d8206d4687))  - (goliatone)
- Datatable translation featues ([dad3c53](https://github.com/goliatone/go-admin/commit/dad3c53928eadcf9c9e19f541c98120d30b8603f))  - (goliatone)
- Admin boot translation queue step ([767fb4e](https://github.com/goliatone/go-admin/commit/767fb4e57f76061cf466004b3cef61a765baf022))  - (goliatone)
- Admin autosave conflict ([f7ceab3](https://github.com/goliatone/go-admin/commit/f7ceab3ddff87dd0dacd639eccab55a7097b4361))  - (goliatone)
- UI for translation ([6d9bc6b](https://github.com/goliatone/go-admin/commit/6d9bc6b8f1a8445ac96939a599b16e49ff3163ed))  - (goliatone)
- Module startup policy ([a7c4db1](https://github.com/goliatone/go-admin/commit/a7c4db1922ece438bed85483bb5a404de0412fba))  - (goliatone)
- Action state reason codes ([5444533](https://github.com/goliatone/go-admin/commit/544453312bdff5258b192c9491269d388de008d0))  - (goliatone)
- Oauth needs re-auth ([8b79c6b](https://github.com/goliatone/go-admin/commit/8b79c6b7b32cdd21eeccb4561ad494b41b190e18))  - (goliatone)
- Update templates ([988719b](https://github.com/goliatone/go-admin/commit/988719bd3a23787fe3a3b5d7ed92a3af4024322c))  - (goliatone)
- Oauth token policy ([841c3d3](https://github.com/goliatone/go-admin/commit/841c3d38468804be6456742ef422bebc1774ad55))  - (goliatone)
- Templates for resources ([b5a5ab0](https://github.com/goliatone/go-admin/commit/b5a5ab0e0816455097782678bf757f6582246897))  - (goliatone)
- Module service callback url ([1c98a90](https://github.com/goliatone/go-admin/commit/1c98a904fd821ebe7a6a33cfc63efdf15ef1c0f8))  - (goliatone)
- Transaction outbox ([5f598cd](https://github.com/goliatone/go-admin/commit/5f598cd483b15c882df628965e9a320eb3c87248))  - (goliatone)
- Services assets ([1ad1006](https://github.com/goliatone/go-admin/commit/1ad1006dc4b08b42fec64ad60b65fc744944adfb))  - (goliatone)
- Services module ([f3764c0](https://github.com/goliatone/go-admin/commit/f3764c02d7973647156fa4ccd244d425b49603fb))  - (goliatone)
- Flag to check persistence cms ([16ad2d4](https://github.com/goliatone/go-admin/commit/16ad2d456b6d83fe71d8f87e8536019b833c0526))  - (goliatone)
- Services UI ([d698352](https://github.com/goliatone/go-admin/commit/d698352f39e0717f12db9eef36b85d4c268fb0d6))  - (goliatone)
- Public and protected router ([3244d8b](https://github.com/goliatone/go-admin/commit/3244d8b7d6037fb44f66ffd4f518feb685932f02))  - (goliatone)
- Ensure menu integrity ([d9a5e1d](https://github.com/goliatone/go-admin/commit/d9a5e1d894b3242c5bc02207d8cdbef437cc38e7))  - (goliatone)
- Protected and public routes ([4561884](https://github.com/goliatone/go-admin/commit/4561884525fb3edbb3e5c5bf3dd86110eef0652d))  - (goliatone)
- Expose protected router ([8b48a2c](https://github.com/goliatone/go-admin/commit/8b48a2c9016a66178ec98a9d49cc1b6a8b9e20ee))  - (goliatone)
- Datatable column menu use filters and visual cues ([84ac117](https://github.com/goliatone/go-admin/commit/84ac117e01c60b398ae9aa0022480607f8b30464))  - (goliatone)
- Protected routes ([11e2a2f](https://github.com/goliatone/go-admin/commit/11e2a2f560d0049ad848107115440dbf12c6f00a))  - (goliatone)
- Menu integrity handler ([c0b6efb](https://github.com/goliatone/go-admin/commit/c0b6efb8551263a559ffed06494b163073f816d0))  - (goliatone)
- Workflow engine setup ([a475c69](https://github.com/goliatone/go-admin/commit/a475c692152573a812828e56c4507c63ee1757db))  - (goliatone)
- Panel entry mode ([ee305d7](https://github.com/goliatone/go-admin/commit/ee305d7b54f0ebb9661d6c9d727e2f33a0a5e9d7))  - (goliatone)
- Update entry model for profile for current user ([7d2aeea](https://github.com/goliatone/go-admin/commit/7d2aeea3720eb914802957af5d1cacdf661aa43b))  - (goliatone)
- Cms page record search matcher ([559ae7c](https://github.com/goliatone/go-admin/commit/559ae7ce0176a93c3d72347b311be1de8f642223))  - (goliatone)
- Settings bun repository defaults ([0522d4e](https://github.com/goliatone/go-admin/commit/0522d4e89f991a79a24592f8ceda1591e7956e2d))  - (goliatone)
- Panel tab scopes ([d72dc70](https://github.com/goliatone/go-admin/commit/d72dc7058a747f65b57ada59a5df1bf393b3ad3a))  - (goliatone)
- Debug panel for permissions ([0bad3b6](https://github.com/goliatone/go-admin/commit/0bad3b6fbb901f02bd005088091857671082ffe6))  - (goliatone)
- New workflow setup ([1cc7c99](https://github.com/goliatone/go-admin/commit/1cc7c995671b71e79df80428bd09a0895622202d))  - (goliatone)
- Workflow migraitons ([e452249](https://github.com/goliatone/go-admin/commit/e4522496f37eb6788a742e620b9845f6a5c03d68))  - (goliatone)
- Translation and permision handling work ([e5563d4](https://github.com/goliatone/go-admin/commit/e5563d42118dd6e6c43dc7e10171e8143952ed4e))  - (goliatone)
- With UI route mode to prefs module ([ad89db7](https://github.com/goliatone/go-admin/commit/ad89db799b1a917b7c162ea0048ddf3b1763f59f))  - (goliatone)
- Form fields to translation panel ([8e918b3](https://github.com/goliatone/go-admin/commit/8e918b390a24d091049dbc18f956891b9193e19e))  - (goliatone)
- Expose user panel configurator ([c3e0072](https://github.com/goliatone/go-admin/commit/c3e00725196baaa6befddcc823759385caaf7276))  - (goliatone)
- Module register for translation capabilities ([a4d0e97](https://github.com/goliatone/go-admin/commit/a4d0e978fb1f79295b1c7c8162b72e0d758d12d0))  - (goliatone)
- User import available/enabled to context ([daaf261](https://github.com/goliatone/go-admin/commit/daaf26130eb7fd362dda1532f0cdbe6b7fc684cf))  - (goliatone)
- Url helpers to resolve admin panel URL ([17bc0c7](https://github.com/goliatone/go-admin/commit/17bc0c7bfcf16f905eec9fc6bbb845284b04fdec))  - (goliatone)
- Bulk user import ([fb95c85](https://github.com/goliatone/go-admin/commit/fb95c856a90225666274c01bd29c157ea2aa728e))  - (goliatone)
- Admin translation capabilities ([f3a78a7](https://github.com/goliatone/go-admin/commit/f3a78a7bf73c30877e9b0004c1bf8499bc2e067d))  - (goliatone)
- Quickstart admin list contract ([191e578](https://github.com/goliatone/go-admin/commit/191e5788d3e44bc90eb62135ea1e93e6c479ce25))  - (goliatone)
- Quickstart view capabilities ([259a610](https://github.com/goliatone/go-admin/commit/259a610c3c4123f46dd7d985343b800301cc0b98))  - (goliatone)
- Permissions debug panel ([46f347f](https://github.com/goliatone/go-admin/commit/46f347fd3affd013a7ef43e7176686d6af70a51d))  - (goliatone)
- Filters and translations ([8aaf1c4](https://github.com/goliatone/go-admin/commit/8aaf1c4598e56d75f9ed9cac9a14f46b41c95232))  - (goliatone)
- Frontend tests ([7205028](https://github.com/goliatone/go-admin/commit/7205028cab4abdab404061ec7701f591ac121edc))  - (goliatone)
- Cms container include translations ([a9e7031](https://github.com/goliatone/go-admin/commit/a9e703105c6d1bb029488de5d725ee5bf993a8d9))  - (goliatone)
- Updated command messages ([dccbc66](https://github.com/goliatone/go-admin/commit/dccbc66202d40bfcd5edb22466ba1c8bd16a8e92))  - (goliatone)
- New translation errors ([eef55ad](https://github.com/goliatone/go-admin/commit/eef55ad6953ea804428b3d4ba2d50f697df331c2))  - (goliatone)
- CreateTranslation to admin cms ([3be1a4a](https://github.com/goliatone/go-admin/commit/3be1a4a6dc32ab3025f27818c9c1967b20767583))  - (goliatone)
- Bulk action for user module ([0aadcfe](https://github.com/goliatone/go-admin/commit/0aadcfebc99bd4630190b2787382f2e6647470bc))  - (goliatone)
- Facade expose translation service ([c9ad91d](https://github.com/goliatone/go-admin/commit/c9ad91d74e87cbef286b2385b576f35df53b93c0))  - (goliatone)
- Updae vite build ([d8e2da5](https://github.com/goliatone/go-admin/commit/d8e2da58e246a6ea585a79f5026ed511c9a54da8))  - (goliatone)
- Content entry routes ([9bc08e7](https://github.com/goliatone/go-admin/commit/9bc08e7d5912ef14bbd7843c42e2f2a1aec2d61f))  - (goliatone)
- Admin boot handle label normalizaiton ([26d25d8](https://github.com/goliatone/go-admin/commit/26d25d8cb2fdee22fe50ea234951c89c2fb35f3a))  - (goliatone)
- Route conflict support ([8f845df](https://github.com/goliatone/go-admin/commit/8f845df3c18a0c6615ae577ad6f5f3241bb073fe))  - (goliatone)
- Panel subresource ([c2860e6](https://github.com/goliatone/go-admin/commit/c2860e65f2353298df499b559ec6370884d377b4))  - (goliatone)
- Default template functions for panel URL ([3274b25](https://github.com/goliatone/go-admin/commit/3274b25a70de1667145faad7f813e86016c5ea4c))  - (goliatone)
- Resolve URL ([a0a2283](https://github.com/goliatone/go-admin/commit/a0a22836e1e7ec3041182c937069fe87147de8a1))  - (goliatone)
- Translation to panel ([46016c6](https://github.com/goliatone/go-admin/commit/46016c6d7c4650e07b98cd1fd1eca8fb6e0bd9d9))  - (goliatone)
- Check validation error for id, action, query, value ([28078c4](https://github.com/goliatone/go-admin/commit/28078c4eb8b7eaca0a9d34e908b1f9072252d7bd))  - (goliatone)
- Subresources for panel ([863a38a](https://github.com/goliatone/go-admin/commit/863a38a83de6fc375ac5ee753b7e78277a8e870b))  - (goliatone)
- Normalize create locale ([59d4113](https://github.com/goliatone/go-admin/commit/59d4113534f83a07a203cadb84a1c41b52343c8f))  - (goliatone)
- Create translation capability ([5c599d2](https://github.com/goliatone/go-admin/commit/5c599d2678933ad37b64bda062a9a0d3fb7a93b3))  - (goliatone)
- Implement translation queue ([9427bc7](https://github.com/goliatone/go-admin/commit/9427bc7a1fec49d8dc9d48a12026806a5d3ca922))  - (goliatone)
- Register template filter aliases ([fea6805](https://github.com/goliatone/go-admin/commit/fea68050aae180f33bde1d07e679d6ddf2366e0a))  - (goliatone)
- Translation auto create ([62bcdea](https://github.com/goliatone/go-admin/commit/62bcdeaf6e6440006814d4dcf4417d4b25b4b638))  - (goliatone)
- Tenant asset ([804f4b7](https://github.com/goliatone/go-admin/commit/804f4b79d5345fda29d92c3e4c40eb61a4ee1cb1))  - (goliatone)
- Object response ([67a4250](https://github.com/goliatone/go-admin/commit/67a4250ebd3a847e2a653980f87f336c5877e360))  - (goliatone)
- Template aliases ([49c79f8](https://github.com/goliatone/go-admin/commit/49c79f81c1a505b50433c7f684134b9abadc0c72))  - (goliatone)
- With path view context ([17a0391](https://github.com/goliatone/go-admin/commit/17a039198d882850cc60249d0a96e580c8534809))  - (goliatone)
- Translation detail ([72e76f5](https://github.com/goliatone/go-admin/commit/72e76f5f5a0e8996d5fa9a2f95f80a22b0fcb115))  - (goliatone)
- Admin layout view context api ([63735f7](https://github.com/goliatone/go-admin/commit/63735f777e9f6f1ba3f6e8a1d64c8f1596fe49ca))  - (goliatone)
- Helper method to commands ([01612f3](https://github.com/goliatone/go-admin/commit/01612f386f28a56522f56af2ce2881c7c3bc8eea))  - (goliatone)
- Ensure cms field projection ([705ecba](https://github.com/goliatone/go-admin/commit/705ecba0dcb56d60b50cc7400f71e227393ad96f))  - (goliatone)
- Validate panel activity wiring ([e8b31a6](https://github.com/goliatone/go-admin/commit/e8b31a6876f1ef8cac7f99fd63c42c111b85c20a))  - (goliatone)
- View context paths ([86a125f](https://github.com/goliatone/go-admin/commit/86a125fdc1ff8afb6bd4a3a4ab7edd9f9c472ea4))  - (goliatone)
- Icon service ([1649282](https://github.com/goliatone/go-admin/commit/164928259966bf12302d7234f349723f8727b5b0))  - (goliatone)
- Translation helpers ([35bd985](https://github.com/goliatone/go-admin/commit/35bd9856cd2c2e1810f14321e1a0bac4f7dc4c39))  - (goliatone)
- Cms content list ootpions using projected fields ([fca9ae5](https://github.com/goliatone/go-admin/commit/fca9ae57509a3fe21a5677f62794baa71c72bb42))  - (goliatone)
- Better error handling for translations ([e25fc52](https://github.com/goliatone/go-admin/commit/e25fc523ac37911bcdd8c265603a764e9f144b27))  - (goliatone)
- Translation templates and better layout handling ([1943202](https://github.com/goliatone/go-admin/commit/194320273bd3aa213dcf101d28c3ecf692a26fb2))  - (goliatone)
- Panel add action scope, icons ([5acdb8a](https://github.com/goliatone/go-admin/commit/5acdb8a7200358cb68ee7aa3e2b6d0af1aeb4c8f))  - (goliatone)
- Build admin layout view with context ([915afd0](https://github.com/goliatone/go-admin/commit/915afd02afa6e33246c135dbbb41ce0dc025c817))  - (goliatone)
- Activity reload enabled ([bf4eb0f](https://github.com/goliatone/go-admin/commit/bf4eb0febf1d455d6c8c89f0072ac825381a3705))  - (goliatone)
- Logger provider to boot ([f871420](https://github.com/goliatone/go-admin/commit/f871420a5588d76007f3604e2bbb9919cf584d00))  - (goliatone)
- Build debug session snapshot ([57c9dbe](https://github.com/goliatone/go-admin/commit/57c9dbee239f29f849a6f1aee3b1a62a512e1fb7))  - (goliatone)
- Build admin layout view context ([5137361](https://github.com/goliatone/go-admin/commit/51373617ffd66598d62ccc6a03fc7f755fa73fe2))  - (goliatone)
- Icon management in admin ([8ff5f0f](https://github.com/goliatone/go-admin/commit/8ff5f0ff6ab6a5f31801cd8c8e578c988d6cf147))  - (goliatone)
- Support translation boot ([f3c4f4b](https://github.com/goliatone/go-admin/commit/f3c4f4bd45ac8e25bdd5e1ddc1eda22cde362718))  - (goliatone)
- Export async use new logger API ([841c129](https://github.com/goliatone/go-admin/commit/841c129a1e7b3bb281614e84dc94ec027c4281c5))  - (goliatone)
- Support for random icons ([5e2fd34](https://github.com/goliatone/go-admin/commit/5e2fd341b81f7d25a2f942a46187b755f6a4db3f))  - (goliatone)
- Render menu icon using helper ([f32fe0c](https://github.com/goliatone/go-admin/commit/f32fe0c5cdc1a3b7f5c366f8583ad74da8390f7f))  - (goliatone)
- Include context in UI routes ([54e3bcc](https://github.com/goliatone/go-admin/commit/54e3bcc9149e29931f67de65e91ce8d578cc124d))  - (goliatone)
- Translation readiness ([31b8ced](https://github.com/goliatone/go-admin/commit/31b8cede91556e5d8812439b60308b3eb3953760))  - (goliatone)
- Admin panel action wiring ([7f1ece8](https://github.com/goliatone/go-admin/commit/7f1ece866378773bd42de0f1fa837f340cb516d6))  - (goliatone)
- Layout view context ([724fc66](https://github.com/goliatone/go-admin/commit/724fc6643dde129e93b6cc08828505f99c56812b))  - (goliatone)
- Quickstart UI feature context ([3703ba1](https://github.com/goliatone/go-admin/commit/3703ba1b861ec4053a928451bb924138f0270d33))  - (goliatone)
- Quickstart translation feature ([97427e2](https://github.com/goliatone/go-admin/commit/97427e29302aeddf5d0d1e51b531c146e513e1dc))  - (goliatone)
- Upload handler ([7a31d8e](https://github.com/goliatone/go-admin/commit/7a31d8e9c98a51afbcb55f8a32fba1d3763ec1c8))  - (goliatone)
- Update action logic in menus ([30443f1](https://github.com/goliatone/go-admin/commit/30443f122f114e5a299bdadfa8e2b6b0630caa7a))  - (goliatone)
- Scoped logging ([6ef4741](https://github.com/goliatone/go-admin/commit/6ef47413939f6cf5a2793ef4eb2c32233e45749f))  - (goliatone)
- Debug view update filters ([34cc563](https://github.com/goliatone/go-admin/commit/34cc5635c24d176261fa3c6a04a0605ae5f35d03))  - (goliatone)
- Admin scoped logger ([21ab83c](https://github.com/goliatone/go-admin/commit/21ab83cd5f24e1a41b85914dc38ede8ee6508a92))  - (goliatone)
- Logger admin setup ([5116532](https://github.com/goliatone/go-admin/commit/5116532635d1591c756e64aadc247e08ce043e5c))  - (goliatone)
- Logger to placeholders ([94e40b0](https://github.com/goliatone/go-admin/commit/94e40b06deafcf3a2e2e7df4bb51b408b2570c75))  - (goliatone)
- Logger to regsitry ([b05f6de](https://github.com/goliatone/go-admin/commit/b05f6de0c1291c118e2becbb227aac6272db706f))  - (goliatone)
- Cms list option derived fields ([6a9acfd](https://github.com/goliatone/go-admin/commit/6a9acfdbb02b1b220f5a66d7c3c0984773ab1999))  - (goliatone)
- Integrate logger in bootstrap ([ad4bdeb](https://github.com/goliatone/go-admin/commit/ad4bdeb43a6190fe6932c5b6b4c2a9e4a1e85186))  - (goliatone)
- Better error handling in auth UI ([a15646d](https://github.com/goliatone/go-admin/commit/a15646d99ea35dbd50ba05f6d02d5c86e2ca802f))  - (goliatone)
- Content type route builder ([252f43a](https://github.com/goliatone/go-admin/commit/252f43aae0c77143f435b22ca1495f33edc79ce2))  - (goliatone)
- Quickstart loggin setup ([9158f07](https://github.com/goliatone/go-admin/commit/9158f07d45b935233393eb6e63bad6a30a636ec4))  - (goliatone)
- Attach debug log bridge ([183f89a](https://github.com/goliatone/go-admin/commit/183f89a16aa1b938603f668b9e0921e5f553c98a))  - (goliatone)
- Support for content fields ([6f3fe78](https://github.com/goliatone/go-admin/commit/6f3fe786b6849c7d962d43b4f1d76027434b97b1))  - (goliatone)
- Support for centralized logging ([90cdd3f](https://github.com/goliatone/go-admin/commit/90cdd3fefa93c02479e20d2d30698c0d4e85bc88))  - (goliatone)
- Feature unavailable handler ([6ae1f6b](https://github.com/goliatone/go-admin/commit/6ae1f6b39b54837615611a904e4a13ac8a8861d9))  - (goliatone)
- Provider commands to dashboard ([9b88597](https://github.com/goliatone/go-admin/commit/9b885977ca0c120a2870ea924efa8012150d49cf))  - (goliatone)
- Refactoring logging to integrate all packages ([6f06db8](https://github.com/goliatone/go-admin/commit/6f06db8da5196c6c169e2a10bc3ac4b8cff3a206))  - (goliatone)
- Content field sortable ([58362ed](https://github.com/goliatone/go-admin/commit/58362edd611e89a900dbc22897b4a9aa522e0502))  - (goliatone)
- Logger wiring for fiber server ([26c2b40](https://github.com/goliatone/go-admin/commit/26c2b409ea99e234cb3c4e0ab0ca5a213b23d43d))  - (goliatone)
- List records to handle datagrid ([42cffff](https://github.com/goliatone/go-admin/commit/42cffff5127d909dec3496e2f8f24e3a80f99682))  - (goliatone)
- Translation exchange ([8d679db](https://github.com/goliatone/go-admin/commit/8d679db540ccdd60c44c7422d6f5cbffc6da9cfd))  - (goliatone)
- Data migration ([40f8884](https://github.com/goliatone/go-admin/commit/40f88847d6204d53037c51b5e6c9ff8f82191e35))  - (goliatone)
- Translation routes for ui ([72c848f](https://github.com/goliatone/go-admin/commit/72c848f4334042c9e6524830a0a09f1b9f75f718))  - (goliatone)
- Transltaion queue ([d61b9e4](https://github.com/goliatone/go-admin/commit/d61b9e421f30a65531e0aff2e5d10bd23876833b))  - (goliatone)
- Translation bootstrap config ([c9df5fc](https://github.com/goliatone/go-admin/commit/c9df5fcd22c47462b4c5489eb65d06d4a5653816))  - (goliatone)
- Translation queue tabs ([3490d9c](https://github.com/goliatone/go-admin/commit/3490d9c9ca8ff5fc3d3da17cf0ed72d9a37241a3))  - (goliatone)
- Translation exchange ui ([9a0a53d](https://github.com/goliatone/go-admin/commit/9a0a53d0fba051a3d73747ff485c94676050785b))  - (goliatone)
- Translation queue ([91ebd18](https://github.com/goliatone/go-admin/commit/91ebd181daa472f05de337a7e57e735221c0da9e))  - (goliatone)
- Feature gates for translation exchange ([073ddab](https://github.com/goliatone/go-admin/commit/073ddab521fee8d028cf1540105cfb83ba61cb06))  - (goliatone)
- Translation workflow ([c534a03](https://github.com/goliatone/go-admin/commit/c534a03d2e9e21574f6584bbde02e89127d2ffe3))  - (goliatone)
- Transltaion workflow ([60e9740](https://github.com/goliatone/go-admin/commit/60e97403d6c4d7b490005143ff6ceb507c616bfb))  - (goliatone)
- Register translation widget ([969a0c9](https://github.com/goliatone/go-admin/commit/969a0c9e2e355dadd34b1dad619791184371808c))  - (goliatone)
- Feature check for translation exchagne ([bb2493e](https://github.com/goliatone/go-admin/commit/bb2493e678a42b6bbaa20195fb5f95f6cc96af29))  - (goliatone)
- Udpate error codes ([4550a48](https://github.com/goliatone/go-admin/commit/4550a48cc619bebe6e7a15f19fbdfdc9f41d9ce2))  - (goliatone)
- Translation preferences ([7a71563](https://github.com/goliatone/go-admin/commit/7a71563fa14261a1768e8d1c5e21595f49bfddd4))  - (goliatone)
- Feature setup ([b966e31](https://github.com/goliatone/go-admin/commit/b966e31c552cade74c131d77282d536c770508b6))  - (goliatone)
- Translation workflow setup ([bf9f7ea](https://github.com/goliatone/go-admin/commit/bf9f7ea4a54df129b7b377c3b5cc22b40117ef1e))  - (goliatone)
- Translation queue dashboard ([53e09a1](https://github.com/goliatone/go-admin/commit/53e09a165f901e756da46d3ed9eebe747815133b))  - (goliatone)
- Permission matrix setup ([e4cfc55](https://github.com/goliatone/go-admin/commit/e4cfc558f2a3a3c0a4af488d6dd7c9cacc904062))  - (goliatone)
- Translation queue, exchange, and assignment ([23d8968](https://github.com/goliatone/go-admin/commit/23d89680db738f0af1d1136e2b39b0a9c7120663))  - (goliatone)
- Support for bulk update users ([0cfc5c2](https://github.com/goliatone/go-admin/commit/0cfc5c2806ba7311a579cf01af8f0c01267239a2))  - (goliatone)
- Translation exchnge workflow ([b247a39](https://github.com/goliatone/go-admin/commit/b247a39d9f362af080a5ddf30de921a10d3808f8))  - (goliatone)
- Translation policy ([c443c51](https://github.com/goliatone/go-admin/commit/c443c51d6e52c8ea4657a2807fbb51418748684c))  - (goliatone)
- Udpated error codes for translation workflow ([f865c89](https://github.com/goliatone/go-admin/commit/f865c8939fba4bd9bd2680d47a6607639c967b70))  - (goliatone)
- Dashboard router register ([6f39742](https://github.com/goliatone/go-admin/commit/6f39742d437d3e61f4e7aa1c376cf4b3c6b88b3c))  - (goliatone)
- Bulk actions in panel definition ([2ff9cfa](https://github.com/goliatone/go-admin/commit/2ff9cfa7ba2e9003ae24432b0d2c86ae03f701af))  - (goliatone)
- Implement actions in panels ([dd8638b](https://github.com/goliatone/go-admin/commit/dd8638b9f1f5cc8a30d527dc8c048ebaca6c069b))  - (goliatone)
- Action payload validation ([1c35770](https://github.com/goliatone/go-admin/commit/1c35770bd481ff27aa64cbf7b69bd307839a6ed3))  - (goliatone)

## <!-- 2 -->🚜 Refactor

- Use widget name const ([90d52ac](https://github.com/goliatone/go-admin/commit/90d52ac9118c336cdfd5fa2c8fcdf77a57c62828))  - (goliatone)
- Dashboard use structs for widgets ([2bedc50](https://github.com/goliatone/go-admin/commit/2bedc50beebd46b53da23df568979ff4d786a60d))  - (goliatone)
- Dashboard rendering mode, SSR default ([6aae6f4](https://github.com/goliatone/go-admin/commit/6aae6f41f119f1bf146b5f91ea33450de1b8455e))  - (goliatone)
- Clean up code ([09f3f6d](https://github.com/goliatone/go-admin/commit/09f3f6d482a59700f4350f67ad16cfab964ed258))  - (goliatone)
- Make code more compact ([9c58c2d](https://github.com/goliatone/go-admin/commit/9c58c2dfd884314920a540760ab27fe2a61354bc))  - (goliatone)
- Use tree vs concrete content types ([64f6968](https://github.com/goliatone/go-admin/commit/64f6968fef75068347f974735138420627611e4c))  - (goliatone)
- Navigation setup ([408b340](https://github.com/goliatone/go-admin/commit/408b3404a5ead8a2f3e8bfe8e4947719c27e8be3))  - (goliatone)
- State management for datagrid ([c69f2d7](https://github.com/goliatone/go-admin/commit/c69f2d749af41237f06328e78906c0e96610d05f))  - (goliatone)
- Js out of templates ([3b871ed](https://github.com/goliatone/go-admin/commit/3b871ed9ac9055892eb82ac68c682329bb37aaa8))  - (goliatone)
- Use url manager ([7952dfb](https://github.com/goliatone/go-admin/commit/7952dfba89dcfe04afe903afe63d212ce5e2be90))  - (goliatone)
- Inject paths to view context ([be0ebdc](https://github.com/goliatone/go-admin/commit/be0ebdc6c7ba3eb613a7e63088f014d557f47f77))  - (goliatone)
- Translation capabilities model ([15777b9](https://github.com/goliatone/go-admin/commit/15777b9667fca9c6ed6858d1eac786949ba6d8c7))  - (goliatone)
- Router definition ([ba899b9](https://github.com/goliatone/go-admin/commit/ba899b90b7eccfcce54d983ac41603192dfe7f13))  - (goliatone)
- Resource views to incorporate latest features ([59cab9f](https://github.com/goliatone/go-admin/commit/59cab9f36f48ec5080302aecca4cb1979c6ffeb9))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.24.0 ([ab3950f](https://github.com/goliatone/go-admin/commit/ab3950fc3d82acea13fea967c37672bc9137068c))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Udpate tests ([e959a11](https://github.com/goliatone/go-admin/commit/e959a11ef442ff7a7f45defd75e119a93959c9c2))  - (goliatone)
- Update gitignore ([b868c32](https://github.com/goliatone/go-admin/commit/b868c32493ee1177e5f022af14e1567e94fe7bc4))  - (goliatone)
- Update guides ([d657861](https://github.com/goliatone/go-admin/commit/d6578611c44e66644b3e2d6ca76ae32c5ee98554))  - (goliatone)
- Update readme ([6f5ce11](https://github.com/goliatone/go-admin/commit/6f5ce11211254a5611b31908674df9e0caa818fe))  - (goliatone)
- Update examples ([7bfaac7](https://github.com/goliatone/go-admin/commit/7bfaac7bca6a6e30192abb30f8f6a179c77580fd))  - (goliatone)
- Update test ([acc658c](https://github.com/goliatone/go-admin/commit/acc658c77eaf05bf0656a903869c5df1c82f0d06))  - (goliatone)
- Update tasks ([f84d720](https://github.com/goliatone/go-admin/commit/f84d7203b9e1e75ad2edbc1f9e6a687dbbdfb938))  - (goliatone)
- Clean code ([e6fa5c0](https://github.com/goliatone/go-admin/commit/e6fa5c07f969fdb531d19b0d693b80f743c4a4a0))  - (goliatone)
- Update deps ([752be84](https://github.com/goliatone/go-admin/commit/752be845da069aa0e34c480437419383cb7e46f0))  - (goliatone)
- Update docs ([c8e3f41](https://github.com/goliatone/go-admin/commit/c8e3f411affac79a2b57646f52140fc94da1b908))  - (goliatone)
- Update task to check service contracts ([e0be5a4](https://github.com/goliatone/go-admin/commit/e0be5a458b138e433d4fd97fe652ff94e8ee1221))  - (goliatone)
- Udpate docs ([929bda9](https://github.com/goliatone/go-admin/commit/929bda9e5f269f8616a165f0f007e7a5948791a7))  - (goliatone)
- Update example ([1e6aad1](https://github.com/goliatone/go-admin/commit/1e6aad1fbef85d05616c442623d8102211d4b50f))  - (goliatone)
- Update format ([d39a099](https://github.com/goliatone/go-admin/commit/d39a099b8750ee8825a3709ce46d4fdb02a9a483))  - (goliatone)
- Udpate deps ([2568f43](https://github.com/goliatone/go-admin/commit/2568f43488f86f4c7abb76739e0a77c1e64d0462))  - (goliatone)
- Update tests ([75fcf6d](https://github.com/goliatone/go-admin/commit/75fcf6da3b445c6eaab6ba179a029e25c3343892))  - (goliatone)
- Ignore build hash ([9eb4936](https://github.com/goliatone/go-admin/commit/9eb4936f890ab40ac07b46ed9dc79c3629043085))  - (goliatone)
- Udpate example ([b50963e](https://github.com/goliatone/go-admin/commit/b50963ed11c8a5ca92cfc9c129f14e934a223ad6))  - (goliatone)
- Udpate readme ([7a22e77](https://github.com/goliatone/go-admin/commit/7a22e7767e3c9f4216a06c1192a714b30133178d))  - (goliatone)
- Clean up code ([7606bf1](https://github.com/goliatone/go-admin/commit/7606bf13852c43c8242ea4343a951546ac496fe7))  - (goliatone)

# [0.24.0](https://github.com/goliatone/go-admin/compare/v0.23.0...v0.24.0) - (2026-02-09)


New minor release: v0.24.0

## <!-- 1 -->🐛 Bug Fixes

- Normalize string value in blocks ([87d337f](https://github.com/goliatone/go-admin/commit/87d337f05921cefba8b6f7b171df29a1261bca7a))  - (goliatone)
- Blick item library picker ([9d5d9dd](https://github.com/goliatone/go-admin/commit/9d5d9dd4c98c5e841d525de3c92f196a0fde7213))  - (goliatone)
- Use patch options in repository ([8cf5798](https://github.com/goliatone/go-admin/commit/8cf5798c7fb49bd163335dc4d155956a2d211fc5))  - (goliatone)
- Serialize error before passing to template ([60005d6](https://github.com/goliatone/go-admin/commit/60005d6fff947587b56277067a402f2514c3d0b5))  - (goliatone)
- Use block library picker ([5fe374b](https://github.com/goliatone/go-admin/commit/5fe374b8c3dc8b7149cc1dd883d5afcb96852c16))  - (goliatone)
- Enforce preview in content routes ([3aa605d](https://github.com/goliatone/go-admin/commit/3aa605d7f835ed854e7e513570bc49070892d4bd))  - (goliatone)
- Public api path cleaning ([959feb8](https://github.com/goliatone/go-admin/commit/959feb837328042b6272b8bb7785c65ca297b67b))  - (goliatone)
- Explicit replace capabilities ([c61188f](https://github.com/goliatone/go-admin/commit/c61188f11f1f2b2d90f44b2aa7c5d724d2bf76e8))  - (goliatone)
- Filters and list setup ([a02cc0b](https://github.com/goliatone/go-admin/commit/a02cc0bf4c3fe41b482292fc778bb35c59972640))  - (goliatone)
- Dashboaard widgets ([f863f6e](https://github.com/goliatone/go-admin/commit/f863f6eb3ccb470ee003c771208c38c634f4fb88))  - (goliatone)
- Type editor item order, unified templates for resources ([3944b69](https://github.com/goliatone/go-admin/commit/3944b69d08646a9a7df82bd448e55cf566ef0339))  - (goliatone)
- Prevent multiple entries of the same widget on load ([054c364](https://github.com/goliatone/go-admin/commit/054c364a0bdcec8960e50c8ad4aa734bed69789d))  - (goliatone)
- Expose with translations and content list option in facace ([3dcd963](https://github.com/goliatone/go-admin/commit/3dcd963a18f50087066436fe1d0c73fa63deeea9))  - (goliatone)
- Use base list template ([abdb189](https://github.com/goliatone/go-admin/commit/abdb189e7020f31d2da32215fbff190aeab1f73f))  - (goliatone)
- Content build order, preview order ([c494244](https://github.com/goliatone/go-admin/commit/c4942449ab31ef122b6cbcb1108460fae9781244))  - (goliatone)
- User module icon ([ec1d4d6](https://github.com/goliatone/go-admin/commit/ec1d4d6b455a0227f7d92fb6f293dc79f3aacb30))  - (goliatone)
- Use generic route ([a2bbbb3](https://github.com/goliatone/go-admin/commit/a2bbbb336de5cc4b6ccb137c1f80f4493f0cf6a0))  - (goliatone)
- Rename menu items ([5091ce0](https://github.com/goliatone/go-admin/commit/5091ce0db9c34b496867e0eda85856754dcdb609))  - (goliatone)
- Register activity module from users module ([20a6635](https://github.com/goliatone/go-admin/commit/20a66353a85d009c880b1b320fc11db846282f68))  - (goliatone)
- Use snake_case for config ([e3ef3fc](https://github.com/goliatone/go-admin/commit/e3ef3fc7e2935334c5362c216659e05beb1d3706))  - (goliatone)
- Use api base route ([293a50b](https://github.com/goliatone/go-admin/commit/293a50b008f6a1cd9fdfc0ee9255b395b876e2c5))  - (goliatone)
- Debug console styling ([c17944b](https://github.com/goliatone/go-admin/commit/c17944b581be11bd1315126c8bcc15a7787d4977))  - (goliatone)
- Dynamic menu item position ([3204da5](https://github.com/goliatone/go-admin/commit/3204da5d0b469132120618922a19406d9743ca49))  - (goliatone)
- Update route helpers ([8e33b8a](https://github.com/goliatone/go-admin/commit/8e33b8a2c8f7462106d8261600dfeefa186561f6))  - (goliatone)
- Set base path in feature falgs module ([bfa25c4](https://github.com/goliatone/go-admin/commit/bfa25c41011320be96cfe9abf001e67b81aec888))  - (goliatone)
- Filter handling ([3129429](https://github.com/goliatone/go-admin/commit/3129429f01750a3e5a636bb1e0b7eb66a559a067))  - (goliatone)
- Run menu registration in order to catch strays ([5a2f65a](https://github.com/goliatone/go-admin/commit/5a2f65a54e09ecdd2b8c8278d6c2c10f7157ed16))  - (goliatone)
- Handling runtime assets ([3752b05](https://github.com/goliatone/go-admin/commit/3752b050eac5a94bf9d7425646275cd3b4f5981b))  - (goliatone)
- Admin handling missing menus ([585c01f](https://github.com/goliatone/go-admin/commit/585c01f321ffe3c4adb4ca3429e412fdb5e8e9a1))  - (goliatone)
- Block library picker setup ([a0d7291](https://github.com/goliatone/go-admin/commit/a0d7291f3557fb5e4b924b20419f990415657ef7))  - (goliatone)
- Error code mapping for cms content types ([3a0bd6e](https://github.com/goliatone/go-admin/commit/3a0bd6efc3a373cf7a40eb0d2d4986230c96d638))  - (goliatone)
- Check if shcmea provided in repo ([489fb11](https://github.com/goliatone/go-admin/commit/489fb11b6094b204c4b2d050ef132cfeed5b8862))  - (goliatone)
- Normalize content type errors ([29f7f7f](https://github.com/goliatone/go-admin/commit/29f7f7fde99739435a2052e71e5f02b6792a5c29))  - (goliatone)
- Expose cateogry in block editor ([a4d6285](https://github.com/goliatone/go-admin/commit/a4d628598d9fb6681f509d765fe6fa49b4bfd3f6))  - (goliatone)
- Merge schema ([67d47ac](https://github.com/goliatone/go-admin/commit/67d47acb1c323204610110146c2d0fd05470b8fe))  - (goliatone)
- Forms use json gui editor ([52b41dc](https://github.com/goliatone/go-admin/commit/52b41dcaf1737ecacebcbb7fedd3580272e5ed1b))  - (goliatone)
- Publish flow for content type ([084c923](https://github.com/goliatone/go-admin/commit/084c923f25a2d8da6514f9a13e7ceb584623a30d))  - (goliatone)
- Include base path to runtime assets ([b183d94](https://github.com/goliatone/go-admin/commit/b183d94915669aff5f2dafbeaf32f36d223e4530))  - (goliatone)
- Collector nil return view context ([def82bb](https://github.com/goliatone/go-admin/commit/def82bb8079f8280c35f32c22c71afde239847e1))  - (goliatone)
- Cms store ([348cfe2](https://github.com/goliatone/go-admin/commit/348cfe24b954466b1785ba46cf2f9eb6f481a25e))  - (goliatone)
- Cms memory store ([7f1d540](https://github.com/goliatone/go-admin/commit/7f1d540166a614ee8af50c3b6119e937c0c37352))  - (goliatone)
- Debug integration address sanitization ([9b6d9f1](https://github.com/goliatone/go-admin/commit/9b6d9f11560ca938c491975ff4de16fd5761eba5))  - (goliatone)
- Repository CMS handling of ID/slug ([738a05c](https://github.com/goliatone/go-admin/commit/738a05cf445b6d5879adb72c3029133e814c57eb))  - (goliatone)
- Resolve content type id ([ee16592](https://github.com/goliatone/go-admin/commit/ee16592fac7d7eb135fde2b90afbb98ca4be4bdc))  - (goliatone)
- Normalize seed permissions ([efd21e7](https://github.com/goliatone/go-admin/commit/efd21e76b30353476d867cd6efb86f3675b629ae))  - (goliatone)
- Fiber provides pointer strings which get corrupted ([a4c8e33](https://github.com/goliatone/go-admin/commit/a4c8e330e210559315759995835db86374dba4d1))  - (goliatone)
- Content type and block editor issues ([a164a56](https://github.com/goliatone/go-admin/commit/a164a56be64a961d52d7772ddd093b9280d80c6f))  - (goliatone)
- Strip unsupported schema keywords ([74aa026](https://github.com/goliatone/go-admin/commit/74aa026d1d38a176be45f8f8951ee5a9c996a3bd))  - (goliatone)
- Update cms types ([c070c86](https://github.com/goliatone/go-admin/commit/c070c86c201f029a98837d3bcca994086c5244ca))  - (goliatone)
- Request display in debug console ([f01cd18](https://github.com/goliatone/go-admin/commit/f01cd18ad59cb500541a9710af11cf9401e19386))  - (goliatone)
- Use route clash detection ([8e633ab](https://github.com/goliatone/go-admin/commit/8e633ab42416226f36e20cec8649396d9cdfb352))  - (goliatone)
- Content type builder use expire ts ([2773052](https://github.com/goliatone/go-admin/commit/277305280c01a037190dbc9cc82e66e73cfd3ad7))  - (goliatone)
- Content type builder block editor ([4a7626f](https://github.com/goliatone/go-admin/commit/4a7626fda71b8d9b15e1ad664cb19a53283b81aa))  - (goliatone)
- Update api client and block library for content type builder ([8cb1045](https://github.com/goliatone/go-admin/commit/8cb1045e7750fcb5f170aed11a56ee283b4887aa))  - (goliatone)
- Repository output ([eb344f5](https://github.com/goliatone/go-admin/commit/eb344f5741db7c51f1012a9e106a26c60defff40))  - (goliatone)
- Block definition filter use slug and type ([7653776](https://github.com/goliatone/go-admin/commit/7653776afef9329515ef8ccadf1e77d13d2cf550))  - (goliatone)
- Content type builder addres registry type ([62eb25f](https://github.com/goliatone/go-admin/commit/62eb25fce542e6c349c3bfd744260ea594153e7e))  - (goliatone)
- Verify identity ([3104f26](https://github.com/goliatone/go-admin/commit/3104f260585b57ccfe02f71daf093fc947703616))  - (goliatone)
- Remove duplicated case ([b14692b](https://github.com/goliatone/go-admin/commit/b14692b8805b13524427795b1c0574546f26f700))  - (goliatone)
- Schema preview action ([41dc6f5](https://github.com/goliatone/go-admin/commit/41dc6f535628aa567f95c4d2e94af3f694d31963))  - (goliatone)
- Filter locale in the go-cms adapter ([82c4c39](https://github.com/goliatone/go-admin/commit/82c4c39f8415b0f6cbbf67a9299e75ffdff00397))  - (goliatone)
- Content type builder fix actions ([d85dbc9](https://github.com/goliatone/go-admin/commit/d85dbc93f26e78154c7d34a455e35ee1f51c643b))  - (goliatone)
- Register providers ([2bd2c17](https://github.com/goliatone/go-admin/commit/2bd2c17c5370a9dc9a126df5a0380730e48ffd02))  - (goliatone)
- Panel instance tracking ([aeaa06f](https://github.com/goliatone/go-admin/commit/aeaa06f5e490f1fcb585aee71b8217b371f6008b))  - (goliatone)
- Content type module definition ([a9fd484](https://github.com/goliatone/go-admin/commit/a9fd4848b1b90908d7158f584ff6558cf0249d07))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.24.0 ([641fbcb](https://github.com/goliatone/go-admin/commit/641fbcbe92d6ebc01a3e1aa015a95ce205673da7))  - (goliatone)

## <!-- 16 -->➕ Add

- Bun patch allowed fields option ([c2915ac](https://github.com/goliatone/go-admin/commit/c2915ac4286972dbbb998caf4edee8b6633f9f71))  - (goliatone)
- Debug handle error pages ([b322182](https://github.com/goliatone/go-admin/commit/b322182c90220080cc1dabc13b48960dbddd2488))  - (goliatone)
- Replace capabilities to cms content type ([b6ffdde](https://github.com/goliatone/go-admin/commit/b6ffddedaa837c7dfaa8f7298eb67464b2c61e76))  - (goliatone)
- Parse options using generics ([7e7eac4](https://github.com/goliatone/go-admin/commit/7e7eac4567bdb67074404c4c4419d51f63a547c6))  - (goliatone)
- Include error source and other meta ([90d2b6f](https://github.com/goliatone/go-admin/commit/90d2b6fdf569bc0eeaf67d2d4487d5a208da8cf9))  - (goliatone)
- Ensure leading slash ([629e666](https://github.com/goliatone/go-admin/commit/629e6665d62bac714bd993d4df5c118db536561c))  - (goliatone)
- ActivityTabPermissionFailureMode to tab handler ([6b1a49b](https://github.com/goliatone/go-admin/commit/6b1a49b4e575d6d5c2fe20cf8e8584b6c0c3cb76))  - (goliatone)
- Error source ([66b7bc1](https://github.com/goliatone/go-admin/commit/66b7bc1790c9f79b2f4498535a141a6898d634ea))  - (goliatone)
- Content tab style ([67a9c1c](https://github.com/goliatone/go-admin/commit/67a9c1ca73ac128d07e65a544969f416b8aab0c1))  - (goliatone)
- Tabs handler ([173a2ff](https://github.com/goliatone/go-admin/commit/173a2ffbeeb685a40961921af25bdb6aea60941a))  - (goliatone)
- New profile record code ([443b18b](https://github.com/goliatone/go-admin/commit/443b18b495d8a6097f0d8fdb01a8397b7284652e))  - (goliatone)
- In memory store helper ([052dcbf](https://github.com/goliatone/go-admin/commit/052dcbf9e80d04f64866eb0041e468676c3c3a87))  - (goliatone)
- New detail view ([0ebf177](https://github.com/goliatone/go-admin/commit/0ebf177fad35c7430cc2a62247faef7b639b6ab5))  - (goliatone)
- Normalization helpers ([3034296](https://github.com/goliatone/go-admin/commit/3034296aaa503e98829dcc26bec4290dea10827c))  - (goliatone)
- Domain errors ([1abc90f](https://github.com/goliatone/go-admin/commit/1abc90f298441c69ee2d3e7d1a9dff4f6e0f776e))  - (goliatone)
- Filters to settings ui ([537e55f](https://github.com/goliatone/go-admin/commit/537e55f777236fc92704b1e2dcb2161bb91a291a))  - (goliatone)
- Filters to roles ui ([f122b10](https://github.com/goliatone/go-admin/commit/f122b105d977a9143536e8cf4d001d4b7466a1c4))  - (goliatone)
- Has instance for definition check ([8739117](https://github.com/goliatone/go-admin/commit/8739117eb02a8e563b09c44953abb0de3002a99e))  - (goliatone)
- Use predicates for list ([f073ef5](https://github.com/goliatone/go-admin/commit/f073ef5a4a95895c666f728851e52fc112b02678))  - (goliatone)
- Prepend implicit tags ([f360bb6](https://github.com/goliatone/go-admin/commit/f360bb6d57bdf3794607f3a4bdb11828554ffbd5))  - (goliatone)
- List predicates ([7be4556](https://github.com/goliatone/go-admin/commit/7be4556e6f7a9abc199ab4ecee92b2902b4a7a6b))  - (goliatone)
- Listquery helper ([a4d6d56](https://github.com/goliatone/go-admin/commit/a4d6d5601d203b419eeb14dc7ca7d201a643ac31))  - (goliatone)
- Use list content with translations ([8c8d139](https://github.com/goliatone/go-admin/commit/8c8d139beb7d4fe19b76ce100ad1bee3d6d67cec))  - (goliatone)
- Admin resolve panel tabs ([cc0e855](https://github.com/goliatone/go-admin/commit/cc0e8552c92377322a9dd93f0f448b9650d806a5))  - (goliatone)
- Content filters fallback ([c614435](https://github.com/goliatone/go-admin/commit/c6144358daeed5998606869f2e2719323d068727))  - (goliatone)
- Debug flags ([c7b956c](https://github.com/goliatone/go-admin/commit/c7b956c6b4469f889515a6bddcd4d6615671eec6))  - (goliatone)
- Debug remote handler ([51d483f](https://github.com/goliatone/go-admin/commit/51d483fc14445eb54d21e45a634e51ff00b55ed1))  - (goliatone)
- Password hash ([e18808f](https://github.com/goliatone/go-admin/commit/e18808fe045334f07dcf9c14e310950f0ce59c42))  - (goliatone)
- Debug user session store ([a735702](https://github.com/goliatone/go-admin/commit/a735702052c89a8a26405875c1ef46849bde1dc5))  - (goliatone)
- List sessions ([272fbb6](https://github.com/goliatone/go-admin/commit/272fbb63241a8ee4fbab1e3fc2f3ad86a5d2341d))  - (goliatone)
- Urls for sessions ([6cf09c5](https://github.com/goliatone/go-admin/commit/6cf09c5edcb0ca7badd5ca7fd0b32da1397a4481))  - (goliatone)
- Expose debug user session and session store in facade ([dbd500c](https://github.com/goliatone/go-admin/commit/dbd500c1d3f8b5b64a8ea21d7fd498ea6ef68889))  - (goliatone)
- Cms content list options ([327351e](https://github.com/goliatone/go-admin/commit/327351e7f3a9474ed41cb590d2caf03194142541))  - (goliatone)
- Debug panels for multi session ([b98a639](https://github.com/goliatone/go-admin/commit/b98a639839ba8cf454d3697a1f82ec299692fef5))  - (goliatone)
- Session ID from context ([3768012](https://github.com/goliatone/go-admin/commit/3768012e3581381d1e11d35b97a4f885981fb4ef))  - (goliatone)
- Debug session store ([219873a](https://github.com/goliatone/go-admin/commit/219873a0d65f8965a4e466cdbd7d4e7a955dd45a))  - (goliatone)
- Debug panel handle sessions; ([4be0b7e](https://github.com/goliatone/go-admin/commit/4be0b7eb653e97312da7676db42cc9af2f7ce1e0))  - (goliatone)
- Debug user sessions ([d99c015](https://github.com/goliatone/go-admin/commit/d99c015065eb436cfe8953f0ce4a0aba25279b51))  - (goliatone)
- New debug permission roles ([44b9006](https://github.com/goliatone/go-admin/commit/44b9006f813a15db01b12c0a44c6c0c9353847b1))  - (goliatone)
- Debug activity session ([c6b7f23](https://github.com/goliatone/go-admin/commit/c6b7f237e763d0ebe8d6d230e5adcc244bd6c2f7))  - (goliatone)
- Debug session ([e294c00](https://github.com/goliatone/go-admin/commit/e294c00a1007e258e763fac49f78dea3bc04efd5))  - (goliatone)
- Register admin roles ([ea73eb9](https://github.com/goliatone/go-admin/commit/ea73eb9d8944ceac82678aa7833122f025f563df))  - (goliatone)
- Update styles ([92a0d0c](https://github.com/goliatone/go-admin/commit/92a0d0c880f0971cef83611d6229535b0cc0ec8f))  - (goliatone)
- Expose user settings methods in facade ([ddc5c24](https://github.com/goliatone/go-admin/commit/ddc5c243ca5178bafe002ec66d896d851d6cf6c4))  - (goliatone)
- Users profile to user module ([2b290ce](https://github.com/goliatone/go-admin/commit/2b290ce14023370963ddbe5130ce29abae6d54b5))  - (goliatone)
- More managed routes ([1019514](https://github.com/goliatone/go-admin/commit/1019514aefc73d4d8268c1ad4e1ba5fd32b620d4))  - (goliatone)
- Init hooks to admin ([0509f57](https://github.com/goliatone/go-admin/commit/0509f57c5e40d309c97fe29841032757cd8295f7))  - (goliatone)
- Admin page routes ([ac89643](https://github.com/goliatone/go-admin/commit/ac8964384bb59fe023537cfa0ad616049846281c))  - (goliatone)
- Templates for settings ([6e279e9](https://github.com/goliatone/go-admin/commit/6e279e93c16581d394a5154f9bc69421a5f28143))  - (goliatone)
- Settings ui quickstart ([370a657](https://github.com/goliatone/go-admin/commit/370a6570528678a24347430c6694ed9f2bb9d771))  - (goliatone)
- Export url helpers ([c6b94a1](https://github.com/goliatone/go-admin/commit/c6b94a14edb8bbb09ae4b130ef627582dc384d98))  - (goliatone)
- User management quickstart ([23340ca](https://github.com/goliatone/go-admin/commit/23340ca90adf729e2499c0441e18903135c5f869))  - (goliatone)
- Quickstart view helpers ([49ffe91](https://github.com/goliatone/go-admin/commit/49ffe914afb95e072ea96b283eaf8f5ff5b0555c))  - (goliatone)
- Translation policy to quickstart ([9eff25a](https://github.com/goliatone/go-admin/commit/9eff25ab804772c1fdb50486a5ace176b2d5d283))  - (goliatone)
- Cms translation fallback support ([67a4802](https://github.com/goliatone/go-admin/commit/67a480285d4b1c335421b9ecd527eddc12e95321))  - (goliatone)
- Api base path helper ([ef19c48](https://github.com/goliatone/go-admin/commit/ef19c48c81ee13a2ca9749bd697908490c87df31))  - (goliatone)
- Translation policy config to quickstart ([3522898](https://github.com/goliatone/go-admin/commit/352289845e7f75f42c3d0896bb75b0d1fac30628))  - (goliatone)
- Support JS errors in debug ([f6aac90](https://github.com/goliatone/go-admin/commit/f6aac907c1187d8202e8c4c4e84a5c88ac57e7d4))  - (goliatone)
- Missing translation support ([ca9dabe](https://github.com/goliatone/go-admin/commit/ca9dabe842c538cb9bd29d4a209f92f68b871a2f))  - (goliatone)
- Cms translation support ([72443ba](https://github.com/goliatone/go-admin/commit/72443ba730ffd9d86bf0829966b887bc4a1dcfca))  - (goliatone)
- Suport for missing translation ([596bb89](https://github.com/goliatone/go-admin/commit/596bb89e3d52d0c0c8f4c30a475c58087dacd8f7))  - (goliatone)
- Tranlation policy to panel ([c8337ce](https://github.com/goliatone/go-admin/commit/c8337ce83f79999375d11f37cf034d99e977f888))  - (goliatone)
- Error code for missing translation ([dedf09c](https://github.com/goliatone/go-admin/commit/dedf09ce042d2e2306569028ce5b62b2b7f15a8d))  - (goliatone)
- Debug cofigured through quickstart ([0a3adc3](https://github.com/goliatone/go-admin/commit/0a3adc30f00f471de6a36d03df389e8098caea41))  - (goliatone)
- Translation policy to deps ([fedba3d](https://github.com/goliatone/go-admin/commit/fedba3d0c624c4e054ff7e0f8d6284a6caf0b52b))  - (goliatone)
- Allow missing translations in cms ([f936c6a](https://github.com/goliatone/go-admin/commit/f936c6abacaf406780d6208835dba6119976beb0))  - (goliatone)
- Admin base path and route ([c00a3c1](https://github.com/goliatone/go-admin/commit/c00a3c1b2c947c25f40428538b4945c09209c028))  - (goliatone)
- Translation policy ([8eb880b](https://github.com/goliatone/go-admin/commit/8eb880be2789d5e9864d44fff1f6fa532c150fc9))  - (goliatone)
- Translation helpers ([529e43b](https://github.com/goliatone/go-admin/commit/529e43b51dd43047cc12d5edd19727515ed8a8fd))  - (goliatone)
- Route paths to centralize route mangment ([1e044df](https://github.com/goliatone/go-admin/commit/1e044df2f22e0d49c2a2559308d039e7568377f3))  - (goliatone)
- Debug panels to quickstart ([bc23656](https://github.com/goliatone/go-admin/commit/bc2365694fbd24ecdba715dafc84a1b6ea76749f))  - (goliatone)
- Url helpers ([5f7f935](https://github.com/goliatone/go-admin/commit/5f7f9358412747ffe86ca3ea11b941ac6667328b))  - (goliatone)
- Expose debug panel JS errors in facade ([2bbeb61](https://github.com/goliatone/go-admin/commit/2bbeb61ee794fdd85c3c1d60bbb3aef08b43fe9b))  - (goliatone)
- Profile module enable skip menu ([74fcdde](https://github.com/goliatone/go-admin/commit/74fcdde85b882aed30915d281d113d99633f7d7f))  - (goliatone)
- Cms types include missing locale and meta info ([9acc7c9](https://github.com/goliatone/go-admin/commit/9acc7c97c9885887d1ec3c2c299cf66705e0c772))  - (goliatone)
- Feature gate preferences adapter ([5615901](https://github.com/goliatone/go-admin/commit/561590102649058c9e46d966a6186453f6283e29))  - (goliatone)
- Workflow management in panels ([03f031d](https://github.com/goliatone/go-admin/commit/03f031d52520a46c89b3f7334daefe78682f89b4))  - (goliatone)
- Enable skip menu in preferences module ([ca85d86](https://github.com/goliatone/go-admin/commit/ca85d861f77752e52012add9ca7d88de7188f3eb))  - (goliatone)
- Cms content include metadata key ([29af402](https://github.com/goliatone/go-admin/commit/29af402878165abd3fdd3b9e5873343ac353b22d))  - (goliatone)
- Dynamic panel factory use perms generator and meta ([7285b90](https://github.com/goliatone/go-admin/commit/7285b90bbc281301325f0a0bae17dd8d5fa4619e))  - (goliatone)
- Debug handle JS errors ([438ceea](https://github.com/goliatone/go-admin/commit/438ceea1fea722f7d3331303be25c18a3f195375))  - (goliatone)
- JS error panel ([5107bfb](https://github.com/goliatone/go-admin/commit/5107bfbe6c4f991785ab370b0afe6c47030a8d2e))  - (goliatone)
- Capture JS context ([ac4f27e](https://github.com/goliatone/go-admin/commit/ac4f27eaa9dee582dbb259bd9686a619d321caef))  - (goliatone)
- View path to templates, template function to work with paths ([a4e046a](https://github.com/goliatone/go-admin/commit/a4e046af66e21531bf81cd56fe003c46891b472b))  - (goliatone)
- Admin debug masker handle query string, headers etc ([812159b](https://github.com/goliatone/go-admin/commit/812159b6a59b0ddad722415260096296f4f036e2))  - (goliatone)
- Quickstart nav helpers ([602efd6](https://github.com/goliatone/go-admin/commit/602efd617527cd6b32057292dd0c824b65e77591))  - (goliatone)
- Better error fiber handling ([5ccfb0b](https://github.com/goliatone/go-admin/commit/5ccfb0bb372c399976d32b6e82055fdfcded7d0f))  - (goliatone)
- Quickstart disable tenants and orgs by default ([b6bf8f0](https://github.com/goliatone/go-admin/commit/b6bf8f07c4114b9a3d41df66aedb31f556cfa1cb))  - (goliatone)
- JS debug error collector ([1d5dc1d](https://github.com/goliatone/go-admin/commit/1d5dc1d7fae5f8ae5299ca2925b07ac51bbcc0b2))  - (goliatone)
- Cms check meta and locales ([8b1a022](https://github.com/goliatone/go-admin/commit/8b1a022de0ac25f2ca7609ad0e1dc2e8f2067970))  - (goliatone)
- Cms demo setup ([0519162](https://github.com/goliatone/go-admin/commit/0519162c611e2c5497c4afaaf808962a64017318))  - (goliatone)
- Preview handling ([6dd82f0](https://github.com/goliatone/go-admin/commit/6dd82f0d844ca5c44bee6102082863703ad3b95c))  - (goliatone)
- Register content entry alieases ([bff11d0](https://github.com/goliatone/go-admin/commit/bff11d0fbd7fd511f081983681e075dc110df76f))  - (goliatone)
- Aliased routes to admin ([b7355c6](https://github.com/goliatone/go-admin/commit/b7355c60e8e9c7babc26b6012b0d53785f09d508))  - (goliatone)
- Content routes ([254c458](https://github.com/goliatone/go-admin/commit/254c458f6e9394b4c747843a33d9675f6f9fbea0))  - (goliatone)
- Debug nonce ([7b4e803](https://github.com/goliatone/go-admin/commit/7b4e803f3cbe7fc3a853792208dd41a0fcd18320))  - (goliatone)
- Menu errors ([080c036](https://github.com/goliatone/go-admin/commit/080c0367f41a8b2625f0359ed3b437ebcc3cf99a))  - (goliatone)
- Content entries and aliases routes ([fc48e6a](https://github.com/goliatone/go-admin/commit/fc48e6a2630e641c1cc532f628918b51dc14641a))  - (goliatone)
- Client JS error collector ([4b72b61](https://github.com/goliatone/go-admin/commit/4b72b612f6b4e6a1561867e49cc82adbb15ee95c))  - (goliatone)
- Scope config and other options to admin ([979f93a](https://github.com/goliatone/go-admin/commit/979f93a27b27bb293fd04920f160942b718d388d))  - (goliatone)
- Helper to include locale in context ([ac18dff](https://github.com/goliatone/go-admin/commit/ac18dff882d5b18e12bc7abeb5d4bdcae79babf0))  - (goliatone)
- New crud context adapter ([291f905](https://github.com/goliatone/go-admin/commit/291f90510bd29bd06699e4d83a307816c6ebd0b5))  - (goliatone)
- Include scopes by default ([6e90b47](https://github.com/goliatone/go-admin/commit/6e90b47e1aacd4ab5d9f4439392a9b9c86bd91c8))  - (goliatone)
- Go-cms content adapter ([f163a68](https://github.com/goliatone/go-admin/commit/f163a68ff698c7e8cb44ba6db86ccdad790699f3))  - (goliatone)
- Apply scoped defaults to sessoin ([46d5016](https://github.com/goliatone/go-admin/commit/46d5016802e4a493cdf08ece17b8c7737414ab20))  - (goliatone)
- Config options for scope mode, default tenant id and default org id ([9b63478](https://github.com/goliatone/go-admin/commit/9b63478d6f51436381a515665fa6912ada42fd22))  - (goliatone)
- Scope debug to quickstart ([841ecaf](https://github.com/goliatone/go-admin/commit/841ecaf4db657b08af6c98cf164ba21c8e769297))  - (goliatone)
- Go cms container page service ([1e2ac04](https://github.com/goliatone/go-admin/commit/1e2ac04bc08a7d101377f899c20fadf585a41840))  - (goliatone)
- Client sql panel, debug toolbar ([ce80be1](https://github.com/goliatone/go-admin/commit/ce80be10f783569a8132abab2015a3bae8861b6f))  - (goliatone)
- Page application service ([8fa6b50](https://github.com/goliatone/go-admin/commit/8fa6b5082be8eac127af453f4582855a581278d5))  - (goliatone)
- Quickstart scope ([e4ef3ab](https://github.com/goliatone/go-admin/commit/e4ef3ab253147773bc8aa8cf07967292d0234048))  - (goliatone)
- Cms workflow check for entity workflows ([6c0670d](https://github.com/goliatone/go-admin/commit/6c0670dfd9f48800f3331370a530c33b845eabdc))  - (goliatone)
- Preferences formgenerator ([ff5beeb](https://github.com/goliatone/go-admin/commit/ff5beeb28837c14465f20326bb383738b2741d40))  - (goliatone)
- HasWorkflow method to check if entity has workflow ([9d54764](https://github.com/goliatone/go-admin/commit/9d547649cc16181edc47804463e0270e887bbc4e))  - (goliatone)
- Default workflows for cms ([9f6b3f3](https://github.com/goliatone/go-admin/commit/9f6b3f3e42d3a60631ba7353223694be9b6386bd))  - (goliatone)
- Content type builder and block picker upgrade ([6c43fa9](https://github.com/goliatone/go-admin/commit/6c43fa976ca3abfbaaa918aecb5e8b3fc1998a0f))  - (goliatone)
- Icon, confirm, varian, overflow to action panel ([d8b1bbb](https://github.com/goliatone/go-admin/commit/d8b1bbb6bffdc4f5382b243710cb23b608766c93))  - (goliatone)
- Workflows and auth flows ([e4c63a6](https://github.com/goliatone/go-admin/commit/e4c63a688508a5b36c8eee14f2a31bf4ceabb475))  - (goliatone)
- Register workflows ([1082da7](https://github.com/goliatone/go-admin/commit/1082da792cbbab099a18c1204a19181ceac51780))  - (goliatone)
- Expose content type service ([866e04d](https://github.com/goliatone/go-admin/commit/866e04df8b9c489769e26b2145a8f5fb11ca04ab))  - (goliatone)
- Block library picker component ([fc0f717](https://github.com/goliatone/go-admin/commit/fc0f717223c49eb8c0798fdaa724fdffdb166d28))  - (goliatone)
- Env from context helper ([71d2d41](https://github.com/goliatone/go-admin/commit/71d2d41713a4f7de59ce44db30a481235416f14d))  - (goliatone)
- Admin workflow auth ([f9625b4](https://github.com/goliatone/go-admin/commit/f9625b48dff0cca971371b3fedf5acb957be822f))  - (goliatone)
- Update datatable and other assets ([ab8b917](https://github.com/goliatone/go-admin/commit/ab8b917ad457a3ceabc5c2a523d20ad89938e05e))  - (goliatone)
- Error config to struct ([23e37a7](https://github.com/goliatone/go-admin/commit/23e37a7cea36776051b0db64566e3ad3207f88b9))  - (goliatone)
- Expose errors in facabe ([a7e5362](https://github.com/goliatone/go-admin/commit/a7e536205beed0afb445b017ea28fd15a6a584cb))  - (goliatone)
- Better fiber error handling ([ffa9dd6](https://github.com/goliatone/go-admin/commit/ffa9dd69ad561b23815cc8fa98dcd5aaae1aad76))  - (goliatone)
- Preferences module exposed in quickstart ([c3b5d25](https://github.com/goliatone/go-admin/commit/c3b5d255e4458c9320892c56f991680fa9ac6255))  - (goliatone)
- Consistent error management ([f56c93b](https://github.com/goliatone/go-admin/commit/f56c93bd613b58590afeb1df0eacb4529bf5c958))  - (goliatone)
- Error codes docs ([6c2b29e](https://github.com/goliatone/go-admin/commit/6c2b29e0af9f4cbf9bec7419e677c30286a9c4e0))  - (goliatone)
- Require perms on boot ([eba7431](https://github.com/goliatone/go-admin/commit/eba7431c12e5b6294d972d8b373decaf7c3a9429))  - (goliatone)
- Theme manifest to admin ([e46ba19](https://github.com/goliatone/go-admin/commit/e46ba193acdec32d98e8a175f1e7e94b745dd3d8))  - (goliatone)
- Config defaults for dashboard preferences udpate perms ([09a087d](https://github.com/goliatone/go-admin/commit/09a087d02018a26c505d4dad2dd69382da311e99))  - (goliatone)
- Normalize menu perms ([24b4d38](https://github.com/goliatone/go-admin/commit/24b4d38723933903db5b42d2dcffe43da5d72ed9))  - (goliatone)
- Preferences use new formgen setup ([f733a4e](https://github.com/goliatone/go-admin/commit/f733a4eaf41d3d269bd2466509501393bc706343))  - (goliatone)
- Uischemas shipped with the package ([79f75f9](https://github.com/goliatone/go-admin/commit/79f75f9a423750f8bdc1398a4788b83471c1b154))  - (goliatone)
- Formgen for preferences ([2abeb53](https://github.com/goliatone/go-admin/commit/2abeb532a76e9160b4036327bb7326997df186c9))  - (goliatone)
- Dashboard permissions for preferences ([524f1a7](https://github.com/goliatone/go-admin/commit/524f1a72eefefa5d07321a0ee1a6bfcf66eeec60))  - (goliatone)
- Preferences module ([5b1a895](https://github.com/goliatone/go-admin/commit/5b1a89501a92095c8bc301ef4b15e64c10cf5f04))  - (goliatone)
- Update debug panel ([c9f73e7](https://github.com/goliatone/go-admin/commit/c9f73e78a5543afb6451af6b32c6d63f3db842a0))  - (goliatone)
- Repository cms handle content ([b07efa7](https://github.com/goliatone/go-admin/commit/b07efa7cb8b07093c459de8cc52bf8f4c9345be8))  - (goliatone)
- Preferences wiring to handle theme ([ab5d8b1](https://github.com/goliatone/go-admin/commit/ab5d8b1c457efc8392de09733a806fb6187f024c))  - (goliatone)
- Theme manifest ([6090f4e](https://github.com/goliatone/go-admin/commit/6090f4ea614a54d360798fffcffd87bfe28cfeec))  - (goliatone)
- Debug http requests ([8db40c8](https://github.com/goliatone/go-admin/commit/8db40c8f7b95f89f6d122abc9935e0be97c5fd30))  - (goliatone)
- Icon picker component ([7ed24a9](https://github.com/goliatone/go-admin/commit/7ed24a9f00f7a61b0ee71191af3f3f014132d931))  - (goliatone)
- Content type fix manager ([54224c2](https://github.com/goliatone/go-admin/commit/54224c292379f69bab8adfe165966ceb48073260))  - (goliatone)
- Normalize cms blocks ([cf5db52](https://github.com/goliatone/go-admin/commit/cf5db522df28c42449584dfa1a7b3377e3c49820))  - (goliatone)
- Append zero args ([7c3c2ba](https://github.com/goliatone/go-admin/commit/7c3c2ba15236bd80a9454fdc7e979e3408a83206))  - (goliatone)
- Preferences options ([6dfe2b7](https://github.com/goliatone/go-admin/commit/6dfe2b7377a02ceee9e35c877cf4675c6e9d1ede))  - (goliatone)
- SQL export in debug panels, content type builder api ([20b744e](https://github.com/goliatone/go-admin/commit/20b744e3bb31cb1face12c269ea3c956b8d589ee))  - (goliatone)
- Session and environment routes ([69b9459](https://github.com/goliatone/go-admin/commit/69b9459403b113885b92aa93e396832850d7bd44))  - (goliatone)
- Env resolution in panel factory ([53f6413](https://github.com/goliatone/go-admin/commit/53f6413da242645aeb77f3389577706d91bbe3e9))  - (goliatone)
- Block definition cache ([d39f6f7](https://github.com/goliatone/go-admin/commit/d39f6f77519be7705814eaacd93b85e2d087dc1f))  - (goliatone)
- Cms has env ([e1a0316](https://github.com/goliatone/go-admin/commit/e1a031647b348e98b8907bb93148a3ec75fa5099))  - (goliatone)
- Cms content version block ([99f36ab](https://github.com/goliatone/go-admin/commit/99f36abe632cff828c1c600a15cdebe4a89208cc))  - (goliatone)
- Slug and env setup in content type builder ([4dbb77f](https://github.com/goliatone/go-admin/commit/4dbb77f03e3f6ac078080548eb59be1f7415bdc4))  - (goliatone)
- Quickstart session env ([e10a78e](https://github.com/goliatone/go-admin/commit/e10a78e76482e59495394b8fae28f647c7442702))  - (goliatone)
- Content type builder drag/drop setup ([c59d12b](https://github.com/goliatone/go-admin/commit/c59d12b1817b5bb5325bbced27530b675e3bd4ba))  - (goliatone)
- Block definition versions ([cce7a83](https://github.com/goliatone/go-admin/commit/cce7a8371fb4466810027c8d98133aea33b53f2b))  - (goliatone)
- Build block definition name ([18b3787](https://github.com/goliatone/go-admin/commit/18b3787307f245c9b68c3542da8c7a76fe5c67a3))  - (goliatone)
- Cms repository handle tags ([6b6c969](https://github.com/goliatone/go-admin/commit/6b6c96900028017f2c49bcfe3d7931e98c229586))  - (goliatone)
- Expose content service admin ([22dfee7](https://github.com/goliatone/go-admin/commit/22dfee77698b306d2100dfced8c4a90ddd2d6234))  - (goliatone)
- Block content type routes ([04122c5](https://github.com/goliatone/go-admin/commit/04122c550fc1f58117aa2c2fdbea2e561b9239b1))  - (goliatone)
- Block field types ([0786b63](https://github.com/goliatone/go-admin/commit/0786b63469ea8331ce9bdedca210e4cba3f9baaf))  - (goliatone)
- Content type builder ([df9b9c3](https://github.com/goliatone/go-admin/commit/df9b9c343ff728d835e96dc48944e5f8cae8e102))  - (goliatone)
- Schema preview fallback ([bafb41b](https://github.com/goliatone/go-admin/commit/bafb41bdf01117c91ea213a62573f975c8461397))  - (goliatone)
- Content type templates ([6c0b5a2](https://github.com/goliatone/go-admin/commit/6c0b5a280ada9d66ea7bcf2669886789d10721d6))  - (goliatone)
- Content type builder to quickstart ([8a797ec](https://github.com/goliatone/go-admin/commit/8a797ece0e330250a98031b84f5a3056e3bbcdc1))  - (goliatone)
- Content type builder actions ([4783807](https://github.com/goliatone/go-admin/commit/4783807259dadfd2d28150fe5fedf30b7235d231))  - (goliatone)
- Widget definition to facade ([b06fdaa](https://github.com/goliatone/go-admin/commit/b06fdaae3b3e9b40998cd21551db8ca0b6bd2fa7))  - (goliatone)
- Diagnostic service ([8f85f03](https://github.com/goliatone/go-admin/commit/8f85f03142889280ce5c29c22810d76be37e99d0))  - (goliatone)
- Debug dashboard route ([88a5e87](https://github.com/goliatone/go-admin/commit/88a5e87f42b0035825dc926c5fb208700f734975))  - (goliatone)
- Register component UI preview ([5172f84](https://github.com/goliatone/go-admin/commit/5172f8428a1d2345bbefdf270e6414d500db28fe))  - (goliatone)
- Dashboard diagnostic binding ([9b3137f](https://github.com/goliatone/go-admin/commit/9b3137fda24d71f82602a3083fff518e9b453a8a))  - (goliatone)
- Register query for dashboard diagnostics ([6c42f44](https://github.com/goliatone/go-admin/commit/6c42f44bd0d2fb8dbe4b754c6b8d48862962d30b))  - (goliatone)
- Dashboard diagnostics ([8fe7e34](https://github.com/goliatone/go-admin/commit/8fe7e342cb7bcbff6b82cb662d1a64cd3f35ae09))  - (goliatone)
- Content type builder module ([e54599b](https://github.com/goliatone/go-admin/commit/e54599b05b3740240ce367723de45dd38edc1309))  - (goliatone)
- Include items to panel ([07048af](https://github.com/goliatone/go-admin/commit/07048af99a4c6beea71c53323fa989ae6a47b62a))  - (goliatone)

## <!-- 2 -->🚜 Refactor

- Clean up integration code ([c5ace32](https://github.com/goliatone/go-admin/commit/c5ace322b1d96155439673dbc9343e91b783d4d9))  - (goliatone)
- Clean up go-cms integration code ([084f46d](https://github.com/goliatone/go-admin/commit/084f46d3f84e74cffa2b9ba9fce292d58ddb9f6b))  - (goliatone)
- Remove reflection for go-cms handling ([ce1b770](https://github.com/goliatone/go-admin/commit/ce1b770a8bc092c1ea295d8361720f708d57579c))  - (goliatone)
- Page options ([409eff4](https://github.com/goliatone/go-admin/commit/409eff4d4a21ff23495de554c3da4afc3b4b61ae))  - (goliatone)
- Use go-errors and clean code ([577610c](https://github.com/goliatone/go-admin/commit/577610c41a0f59c13bcae969f734b440b6ae0438))  - (goliatone)
- Consolidate code ([454b8d0](https://github.com/goliatone/go-admin/commit/454b8d0977b478b1d226e00ba26900d59c60523b))  - (goliatone)
- Admin dashboard use script ([357a657](https://github.com/goliatone/go-admin/commit/357a6573a42344312a65b2bb1020ecc10e10e645))  - (goliatone)
- Use URL manager paths ([dcd1395](https://github.com/goliatone/go-admin/commit/dcd1395150d2c8d05cd532d0e40ffee5764a593d))  - (goliatone)
- Shared api paths for fronte end code ([f00d207](https://github.com/goliatone/go-admin/commit/f00d20729d5f38a4bf7fd8ab36edfb92f0175a18))  - (goliatone)
- Refactor template ur URL helper ([808c8b5](https://github.com/goliatone/go-admin/commit/808c8b5f90dc682833bf079052692580fb9ecff2))  - (goliatone)
- Use content pages ([3c40e9a](https://github.com/goliatone/go-admin/commit/3c40e9a827eb115e4973f7cf34f0eb1e3afe8ea8))  - (goliatone)
- Update to use new go-cms version ([ed2b93e](https://github.com/goliatone/go-admin/commit/ed2b93ed21a1134dd4604a6a035d35bd542d5782))  - (goliatone)
- Use better error messages ([485b371](https://github.com/goliatone/go-admin/commit/485b3716462ae213b41dd13f2e50b48324824eb7))  - (goliatone)
- Content types and block editor alignment ([d6453ff](https://github.com/goliatone/go-admin/commit/d6453ff4f6ce0378e1d2f0a12b919b20714e8d62))  - (goliatone)
- Unify modal use, toast, and other client code ([f9d9202](https://github.com/goliatone/go-admin/commit/f9d9202b11a4559efa22cf35b9b1e2775c65ef50))  - (goliatone)
- Content type builder style ([e69e385](https://github.com/goliatone/go-admin/commit/e69e385c57fc9d84e99c3300400e04ee1274fb94))  - (goliatone)
- Content type builder update block editor ([b5a3a77](https://github.com/goliatone/go-admin/commit/b5a3a7734be675e96c4a124d444a60c733e8684d))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.23.0 ([cc30ada](https://github.com/goliatone/go-admin/commit/cc30adaed4822853f9d75d897037390dbceaa478))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update deps ([942656c](https://github.com/goliatone/go-admin/commit/942656ce3d1d934fd5b79dd2fe950f64afb600d1))  - (goliatone)
- Update example ([cc63bc9](https://github.com/goliatone/go-admin/commit/cc63bc9c77f55811e260b4b533e9a78083a60b80))  - (goliatone)
- Update test ([3d40d49](https://github.com/goliatone/go-admin/commit/3d40d4987e98515b578f33f1994c87e1540dd33b))  - (goliatone)
- Clean up ([23e5251](https://github.com/goliatone/go-admin/commit/23e52510fb64bcc98f840499f4282c7281af4655))  - (goliatone)
- Update docs ([9f9441b](https://github.com/goliatone/go-admin/commit/9f9441b1f6781b95229403a3cc24ea98608ec04e))  - (goliatone)
- Udpate tests ([a9dee8c](https://github.com/goliatone/go-admin/commit/a9dee8c190b0df7644fe3586b0190b6478e1668d))  - (goliatone)
- Udpate example ([66ca371](https://github.com/goliatone/go-admin/commit/66ca371960e6fddec127f84b510fb41a0ac93fe5))  - (goliatone)
- Udpate deps ([d8eb523](https://github.com/goliatone/go-admin/commit/d8eb5235a6bd3886e711a997f37f36f66359b803))  - (goliatone)
- Update readme ([fe1ddfc](https://github.com/goliatone/go-admin/commit/fe1ddfca88f270c5eeb1a67c32aa683023dce75d))  - (goliatone)
- Udpate test ([3c5175f](https://github.com/goliatone/go-admin/commit/3c5175fb0bc0fa063421e15205f74be51a622207))  - (goliatone)
- Update examples ([f0b73f8](https://github.com/goliatone/go-admin/commit/f0b73f8f4be672d3c738f6eb39dc66b5c232d710))  - (goliatone)
- Remove legacy code ([e169ef7](https://github.com/goliatone/go-admin/commit/e169ef7f68d85641bed6b100b0a25a1ff99c16f2))  - (goliatone)
- Update guides ([6a2239c](https://github.com/goliatone/go-admin/commit/6a2239cef3dd4fb120b5a0bece89c944ea5ddc32))  - (goliatone)
- Update changelog ([fb6a1f1](https://github.com/goliatone/go-admin/commit/fb6a1f1398eb88d128fbfb06eec30c0a57ddd415))  - (goliatone)
- Update format ([4a08827](https://github.com/goliatone/go-admin/commit/4a0882706ccbcb4c378d8394d4ea78b52d68bb9e))  - (goliatone)

# [0.23.0](https://github.com/goliatone/go-admin/compare/v0.22.0...v0.23.0) - (2026-01-29)


New minor release: v0.23.0

## <!-- 1 -->🐛 Bug Fixes

- Clone ui schema in cms records in memory ([acea9d4](https://github.com/goliatone/go-admin/commit/acea9d4dd92c6df0125d0d804da4229897a47175))  - (goliatone)
- Block schema version in editor ([270b5d8](https://github.com/goliatone/go-admin/commit/270b5d888e9db35f1d01e6e6e6c3655cae935f83))  - (goliatone)
- Repository cms block normalize ids ([fbfc83e](https://github.com/goliatone/go-admin/commit/fbfc83e0f1c07d80f375e43a0954a00dd84f36b8))  - (goliatone)
- Block editor animation use requestAnimationFrame ([5e530d1](https://github.com/goliatone/go-admin/commit/5e530d13ac5b14e2e87a561c4bf94353373720da))  - (goliatone)
- Block editor TS scope issues ([38c13bb](https://github.com/goliatone/go-admin/commit/38c13bb1a693db84246d4fa0471ceaa6237a028d))  - (goliatone)
- Function signature ([fdb99bf](https://github.com/goliatone/go-admin/commit/fdb99bf0eea33dfc679f946df8e8c389f86dc8ef))  - (goliatone)
- Address timeline UX issues ([9060a3a](https://github.com/goliatone/go-admin/commit/9060a3ad188e818857757c8af403ea2e304deb10))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.23.0 ([76fd6fc](https://github.com/goliatone/go-admin/commit/76fd6fcd00fc485703c0843c4c1624f00ffaf8fb))  - (goliatone)

## <!-- 16 -->➕ Add

- Ui schema and status ([8797b75](https://github.com/goliatone/go-admin/commit/8797b753c612f4175e844212526607ca00b51065))  - (goliatone)
- Content type repository ([91a63f3](https://github.com/goliatone/go-admin/commit/91a63f30e470356040a3bcd2a16933f1a43e8ede))  - (goliatone)
- Unregsiter panel support ([149e9d2](https://github.com/goliatone/go-admin/commit/149e9d244a7d2929b77a8c8a1f76d8fd905c255b))  - (goliatone)
- Schema fitler ([b626c23](https://github.com/goliatone/go-admin/commit/b626c232efa101f973db9fe49edc4a4d48c795ce))  - (goliatone)
- Form schema to panel def ([5d84881](https://github.com/goliatone/go-admin/commit/5d848816ec09285ff4927a47655791ddddbe6cb4))  - (goliatone)
- CMS content type adapter ([ed3545b](https://github.com/goliatone/go-admin/commit/ed3545bc3694ac1096f8830d97abc12e0153a6d6))  - (goliatone)
- Unregister panel ([35741f3](https://github.com/goliatone/go-admin/commit/35741f3ffa899305d7f75f818f75f95ec9af5bcd))  - (goliatone)
- Dynamic panel factory ([3d5ef58](https://github.com/goliatone/go-admin/commit/3d5ef584deeb54bb89ec5dfc6e83501ac6d42d11))  - (goliatone)
- Cms schema guardrails ([97ab554](https://github.com/goliatone/go-admin/commit/97ab5542d0c27c2767781b8f03c8aae6216284b2))  - (goliatone)
- Content type builder ([9b1c9fa](https://github.com/goliatone/go-admin/commit/9b1c9fa9c14eda8420e600037f0a2da5c5e549ec))  - (goliatone)
- Block editor updates ([02ee783](https://github.com/goliatone/go-admin/commit/02ee783fd48bd7e9904374d6739502bfd2aef05a))  - (goliatone)
- Refactor block editor ([3f0fae3](https://github.com/goliatone/go-admin/commit/3f0fae3312a13cc5941d5e0f485183c7709cc40d))  - (goliatone)
- Support embedded blocks ([04970eb](https://github.com/goliatone/go-admin/commit/04970eb0da719bf7900bc7c73688df09fa3a0478))  - (goliatone)
- Repository cms ([ddd6eea](https://github.com/goliatone/go-admin/commit/ddd6eea1accb437607580a90bbcd0409a83aa41b))  - (goliatone)
- Expose public api methods ([3cad564](https://github.com/goliatone/go-admin/commit/3cad564eeae4e4b1f63ce710a189069be9181764))  - (goliatone)
- Json schema editor ([5fadcf3](https://github.com/goliatone/go-admin/commit/5fadcf3e248a662fd94cff79920cc326b06c53aa))  - (goliatone)
- Graphql schem deliver setup ([265f660](https://github.com/goliatone/go-admin/commit/265f660d77d6f0e60dd8cf8e53c481307ac10a2a))  - (goliatone)
- Expose boot schema registry ([ff37f22](https://github.com/goliatone/go-admin/commit/ff37f22041f0ee11474e47f8045220d0ebca2cbf))  - (goliatone)
- Block editor ([1a09030](https://github.com/goliatone/go-admin/commit/1a0903041470d43676b36845f043ead27fb0132e))  - (goliatone)
- Boot schema registry wiring ([7edf213](https://github.com/goliatone/go-admin/commit/7edf21369ae65fd7626f4d7cea6a26c54880726a))  - (goliatone)
- Admin schema registry ([31eaae1](https://github.com/goliatone/go-admin/commit/31eaae192ba16d92de2e2b8ad97cab8a6f095ed7))  - (goliatone)
- Block conflict resolution ([9c7d6f7](https://github.com/goliatone/go-admin/commit/9c7d6f7565532edda65d27438a0ef4da904f8f21))  - (goliatone)
- Support for block editor ([8b4f066](https://github.com/goliatone/go-admin/commit/8b4f066e2fdc387c7f17090987fc2e4c77bc9853))  - (goliatone)
- Error handling for frontend ([1d7f495](https://github.com/goliatone/go-admin/commit/1d7f4958a10ab66b055effb882e03a914f058525))  - (goliatone)
- Admin repository cms ([16a40cd](https://github.com/goliatone/go-admin/commit/16a40cdad47b22f63a8593310f4d7060913bd634))  - (goliatone)
- Cms demo updated ([02d4cbc](https://github.com/goliatone/go-admin/commit/02d4cbc85bc2c7ff5f9a09cc31723c9c76cb88ac))  - (goliatone)
- Register cms routes from service ([bc2aaaf](https://github.com/goliatone/go-admin/commit/bc2aaaf940a839451e43741baa83eb48cc20127f))  - (goliatone)
- Cms routes registered ([2bfc25c](https://github.com/goliatone/go-admin/commit/2bfc25cbcf0894930025f72dd0b3fa46bd846ee8))  - (goliatone)
- Expose CMS types to facade ([5a6c362](https://github.com/goliatone/go-admin/commit/5a6c3624a8bc5f04b5c6e95feb9bc8d03dd9b893))  - (goliatone)
- Wire create to cms repo ([0d5531b](https://github.com/goliatone/go-admin/commit/0d5531bca5189521e1caed53648ea88ae99cf442))  - (goliatone)
- Update routing for public API ([3c2cfb7](https://github.com/goliatone/go-admin/commit/3c2cfb7e0c8a0af59686f86b4f3b34b59c5a1eb5))  - (goliatone)
- Admin cms workflow ([e6b925d](https://github.com/goliatone/go-admin/commit/e6b925dcc949a3d2dbc5bab8abae7b0862894682))  - (goliatone)
- Transition mangement ([417b3ca](https://github.com/goliatone/go-admin/commit/417b3cacfbe06dc9aa25252927fd92afa13a28f2))  - (goliatone)
- Bootstrap gql ([c178fb0](https://github.com/goliatone/go-admin/commit/c178fb0f954a1f7cfb0b0469f198037104d19b04))  - (goliatone)
- Content type model ([d6344e5](https://github.com/goliatone/go-admin/commit/d6344e5ef1a31d7a70bcd0378aae4a11a00b435d))  - (goliatone)
- Updated cms demo ([e92407d](https://github.com/goliatone/go-admin/commit/e92407d5531bc55066eb958ab7c75d533b9dd30d))  - (goliatone)
- Boot bindings include cms setup ([d118f30](https://github.com/goliatone/go-admin/commit/d118f3086c9b3ddb1858b9a728321ac3173b062d))  - (goliatone)
- Graphql management registry ([af31dc3](https://github.com/goliatone/go-admin/commit/af31dc330787eaddd4a68e635c138fddcaeaea49))  - (goliatone)
- Graphql management services ([7c4663e](https://github.com/goliatone/go-admin/commit/7c4663e23b343fa21d31a447e13050f9d3bb4581))  - (goliatone)
- Go-cms integration ([1746f27](https://github.com/goliatone/go-admin/commit/1746f27d619d7d43302c73250240623a8ea58217))  - (goliatone)
- Cms schema helpers ([725bfe2](https://github.com/goliatone/go-admin/commit/725bfe206d6e4c3a06de9f7badfc97e37c3f0a65))  - (goliatone)
- Cms repository ([9ca8dd2](https://github.com/goliatone/go-admin/commit/9ca8dd2d6148d34b16941767f5add678ef5ea5d5))  - (goliatone)
- Context public ([cc39716](https://github.com/goliatone/go-admin/commit/cc39716f41af23fa762d30d13fe381fa40f30b47))  - (goliatone)
- Graphql support ([e8060b5](https://github.com/goliatone/go-admin/commit/e8060b59d7b6d89748ca2f32d81a13939ca76df5))  - (goliatone)
- Content URL for cms content type ([ffd350c](https://github.com/goliatone/go-admin/commit/ffd350ccd439784a931416b430383dc9e82739aa))  - (goliatone)
- Validation helper ([0430596](https://github.com/goliatone/go-admin/commit/043059611e6a5058fc81945a94858d7d1942c92d))  - (goliatone)
- CMS repository update to handle content type ([9d5df8a](https://github.com/goliatone/go-admin/commit/9d5df8a1e20f5373e193d59cf884f39a0f4de658))  - (goliatone)
- Updated CMS container ([8f6ef49](https://github.com/goliatone/go-admin/commit/8f6ef491a0e94a4267bdb7fe71954e65bc53f095))  - (goliatone)
- Error helpers ([ca52ca7](https://github.com/goliatone/go-admin/commit/ca52ca791eb7c1da86be881904a2264138ed6fb8))  - (goliatone)
- Cms memory store ([4541035](https://github.com/goliatone/go-admin/commit/45410356b2925948c423a7a059af90378cd24e38))  - (goliatone)
- Cms types ([81572fc](https://github.com/goliatone/go-admin/commit/81572fcea78cd8eac00e52f037563ddb5069a79a))  - (goliatone)
- Content type support ([374d4cc](https://github.com/goliatone/go-admin/commit/374d4cc438dac2eba7e07a321a0e884758ad6b64))  - (goliatone)
- Client code for activity display ([2085dc6](https://github.com/goliatone/go-admin/commit/2085dc659f5559a6a8550b165a550760f11a621c))  - (goliatone)
- Updated activity preview ([f550edd](https://github.com/goliatone/go-admin/commit/f550edd36c3f686dae5a7a0b2bbb97a3550f52f2))  - (goliatone)
- Include activity enricher to activity flow ([f6dc63f](https://github.com/goliatone/go-admin/commit/f6dc63f42524cbe6aba5c7571cc239023649076c))  - (goliatone)
- Include metadata key in formatter ([cd1b2be](https://github.com/goliatone/go-admin/commit/cd1b2be73022eda17b6cd2f78e3d435fdc3520d4))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.22.0 ([bfe119e](https://github.com/goliatone/go-admin/commit/bfe119e637cd06cc572de097920431c3950907e7))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update deps ([9db2fc9](https://github.com/goliatone/go-admin/commit/9db2fc96085549a2696ced03e377a753ed302dd3))  - (goliatone)
- Format ([0671b7a](https://github.com/goliatone/go-admin/commit/0671b7afe12059f1278a8d420e06f50f42f9ad70))  - (goliatone)
- Update test ([9b5893b](https://github.com/goliatone/go-admin/commit/9b5893b03deb20774267729a6fdcc6520463669a))  - (goliatone)
- Update examples ([e16c829](https://github.com/goliatone/go-admin/commit/e16c829bab28b857f4d7788c65d2556680001d99))  - (goliatone)
- Udpate deps ([d36101a](https://github.com/goliatone/go-admin/commit/d36101a50a0585d04051de11f442bf5632c0b664))  - (goliatone)
- Udpate test ([daaff51](https://github.com/goliatone/go-admin/commit/daaff51e33b13db696567fc56ddbf7c70a541f60))  - (goliatone)
- Udpate testc ([55af6b2](https://github.com/goliatone/go-admin/commit/55af6b2a9887ff931187dbf824bad7822021bd41))  - (goliatone)
- Update depsc ([f7febd7](https://github.com/goliatone/go-admin/commit/f7febd746c5ff94d7d9b84dd6b46837aac458276))  - (goliatone)
- Clean up ([58ae602](https://github.com/goliatone/go-admin/commit/58ae60287a901a7aa8cd21a70541431f80c43523))  - (goliatone)
- Update format ([691bc4a](https://github.com/goliatone/go-admin/commit/691bc4afa8249b839dca0651845aa97c09fbd09d))  - (goliatone)
- Update guides ([57fe98e](https://github.com/goliatone/go-admin/commit/57fe98e0b709414c61bce38f9b6d639e85812900))  - (goliatone)
- Update tests ([f39e0f8](https://github.com/goliatone/go-admin/commit/f39e0f8da3eec8cfd712fa3d1100e4abbded9a75))  - (goliatone)

# [0.22.0](https://github.com/goliatone/go-admin/compare/v0.21.1...v0.22.0) - (2026-01-26)


New minor release: v0.22.0

## <!-- 1 -->🐛 Bug Fixes

- Deadlock ([8946004](https://github.com/goliatone/go-admin/commit/8946004a25a2af015e50351f13c47325b80375fc))  - (goliatone)
- Updated activity formatter to use new actor id ([a22d459](https://github.com/goliatone/go-admin/commit/a22d459c41906c79823ab0525fd0113692089896))  - (goliatone)
- Resolve route precedence ([9ea3e60](https://github.com/goliatone/go-admin/commit/9ea3e6028feb6adcc2366e37caf05b5a1a1c7ec3))  - (goliatone)
- Style. add: descriptions to feature flags ([4a398be](https://github.com/goliatone/go-admin/commit/4a398beb7f18811084801676b56f32298affd930))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.22.0 ([32cb4a0](https://github.com/goliatone/go-admin/commit/32cb4a042bc6e5c45ff9fa9b4b077bb353790385))  - (goliatone)

## <!-- 16 -->➕ Add

- Activity enrichment implementation ([55a1f29](https://github.com/goliatone/go-admin/commit/55a1f29521860f290bc8f8880f0a67417ef97f3e))  - (goliatone)
- Format group ID ([03d5e76](https://github.com/goliatone/go-admin/commit/03d5e76721a6a4e488331e58674f3db0ef2a0f82))  - (goliatone)
- Update formatting for UI dates ([83ba0a8](https://github.com/goliatone/go-admin/commit/83ba0a8527846cf965f990d0345c69e10b32c7a3))  - (goliatone)
- Activity resolvers ([7764e21](https://github.com/goliatone/go-admin/commit/7764e21acb6efc1531a77491aa2cc65f261fba2c))  - (goliatone)
- Activity timeline implementation ([1c570e8](https://github.com/goliatone/go-admin/commit/1c570e8f044913c4b79b592a11dd7a9f4111a669))  - (goliatone)
- Implement activity timeline view ([4460262](https://github.com/goliatone/go-admin/commit/4460262519068528f9aabed74dcf23edf32b2bb8))  - (goliatone)
- Updated page resources ([5c9915b](https://github.com/goliatone/go-admin/commit/5c9915b0f0d4cc7062cae8c9cd42900e917850df))  - (goliatone)
- Example definition for content ([1df941c](https://github.com/goliatone/go-admin/commit/1df941c0973ce42e76d09c0ca3469a8ab3ef3fb8))  - (goliatone)
- Updated activity preview ([f1dbf6f](https://github.com/goliatone/go-admin/commit/f1dbf6f7b6e1aadc0a3af311dea6ff83d27bb054))  - (goliatone)
- Wire workflows ([ab98519](https://github.com/goliatone/go-admin/commit/ab985190487a7d288dea0823d3f0ff076b18223a))  - (goliatone)
- Register preview routes ([1b2e266](https://github.com/goliatone/go-admin/commit/1b2e26636240a4d3c222074048a4cf12e1e904a4))  - (goliatone)
- Generate preview ([deb79eb](https://github.com/goliatone/go-admin/commit/deb79eb47ad25953e8e27821fbd5010d3d328886))  - (goliatone)
- Worfklow integration with panel ([c4aaa84](https://github.com/goliatone/go-admin/commit/c4aaa84c1c96315975de363f8060a92ad1957e6a))  - (goliatone)
- Workflow auth to facade ([1ce14af](https://github.com/goliatone/go-admin/commit/1ce14af292fcf3029ae75d9bd9a5780c3c405a85))  - (goliatone)
- Panel workflow setup ([abeb96f](https://github.com/goliatone/go-admin/commit/abeb96fd3d006e1cccae91cf92487a07db4d1dbb))  - (goliatone)
- MenuByLocation to cms service ([8048d96](https://github.com/goliatone/go-admin/commit/8048d962f7d2374098f08b60c615e50b0887d3f1))  - (goliatone)
- Cms menu management ([a98d541](https://github.com/goliatone/go-admin/commit/a98d5413aacaf294cd2766fdbfefc5761d4ac4d4))  - (goliatone)
- Integrate menu management ([00bb154](https://github.com/goliatone/go-admin/commit/00bb15493172bdf410a9b133f3543e23810d9c6a))  - (goliatone)
- Public menu get by location ([c19a18f](https://github.com/goliatone/go-admin/commit/c19a18fa92fecfd6915f99c74d91e11f2d6c1588))  - (goliatone)
- Activity frontend code ([7ae2083](https://github.com/goliatone/go-admin/commit/7ae2083eb8451ed19a6d695a22101838b0841dab))  - (goliatone)
- Preview panel binding ([b8411eb](https://github.com/goliatone/go-admin/commit/b8411eb1ee3dfd08550cff97b804f7ffe656f0be))  - (goliatone)
- Update step for routes ([f765a67](https://github.com/goliatone/go-admin/commit/f765a674a930408950e7187b5599df1e82aa5467))  - (goliatone)
- Udpate translate interface ([34e40e5](https://github.com/goliatone/go-admin/commit/34e40e55c40b33c83e5a0496cac5002530305e91))  - (goliatone)
- Update workflow ([c0e0e69](https://github.com/goliatone/go-admin/commit/c0e0e69915b183a31e136d5881e1023f4ddf5571))  - (goliatone)
- Udpated translate interface ([24cd94d](https://github.com/goliatone/go-admin/commit/24cd94d7e1f903172e59a903a48222369959cbef))  - (goliatone)
- Workflows in deps ([350eb8d](https://github.com/goliatone/go-admin/commit/350eb8d388fe3f67269d1449c2f61bce8a0d9191))  - (goliatone)
- Activity labels ([43336cd](https://github.com/goliatone/go-admin/commit/43336cdce773d1b0e77b40472d3b4e348370c9b0))  - (goliatone)
- Expose preview and transition to facade ([22db55b](https://github.com/goliatone/go-admin/commit/22db55b289b1f9f9c8687350fa36205fb9b7a5af))  - (goliatone)
- Public api ([ac282b1](https://github.com/goliatone/go-admin/commit/ac282b11fe1c823b356eedc828f9e3b675fe8766))  - (goliatone)
- Simple workflow ([ba3a165](https://github.com/goliatone/go-admin/commit/ba3a165bc66a087b64d44c046b25a5c99c673952))  - (goliatone)
- User roles context ([ccb8208](https://github.com/goliatone/go-admin/commit/ccb82082d80d88e28cb67058ec9a46df7db11553))  - (goliatone)
- Activity action labels ([21f92dc](https://github.com/goliatone/go-admin/commit/21f92dcd2c56fc9d164ddb95b836009a36adec21))  - (goliatone)
- Rewrite roles for HTML ([2543392](https://github.com/goliatone/go-admin/commit/2543392bcced7d9c790dec38ec1d7611b5df6a67))  - (goliatone)
- Templates for activity ([b9ade60](https://github.com/goliatone/go-admin/commit/b9ade60880a4f6777255ec20c7d78684e6060367))  - (goliatone)
- Admin context include translator ([68758e8](https://github.com/goliatone/go-admin/commit/68758e8ad3d98f48dfb463386adbb09030e3c5ea))  - (goliatone)
- Cms workflow types ([c78ea6c](https://github.com/goliatone/go-admin/commit/c78ea6cafd4949c21e51d3e56971eee46926c8c7))  - (goliatone)
- Boot workflow ([1fa83e6](https://github.com/goliatone/go-admin/commit/1fa83e696c5be852d9c0806afab0d0a900cf33ec))  - (goliatone)
- Enable public api ([9c596dd](https://github.com/goliatone/go-admin/commit/9c596ddc654416628dbaa41e748e57f4644e37a9))  - (goliatone)
- Workflow integration for content ([8a75c06](https://github.com/goliatone/go-admin/commit/8a75c06b38d04d249f1486d3730a8071c4f96b44))  - (goliatone)
- Activity frontend display ([19a6fd5](https://github.com/goliatone/go-admin/commit/19a6fd5918b575ac270edf21bd31efee9fcff7ad))  - (goliatone)
- Activity widget ([05975af](https://github.com/goliatone/go-admin/commit/05975afa5a86f341d4be33ceb5a532d58295890c))  - (goliatone)
- Feature gate scope RBAC support ([2ca9a40](https://github.com/goliatone/go-admin/commit/2ca9a403818ae0782cc7a811e854fbd30a3de6dd))  - (goliatone)
- Updated permission matrix ([51752a6](https://github.com/goliatone/go-admin/commit/51752a630e3a6876968ddc27f2f4f4bd5884768e))  - (goliatone)
- Resource list for user ([043c524](https://github.com/goliatone/go-admin/commit/043c52407eea13059854b371e24c1f3d32bf5e33))  - (goliatone)
- Import role ([430c5a3](https://github.com/goliatone/go-admin/commit/430c5a3448f866b80e86980decaca7decc062528))  - (goliatone)
- Expose bulk user import ([aaf1a1e](https://github.com/goliatone/go-admin/commit/aaf1a1e648cd67f97b6eb0e95555008a1f5b991b))  - (goliatone)
- User import debug integration ([cf11a4e](https://github.com/goliatone/go-admin/commit/cf11a4e308e341c88df132fea2326d5999efd8a3))  - (goliatone)
- User import step to boot ([9e7d829](https://github.com/goliatone/go-admin/commit/9e7d829abb027b802f65a17497bc399022166413))  - (goliatone)
- User import perms ([3ca4ab4](https://github.com/goliatone/go-admin/commit/3ca4ab458733ce131ab86ec1ec10522988ea3345))  - (goliatone)
- Import for auth action ([d7b876c](https://github.com/goliatone/go-admin/commit/d7b876c2972f5b6a9bdfe38c8c2ff82505372b7a))  - (goliatone)
- New form generator ([f321ada](https://github.com/goliatone/go-admin/commit/f321ada2ae032ebb0ce38e6a70adde5987fe435c))  - (goliatone)
- Role meta to user module ([fceef78](https://github.com/goliatone/go-admin/commit/fceef78831de01d40b07a20c817c987a0ec0614b))  - (goliatone)
- Integrate roles with user ([244586e](https://github.com/goliatone/go-admin/commit/244586ea6580ed6b57eda4a1b00f896c572c616a))  - (goliatone)
- Boot user import setup ([d7ec30d](https://github.com/goliatone/go-admin/commit/d7ec30d478a93598dbabcfd688843a1dd8d4098f))  - (goliatone)
- Formgen helpers ([58c6a4d](https://github.com/goliatone/go-admin/commit/58c6a4d005fe8d6898ae86b4afcc6c45903e816e))  - (goliatone)
- Bulk user import ([18da2c0](https://github.com/goliatone/go-admin/commit/18da2c0caeba362e132be810197d4cc6c0af6495))  - (goliatone)
- User record and role records ([bba5183](https://github.com/goliatone/go-admin/commit/bba51838e941437cc3df819d8ff3e969977e2aeb))  - (goliatone)
- Permission matrix; ([66911f8](https://github.com/goliatone/go-admin/commit/66911f809e01f32b1b918bad0def62dcd430ea8f))  - (goliatone)
- User import setup ([72ec68e](https://github.com/goliatone/go-admin/commit/72ec68eb66de88a59ea1fdf420dceb3678cbcb69))  - (goliatone)
- Roles formgen setup ([0b05c02](https://github.com/goliatone/go-admin/commit/0b05c0294954407346fd4d021d3fa67d8acb38d8))  - (goliatone)
- Users import setup ([c18de01](https://github.com/goliatone/go-admin/commit/c18de01ce51ec568cdd9611d473706cfe1458086))  - (goliatone)
- Roles UI setup ([96578a6](https://github.com/goliatone/go-admin/commit/96578a6f84d986b4a85c77133b9b777d9ad3d4c5))  - (goliatone)
- User role routes ([7a8fd94](https://github.com/goliatone/go-admin/commit/7a8fd94cc507a215be9d825053cb4671b0f0785a))  - (goliatone)
- Role management and user import ([8763467](https://github.com/goliatone/go-admin/commit/8763467b8488d23ce8029c2d0addf15936cd2f6d))  - (goliatone)
- Feature descriptions ([8f40055](https://github.com/goliatone/go-admin/commit/8f400557b80b8251015c3e05d508e8c791fd08f5))  - (goliatone)
- Feature catalog setup ([62c788d](https://github.com/goliatone/go-admin/commit/62c788d34edd5e1b038bb46526a19813900cdab4))  - (goliatone)
- Feature catalog option ([cff6b87](https://github.com/goliatone/go-admin/commit/cff6b87ff9f0e01c7a3cf8ed3739f4923a09cf24))  - (goliatone)
- Feature catalog ([33a0241](https://github.com/goliatone/go-admin/commit/33a02415164bc025dc5d6507727d22a45f4a4166))  - (goliatone)
- Feature flags manager ([a742644](https://github.com/goliatone/go-admin/commit/a7426447982accc5be7ccdbb840528f21d8b33be))  - (goliatone)

## <!-- 2 -->🚜 Refactor

- Use new go-auth adapter for feature flags ([e627983](https://github.com/goliatone/go-admin/commit/e6279839f7e46a4117175e42da684251cdb0f4b6))  - (goliatone)
- Use scope chain for feat gate ([9ebc2e3](https://github.com/goliatone/go-admin/commit/9ebc2e3fa60318431b3fa1ac2eb6c91b2fe1f582))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.21.1 ([46f5526](https://github.com/goliatone/go-admin/commit/46f55260560e32377e46555ab0ee355658704b89))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update deps ([49c8272](https://github.com/goliatone/go-admin/commit/49c8272ab4de28d518d66ba461f07a4759b2882e))  - (goliatone)
- Update tests ([c67dccd](https://github.com/goliatone/go-admin/commit/c67dccd4eb6580d7a5f4b30a414f980434d43155))  - (goliatone)
- Update format ([ee64ded](https://github.com/goliatone/go-admin/commit/ee64dedb346befb1810f7215aa98bb9ec7d03bd2))  - (goliatone)
- Update assets ([5a29817](https://github.com/goliatone/go-admin/commit/5a298179ab8f87cc0cb91d6cd3f93d9422cda0b7))  - (goliatone)
- Update examples ([54bc288](https://github.com/goliatone/go-admin/commit/54bc288529c59ee4319238aa975d072e135af4e5))  - (goliatone)
- Udpate deps ([e09f97a](https://github.com/goliatone/go-admin/commit/e09f97ad899d791b5aa5d8b6df431fae3532c220))  - (goliatone)
- Udpate test ([dd84f06](https://github.com/goliatone/go-admin/commit/dd84f061dc953541b28a5c9efb59786bbd2f3f73))  - (goliatone)
- Update guides ([a0b8a97](https://github.com/goliatone/go-admin/commit/a0b8a975e12b4e8daeae50ba15fd9ee9805774b1))  - (goliatone)

# [0.21.1](https://github.com/goliatone/go-admin/compare/v0.21.0...v0.21.1) - (2026-01-23)


New patch release: v0.21.1

## <!-- 13 -->📦 Bumps

- Bump version: v0.21.1 ([d98e5d4](https://github.com/goliatone/go-admin/commit/d98e5d414b13dca6ce30ccd80a745ae512abc972))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.21.0 ([bc57d1c](https://github.com/goliatone/go-admin/commit/bc57d1cd933d7ec98f8db4b379883c491343738b))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update deps ([c96eab2](https://github.com/goliatone/go-admin/commit/c96eab24af0b15c67e2d5e7c0cb8d92ef03acc00))  - (goliatone)

# [0.21.0](https://github.com/goliatone/go-admin/compare/v0.20.0...v0.21.0) - (2026-01-23)


New minor release: v0.21.0

## <!-- 1 -->🐛 Bug Fixes

- Debug console styling ([053565b](https://github.com/goliatone/go-admin/commit/053565b1b15b191f6d2732f086a9b49ecbf51aa8))  - (goliatone)
- Dedup scopes ([d4561c3](https://github.com/goliatone/go-admin/commit/d4561c3defc372ff4c9b3045c2bc04e58df67920))  - (goliatone)
- Admin activity enrich with tenant/org before logging ([67c0888](https://github.com/goliatone/go-admin/commit/67c08882e3c219ccfd8e5473050a378a7b4bdb54))  - (goliatone)
- Icon for feature flags module ([584c186](https://github.com/goliatone/go-admin/commit/584c18630fa3866bbb20f1c1fd3b22d8f6a2b46b))  - (goliatone)
- Nav helper handle active menu item ([08f2f29](https://github.com/goliatone/go-admin/commit/08f2f296afd7872a3afcf853d32ad790d1e0fd39))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.21.0 ([1193b34](https://github.com/goliatone/go-admin/commit/1193b34672e9521cc62e8532040e2c48fe8948bf))  - (goliatone)

## <!-- 16 -->➕ Add

- Updated shell and console panels ([3d52e0c](https://github.com/goliatone/go-admin/commit/3d52e0cebcec62fb79722d6ea0da93a1d9ccaeec))  - (goliatone)
- New assets for icon and logo with support for variants ([01b8124](https://github.com/goliatone/go-admin/commit/01b8124a601c639a994c7db75b2c6a89f4f9ee21))  - (goliatone)
- Version to api ([42415e1](https://github.com/goliatone/go-admin/commit/42415e1a0e02a489be51a0de686705b0925e66f6))  - (goliatone)
- New search box component ([417d40c](https://github.com/goliatone/go-admin/commit/417d40cc5082c3d7c3a48c19308d7c10f14606f3))  - (goliatone)
- Updated UI components ([7924bde](https://github.com/goliatone/go-admin/commit/7924bde2a34091172fd875862c58fd33ceba4d04))  - (goliatone)
- Feature flag client ([ddc3608](https://github.com/goliatone/go-admin/commit/ddc3608d79d577e7b36de4570744dfdf0ad8d5de))  - (goliatone)
- Routes with feature gates ([2648807](https://github.com/goliatone/go-admin/commit/26488076f0d6da1532917731571c9f7ce783ff5c))  - (goliatone)
- Feature enabled use gate ([79dffb4](https://github.com/goliatone/go-admin/commit/79dffb4f9030e0d0f089bacc07560f82e41ea922))  - (goliatone)
- Feature flags in auth ui ([b7dbb00](https://github.com/goliatone/go-admin/commit/b7dbb0021423e67ada70b97bfaefdeb67e4d151b))  - (goliatone)
- Feature flag UI manager component ([e1332e4](https://github.com/goliatone/go-admin/commit/e1332e48d942e4e77cc05f93850d8dc89e992ff8))  - (goliatone)
- URL resolver to boot ([c5e4ace](https://github.com/goliatone/go-admin/commit/c5e4ace50ae567419e08b2d6d98e9ad6d10667db))  - (goliatone)
- Updated style for feature flag UI ([18c0055](https://github.com/goliatone/go-admin/commit/18c0055044988cd04a73c0cd65b672e29f0a33ff))  - (goliatone)
- Feature flags UI ([f424968](https://github.com/goliatone/go-admin/commit/f42496844ed43da4fc4f03619870c51e6e7d9d84))  - (goliatone)
- URL manager to DI container ([82673bc](https://github.com/goliatone/go-admin/commit/82673bc91ae1f37c49098cf32d33591c540a2933))  - (goliatone)
- URL config ([5e66ebd](https://github.com/goliatone/go-admin/commit/5e66ebd3419286c282aeffdaf8ee51aab7e56cb0))  - (goliatone)
- URL config defaults ([c87cc69](https://github.com/goliatone/go-admin/commit/c87cc69e25238d33533555d3f626cd38ecd29b1b))  - (goliatone)
- URL manager ([f3df5b8](https://github.com/goliatone/go-admin/commit/f3df5b8c80412bf16fb31d77c45c597f78bab428))  - (goliatone)
- Feature flags module ([5fc78cd](https://github.com/goliatone/go-admin/commit/5fc78cda6af937219b2eb13df2880409d51ce0da))  - (goliatone)
- List method to feature override ([82612b3](https://github.com/goliatone/go-admin/commit/82612b3c047f43da710f39f4c825e9c8883dcb37))  - (goliatone)
- ROuteSpec for api/feature-flags ([9755370](https://github.com/goliatone/go-admin/commit/9755370de0b21a1a5da86b6d0338f10d88b6b6f3))  - (goliatone)
- List feature flags ([893fe2e](https://github.com/goliatone/go-admin/commit/893fe2e2dc7bffbf83d17f70107051de8f3ee327))  - (goliatone)
- Debug feature flag ([0480753](https://github.com/goliatone/go-admin/commit/048075363a1bb2796e6ff383a1cee7b7f2c2ee07))  - (goliatone)
- Support feature flag keys ([8ceb8b8](https://github.com/goliatone/go-admin/commit/8ceb8b8aed1edc23662ebac46c6e646befed5e47))  - (goliatone)
- Feature flags management ([296299a](https://github.com/goliatone/go-admin/commit/296299a37af97176cddf9adde002576c660ef60b))  - (goliatone)
- Feature flags ([db092f1](https://github.com/goliatone/go-admin/commit/db092f1045cb63f712df824aaae9427c84c76394))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.20.0 ([b47d3de](https://github.com/goliatone/go-admin/commit/b47d3de6d292d679742876a7d297f05a96efc96c))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update examples ([96c9ba3](https://github.com/goliatone/go-admin/commit/96c9ba3a9067f0a941ee05e5c7f61684a3080f3f))  - (goliatone)
- Update guides ([5f7211f](https://github.com/goliatone/go-admin/commit/5f7211faf45ac6680c055347a6a44eb16a1a29a1))  - (goliatone)
- Update tests ([7eb64e5](https://github.com/goliatone/go-admin/commit/7eb64e599b418da10280e60641eeee3328049720))  - (goliatone)

# [0.20.0](https://github.com/goliatone/go-admin/compare/v0.19.0...v0.20.0) - (2026-01-22)


New minor release: v0.20.0

## <!-- 1 -->🐛 Bug Fixes

- Error messages ([b01882f](https://github.com/goliatone/go-admin/commit/b01882fbecdb674f6ef499e3c600116f149a0f68))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.20.0 ([d3091b0](https://github.com/goliatone/go-admin/commit/d3091b0532e45a618f9611de4a3eca69f09c4ee2))  - (goliatone)

## <!-- 16 -->➕ Add

- Admin feature gate integration ([639531e](https://github.com/goliatone/go-admin/commit/639531e73443ec9611069b62f225acd6a123354f))  - (goliatone)
- Runtime feature overrides ([0565bf9](https://github.com/goliatone/go-admin/commit/0565bf9dbb34fdedeceff02546ab11ed0229e11e))  - (goliatone)
- Quickstart use feature gate package ([b6fb3a8](https://github.com/goliatone/go-admin/commit/b6fb3a85e7a1f65aa7f3077439b9a861172f6d74))  - (goliatone)

## <!-- 2 -->🚜 Refactor

- Admin feature gate management ([9841d7b](https://github.com/goliatone/go-admin/commit/9841d7b825a729b535957aafb325693b4e99195a))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.19.0 ([e6e1ba3](https://github.com/goliatone/go-admin/commit/e6e1ba38dc897cdf019e62a835fa3037164b9735))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update tests ([f765dc2](https://github.com/goliatone/go-admin/commit/f765dc2c96a09dc606717e36944d43e99fa34ed2))  - (goliatone)
- Update deps ([6b3b5a2](https://github.com/goliatone/go-admin/commit/6b3b5a233bac56972c01791fc53ed1a09553820c))  - (goliatone)
- Update guides ([9be76b5](https://github.com/goliatone/go-admin/commit/9be76b5b90f791cfff966f248ca8fbf0c12cb701))  - (goliatone)
- Update examples ([d63dbd3](https://github.com/goliatone/go-admin/commit/d63dbd36f5feb30ec081b5823cdd12dec5433517))  - (goliatone)
- Udpate deps ([446d385](https://github.com/goliatone/go-admin/commit/446d3856ba1a739b35fa0ad31566d2cb080cf23e))  - (goliatone)
- Udpate example ([8e56b3a](https://github.com/goliatone/go-admin/commit/8e56b3acddcd9834d0a52cd11947d463474efe58))  - (goliatone)

# [0.19.0](https://github.com/goliatone/go-admin/compare/v0.18.0...v0.19.0) - (2026-01-21)


New minor release: v0.19.0

## <!-- 1 -->🐛 Bug Fixes

- User migrations use dialect migration option ([b5d404c](https://github.com/goliatone/go-admin/commit/b5d404c1b1d0376b6ca5067a9fb5cb67539b572c))  - (goliatone)
- Use new migration setup from go-users ([fe46300](https://github.com/goliatone/go-admin/commit/fe46300ce9a513b2601405cf90ea454a0081ab1a))  - (goliatone)
- Normalize templates ([2d2338e](https://github.com/goliatone/go-admin/commit/2d2338e6ffd202eed911498f4209008e44a7e756))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.19.0 ([384be6c](https://github.com/goliatone/go-admin/commit/384be6c3b5f85dc29e63937be6064a1b41878786))  - (goliatone)

## <!-- 16 -->➕ Add

- Quickstart migrations ([ede1f61](https://github.com/goliatone/go-admin/commit/ede1f616e96a2126107f2eeadfdb64cda26e57e3))  - (goliatone)
- Update client style ([5a9e62c](https://github.com/goliatone/go-admin/commit/5a9e62c76127beeb8b389e5cb33a21f3a7e9ecc7))  - (goliatone)
- Templates updated for auth flow ([e1a0297](https://github.com/goliatone/go-admin/commit/e1a029710feb29e8b6b608bca9adcba4c77317d6))  - (goliatone)
- Auth ui flow handler ([2873158](https://github.com/goliatone/go-admin/commit/28731580c6909574564ac139101b091d02205bc8))  - (goliatone)
- Context for template in auth ([65bd19d](https://github.com/goliatone/go-admin/commit/65bd19d1fadf620e5a693ecf750cf4615448d590))  - (goliatone)
- Password reset confirmation path option ([42d6b97](https://github.com/goliatone/go-admin/commit/42d6b9767d647b051f3676286c1b3ebd8ebe3514))  - (goliatone)
- Secure link to quickstart ([ddcce66](https://github.com/goliatone/go-admin/commit/ddcce66eda202333364f1aa722889a2443d1e66b))  - (goliatone)
- Password reset confirm ([b97fc75](https://github.com/goliatone/go-admin/commit/b97fc758fbd4d8c3add749f0ec953c1669613fa4))  - (goliatone)
- Updated template setup for logo ([91d1932](https://github.com/goliatone/go-admin/commit/91d1932924aa9ac182ab9e4c6385dc237983b49a))  - (goliatone)
- Better theme support ([d281f3e](https://github.com/goliatone/go-admin/commit/d281f3e2534f07a4c49addbf4fad574ec05eafa9))  - (goliatone)
- Updated registration UI ([6273fd9](https://github.com/goliatone/go-admin/commit/6273fd98ba1de4c82614f128c5d87d535745867b))  - (goliatone)
- Udpated template setup ([0ca0cf1](https://github.com/goliatone/go-admin/commit/0ca0cf118ba3a0642d79e3d3cef238c0ea386bff))  - (goliatone)
- Auth ui and onboarding setup ([b18d95c](https://github.com/goliatone/go-admin/commit/b18d95c03d93e475a27b5fb53464630998474b11))  - (goliatone)
- Pwd reset template ([6f042f0](https://github.com/goliatone/go-admin/commit/6f042f0a2163217b73ad9c7f65ea442c9d16b60c))  - (goliatone)
- Register template ([cdeeb0b](https://github.com/goliatone/go-admin/commit/cdeeb0b7ad24a126ae131935c693becad449ea80))  - (goliatone)
- Secure link example ([977100f](https://github.com/goliatone/go-admin/commit/977100fb0153bcee3e4fa4b885b6bbe9a7593f8a))  - (goliatone)
- Client assets for login ([0876970](https://github.com/goliatone/go-admin/commit/087697047f05cb676da441bf9a7f9e2ef53e0a07))  - (goliatone)
- Optional auth ui flags ([33560ab](https://github.com/goliatone/go-admin/commit/33560ab61f9152dfdd7da5aa034c07ed39044afa))  - (goliatone)
- Refactor templates login to be able to have partials ([1b7d93a](https://github.com/goliatone/go-admin/commit/1b7d93a1d2d8ef7ff21a75dda4967e9b99e3b21d))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.18.0 ([5c885cf](https://github.com/goliatone/go-admin/commit/5c885cf4f306c11df3dd313e1e878baf6c390d6b))  - (goliatone)

## <!-- 30 -->📝 Other

- PR [#3](https://github.com/goliatone/go-admin/pull/3): login tpl ([fd15dd3](https://github.com/goliatone/go-admin/commit/fd15dd311467b1d4525661ea3aa90b7905a44d02))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update deps ([b849569](https://github.com/goliatone/go-admin/commit/b8495691d9bca74ed7bb1f6f084934b9e9e13bab))  - (goliatone)
- Udpate example ([25e84e1](https://github.com/goliatone/go-admin/commit/25e84e16b1035052302e1df46cbbc442a97c8fe0))  - (goliatone)
- Update readme ([b08254a](https://github.com/goliatone/go-admin/commit/b08254aaea05e435933464858b475cd892176993))  - (goliatone)
- Update tests ([a7876fd](https://github.com/goliatone/go-admin/commit/a7876fd9f286b059ec53112b11058c552bd48d60))  - (goliatone)
- Update examples ([427285e](https://github.com/goliatone/go-admin/commit/427285eee93c4ac00c99b66c25cb1a2cb4c55b16))  - (goliatone)
- Update guides ([490f2b2](https://github.com/goliatone/go-admin/commit/490f2b2608f229afa4ba919de94e7d23a51b6393))  - (goliatone)

# [0.18.0](https://github.com/goliatone/go-admin/compare/v0.17.0...v0.18.0) - (2026-01-18)


New minor release: v0.18.0

## <!-- 13 -->📦 Bumps

- Bump version: v0.18.0 ([6650ac5](https://github.com/goliatone/go-admin/commit/6650ac56c2e84e09bfdf210763d9d843f61e3727))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.17.0 ([75ee63d](https://github.com/goliatone/go-admin/commit/75ee63d8cabbc53a3e1f39e305135453c2126d0a))  - (goliatone)

# [0.17.0](https://github.com/goliatone/go-admin/compare/v0.16.0...v0.17.0) - (2026-01-18)


New minor release: v0.17.0

## <!-- 1 -->🐛 Bug Fixes

- Fs setup ([9f1d24a](https://github.com/goliatone/go-admin/commit/9f1d24ab2a6649555ace5c863a127d9c5ca5478d))  - (goliatone)
- Keep selve out of update ([7f5f356](https://github.com/goliatone/go-admin/commit/7f5f356c53624cf5c222995ebb6249e8477c852a))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.17.0 ([259d5b6](https://github.com/goliatone/go-admin/commit/259d5b6119cd347118826e844d6e556db3839426))  - (goliatone)

## <!-- 16 -->➕ Add

- Facade for export meta ([9c8232a](https://github.com/goliatone/go-admin/commit/9c8232aed2ade80e0f2cc7514dba6edf20e4c676))  - (goliatone)
- Assets for admin ([2652910](https://github.com/goliatone/go-admin/commit/265291056db7b8f8131d58b0eecb210411d56d55))  - (goliatone)
- Debug panel collector and registry ([1247583](https://github.com/goliatone/go-admin/commit/12475835a2305eabbe58e109798aeeea0d8299f2))  - (goliatone)
- Updated debug panels ([53d1c29](https://github.com/goliatone/go-admin/commit/53d1c2917d3a829c365e33150ad085f0f532f673))  - (goliatone)

## <!-- 2 -->🚜 Refactor

- Use CSS outside templates ([9efbfd9](https://github.com/goliatone/go-admin/commit/9efbfd9a3cdf633c5cf25dea52fe9386e6239e0b))  - (goliatone)
- Debug client setup ([5e9bb2e](https://github.com/goliatone/go-admin/commit/5e9bb2eecdfb5ba5a92299af88140fdaf8a8273d))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.16.0 ([88f8bfc](https://github.com/goliatone/go-admin/commit/88f8bfc70a255d7a8590c443d128f4bd4f139a74))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update docs ([bc4a412](https://github.com/goliatone/go-admin/commit/bc4a412b4a93892326a045ad1cac55378578f980))  - (goliatone)
- Update examples ([5f8f3d9](https://github.com/goliatone/go-admin/commit/5f8f3d98dbdee713e6276627380dce6e46de4832))  - (goliatone)
- Update gitignore ([16766e1](https://github.com/goliatone/go-admin/commit/16766e160dc9678c5ed022427b5db67c0190b17b))  - (goliatone)
- Update deps ([9d6b766](https://github.com/goliatone/go-admin/commit/9d6b7666b088276ccd84df1296a1a8f9452b9c35))  - (goliatone)
- Update tests ([5912931](https://github.com/goliatone/go-admin/commit/5912931f2b874e1bfe3ce0fec2a48430c4bb6b50))  - (goliatone)

# [0.16.0](https://github.com/goliatone/go-admin/compare/v0.15.0...v0.16.0) - (2026-01-17)


New minor release: v0.16.0

## <!-- 1 -->🐛 Bug Fixes

- Udpate session per user ([4a58654](https://github.com/goliatone/go-admin/commit/4a58654dc0d9f1fda5cdb2759de8cd59af353ad8))  - (goliatone)
- Connection and fallback for repl ([acd4bba](https://github.com/goliatone/go-admin/commit/acd4bba6b6683a60245bda4abcb51051a7fe4c0f))  - (goliatone)
- Use admin base path in normalzie debug config ([327ff0e](https://github.com/goliatone/go-admin/commit/327ff0ea6a541ccc2daf99261061c62d34a13c17))  - (goliatone)
- Exclude floating debug button on debug page ([4fa0299](https://github.com/goliatone/go-admin/commit/4fa0299f67bace4688698a3a7a5b13703a60f19a))  - (goliatone)
- Expose debug to facade ([2e265d6](https://github.com/goliatone/go-admin/commit/2e265d68c99f7e9dd57c6a69224286592c059cdd))  - (goliatone)
- Debug layout ([a947c44](https://github.com/goliatone/go-admin/commit/a947c44ba2d8da17661454a6eadac73de884dce8))  - (goliatone)
- Debug console copy to clipboard buttons ([1e37f8c](https://github.com/goliatone/go-admin/commit/1e37f8c5e87f7b722e55dfe794ce8eb7cbaf2766))  - (goliatone)
- Expose debug panels ([ba6f098](https://github.com/goliatone/go-admin/commit/ba6f098b289b7916ddb952a3c2ffafb3f438b0c9))  - (goliatone)
- Use actual go-command interface ([13a508f](https://github.com/goliatone/go-admin/commit/13a508f6d4b985b365c88f6c83dbc0136722deda))  - (goliatone)
- Typeo ([b317f31](https://github.com/goliatone/go-admin/commit/b317f31c80afffb0868aecc57ebdad9dd45d0709))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.16.0 ([c1f0e5e](https://github.com/goliatone/go-admin/commit/c1f0e5e0803638570a8c55cdbe7fa6d263a78d25))  - (goliatone)

## <!-- 16 -->➕ Add

- Json path search for content ([905feab](https://github.com/goliatone/go-admin/commit/905feabf063abfb7d2aa76e16f92e16ac14befa2))  - (goliatone)
- Debug token filtering ([b6eb93c](https://github.com/goliatone/go-admin/commit/b6eb93c1b23fe5e393c384d6f3c2eb0514f8a078))  - (goliatone)
- Debug base path ([ebfd0d4](https://github.com/goliatone/go-admin/commit/ebfd0d460aa0056853629ba944d0e8497603e139))  - (goliatone)
- Updated placeholers ([c509387](https://github.com/goliatone/go-admin/commit/c50938741f5655cc2c77cdbba3757f8a8aa6be1e))  - (goliatone)
- Hide content header ([955cbf7](https://github.com/goliatone/go-admin/commit/955cbf71856e56b51178302f758cd04d4c0acca4))  - (goliatone)
- Udpated debug panels ([ea82081](https://github.com/goliatone/go-admin/commit/ea820817276cf48e3b58570933387f981828a240))  - (goliatone)
- Debug integrations ([f20f034](https://github.com/goliatone/go-admin/commit/f20f034dfd2136897b9b5c11c8cb739ac0163423))  - (goliatone)
- Optional header rendering ([f11ea80](https://github.com/goliatone/go-admin/commit/f11ea809410a49dcbacb3e1af8951b9248c39a36))  - (goliatone)
- Update debug toolbar ([3ae4ce6](https://github.com/goliatone/go-admin/commit/3ae4ce6d1c30af358fd4efce1080d0d1e74351dc))  - (goliatone)
- Update debug assets ([4d64fff](https://github.com/goliatone/go-admin/commit/4d64fffd204411746ccb1a87188fe8c7da733181))  - (goliatone)
- Demo info ([5e769fa](https://github.com/goliatone/go-admin/commit/5e769fad3b9ca6b46b7189b643695b183e7cf03a))  - (goliatone)
- Debug view ([017da23](https://github.com/goliatone/go-admin/commit/017da2364e35df9c774017eedd9699cc2921f997))  - (goliatone)
- Debug template to respect layout options ([b0a6312](https://github.com/goliatone/go-admin/commit/b0a6312197d3d01144edde2db7da1f9cb480c294))  - (goliatone)
- Debug page should be optionally rendered in site ([4fe6d8b](https://github.com/goliatone/go-admin/commit/4fe6d8b561ae5adb0395d0e04979374832a55c1e))  - (goliatone)
- Debug index admin template ([2142fec](https://github.com/goliatone/go-admin/commit/2142fec922ce4bd006003e7de9bbee6308e926ea))  - (goliatone)
- Updated debug setup ([d27397d](https://github.com/goliatone/go-admin/commit/d27397d369194d8e2e69bd1820231b62a19e5f96))  - (goliatone)
- Examples shown ([570f8cb](https://github.com/goliatone/go-admin/commit/570f8cb91caa2e63742197fb744b82286b67392d))  - (goliatone)
- Update toolbars and debugger ([134f4b9](https://github.com/goliatone/go-admin/commit/134f4b91dd27611c978af80b8e938519681412f6))  - (goliatone)
- Debug panels to facade ([9e4c20f](https://github.com/goliatone/go-admin/commit/9e4c20f5e8332cefbd1ebb2e6904498d880dbcd1))  - (goliatone)
- Repl update ([77f0e1d](https://github.com/goliatone/go-admin/commit/77f0e1d6a927ccc88cf8a2c6648aa53204bce762))  - (goliatone)
- Dist output ([fb98f59](https://github.com/goliatone/go-admin/commit/fb98f5953d64de947915590e7c0a03df199929c9))  - (goliatone)
- Styling ([41e3bd6](https://github.com/goliatone/go-admin/commit/41e3bd6de80176dc481c9b91fa03657967355c77))  - (goliatone)
- Highlighting support ([286c15f](https://github.com/goliatone/go-admin/commit/286c15fecf8b729fb386ad75336238049e52b7ae))  - (goliatone)
- RPLE catalog ([a3c884f](https://github.com/goliatone/go-admin/commit/a3c884f36c8479aca8ecb60c235a170ef4d5788f))  - (goliatone)
- Repl debug commands ([b422839](https://github.com/goliatone/go-admin/commit/b422839e02ab24ca9c977b101440e029a4949ab4))  - (goliatone)
- Repl panels to debug ([733b8f2](https://github.com/goliatone/go-admin/commit/733b8f229314deefee1e1b80e0f37f51fcbaac1a))  - (goliatone)
- Debug repl implementation ([e378c98](https://github.com/goliatone/go-admin/commit/e378c986e27637a27d776aed52c4fd7865fb0434))  - (goliatone)
- Register REPL ws routes ([1b3f452](https://github.com/goliatone/go-admin/commit/1b3f4528c777be32e0d1ec87659dcf2eed4af92e))  - (goliatone)
- Repl debug app ([3270015](https://github.com/goliatone/go-admin/commit/3270015c527283880aed85f100257d006df2780f))  - (goliatone)
- Debug REPL setup ([12615b2](https://github.com/goliatone/go-admin/commit/12615b241c9013946d2e8eda4ec2e36bba08d616))  - (goliatone)
- REPL module registration ([9b4e62f](https://github.com/goliatone/go-admin/commit/9b4e62f6b650e25e43ac06a2db885f4a8d1288e0))  - (goliatone)
- Dynamic registration of debug panels ([551adbe](https://github.com/goliatone/go-admin/commit/551adbe03f33b138f00fdef6a129326345a166b8))  - (goliatone)
- Debug page UI ([8075931](https://github.com/goliatone/go-admin/commit/80759315ea76b9d0b8f2d1c2483ad7401b25a90d))  - (goliatone)

## <!-- 2 -->🚜 Refactor

- Expose const for types ([33b9df3](https://github.com/goliatone/go-admin/commit/33b9df332e4f25eaebafa16f21672f95c34281e2))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.15.0 ([0a6369a](https://github.com/goliatone/go-admin/commit/0a6369ae0071884e610ffeabc5a270e3c4834e90))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update examples ([c69e6db](https://github.com/goliatone/go-admin/commit/c69e6dbcac2a01d944e8a4ab634c068991321b50))  - (goliatone)
- Update format ([d31cbb8](https://github.com/goliatone/go-admin/commit/d31cbb8ccbb41de338e2c5bf827e815b1daed8a5))  - (goliatone)
- Clean up templates ([b58231e](https://github.com/goliatone/go-admin/commit/b58231ed95ad9be37c50a76480af6f29eb234d05))  - (goliatone)
- Update depsc ([e452649](https://github.com/goliatone/go-admin/commit/e452649aa3356a58a7f42cf6a53fdb2c86cf024d))  - (goliatone)
- Update deps ([7a85acb](https://github.com/goliatone/go-admin/commit/7a85acbf914f86a13bd0f928ad759f3d22c3a71b))  - (goliatone)
- Update tests ([9c796f0](https://github.com/goliatone/go-admin/commit/9c796f0abada6a566447538c126ca6729a3daf6a))  - (goliatone)

# [0.15.0](https://github.com/goliatone/go-admin/compare/v0.14.0...v0.15.0) - (2026-01-16)


New minor release: v0.15.0

## <!-- 13 -->📦 Bumps

- Bump version: v0.15.0 ([c122dfc](https://github.com/goliatone/go-admin/commit/c122dfc4ace2a2498062e2cd443d18c76499fe45))  - (goliatone)

## <!-- 16 -->➕ Add

- Expose debug query hook provider ([81b5f9b](https://github.com/goliatone/go-admin/commit/81b5f9bcfa577f94c4d3259ae4ec285def5ef742))  - (goliatone)
- Debug quickstart module ([a30912d](https://github.com/goliatone/go-admin/commit/a30912d1e335a259c3f61bcb28446aa838ab3fb8))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.14.0 ([d975242](https://github.com/goliatone/go-admin/commit/d975242164052b5465d0941fd7c5ad02695252de))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update examples ([3be9031](https://github.com/goliatone/go-admin/commit/3be9031d099c777ea0dc98c0c3e8a12c2c7ad613))  - (goliatone)
- Update deps ([ab4e31e](https://github.com/goliatone/go-admin/commit/ab4e31e1192727757c325d56836ee51a7fb708ec))  - (goliatone)
- Udpate readme ([8ee2437](https://github.com/goliatone/go-admin/commit/8ee2437af335b6d8fa2857f1811440b87475ec9e))  - (goliatone)
- Update tests ([4d60a57](https://github.com/goliatone/go-admin/commit/4d60a579a43abf980accb0a3acdc60f7aa0278dd))  - (goliatone)

# [0.14.0](https://github.com/goliatone/go-admin/compare/v0.13.0...v0.14.0) - (2026-01-15)


New minor release: v0.14.0

## <!-- 1 -->🐛 Bug Fixes

- Include theme context with capture view context ([b2c9b8e](https://github.com/goliatone/go-admin/commit/b2c9b8e881bc4bd75d666db6cc684dd74f969781))  - (goliatone)
- Empty activity slice ([b98f252](https://github.com/goliatone/go-admin/commit/b98f2521036ecc2fca2cbc21cae14b47aeed7cad))  - (goliatone)
- Debug toolbar icon alignment ([6e5f68d](https://github.com/goliatone/go-admin/commit/6e5f68decaf278a19b84d7a00516efe481814031))  - (goliatone)
- Root asset check ([f5979d4](https://github.com/goliatone/go-admin/commit/f5979d4600883e43614d88532ccb2f2a74c429cb))  - (goliatone)
- Remove register providers ([0ab9234](https://github.com/goliatone/go-admin/commit/0ab92341748423333d1b46c3852fde88681ae0f0))  - (goliatone)
- Use proper func syntax ([aca3b11](https://github.com/goliatone/go-admin/commit/aca3b11ddc1065d7d79697feb8e0db6180fc953c))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.14.0 ([c8ae63b](https://github.com/goliatone/go-admin/commit/c8ae63be14bcf9bbc4494310008cc998aab14761))  - (goliatone)

## <!-- 16 -->➕ Add

- Query hook for SQL for debug panel ([d160325](https://github.com/goliatone/go-admin/commit/d160325a72cea7511a842dbeb1c9c1b1dbde61d4))  - (goliatone)
- Activity permission for def ([e2dce04](https://github.com/goliatone/go-admin/commit/e2dce040b9053c748770787ab7303bc3381ed870))  - (goliatone)
- Wire activity in boot ([8763877](https://github.com/goliatone/go-admin/commit/876387775a4fc2cf6b41689e3a2b247eb9bd688a))  - (goliatone)
- Integrate activity feed ([5a23072](https://github.com/goliatone/go-admin/commit/5a23072594ec44c9e4f2c9ad98d12e17065cb9e1))  - (goliatone)
- Activity key ([7234079](https://github.com/goliatone/go-admin/commit/7234079b35f5bbaa00afbab5ac4c558e5a575840))  - (goliatone)
- Activity permision attr to config ([62991ae](https://github.com/goliatone/go-admin/commit/62991ae3945766adf7137557a5b16bd7335ac8db))  - (goliatone)
- Refs to activity types ([87655ac](https://github.com/goliatone/go-admin/commit/87655ac957aed7e2f46947b94a614810b758a41e))  - (goliatone)
- Tracking job activity ([c69171f](https://github.com/goliatone/go-admin/commit/c69171f98b5ac846ca9bca7231a2a61926378e49))  - (goliatone)
- Register activity module ([a4e7202](https://github.com/goliatone/go-admin/commit/a4e72022af6a8922e42ba797fbdfe206051c9eea))  - (goliatone)
- Toolbar fab setup ([9ed012c](https://github.com/goliatone/go-admin/commit/9ed012c84bc4eebeb84fa398ad82f9d4640b05ec))  - (goliatone)
- Activity UI layout ([0f3a97a](https://github.com/goliatone/go-admin/commit/0f3a97a6b49801d4bcfba449fb6400f1d2c9f071))  - (goliatone)
- Toolbar setup ([5c5ea78](https://github.com/goliatone/go-admin/commit/5c5ea78b888e610b9ae3b139564cc3e67eaf79e9))  - (goliatone)
- Toolbar alignment ([01eb391](https://github.com/goliatone/go-admin/commit/01eb391cab3a5d3148d0a540977b7c887704d9f4))  - (goliatone)
- Updated debug toolbar ([dc1138a](https://github.com/goliatone/go-admin/commit/dc1138ab2680f6423d628ec53159cc4a41d0a123))  - (goliatone)
- Activity routes ([892cff6](https://github.com/goliatone/go-admin/commit/892cff691fd5edd60ed9daa1da563f60910f0d80))  - (goliatone)
- Activity resource ([462120f](https://github.com/goliatone/go-admin/commit/462120ff413efa5a8ae6d10b0430ad2c216801db))  - (goliatone)
- Activity module ([622f948](https://github.com/goliatone/go-admin/commit/622f948640ddedfee34589db65e2eeed8c842966))  - (goliatone)
- Activity read ([4662444](https://github.com/goliatone/go-admin/commit/46624448b0ebf4da8fb1bb7130f4aa2549a5d135))  - (goliatone)
- Toolbar debug floating button ([d2e1d5c](https://github.com/goliatone/go-admin/commit/d2e1d5c33023f4012ba3f1afb581a07bb54b348b))  - (goliatone)
- Check for router type ([ef76599](https://github.com/goliatone/go-admin/commit/ef76599beea298c26e94c90a076296b223740124))  - (goliatone)
- New style for debug ([aa6acc4](https://github.com/goliatone/go-admin/commit/aa6acc47552ba88dd4b9e42f7f19f27079a9af65))  - (goliatone)
- Register fallback ([904f2e5](https://github.com/goliatone/go-admin/commit/904f2e5f2337351fa9b7e3e88e315072e3f9897b))  - (goliatone)
- Inject vars to template for toolbar ([39e3844](https://github.com/goliatone/go-admin/commit/39e384442e3bf7cee542e4e62b16195a4f505fe7))  - (goliatone)
- Expose debug panels ([12e6533](https://github.com/goliatone/go-admin/commit/12e6533a4013923de896e9abc2947f9926273421))  - (goliatone)
- Toolbar styling ([a388be9](https://github.com/goliatone/go-admin/commit/a388be96d6508a154069708974f39fbf9b8fcfe6))  - (goliatone)
- Toolbar debug ([d84c97c](https://github.com/goliatone/go-admin/commit/d84c97cefcedea69b210b8758eee99d064e03205))  - (goliatone)
- Debug toolbar assets ([aa20992](https://github.com/goliatone/go-admin/commit/aa209926197a4ff663339c01fc04753342c10cd4))  - (goliatone)
- Debug toolbar ([5afff62](https://github.com/goliatone/go-admin/commit/5afff62e5972321a78603b756118480eb44ef30b))  - (goliatone)
- View perms for debug ([4d05772](https://github.com/goliatone/go-admin/commit/4d05772fb1ee89c1df62ed809e6a0c7573fc3516))  - (goliatone)
- Debug collector patch for slog ([f43a843](https://github.com/goliatone/go-admin/commit/f43a843d6165c0eb602349c504cfe90d58671cbf))  - (goliatone)
- Debug masker integration ([fb47090](https://github.com/goliatone/go-admin/commit/fb470904a73429b14852d02cd83df54a960f8ff4))  - (goliatone)
- Admin expose router ([fd80dc8](https://github.com/goliatone/go-admin/commit/fd80dc80fab424bbd5734dadac6f812035c60fa4))  - (goliatone)
- Include router in module context ([adc5f27](https://github.com/goliatone/go-admin/commit/adc5f27e1232382f17b18302ef71e0c25f8a66a0))  - (goliatone)
- Quickstart resolve assets dir ([fea4e30](https://github.com/goliatone/go-admin/commit/fea4e30d7c3f43a15c3d7bc50009dd4eb6e645b6))  - (goliatone)
- AdminRouter exposed in ModuleContext ([af185a3](https://github.com/goliatone/go-admin/commit/af185a3cbaa90c30703c6fcd9a009fa5c8050acc))  - (goliatone)
- Debug client assets ([802b257](https://github.com/goliatone/go-admin/commit/802b257575a7a385542fa4f2537132fe3c223c47))  - (goliatone)
- Debug module panel def ([85b41b7](https://github.com/goliatone/go-admin/commit/85b41b7ae7782564629def86173997c4e54bee7c))  - (goliatone)
- Admin debug collector ([37d9401](https://github.com/goliatone/go-admin/commit/37d9401e3efac6cbe89eb690e3a89fd1f4318d26))  - (goliatone)
- Register paths ([ab77fec](https://github.com/goliatone/go-admin/commit/ab77fecbd883f4b57d689e206fe18d3b8217ea0d))  - (goliatone)
- Settings adapter ([46893b3](https://github.com/goliatone/go-admin/commit/46893b3597ef5b207ffcf60e28886c29fc30574c))  - (goliatone)
- Expose facade module ([eba4b72](https://github.com/goliatone/go-admin/commit/eba4b72ad5dae095bb767f800dca46c41aeccc95))  - (goliatone)
- Register debug ([c788c57](https://github.com/goliatone/go-admin/commit/c788c577bff195652231df3368a7d6e200f10799))  - (goliatone)
- Config setup for debug ([ca25ca3](https://github.com/goliatone/go-admin/commit/ca25ca3be959ec030f263997d7bb1c55de33f65a))  - (goliatone)
- Cache for settings ([3b0ee7a](https://github.com/goliatone/go-admin/commit/3b0ee7a54c9150a27f18ae6d50238bc8d25b97b9))  - (goliatone)
- Ring buffer for debug ([fe65c7a](https://github.com/goliatone/go-admin/commit/fe65c7a06bc1d6c756599aaa91959a4e6c6ca60c))  - (goliatone)
- Debug module ([1e13160](https://github.com/goliatone/go-admin/commit/1e1316018b736552a63d9bc1aa208aa63dda1b23))  - (goliatone)
- Debug client ([81545f8](https://github.com/goliatone/go-admin/commit/81545f83a7d8628aa3adc323fe5016d4e57e4125))  - (goliatone)
- Debug panel ([6cab077](https://github.com/goliatone/go-admin/commit/6cab0770bb32fcb8baa800b7fecc82953468e559))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.13.0 ([849c7f6](https://github.com/goliatone/go-admin/commit/849c7f67275dc897719203fd13ad0f873028b437))  - (goliatone)

## <!-- 30 -->📝 Other

- PR [#2](https://github.com/goliatone/go-admin/pull/2): activity feat ([e4b5887](https://github.com/goliatone/go-admin/commit/e4b58873f77ec6bcebec351db31a9b8b025dd4d5))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update examples ([73039d3](https://github.com/goliatone/go-admin/commit/73039d3fdc06091a348c8e2e32716d9f4263f041))  - (goliatone)
- Update changelog ([be8e965](https://github.com/goliatone/go-admin/commit/be8e9651a3555629d0cfd83ee70ed02f995efdb9))  - (goliatone)
- Update readme ([82dd66c](https://github.com/goliatone/go-admin/commit/82dd66cffbdb21ee3cb1e0a42c4b3934ed5a94f3))  - (goliatone)
- Update tests ([957f920](https://github.com/goliatone/go-admin/commit/957f920e8ef665cb166523d7a0f7a252cf136dde))  - (goliatone)
- Update deps ([1693019](https://github.com/goliatone/go-admin/commit/169301918945ab435df39f7bcae2721ff61de3d4))  - (goliatone)
- Update dev:serve task ([a74d953](https://github.com/goliatone/go-admin/commit/a74d95376382a50749db4a874bcd9076d5529827))  - (goliatone)

# [0.13.0](https://github.com/goliatone/go-admin/compare/v0.12.0...v0.13.0) - (2026-01-14)


New minor release: v0.13.0

## <!-- 1 -->🐛 Bug Fixes

- Datatable should clamp results to max/total ([4e40ff8](https://github.com/goliatone/go-admin/commit/4e40ff89a459ded9e706160dc508d21bb56f16aa))  - (goliatone)
- Template use singualr label ([fe60afb](https://github.com/goliatone/go-admin/commit/fe60afb6e7ccf9cce1332543d40bb380125dc517))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.13.0 ([4b1c515](https://github.com/goliatone/go-admin/commit/4b1c5157404b9ca7bd7efdbfe3dcc8aaf9bb4f04))  - (goliatone)

## <!-- 16 -->➕ Add

- Mock data ([5e93f9b](https://github.com/goliatone/go-admin/commit/5e93f9bba20094c3cffeb42fb93ad8ad6a323dec))  - (goliatone)
- Quickstart UI routes ([a1cb6dd](https://github.com/goliatone/go-admin/commit/a1cb6dd28b7c202fc1259bdf40071abd53ed5f9e))  - (goliatone)
- Quickstart theme view ([286ade6](https://github.com/goliatone/go-admin/commit/286ade6ef819c96d9a9a550b575cb59dfc17cd60))  - (goliatone)
- Quickstart export renderers ([f97d50b](https://github.com/goliatone/go-admin/commit/f97d50b58329accf49502e8b04283b31905ccb96))  - (goliatone)
- Auth UI to quickstart ([f57d3b6](https://github.com/goliatone/go-admin/commit/f57d3b63cda38be96bd1c72a62605688aa5acbc6))  - (goliatone)
- Asset probe for quickstart ([93dfc83](https://github.com/goliatone/go-admin/commit/93dfc838ce8c4ffba35cf9579adfa44d1931a3e6))  - (goliatone)
- Proper labels for items ([59976dc](https://github.com/goliatone/go-admin/commit/59976dc254540b6dc2f3e3755a1b94186a4a613f))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.12.0 ([3449b05](https://github.com/goliatone/go-admin/commit/3449b05bfcd5f40a65ccb6fa33c3c45ebc15b8a0))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update deps ([7ecf488](https://github.com/goliatone/go-admin/commit/7ecf488d7f47d08d181e59917f6ced3e630ce2d0))  - (goliatone)
- Update readme ([2df05c8](https://github.com/goliatone/go-admin/commit/2df05c8c57bb5017e3885e8981e6b6275422f47a))  - (goliatone)
- Update examples ([95dda31](https://github.com/goliatone/go-admin/commit/95dda3163456291243c3fc26eb1f335db5526436))  - (goliatone)

# [0.12.0](https://github.com/goliatone/go-admin/compare/v0.11.0...v0.12.0) - (2026-01-13)


New minor release: v0.12.0

## <!-- 1 -->🐛 Bug Fixes

- Tie quickstart to go-admin version ([6a3e314](https://github.com/goliatone/go-admin/commit/6a3e31471f163d9f4638fc14438d9d7179932542))  - (goliatone)
- Add new interface ([6390c8e](https://github.com/goliatone/go-admin/commit/6390c8e6b04489952d93bc86e870e16ab8aaca65))  - (goliatone)
- Include body in binding ([7436b86](https://github.com/goliatone/go-admin/commit/7436b86ad217ee39b2496dac743eb040ba631924))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.12.0 ([d3e6a59](https://github.com/goliatone/go-admin/commit/d3e6a5970bb7f0ddf29e4a97ed0b9d9840ca3e40))  - (goliatone)

## <!-- 16 -->➕ Add

- View engine ([035dd48](https://github.com/goliatone/go-admin/commit/035dd48304d9d61f81c4d2196ac7eeca07390179))  - (goliatone)
- Quickstart template funcs ([b931418](https://github.com/goliatone/go-admin/commit/b9314187262a9ff35b7e679330b6f5947906a714))  - (goliatone)
- Expose admin types ([08a720a](https://github.com/goliatone/go-admin/commit/08a720a6f8947e04bcf839dfc0046de6e9cf39ef))  - (goliatone)
- Command bus udpate ([2ff009e](https://github.com/goliatone/go-admin/commit/2ff009ea1259d14ba2954cd99f7c41d9f1cb52db))  - (goliatone)
- New command registraion flow ([66cec4f](https://github.com/goliatone/go-admin/commit/66cec4f9dc3f5cd5a2f1561c85be6011dab9ac59))  - (goliatone)
- New command bus ([9f8d8e8](https://github.com/goliatone/go-admin/commit/9f8d8e8068a00cc6cd9441d3ecd12870fe341a2b))  - (goliatone)
- Register commands ([b021fd2](https://github.com/goliatone/go-admin/commit/b021fd25e594d84c5fa71a3158e273f2cfd1767b))  - (goliatone)
- Task to publish quickstart ([905d499](https://github.com/goliatone/go-admin/commit/905d499296c5aaed84b131dae43704268a4fbae9))  - (goliatone)
- CLI helpers ([d8d4ef9](https://github.com/goliatone/go-admin/commit/d8d4ef91bcd4f5761fd0ee9b0d2de6d31b00283f))  - (goliatone)
- Cli config ([28e0980](https://github.com/goliatone/go-admin/commit/28e09801378420f008fb29a3ee2f8547f0c2435b))  - (goliatone)
- Command messages ([92f934f](https://github.com/goliatone/go-admin/commit/92f934ffe523a32a7cc88f387cfeef564bb9be80))  - (goliatone)
- Command bus ([5c29185](https://github.com/goliatone/go-admin/commit/5c29185345b015727d1405e20eed67830f1141ce))  - (goliatone)
- Base ([bfab648](https://github.com/goliatone/go-admin/commit/bfab6489f98eaa614b72911e0f2e2f2b8efbe5bf))  - (goliatone)

## <!-- 2 -->🚜 Refactor

- Command implementation ([c047cc3](https://github.com/goliatone/go-admin/commit/c047cc32005a160715e4eed51d68da69daa73989))  - (goliatone)
- Update command facades ([8613d49](https://github.com/goliatone/go-admin/commit/8613d4916f05b660bc9d116c3205a1bde1482a84))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.11.0 ([a8019a4](https://github.com/goliatone/go-admin/commit/a8019a4be073855b785395cc1cc8032b4e0aec28))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Udpate example ([b69e987](https://github.com/goliatone/go-admin/commit/b69e9877c3b3b05caf48d4c4f5ab7d17b8266658))  - (goliatone)
- Update deps ([7b290be](https://github.com/goliatone/go-admin/commit/7b290bef9405ed029cd8b425b14c1de8a6ceb554))  - (goliatone)
- Update readme ([4fa92c6](https://github.com/goliatone/go-admin/commit/4fa92c6bc11fd80088a7a5413bcad50d2988bc53))  - (goliatone)
- Update tests ([c8d97ae](https://github.com/goliatone/go-admin/commit/c8d97ae03b7b37d6ce80ea76014ee4d25a22909b))  - (goliatone)
- Update examples ([b94aa83](https://github.com/goliatone/go-admin/commit/b94aa8352b791c86ed8d011690a25c08ef5068ce))  - (goliatone)
- Udpate deps ([43aceba](https://github.com/goliatone/go-admin/commit/43acebac2b1b37b49479857ddf53f090f50897a7))  - (goliatone)

# [0.11.0](https://github.com/goliatone/go-admin/compare/v0.10.0...v0.11.0) - (2026-01-13)


New minor release: v0.11.0

## <!-- 1 -->🐛 Bug Fixes

- Format ([8806cde](https://github.com/goliatone/go-admin/commit/8806cdeeb7fde7f89dfc9f557607fbda15b51144))  - (goliatone)
- Testing prefs ([c4f745f](https://github.com/goliatone/go-admin/commit/c4f745f1b8b272960263538d7edd151c938a35fd))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.11.0 ([12c6205](https://github.com/goliatone/go-admin/commit/12c620509c2a86099cf62f53133a67252277209e))  - (goliatone)

## <!-- 16 -->➕ Add

- Use go-errors for prefs ([845eac4](https://github.com/goliatone/go-admin/commit/845eac4e4f886d59d28de80b752465d47b8fde2c))  - (goliatone)
- Config defaults for admin prefs ([d635ed1](https://github.com/goliatone/go-admin/commit/d635ed1292bc6a1ddbfe29f19383273de8b87b42))  - (goliatone)
- Take tenant and org ID into account in contxt ([46c7cee](https://github.com/goliatone/go-admin/commit/46c7cee0ed98cd71f7bdff21c3837718c66758bd))  - (goliatone)
- Expose preference types ([e86eb1f](https://github.com/goliatone/go-admin/commit/e86eb1f999c414a3bf2a87936f698bd82308ff4c))  - (goliatone)
- Upsert and delete actions to user prefs ([84dd3ac](https://github.com/goliatone/go-admin/commit/84dd3ac1213b4a7d9b67f11e07c334f62c869f2c))  - (goliatone)
- Preferences query and scope ([e68ce24](https://github.com/goliatone/go-admin/commit/e68ce24806f96e34b7dfdbcbbb32ad33c76db082))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.10.0 ([ded70f4](https://github.com/goliatone/go-admin/commit/ded70f47ea09ff90d2a0001d480904efdb05a5bd))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update examples ([d551528](https://github.com/goliatone/go-admin/commit/d551528c0161470cbd2a5d2fef94c88a2fb6ed47))  - (goliatone)
- Update readme ([0595483](https://github.com/goliatone/go-admin/commit/059548371e91d5d2233ed380b9b1964375e74e49))  - (goliatone)
- Update tests ([d6a8e6b](https://github.com/goliatone/go-admin/commit/d6a8e6b925402499313e87826439d591579e6e6f))  - (goliatone)

# [0.10.0](https://github.com/goliatone/go-admin/compare/v0.9.0...v0.10.0) - (2026-01-12)


New minor release: v0.10.0

## <!-- 1 -->🐛 Bug Fixes

- Test for routes ([132f093](https://github.com/goliatone/go-admin/commit/132f093d9317b51fef7db64271a9067b4384be91))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.10.0 ([310e24e](https://github.com/goliatone/go-admin/commit/310e24eaa77413e1dbeb2e952f2338dedd4fcca7))  - (goliatone)

## <!-- 16 -->➕ Add

- Clear method to user preferences ([5fd367f](https://github.com/goliatone/go-admin/commit/5fd367f7c10727149726df9fbd6d2d1d1679faf3))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.9.0 ([65e6061](https://github.com/goliatone/go-admin/commit/65e60617c36488c11957fdb2685e5cf426539d18))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update style ([c8f2cd0](https://github.com/goliatone/go-admin/commit/c8f2cd0f517daede7705f2b39c848e83564e968e))  - (goliatone)
- Update deps ([574413e](https://github.com/goliatone/go-admin/commit/574413e522ae122a715952c9b2e5b78a48e11336))  - (goliatone)
- Update tests ([b95e093](https://github.com/goliatone/go-admin/commit/b95e0931eee0ae07e127490bb0032260d9a219c7))  - (goliatone)
- Update readme ([c1577fd](https://github.com/goliatone/go-admin/commit/c1577fddcf2109782ebbb645f525f215d510be6b))  - (goliatone)

# [0.9.0](https://github.com/goliatone/go-admin/compare/v0.8.0...v0.9.0) - (2026-01-12)


New minor release: v0.9.0

## <!-- 13 -->📦 Bumps

- Bump version: v0.9.0 ([bef6be8](https://github.com/goliatone/go-admin/commit/bef6be80b9ed0fd42972061d7a92ef910b3eda14))  - (goliatone)

## <!-- 16 -->➕ Add

- With preferences setup ([fcb894e](https://github.com/goliatone/go-admin/commit/fcb894ee364960eb462f6bd8cf60f73be0dc7d09))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.8.0 ([aaf8ae2](https://github.com/goliatone/go-admin/commit/aaf8ae2aa5c5cb5ef6b928168c2488872021deb8))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update deps ([57d3ce6](https://github.com/goliatone/go-admin/commit/57d3ce601ebea357c1677944add0d743ab2064f6))  - (goliatone)

# [0.8.0](https://github.com/goliatone/go-admin/compare/v0.7.0...v0.8.0) - (2026-01-10)


New minor release: v0.8.0

## <!-- 13 -->📦 Bumps

- Bump version: v0.8.0 ([a2c463a](https://github.com/goliatone/go-admin/commit/a2c463ae39fed11e50bc1fd568ba102167c93d42))  - (goliatone)

## <!-- 16 -->➕ Add

- Better error info ([490684c](https://github.com/goliatone/go-admin/commit/490684cec573d29ad40573772d5c624cb7253afc))  - (goliatone)
- Acl to panel ([c02337d](https://github.com/goliatone/go-admin/commit/c02337d284eba1b8113320c81c90f508b1758507))  - (goliatone)
- Form generator confit ([907eaaa](https://github.com/goliatone/go-admin/commit/907eaaaa93cd7bbc595720d6e4e9a92e14395e19))  - (goliatone)
- Preferences setup ([b7cf9fc](https://github.com/goliatone/go-admin/commit/b7cf9fcb4b7e1edd6e06960852c3da891db2edb8))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.7.0 ([015c223](https://github.com/goliatone/go-admin/commit/015c2238d8754a3e2f2ca609b34d5797fe14ebf4))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update tests ([1d136e9](https://github.com/goliatone/go-admin/commit/1d136e992c5406d36a8ccbd574b188107dd3f82a))  - (goliatone)
- Update readme ([b3641ec](https://github.com/goliatone/go-admin/commit/b3641ec7d9492cf5ebb7422bcc731429f42042c4))  - (goliatone)
- Update deps ([6ec8f9e](https://github.com/goliatone/go-admin/commit/6ec8f9efa18a8fdbd99b28a3de8f0004d0b5db98))  - (goliatone)

# [0.7.0](https://github.com/goliatone/go-admin/compare/v0.6.0...v0.7.0) - (2026-01-09)


New minor release: v0.7.0

## <!-- 1 -->🐛 Bug Fixes

- Typeo ([ffaa2b6](https://github.com/goliatone/go-admin/commit/ffaa2b69a023839a5ea5749788b22db1d0bfc819))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.7.0 ([d67df54](https://github.com/goliatone/go-admin/commit/d67df544c34bda8d660e3077abd0d187066ddbd5))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.6.0 ([07007e7](https://github.com/goliatone/go-admin/commit/07007e7167616d5ed0154ed0a8043aadbc07cbc4))  - (goliatone)

# [0.6.0](https://github.com/goliatone/go-admin/compare/v0.5.0...v0.6.0) - (2026-01-09)


New minor release: v0.6.0

## <!-- 13 -->📦 Bumps

- Bump version: v0.6.0 ([9b8366c](https://github.com/goliatone/go-admin/commit/9b8366c71ed1cf19eb79afea9ad61becb966e627))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.5.0 ([13a6a18](https://github.com/goliatone/go-admin/commit/13a6a18c7f9c76f728861093876d1828ce8f6b6f))  - (goliatone)

# [0.5.0](https://github.com/goliatone/go-admin/compare/v0.4.0...v0.5.0) - (2026-01-09)


New minor release: v0.5.0

## <!-- 13 -->📦 Bumps

- Bump version: v0.5.0 ([1505ca2](https://github.com/goliatone/go-admin/commit/1505ca25559037c15c3f264bf86897ec3129566f))  - (goliatone)

## <!-- 16 -->➕ Add

- Form generator incorporate optional configuration ([b3799d2](https://github.com/goliatone/go-admin/commit/b3799d29762b16c602449063eae6446b4801040c))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.4.0 ([d367e49](https://github.com/goliatone/go-admin/commit/d367e49c081b963939eecb42de3aa04181d7c5e4))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update docs ([b7586c1](https://github.com/goliatone/go-admin/commit/b7586c1c07c73f252faacd26a3be3b44d0ca31d1))  - (goliatone)
- Update tests ([407824e](https://github.com/goliatone/go-admin/commit/407824e0b3a7db6b867884c77bde4c974fb4b7ef))  - (goliatone)
- Update deps ([eb2ebe2](https://github.com/goliatone/go-admin/commit/eb2ebe25f43ddcf55ea49a767e6c45bae5aa826b))  - (goliatone)

# [0.4.0](https://github.com/goliatone/go-admin/compare/v0.3.0...v0.4.0) - (2026-01-08)


New minor release: v0.4.0

## <!-- 1 -->🐛 Bug Fixes

- Facade for area def ([59f6fb2](https://github.com/goliatone/go-admin/commit/59f6fb247bb88f0194a6d83b181c28d0996091c1))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.4.0 ([19ef68f](https://github.com/goliatone/go-admin/commit/19ef68fa8967ae42ab9323e2988f7d2671a2e854))  - (goliatone)

## <!-- 16 -->➕ Add

- Tab rendering ([ccd1f32](https://github.com/goliatone/go-admin/commit/ccd1f327bb68da7be393ce185a679ef6b354c37b))  - (goliatone)
- Include templates for content ([5e9e2c5](https://github.com/goliatone/go-admin/commit/5e9e2c5d8bc8dba7ce67f5bf9d7d7dace3fea01b))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.3.0 ([82884c3](https://github.com/goliatone/go-admin/commit/82884c3c9ea76760758b9c9c73306f85c6de6a53))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Udpate assets ([1436868](https://github.com/goliatone/go-admin/commit/1436868bfdae3fb6b8f684e42967e2a02798adca))  - (goliatone)
- Update examples ([f82e394](https://github.com/goliatone/go-admin/commit/f82e39480ba96af03ad982ec09fb901b80427e2f))  - (goliatone)
- Update tests ([ec11d1c](https://github.com/goliatone/go-admin/commit/ec11d1ceee86c342e859fa3c9c9772ad3bdd00fb))  - (goliatone)

# [0.3.0](https://github.com/goliatone/go-admin/compare/v0.2.0...v0.3.0) - (2026-01-08)


New minor release: v0.3.0

## <!-- 1 -->🐛 Bug Fixes

- Root dir to client ([874155d](https://github.com/goliatone/go-admin/commit/874155d7aa213ef20eab1c0d05a6c3076f9b66e0))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.3.0 ([db1e217](https://github.com/goliatone/go-admin/commit/db1e217c41d7a6151225994205eafd6c62b4f9ff))  - (goliatone)

## <!-- 2 -->🚜 Refactor

- Move templates to client ([f86a97c](https://github.com/goliatone/go-admin/commit/f86a97c9eb84a2a47fb2608171b2aa6ee433f769))  - (goliatone)
- Move assets from example to package ([5716566](https://github.com/goliatone/go-admin/commit/5716566dec232517e5005bc6ce6f090ec46e8809))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.2.0 ([e6c0f9c](https://github.com/goliatone/go-admin/commit/e6c0f9c46266a38b79d2eb4d459f48778508bc86))  - (goliatone)

## <!-- 30 -->📝 Other

- PR [#1](https://github.com/goliatone/go-admin/pull/1): assets ([c4538d1](https://github.com/goliatone/go-admin/commit/c4538d10f118880325afaa1e352f3ea7706f90d8))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update assets runtime ([5d2b8d9](https://github.com/goliatone/go-admin/commit/5d2b8d95480df5a5919a0eab23347883481c892c))  - (goliatone)
- Update task to serve assets ([72e8058](https://github.com/goliatone/go-admin/commit/72e8058bd83d96d5ce422abea37f79c0fee100a1))  - (goliatone)
- Update tests ([f405780](https://github.com/goliatone/go-admin/commit/f4057805ee988481d86d6887cb7bfa3be04069b6))  - (goliatone)

# [0.2.0](https://github.com/goliatone/go-admin/compare/v0.1.0...v0.2.0) - (2026-01-07)


New minor release: v0.2.0

## <!-- 13 -->📦 Bumps

- Bump version: v0.2.0 ([8c7a205](https://github.com/goliatone/go-admin/commit/8c7a2056249a5ada4bd62ee0c5e3286f8af13252))  - (goliatone)

## <!-- 16 -->➕ Add

- Tabs and panel support ([d126dc9](https://github.com/goliatone/go-admin/commit/d126dc903c9857e696c647ddac2163dfec46b19a))  - (goliatone)
- Role assignment lookup ([707b317](https://github.com/goliatone/go-admin/commit/707b317a20759f03e68221115f07fb1fbcda2095))  - (goliatone)
- Penal tabs support ([c8c8cdf](https://github.com/goliatone/go-admin/commit/c8c8cdf60639e6270ac7ff4164479b68ba21c04e))  - (goliatone)
- Response envelope ([15b4c8c](https://github.com/goliatone/go-admin/commit/15b4c8c544e042410d8746fe150f008b6767a5e4))  - (goliatone)
- Support for tabs in panel ([97385fc](https://github.com/goliatone/go-admin/commit/97385fcb0f1f4913dfed12144400d230cb344d8a))  - (goliatone)
- Role lookup and panel setup ([11dd17a](https://github.com/goliatone/go-admin/commit/11dd17a9fce914866381d07578b141761889da2c))  - (goliatone)
- Datatable updates ([bc7ff63](https://github.com/goliatone/go-admin/commit/bc7ff636cef84767e2afb2265200883ad29c6da9))  - (goliatone)
- Tabs panel ([b4ee541](https://github.com/goliatone/go-admin/commit/b4ee541e9bc0ce1097653fa633bcc35f14578da7))  - (goliatone)
- Tabs ([3a36da8](https://github.com/goliatone/go-admin/commit/3a36da8ac726adfdcc008d3b2423237dc5be65e1))  - (goliatone)

## <!-- 3 -->📚 Documentation

- Update changelog for v0.1.0 ([2a749b7](https://github.com/goliatone/go-admin/commit/2a749b700883b2369bdda08cc2ea8ac5db5baa82))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Udpate example ([95d28b8](https://github.com/goliatone/go-admin/commit/95d28b8be218fa562d3ec9fc7be5e94a854380ae))  - (goliatone)
- Update tests ([991902e](https://github.com/goliatone/go-admin/commit/991902ec603d34fa25210fe655b8595ecc79d134))  - (goliatone)
- Update examples ([aee947f](https://github.com/goliatone/go-admin/commit/aee947f656c2c6eadc274f9b9ab8ac757e1f80bd))  - (goliatone)
- Update deps ([12109d6](https://github.com/goliatone/go-admin/commit/12109d67421c2bc35db550d51b64249593f757db))  - (goliatone)

# [0.1.0](https://github.com/goliatone/go-admin/tree/v0.1.0) - (2026-01-07)


New minor release: v0.1.0

## <!-- 1 -->🐛 Bug Fixes

- Build seed menu ([f24d802](https://github.com/goliatone/go-admin/commit/f24d802161bf662afeb9a11b3ec30eb7d64c1121))  - (goliatone)
- Error mapping to normalize http messages ([2b8e7d5](https://github.com/goliatone/go-admin/commit/2b8e7d562b6c6c7714c3452e9a4522f9642a8463))  - (goliatone)
- Users edit replace id param ([cd78a80](https://github.com/goliatone/go-admin/commit/cd78a80d63487338ce0586aa7e29148b7c6ddd16))  - (goliatone)
- Use pointer position for menu item ([b65bbe3](https://github.com/goliatone/go-admin/commit/b65bbe3d03e871d1822899476689bb863106a22c))  - (goliatone)
- Navigation ordering ([5e84c75](https://github.com/goliatone/go-admin/commit/5e84c752dbd5d875987d7e3ccae7a3b1e9a210d9))  - (goliatone)
- Include locale in cms query ([9128d24](https://github.com/goliatone/go-admin/commit/9128d2429f43f657789b4b31d9e6ca7f391a33bb))  - (goliatone)
- Add parent id to main menu ([55766d1](https://github.com/goliatone/go-admin/commit/55766d1509ce37b3d711e0f0ada8f98654f74c4d))  - (goliatone)
- Quickstart menu builder ([d4a1c49](https://github.com/goliatone/go-admin/commit/d4a1c4949abf7eabccca835facb9892a56b6c0c8))  - (goliatone)
- Prevent duplicates in menus ([deff818](https://github.com/goliatone/go-admin/commit/deff818a8ce4463cc3f9abd5ca20312f31a6b27f))  - (goliatone)
- Navigation menu builder ([8f06b46](https://github.com/goliatone/go-admin/commit/8f06b464e45f13e33b9654849e86b9730e80c29c))  - (goliatone)
- Make module filtrable ([252e8a7](https://github.com/goliatone/go-admin/commit/252e8a72c8f4de2944caab6b8f97bbe5e7b33bd9))  - (goliatone)

## <!-- 13 -->📦 Bumps

- Bump version: v0.1.0 ([5f35d3f](https://github.com/goliatone/go-admin/commit/5f35d3f95461e8472d7c1bba2963daeed0f1b72d))  - (goliatone)

## <!-- 16 -->➕ Add

- Quickstart support config with flags ([7d1e21d](https://github.com/goliatone/go-admin/commit/7d1e21d6aaf4dafcbe490fba5f977e8f021e5ef4))  - (goliatone)
- Quickstart dashboard renderer and templates ([b5c59c1](https://github.com/goliatone/go-admin/commit/b5c59c1903e8e7845c3380cad3482b0253ee14bf))  - (goliatone)
- Quickstart feature gates ([3c3d3de](https://github.com/goliatone/go-admin/commit/3c3d3dede447ee77b000bc371c2d661ee45ddc8c))  - (goliatone)
- Ssr tempalte ([03b3d9a](https://github.com/goliatone/go-admin/commit/03b3d9a6a36098c8b5c569d198e9bb3b5c77d7fb))  - (goliatone)
- Quickstart auth setup ([1394cc4](https://github.com/goliatone/go-admin/commit/1394cc4926f240205682173aeb643c415bfb817e))  - (goliatone)
- Export service refactored ([43d9749](https://github.com/goliatone/go-admin/commit/43d974900a7cae0ec38f04b2af9a6e9950e299e4))  - (goliatone)
- Export config panel setup ([3f25c03](https://github.com/goliatone/go-admin/commit/3f25c032e46284d6d283f375f403f28e4ffa6765))  - (goliatone)
- Integrate go-export with admin ([58ac0c4](https://github.com/goliatone/go-admin/commit/58ac0c475a0e115cfad5b82ed45b58e8de624efc))  - (goliatone)
- Export registration to boot ([8066d2c](https://github.com/goliatone/go-admin/commit/8066d2c6befa017fc8a4ff67ed2aab6f29197b53))  - (goliatone)
- Export integration ([e94b9f0](https://github.com/goliatone/go-admin/commit/e94b9f0164aa8960c6b8515b544f4b9413b23e6e))  - (goliatone)
- Export setup in quickstart ([cdcb130](https://github.com/goliatone/go-admin/commit/cdcb1304d78676569a1f1507631af9ea072481fd))  - (goliatone)
- Boosted quickstart for a more batteries included setup ([df2e5e7](https://github.com/goliatone/go-admin/commit/df2e5e753073dff4fc37c83c4edf6b7dda04b5b9))  - (goliatone)
- Admin config to adapter result ([906056b](https://github.com/goliatone/go-admin/commit/906056b8b6d89dccc4ae88d74336b0ccf584eeca))  - (goliatone)
- QueryValues to crud context adapter ([ff5d8ca](https://github.com/goliatone/go-admin/commit/ff5d8ca788ab8788db0e4ca35dc925257f8e8257))  - (goliatone)
- Preference ui management ([95ebd75](https://github.com/goliatone/go-admin/commit/95ebd7562b6cbba590f40d0bf5815bba1b295233))  - (goliatone)
- In mememory notification service ([89d44b7](https://github.com/goliatone/go-admin/commit/89d44b755fa7f86e821a9ef276741bb957078cf5))  - (goliatone)
- Updated API for admin ([d8a8810](https://github.com/goliatone/go-admin/commit/d8a8810dc1de37e6d2d1ab01e28959928635b073))  - (goliatone)
- Attach tenants to default module ([aebb6fc](https://github.com/goliatone/go-admin/commit/aebb6fc732d0337ef7372cefec72598cdcd25110))  - (goliatone)
- Canonical name handling for nav ([3cab581](https://github.com/goliatone/go-admin/commit/3cab581c5063dd1c5dbd2fbf323760080429b0cc))  - (goliatone)
- Extract locale from context ([781b1bb](https://github.com/goliatone/go-admin/commit/781b1bb020a87f4718a8cdfd9858f2258b26e45c))  - (goliatone)
- Cms adapter setup ([2d2558f](https://github.com/goliatone/go-admin/commit/2d2558f805d00c2beb35d6d41babb50489850475))  - (goliatone)
- Updated quickstart setup ([488d372](https://github.com/goliatone/go-admin/commit/488d372fd53d2835a29acdeb73f5dc1fe03b771c))  - (goliatone)
- Admin pkg ([8b993b3](https://github.com/goliatone/go-admin/commit/8b993b380329ba3fd5a30bf6044d89c5141d0882))  - (goliatone)
- Admin modules ([4809cb6](https://github.com/goliatone/go-admin/commit/4809cb6ffb77ef7562b4c305f1c125c0fae8893f))  - (goliatone)
- Admin notifications ([7e32d56](https://github.com/goliatone/go-admin/commit/7e32d56b5baefd102aaa85aac97cd0d27a6f92e8))  - (goliatone)
- Admin deps ([317a485](https://github.com/goliatone/go-admin/commit/317a4851b31e10c3b744e1689d73952b22aa1ed0))  - (goliatone)
- Internal boot refactoring ([21135b9](https://github.com/goliatone/go-admin/commit/21135b9ce2c58d555630dd1688408efe1136e291))  - (goliatone)
- Dashboard godash config ([c678d38](https://github.com/goliatone/go-admin/commit/c678d385b504ded079ed4a1ebc8dfb202548db7c))  - (goliatone)
- Config defaults ([2646f90](https://github.com/goliatone/go-admin/commit/2646f9051597ccd481a62971c4c0aac18dea374b))  - (goliatone)
- Bootstrap refactoring ([ffae32e](https://github.com/goliatone/go-admin/commit/ffae32ef8baaa474df25f56447158ea6db647594))  - (goliatone)
- Template setup ([f3d904e](https://github.com/goliatone/go-admin/commit/f3d904e6fe3db88c3d96942d5524a687bddcf50c))  - (goliatone)
- Fiber eror handler ([c2e493a](https://github.com/goliatone/go-admin/commit/c2e493ae5c2a5d777c0ad0c00a6254c556e3ac75))  - (goliatone)
- Activity integration with notification ([0efa1db](https://github.com/goliatone/go-admin/commit/0efa1db897e25f0a9c34c60dc026a402e570d4a8))  - (goliatone)
- Activity panel ([893d41e](https://github.com/goliatone/go-admin/commit/893d41e20a9055068d2080de429a2da338425a82))  - (goliatone)
- Select from request in theme ([e916da4](https://github.com/goliatone/go-admin/commit/e916da413c27d3375b14f0a6c64ebf32fdfe19fa))  - (goliatone)
- Profile use persistence store ([34b55cf](https://github.com/goliatone/go-admin/commit/34b55cf471100dca3a8c1d6d797448d72050825c))  - (goliatone)
- Add repository registry ([89dbccd](https://github.com/goliatone/go-admin/commit/89dbccdce8fd2e0a108d6c924b22dbd409b21920))  - (goliatone)
- Menu and menu item name access ([e89009d](https://github.com/goliatone/go-admin/commit/e89009dc3bf0e4dcf20d4a19bb2ea07e3ec3bdd7))  - (goliatone)
- Channel support for activity ([5d1b5af](https://github.com/goliatone/go-admin/commit/5d1b5af6947d6a3e3277588d02ce1856d78abae7))  - (goliatone)
- Datatable assets for actions ([0dad11f](https://github.com/goliatone/go-admin/commit/0dad11fbbd1cc7b775f637e774503a0cdc8422a1))  - (goliatone)
- Session management ([9f11062](https://github.com/goliatone/go-admin/commit/9f11062d245adab2cc99ff1262ca27f6d8981096))  - (goliatone)
- User management commadns ([97c2487](https://github.com/goliatone/go-admin/commit/97c248756177bf03d0e3f037b2ef08f2d6f0b609))  - (goliatone)
- Quickstart support for demo ([d1d6b32](https://github.com/goliatone/go-admin/commit/d1d6b3263712bdf26b456782fc3fd44dca81a2d0))  - (goliatone)
- Quick start for demo ([c2523ac](https://github.com/goliatone/go-admin/commit/c2523acf0ab293b2363ca122e21eb52c4e6da06f))  - (goliatone)
- Settings adapter ([48e47c4](https://github.com/goliatone/go-admin/commit/48e47c4e622c6e8b509bd67f9ddb726c52b0860b))  - (goliatone)
- Tenants crud ([df25659](https://github.com/goliatone/go-admin/commit/df25659893356ec82a155110c21419063fa93faa))  - (goliatone)
- Activity record imp ([852df24](https://github.com/goliatone/go-admin/commit/852df2461ad0b4773185d7841c067fd0f605f346))  - (goliatone)
- Crud resource views ([3c48078](https://github.com/goliatone/go-admin/commit/3c4807879c87a6e0aa938c4be254a5d8e5f1ae5a))  - (goliatone)
- Sidebar setup ([97e0454](https://github.com/goliatone/go-admin/commit/97e04546690dd27ece3417d1cba7e056898e6065))  - (goliatone)
- Repository imp ([6907dde](https://github.com/goliatone/go-admin/commit/6907dde6ea894d900ddb1403c351e256e32e5cae))  - (goliatone)
- Admin users module ([e2f7e08](https://github.com/goliatone/go-admin/commit/e2f7e08badd756d2bd5da24bd2c7ba96680cb8a0))  - (goliatone)
- Admin organizations module ([170aaa3](https://github.com/goliatone/go-admin/commit/170aaa375d767ff0555b16db438cc5f948f85d52))  - (goliatone)
- Admin cms adapters ([0bd84a7](https://github.com/goliatone/go-admin/commit/0bd84a767e470173251afe1666a20e6fd7b23e92))  - (goliatone)
- Admin preferences module ([5bef561](https://github.com/goliatone/go-admin/commit/5bef561b231f3f6bcd578c322f3e06d40addcd20))  - (goliatone)
- Admin tenants module ([cb04e1a](https://github.com/goliatone/go-admin/commit/cb04e1a79257e0cd5e0097e8a7ef424a1667cbc5))  - (goliatone)
- Admin theme ([2dfcd04](https://github.com/goliatone/go-admin/commit/2dfcd04aa77f9c01cfc2190df379fac1f1dc2af6))  - (goliatone)
- Admin profile ([8094c6f](https://github.com/goliatone/go-admin/commit/8094c6f6409fc698e708a4fd9a2a73609d1e8309))  - (goliatone)
- Testdata ([75f7dad](https://github.com/goliatone/go-admin/commit/75f7dade91e97fd8b2735135d65b72a5c8b9be06))  - (goliatone)
- Media initial pass ([36ac1f1](https://github.com/goliatone/go-admin/commit/36ac1f1e2125ff93790d20d5f2219c62d80cda3f))  - (goliatone)
- Bulk and export initial pass ([a0fdf5b](https://github.com/goliatone/go-admin/commit/a0fdf5b09b5d1d32f87331e7266377cdb4c8fdad))  - (goliatone)
- Feature management to jobs ([a97835f](https://github.com/goliatone/go-admin/commit/a97835ff0d944e8825372b6b09977a7954155a30))  - (goliatone)
- Noop notification service ([f9cc161](https://github.com/goliatone/go-admin/commit/f9cc161cbfa5ce3876ecc11e134ccc2b684cdb2b))  - (goliatone)
- Handler for feature disabled ([85b4a6c](https://github.com/goliatone/go-admin/commit/85b4a6c58a7b056a1ccfdf116ea43337879e05f5))  - (goliatone)
- Normalzie error ([a742e42](https://github.com/goliatone/go-admin/commit/a742e4231828c42f7057c53bdb0427f2229b8abf))  - (goliatone)
- CMS memory repo imp ([b0e5d46](https://github.com/goliatone/go-admin/commit/b0e5d468d23d4cc103822df397469f5afdf9ee2d))  - (goliatone)
- Translator implementation ([963f4fc](https://github.com/goliatone/go-admin/commit/963f4fc1cae11b89f4836643ad3919af7f1ac5a1))  - (goliatone)
- Repository CRUD ([a7b69f4](https://github.com/goliatone/go-admin/commit/a7b69f47f01d8b4aa4f76319b248e217c16c523a))  - (goliatone)
- CMS repository ([1bf5a0a](https://github.com/goliatone/go-admin/commit/1bf5a0a2f4048d900b4bf20ceec6eeedd5c59b0b))  - (goliatone)
- Panel form adapter ([4bf8cda](https://github.com/goliatone/go-admin/commit/4bf8cdab48da4791c8462956a6459449851dbe01))  - (goliatone)
- Feature flag management ([4e0532a](https://github.com/goliatone/go-admin/commit/4e0532a74c17313fb67439f3fc9e49e463b65cc4))  - (goliatone)
- Navigation item implements requirements for menu ([30c3b25](https://github.com/goliatone/go-admin/commit/30c3b25a1f83b90e4219a66705d6175d53b8a426))  - (goliatone)
- Translation for modules ([10db282](https://github.com/goliatone/go-admin/commit/10db282044b37186f3dda3c534ec3bd932b9451e))  - (goliatone)
- Feature flag ([111c6f4](https://github.com/goliatone/go-admin/commit/111c6f4bf3fdeddc9ac04a8159774674c7af6c0a))  - (goliatone)
- Class/style to cms setup ([2ffe61e](https://github.com/goliatone/go-admin/commit/2ffe61ee754bbea98087479f3fa765a8d6e32b96))  - (goliatone)
- Feature flag setup ([e72046c](https://github.com/goliatone/go-admin/commit/e72046c087a1836988cb87b31191e92fc0f8ce42))  - (goliatone)
- Config menu code ([296e809](https://github.com/goliatone/go-admin/commit/296e809afcab3dadcf07ba12540ec30a7f1e02a3))  - (goliatone)
- Module support ([e34d24b](https://github.com/goliatone/go-admin/commit/e34d24b3f425029fcc58d4306c60e85297dc64c6))  - (goliatone)
- Activity, notifications, and settings ([7eddea7](https://github.com/goliatone/go-admin/commit/7eddea7c76923fce6f3bc8e2a8c1fd20b63f0705))  - (goliatone)
- Settings implementation ([82c05cf](https://github.com/goliatone/go-admin/commit/82c05cfd8eea69428184da92505d8416202699fc))  - (goliatone)
- Navigation setup ([d9d2a3d](https://github.com/goliatone/go-admin/commit/d9d2a3d97b3fbfe69ce2cd3b267f1b7971b9e107))  - (goliatone)
- Initial implementation ([103e028](https://github.com/goliatone/go-admin/commit/103e0281d1f7530150c7a219d16f02f016d77952))  - (goliatone)

## <!-- 2 -->🚜 Refactor

- Quickstart use go-cms built it ([4e1a49f](https://github.com/goliatone/go-admin/commit/4e1a49f96607ad71d6aa6f96413131d62d3c6dac))  - (goliatone)
- Move functionality to go-cms ([7a56366](https://github.com/goliatone/go-admin/commit/7a563662db86a558e16f94bebfe859fe4d12e141))  - (goliatone)
- Remove code that is handled by go-cms ([fac7b92](https://github.com/goliatone/go-admin/commit/fac7b921c1d6c94bc9cd0fc89eae8bc3cb315d88))  - (goliatone)
- Update our go-cms adapter for latest version ([2450228](https://github.com/goliatone/go-admin/commit/245022850a388b010afcc9fde8ea7a8dc99da9e5))  - (goliatone)
- Admin setup ([8eaa8b6](https://github.com/goliatone/go-admin/commit/8eaa8b661d76e0ba367a571b4d493160ca567c14))  - (goliatone)
- Break down admin ([205e873](https://github.com/goliatone/go-admin/commit/205e87302a9a3fe4719f4e5508da65c9a695029d))  - (goliatone)
- Settings priorities ([66de09c](https://github.com/goliatone/go-admin/commit/66de09c345529da147eae54f26d9336b1891c82d))  - (goliatone)
- Feature enabledment ([43fc0a1](https://github.com/goliatone/go-admin/commit/43fc0a1b8ebb6f1f6d84a6eac6a9183402ed41d2))  - (goliatone)
- Break down admin in smaller packages ([57945a1](https://github.com/goliatone/go-admin/commit/57945a14081a9ce083691dc4b07ea5778ce514a0))  - (goliatone)
- Move boot to package ([cec2bb0](https://github.com/goliatone/go-admin/commit/cec2bb02b70b1036b3439fcdabbd6af7fd17a7e7))  - (goliatone)
- CMS integration ([66be785](https://github.com/goliatone/go-admin/commit/66be785c289de4b6d35a29a2ff3563c86b2e557a))  - (goliatone)
- Feature management ([a51f411](https://github.com/goliatone/go-admin/commit/a51f4110a61d5e9a097db0c3e6ecda301fda28db))  - (goliatone)

## <!-- 22 -->🚧 WIP

- Support for remote checker ([9d83499](https://github.com/goliatone/go-admin/commit/9d8349995bcc344064598ae4dcee6d62eb6ccae6))  - (goliatone)

## <!-- 7 -->⚙️ Miscellaneous Tasks

- Update readme ([9e0a4e5](https://github.com/goliatone/go-admin/commit/9e0a4e5cbffa9b3fb38a5acda32d7f1d2fd2e3ba))  - (goliatone)
- Udpate example ([3ce91c1](https://github.com/goliatone/go-admin/commit/3ce91c10327301f0a801c21f891b081a232fb5bb))  - (goliatone)
- Update tests ([97345d0](https://github.com/goliatone/go-admin/commit/97345d07847f38395656fa2b64ef5a8fcee2bfe3))  - (goliatone)
- Update examples ([879e690](https://github.com/goliatone/go-admin/commit/879e69049519645a480a1150199cf82337de7f89))  - (goliatone)
- Update deps ([f805112](https://github.com/goliatone/go-admin/commit/f805112de2ff97468c410b550bff652982a0cb73))  - (goliatone)
- Update example ([5da2bab](https://github.com/goliatone/go-admin/commit/5da2babae26ed86a0081c66025b170847e2cd8cc))  - (goliatone)
- Update docs ([b638295](https://github.com/goliatone/go-admin/commit/b6382959f27b4611a31a33ddd8b176c3b5dc18f0))  - (goliatone)
- Update gitignore ([db91552](https://github.com/goliatone/go-admin/commit/db91552ec1908bb91af7ca95cf1495e53b25fe5e))  - (goliatone)
- Update commerce ([7d3aea1](https://github.com/goliatone/go-admin/commit/7d3aea1b819a8125bc79d2627274954d60857c70))  - (goliatone)
- Update datagrid filters ([9248de9](https://github.com/goliatone/go-admin/commit/9248de907c1008c9ac9067be2135c6759bab4738))  - (goliatone)
- Update datatable assets ([8cd65af](https://github.com/goliatone/go-admin/commit/8cd65afc62e747b451e2ba165c95795aee56b0e1))  - (goliatone)
- Udpate test ([1e2203a](https://github.com/goliatone/go-admin/commit/1e2203a81921c2fed01ae30344d7563564f1afde))  - (goliatone)
- Update assets ([45de763](https://github.com/goliatone/go-admin/commit/45de7632ab2534588f5ee11a05ecd168abc5e128))  - (goliatone)
- Update module exmaple ([bcd6203](https://github.com/goliatone/go-admin/commit/bcd62035e2d14b09f52200d7ed28e0e0bf4ad205))  - (goliatone)
- Update example style ([e3051e7](https://github.com/goliatone/go-admin/commit/e3051e758ff328314d7aa808b5da68415814ad2e))  - (goliatone)
- Example templates ([74d23ed](https://github.com/goliatone/go-admin/commit/74d23ed807d5e312e8a61e009d19ad46d1632b5c))  - (goliatone)
- Example update ([ff16170](https://github.com/goliatone/go-admin/commit/ff16170e3c7fdf46121bd546f3f6cd43f1dcdadc))  - (goliatone)
- Initial commit ([2197564](https://github.com/goliatone/go-admin/commit/2197564725b64c8ef15d034763ee283ee95ac4ba))  - (goliatone)


