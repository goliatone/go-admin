# Repository Agent Guidance

Important, the user wants to review all code changes before manually committing to git, agents should never use git unless directly prompted.

## Project Context

This repository uses `.ctx/` as the canonical feature context system. For meaningful feature work, read `.ctx/README.md` and the relevant `.ctx/specs/<feature>/` files before making changes. Keep `REQUIREMENTS.md`, `DESIGN.md`, and `TASKS.md` aligned with implementation.

## Documentation

Do not duplicate concrete package or toolchain versions in READMEs, guides or
other maintained documentation. Link to module manifests, package manifests or
tool configuration for current requirements; use release placeholders in commands.
Keep release-specific versions in changelogs. API/import-path generations, schema
versions and browser support contracts may retain numbers that define behavior.

## Release Notes

Manual release notes are temporary and optional.

- Write next-release migration or operator notes in `.release-notes.md`.
- Do not commit `.release-notes.md`; it is ignored by git.
- `./taskfile release [patch|minor|major]` automatically includes non-empty `.release-notes.md` content in the generated `CHANGELOG.md`.
- The release task snapshots notes before preparation and deletes them only after a successful atomic push if they are unchanged and still untracked.
- Use `RELEASE_NOTES_FILE=path` or `./taskfile release --notes path` only for another untracked scratch file.
- Keep release note text ready to appear verbatim in `CHANGELOG.md`; include headings such as `## Migration Notes` when useful.
- Release preflight ignores untracked files, rejects tracked working-tree changes, validates coordinated root and quickstart tags, tests the publishable graph, and advances examples development metadata.
- Documentation presence, links and prose never gate releases. Keep documentation checks behind the opt-in `doccheck` build tag; default tests must still validate code and required runtime/build assets.
- Release runs in a disposable detached worktree at the starting commit. Later edits and staging stay local. Synchronize the original branch manually after publication. `quickstart:sync:check` remains a working-source diagnostic.
- Pre-push failures discard the worktree and remove only release-created tags. After a successful push, retry failed browser publication with `./taskfile release:client:publish vX.Y.Z`.

Use this path for migration guidance that should ship with a release but should not depend on remembering a special commit message.
