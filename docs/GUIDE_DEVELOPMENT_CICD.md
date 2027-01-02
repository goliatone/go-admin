# Development and CI/CD Guide

This guide documents the current Go development quality workflow for `go-admin`,
both locally and in GitHub Actions.

It is focused on the lint/test/quality path that now centers on
`golangci-lint`, while keeping security scanning and broader test workflows
separate.

## 1. Purpose

Use this guide to standardize:

- local development commands
- the expected pull request validation flow
- the main-branch quality gate
- how to work incrementally in a large codebase with existing lint debt
- what remains to finish the migration from standalone tools to the unified
  lint workflow

## 2. Current Quality Model

The repository now uses these layers:

- Formatting: `gofmt`
- Tests and race detection: `go test`, `go test -race`
- Lint and maintainability checks: `golangci-lint`
- Local resource and concurrency analysis: pinned GoHawk default core checks
- Security scans: `govulncheck`, `gosec`
- Example-specific and productization workflows: separate GitHub Actions jobs

The canonical files for this workflow are:

- `.golangci.yml`
- `.golangci-lint-version`
- `.github/workflows/go-quality.yml`
- `taskfile`
- `tools/quality/baseline.sh`

## 3. What Runs Where

### 3.1 Local workflow

Local development should optimize for fast iteration:

- use targeted tests first
- use `go:lint:new` for change-scoped lint feedback
- use `go:lint:report` when you need to inspect the current backlog
- use `go:quality:pr` before opening or updating a PR

### 3.2 GitHub workflow

Blocking test and race-test jobs cover root, quickstart and examples on pull
requests, merge queue, main pushes and manual runs. The race job invokes
`./taskfile go:race`. The tests of each package have 20 minutes there, and
`GO_RACE_TIMEOUT` sets another limit, for example `30m`. GoHawk remains local
while its findings are evaluated.

GitHub uses three lint modes:

- `Lint New Issues`: blocking on pull requests and merge queue
- `Lint Full Repository (Advisory)`: non-blocking backlog visibility on pull requests
- `Lint Full Repository`: blocking on `main` and manual workflow runs

This split keeps PR feedback fast and fair while still making the repository
backlog visible.

## 4. Local Setup

### 4.1 Install the quality tools

Install the repo-managed Go quality tools:

```bash
./taskfile go:tools:all
```

This installs:

- `golangci-lint`
- `govulncheck`
- `gosec`
- `gohawk`

Security and GoHawk tasks verify the installed scanner's package and version
against the taskfile pins and install a matching binary when needed. The installer returns
the binary from `GOBIN` (or `GOPATH/bin`), even when an older copy appears first
on `PATH`.

Use the toolchain declared in [go.mod](../go.mod) and the compatible quality-tool
pins maintained in [.golangci-lint-version](../.golangci-lint-version) and
[taskfile](../taskfile). Install through the tasks above to keep scanner and
export-data support aligned with the repository toolchain.

If you only need the linter:

```bash
./taskfile go:tools:golangci-lint
```

### 4.2 Verify your branch baseline

The incremental lint flow compares against `origin/main` by default. Before
using `go:lint:new`, make sure your local refs are current:

```bash
git fetch origin main
```

If needed, override the comparison base:

```bash
GO_LINT_NEW_FROM_REV=origin/main ./taskfile go:lint:new
GO_LINT_NEW_FROM_REV=HEAD~1 ./taskfile go:lint:new
```

## 5. Local Tutorial

This is the recommended day-to-day workflow for backend changes.

### Step 1: Find the code you need

```bash
rg -n "SymbolName|TypeName|route_name" admin quickstart examples
```

### Step 2: Make the change

Keep the change narrow. Prefer structural fixes over localized patches.

### Step 3: Format and run focused tests

```bash
./taskfile go:fmt
go test ./admin/... -run TestName
```

Use package-targeted tests before broader runs whenever possible.

### Step 4: Run change-scoped lint checks

```bash
./taskfile go:lint:new
```

This is the default local lint command for large branches. It catches new
problems introduced by your changes without forcing you to fix the full repo
backlog.

### Step 5: Inspect backlog findings when needed

If you are cleaning up an area or validating refactor opportunities, run:

```bash
./taskfile go:lint:report
```

This reports findings but does not fail on them. Use it to identify:

- duplicate helper logic
- oversized functions
- deeply nested conditionals
- dead code and redundant abstractions

### Step 6: Autofix what is safe

For linters and formatters that support fixes:

```bash
./taskfile go:lint:fix
```

Review the diff after running autofix. Do not assume every fix is worth keeping.

### Step 7: Run the PR-equivalent local gate

Before pushing:

```bash
./taskfile go:quality:pr
```

This runs:

- formatting check
- tests
- change-scoped linting

### Step 8: Run the full quality gate when working on cleanup or release prep

```bash
./taskfile go:quality:all
```

This runs:

- formatting and `go fix`
- formatting check
- tests
- race tests
- full-repository `golangci-lint` across the maintained modules, without a revision filter
- `govulncheck`
- `gosec`
- GoHawk default core checks (blocking locally)

GoHawk runs last and fails the full local gate on findings or analysis errors.
It is excluded from `go:quality:pr` and the baseline-aware gate. To inspect its
findings directly without running formatting, fixes or the other checks:

```bash
./taskfile go:gohawk
```

This analyzes all three maintained modules even when one reports findings.
Explicit package targets are also supported, for example
`./taskfile go:gohawk ./admin/... ./quickstart/...`. The standalone task returns
0 for a clean scan, 3 for findings and 1 for analysis/build failures in the
default multi-module run. No experimental selection flags or suppression
baseline are applied. GoHawk's default scan covers production code; retain the
existing test linters and race tests for test-code coverage. The pinned release
is maintained in [taskfile](../taskfile); `./taskfile go:tools:gohawk` explicitly
reinstalls it after a Go toolchain upgrade.

Default quality checks cover maintained packages in the root, quickstart, and
examples modules. Loose go-admin evidence and replay workspaces live outside the module
at `../go-admin-evidence/` (relative to the repository root). Historical `evidence/`
workspace paths resolve there; existing ZIP archives retain their recorded paths.
Default quality checks exclude archived evidence and npm dependencies; formatting
also leaves context snapshots and separate agent worktrees untouched.
Explicit package targets remain available. Run `./taskfile go:lint` for full lint
validation, including findings outside the current diff.

Use this before major merges, release prep, or when modifying shared
infrastructure.

## 6. Command Reference

### 6.1 Lint commands

```bash
./taskfile go:lint
```

Runs full `golangci-lint` across the default package set.

```bash
./taskfile go:lint:new
```

Runs `golangci-lint` only against issues introduced after
`GO_LINT_NEW_FROM_REV`.

```bash
./taskfile go:lint:report
```

Runs full `golangci-lint` but does not fail the shell on findings.

```bash
./taskfile go:lint:fix
```

Runs autofix-capable lints and formatters.

### 6.2 Quality commands

```bash
./taskfile go:quality:pr
```

Best local approximation of the blocking PR gate.

```bash
./taskfile go:quality:all
```

Full quality and security pass.

```bash
./taskfile go:quality:baseline
```

Baseline-aware quality run for backlog-managed adoption.

### 6.3 Baseline commands

```bash
./taskfile go:baseline:update:golangci-lint
```

Writes or refreshes `ops/quality/baselines/golangci-lint.txt`.

```bash
./taskfile go:baseline:update:gosec
```

Writes or refreshes `ops/quality/baselines/gosec.txt`.

Use baselines deliberately. Refresh them only after intentional cleanup or
when you are formally accepting the current backlog.

### Frontend toolchain and productization checks

Use Node from [.node-version](../.node-version) and npm from each workspace's
`packageManager` field: [admin assets](../pkg/client/assets/package.json) and
[sync client](../pkg/go-sync/client/package.json). Both npm workspaces enforce
engine requirements during installation. Run `npm ci`,
`npm audit --audit-level=high` and `npm test` in
`pkg/client/assets` and `pkg/go-sync/client`. The productization workflow audits
both lockfiles in a separate required matrix job, so audit failures do not hide
unit-test results. The aggregate gate requires audits and all test/build jobs.

The stylesheet uses Tailwind through its official PostCSS plugin. Production,
CSS-only and watch builds share `scripts/build-css.mjs`; the watcher uses Node's
filesystem API. Keep `@source` paths and runtime utility declarations in
`input.css`. Public component selectors remain emitted without a legacy safelist.
The scoped forms plugin still applies only under `admin-theme-root`, `site-shell`
and `admin-forms-root`. Components and utilities remain unlayered to preserve
selector precedence alongside go-formgen’s existing host stylesheet.

The generated stylesheet requires Safari 16.4+, Chrome 111+ or Firefox 128+.
Run the browser suite (`npm run e2e`, with the example server running) when
changing the CSS toolchain; it includes computed-style checks for forms scoping,
public buttons, hidden panels and dynamic modal widths. Review representative
pages visually as well as testing a clean build.

### 6.4 Release commands and prerequisites

The coordinated release publishes the root module, quickstart module, and
browser client at one version. Because `./taskfile release` creates a release
commit, creates both module tags, pushes them atomically, and publishes browser
assets, run it only when you intend to publish.

Browser-client release preflight requires:

- Node from [.node-version](../.node-version)
- npm from the browser client's [packageManager field](../pkg/client/assets/package.json), satisfying its `engines` requirements
- `tar`
- an authenticated GitHub CLI (`gh auth status` must succeed)

Documentation presence, links and prose never gate package releases. Default
tests validate code and required runtime/build assets. To run optional
documentation maintenance checks from the workspace root, use
`go test -tags=doccheck . ./quickstart`; release tasks do not enable this tag.
Release Go commands override environment and saved `GOFLAGS` with
`-buildvcs=false` and run code tests with `-count=1`, so local test filters,
short/list modes and saved documentation tags cannot change the release gate.

Before releasing, run the release regression suite and the normal quality gate:

```bash
./taskfile release:test
./taskfile go:quality:all
```

For release-specific migration or operator guidance, write the final text to
the ignored `.release-notes.md` file. The release task snapshots non-empty
notes for `CHANGELOG.md`. It deletes the scratch file only after the atomic
push succeeds and only if the file is still untracked and unchanged. Edits
made during preparation remain for the next release. If two drafts collide
during cleanup, check the recovery path printed by the command. Use
`RELEASE_NOTES_FILE=path` or `--notes path` for another untracked regular file, or
`--no-release-notes` to skip notes.

Publish with one of:

```bash
./taskfile release patch
./taskfile release minor
./taskfile release major
```

Start on a local branch with a clean index and no tracked edits. Release
fetches the branch and tags from `origin`. If the branch is behind or has
diverged, synchronize it before retrying. Both coordinated tags must identify
the same version and commit.

The command creates a temporary detached Git worktree at the starting commit.
Once it reports the snapshot, you can edit or stage files in the original
checkout. Those changes stay local. Release runs tidy and tests with
workspace mode disabled in the detached worktree, advances the examples
dependencies and client version, and generates the changelog. It stages only
release metadata and builds a local Go module proxy from a fresh export of
that index. Quickstart consumes the staged root module with
`GOWORK=off -mod=readonly`.
The proxy is consumed through an isolated module cache, so an older cached copy
cannot satisfy the check. This gate catches nested-module metadata defects that
a temporary local `replace` cannot expose; untracked files do not affect the
proxy archive. The archive checker, dependency download and consumer test all
run from the fresh staged copy, so preparation-generated files cannot enter the
archive. A checkout-local TMPDIR is replaced by external temporary storage.

Before committing or pushing coordinated tags, staged validation checks the
browser client in a separate disposable source copy. It installs locked
development dependencies with `npm ci --ignore-scripts --include=dev`, runs
`npm test` (lint, build and unit tests) and `npm run test:public` (installed
package/type/runtime checks), then validates deterministic release packaging.
Generated frontend assets never modify Go archive inputs or the checkout.
README prose is excluded from content scans; code, declarations, source maps,
package paths and export targets remain validated.

`./taskfile quickstart:sync:check [version]` retains its development behavior:
it checks current working sources, permits a dirty tree and restores its four
root/quickstart metadata files on completion or interruption. This diagnostic
does not establish that a tracked release artifact passes. The real-graph case
in `release:test` separately exercises isolated tracked preparation and proxy
consumption. `RELEASE_TEST_FILTER` can select named shell regression cases;
omitting it runs the complete suite, and a filter matching nothing fails.

Release verifies that the commit contains the validated tree and has the
starting commit as its only parent. A Git hook that stages additional changes
will stop the release. Release pushes only the branch and both coordinated
tags atomically, even with `push.followTags` enabled. A remote branch change
during preparation blocks the push. The temporary worktree is removed on
success, failure or interruption. A failed push removes only the local tags
created by this attempt.

The original branch stays at its local commit. When ready, save any edits
and run `git pull --ff-only` on that branch. If you committed more work
during release, reconcile it with the release commit first. If the push
succeeded but browser publication failed, retry only the assets with:

```bash
./taskfile release:client:publish vX.Y.Z
```

The recovery publisher exports the requested tag, repeats the same frontend
checks before creating/uploading assets, and refuses publication when the root
and quickstart tags are not aligned. See
`browser-client-compatibility.md` for the consumer version contract.

## 7. How to Interpret Lint Findings

The current lint config is intentionally pragmatic. It targets maintainability
and correctness rather than style purity.

### 7.1 Duplication

Primary linter:

- `dupl`

What to do:

- extract shared helper logic only when the duplication reflects the same
  domain operation
- avoid abstracting unrelated code just to silence a linter
- prefer a well-named helper or small adapter over copy-pasted branching logic

Good candidates:

- repeated module registration setup
- duplicated object resolver branches
- repeated permission or routing normalization logic

### 7.2 Large or complex functions

Primary linters:

- `gocyclo`
- `funlen`
- `nestif`

What to do:

- split orchestration from transformation
- move branch-specific behavior into small helpers
- replace deep nesting with guard clauses
- separate parsing, validation, and persistence concerns

Good candidates:

- handlers doing validation plus data loading plus rendering
- large module `Register` methods
- one-file services that own several unrelated responsibilities

### 7.3 Dead code and redundant abstractions

Primary linters:

- `unused`
- `staticcheck`
- `ineffassign`
- `unconvert`

What to do:

- delete unused exported helpers when they are not part of a real external contract
- remove stale interfaces that only wrap one implementation without adding a seam
- collapse unnecessary conversions and assignments
- treat `staticcheck` findings as design cleanup opportunities, not only bug reports

### 7.4 Correctness issues

Primary linters:

- `govet`
- `staticcheck`
- `errcheck`

What to do:

- fix these first
- do not suppress unless the code is intentionally correct and the reason is documented
- if a suppression is required, use a specific `nolint` with explanation

### 7.5 Error-handling policy

Classify every fallible operation at its owning boundary:

1. **Required operations** include validation, authorization, persistence,
   parsing needed for correctness, and domain mutations. Return their errors or
   preserve the cause while wrapping them. Use the repository's `go-errors`
   conventions when the caller needs a structured category or code.
2. **Boundary-mapped operations** are converted once by the HTTP, command, job,
   or CLI adapter. Lower layers return errors and should not also render a
   response or log the same failure unless an additional operational event is
   intentionally required.
3. **Best-effort operations** are side effects whose failure must not replace
   the primary result, such as optional telemetry. Isolate their errors and
   panics and observe failures through an existing logger, metric, or observer
   when possible. Keep this behavior behind a named helper and cover meaningful
   failure isolation with tests.
4. **Contractually ignorable operations** are rare. Use a specific, explained
   `nolint` only when the result cannot affect correctness and there is no useful
   observation path. A blank assignment by itself is not an explanation.

Additional rules:

- Preserve errors for `errors.Is` and `errors.As`; avoid replacing a useful
  cause with a new message-only error.
- Do not both log and return the same error unless it crosses an asynchronous
  or process boundary, or the log represents a separate operational event.
- Check cleanup errors. Production code should return or join relevant cleanup
  failures; tests should report them from `t.Cleanup` with `t.Errorf`.
- Use comma-ok type assertions. Tests should fail with useful context when a
  fixture or result has an unexpected type instead of relying on a panic.
- Check test setup, readback, and marshaling errors. Discarding those failures
  can make a passing test meaningless.
- Every `nolint` must name the exact linter, explain why the code is correct,
  and remain as narrow as possible.

When deciding whether an operation is best-effort, write down the primary
operation whose result must be preserved and the safe observation channel. If
neither is clear, treat the error as required.

## 8. GitHub Actions Workflow

The GitHub workflow file is `.github/workflows/go-quality.yml`.

### 8.1 Pull request behavior

On pull requests:

- `Lint New Issues` is required and blocks merge
- `Lint Full Repository (Advisory)` runs with `--issues-exit-code=0`
- advisory output is for backlog visibility, not for merge blocking

This means:

- new lint regressions are not allowed
- pre-existing backlog does not force unrelated PRs to clean the whole repo

### 8.2 Main branch behavior

On push to `main`:

- `Lint Full Repository` runs as a blocking job

This is stricter than the PR gate and protects the default branch from drifting.

### 8.3 Other CI workflows

This guide only covers the Go quality pipeline. Other workflows in the
repository still exist for:

- example E2E productization checks
- feature-specific or domain-specific validation

Keep those workflows separate unless there is a clear operational benefit to
consolidating them.

## 9. Recommended Team Workflow

Use this as the default developer sequence:

1. Fetch `origin/main`.
2. Implement the change.
3. Run targeted tests.
4. Run `./taskfile go:lint:new`.
5. Run `./taskfile go:quality:pr`.
6. Push branch and open PR.
7. Review advisory backlog results only if they touch the same area.

When doing cleanup work:

1. Run `./taskfile go:lint:report`.
2. Pick one category at a time: duplication, complexity, or dead code.
3. Refactor in small slices.
4. Re-run package tests and `./taskfile go:lint`.
5. Avoid mixing cleanup with unrelated feature work unless the cleanup is
   required to land the change safely.

## 10. Migration Status

Completed:

- `golangci-lint` is the canonical maintainability linter
- `go vet` and `staticcheck` are covered through `golangci-lint`
- local `taskfile` targets now support full, incremental, report, fix, and baseline modes
- GitHub Actions has PR blocking, PR advisory, and main-branch strict modes
- legacy `staticcheck`-named task aliases have been removed

Still in transition:

- the backlog is visible but not yet systematically reduced
- pre-commit automation is not yet standardized
- security scanning remains adjacent rather than fully documented as part of one operator playbook

## 11. Future Work

When a task is completed, keep it in this list and change its checkbox from
`- [ ]` to `- [x]` so the migration history stays visible.

- [x] Task CICD-001: Remove or rename legacy `staticcheck`-named task aliases once all local docs/scripts use `go:lint*` targets directly.
- [ ] Task CICD-002: Decide whether `ops/quality/baselines/golangci-lint.txt` should become a committed baseline for CI-assisted incremental rollout or remain a local-only migration tool.
- [ ] Task CICD-003: Add a repo-supported pre-commit hook or pre-commit framework config that runs `go:fmt:check` and `go:lint:new`.
- [ ] Task CICD-004: Add a dedicated GitHub Actions workflow or extend the current quality workflow to report `govulncheck` and `gosec` with the same operator-facing conventions as the lint pipeline.
- [ ] Task CICD-005: Reduce the current duplication backlog in `admin/` by extracting repeated resolver and module-registration patterns only where the abstractions are semantically real.
- [ ] Task CICD-006: Break up oversized functions and large files flagged by `funlen`, `gocyclo`, and `nestif`, starting with shared infrastructure packages before example apps.
- [ ] Task CICD-007: Audit existing `nolint` directives and require every remaining suppression to be specific, justified, and still valid under the current configuration.
- [ ] Task CICD-008: Review and tune linter thresholds after the first cleanup wave so the configuration stays strict enough to matter but not noisy enough to be ignored.
- [ ] Task CICD-009: Document ownership and policy for refreshing lint and security baselines so baseline updates do not become a way to hide regressions.

## 12. Definition of Done For This Workflow

The migration is fully complete when:

- developers use `go:lint`, `go:lint:new`, and `go:quality:pr` as the normal path
- PRs are blocked only by real new regressions
- the backlog is being reduced intentionally rather than ignored
- legacy standalone lint commands are no longer the source of truth
- local and GitHub workflows are documented in one place and stay current
