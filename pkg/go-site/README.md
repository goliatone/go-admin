# Publish a static site

Use package `site` from `github.com/goliatone/go-admin/pkg/go-site`. Run the [standalone example](example_test.go) from the module root with `GOWORK=off go test -mod=readonly ./pkg/go-site -run Example -v`. It needs no admin process or database.

## Build a candidate

1. Create a private temporary directory and open a publisher with `site.Open(ctx, config)`. Choose Local mode, site and channel, `https://example.org/help`, locale `fr`, and the SHA-256 identities of the input schema, configuration, theme and renderer. Supply a trusted deterministic renderer. Local activation supports Linux and macOS. Keep the directory on a local filesystem with file locking and atomic rename. Never serve this root.
2. Call `Initialize(ctx)` once for a new local site. On restart, open the same configuration and check `Active(ctx)`. If first setup stopped before initialization completed and no activation lock exists, repeat `Initialize` with a fresh context. If the site was already initialized and its state is missing, restore from backup. Leave all lock files in place.
3. Pass `Build(ctx, input)` a fixed UTC cutoff, the earliest expiry, a French guide at `/fr/docs` with a projected JSON title, and a stylesheet named with its content digest. Use mount-relative target paths and relative asset filenames. Enable sitemap and robots. Expect four files including `fr/docs/index.html`. The sitemap should contain `https://example.org/help/fr/docs`.
4. Record the candidate ID outside the publisher. Check `Candidate.PredecessorID` and the added, changed and removed routes. An empty ID means first publication. Reopening the candidate with `Verify` shows the same predecessor even after another release goes live. Use `ReadFile` with the ID and a manifest filename to inspect a result. The candidate directory contains only public output. Keep inputs and review details private.

Use `Config.Reserved` for absolute prefixes such as `/help/admin` and `HostRoutes` for host-owned paths and their allowed fragment IDs. Pass mounted URLs in `BuildInput.SearchURLs`. Redirects and retirements use mount-relative paths. Mark an asset `Immutable` only when its filename contains at least the first 12 hex digits of its SHA-256. Changing the bytes requires a new filename. Keep previous redirect sources live or list each retired path in both `ApprovedRetirements` and `Retirements`. Give local images and stylesheets their correct media types, including behind redirects. Links such as `/help/fr/café` and `/help/fr/caf%C3%A9` refer to the same page.

Wait for a successful build before promoting. If a storage sync fails, correct the filesystem problem and repeat the build. A directory alone does not prove that the seal completed.

## Verify and reproduce

Keep the version digests and route policy used for each build. Verification needs matching trusted settings. After restart call `Verify(ctx, id)`, then `Archive(ctx, id)`. Move the original ZIP and separately reviewed ID to an offline host. Open a fresh root with the same trusted settings and call `Rebuild(ctx, archive, id)`. Compare the four hashes. A different valid archive must fail. Investigate the source or theme on mismatch. Never replace the reviewed ID with the failing result.

For ExportOnly mode supply a reviewed baseline and its independently pinned `InventoryDigest`, or explicitly set `FirstPublication` for a site with no prior release. Compare the baseline again before deploying. Local transitions are disabled. For either mode approve redirects and retirements in the trusted settings. Only enable `AllowEmpty` for an intentional omission.

## Activate and recover

Promote the first verified candidate with an empty expected activation ID. Keep the returned activation ID for the next transition. Request `/help/fr/docs`, then send its ETag in If-None-Match. Expect 200 then 304. Repeat with different data, theme, scope and mount in a second site. Neither publisher can verify the other site's ID.

Pass the current activation ID to `Promote` or `Rollback`. A rollback target must have been live. If a response is lost, reopen and repeat the identical request. On `errors.Is(err, site.ErrConflict)`, check the current activation, baseline and candidate expiry. An expired candidate remains inspectable. Review the source and build a fresh one before activation. Keep historical immutable assets for cached pages. Arrange replacement before expiry. The host owns authorization, origin checks and the public HTTP adapter.
