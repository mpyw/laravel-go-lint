---
name: release
description: "Release a version of laravel-go-lint: choose the branch, bump the README, run the workflow, write the release notes, and check the result. Read before releasing, and before proposing a release."
---

# Releasing

Propose a release, and start one only when the owner says so. [The branches](../../../AGENTS.md#the-branches) in AGENTS.md says which branch a version comes from.

## Before

- The commit's files must have been green in CI, on the branch or in the pull request. The workflow doesn't look.
- When a release adds or widens checks, run the linter on public projects that use Laravel Go, and read each report by hand. One false report stops the release. Only read and analyze their code, and never run it. Use projects on the framework version that the linter is for.

## Release

1. On the release's branch, change the version in the README's install lines. There are four: the mise command, the mise config, `VERSION=`, and golangci-lint's `version:`. Commit as `Install vX.Y.Z in the README [skip ci]`, and push.
2. Run `gh workflow run tag_and_release.yml --ref <branch> -f version=vX.Y.Z`, and wait for it. It tags, builds the binaries, and builds the site.
3. Write the notes, and set them with `gh release edit vX.Y.Z --title vX.Y.Z --notes-file <file>`. Read the last release for the shape:
   - one or two sentences on what it is for, and the `go.laravel.com` version that it follows
   - `New reports`, a table by analyzer
   - `Changed` and `Fixed`, when there are any, with the reports that go away
   - `Install`, and the link of the full changelog
4. When the release isn't from `main`, change the install lines of `main` too, if this is now the newest release. A control in `mutants` may hold lines near them, so check that every patch applies.

## After

- Install it with `go install github.com/mpyw/laravel-go-lint/cmd/laravelgolint@vX.Y.Z` into an empty `GOBIN`, and run it on a small project with a mistake that the release is about. It must report that, and its first line must not name another version.
- See that the site shows the version, and that `latest` leads to it when it is the newest.
- Tick the items of the issues that it completes.
