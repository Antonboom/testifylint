---
name: update-toolchain
description: Update Go and golangci-lint for testifylint, synchronize workflow and go.mod versions, review code for simplifications, and verify the upgrade with Task and a CLI smoke test.
---

# Update the Go toolchain

## Verify the manually installed tools

The contributor installs the latest stable [Go](https://go.dev/doc/install) and
[golangci-lint](https://github.com/golangci/golangci-lint/releases) locally.

From the repository root, run `GOTOOLCHAIN=local go version` to identify the installed
Go binary, `go version` to check the toolchain selected for this module, and
`golangci-lint version` to check the linter release and the Go version used to build it.
Confirm in the [golangci-lint changelog](https://golangci-lint.run/docs/product/changelog/)
that the linter supports the target Go minor series. If the tools are missing or
incompatible, report which local installation needs attention before updating the repo.

## Update the repository

Use the latest stable Go release verified locally with the selected linter for active
development, CI, and release builds. The module's `go` directive records its minimum
supported version.

To keep testifylint compatible with integration into golangci-lint, read `go.mod` at the
golangci-lint release tag selected for CI. Treat its `go` directive and
`golang.org/x/tools` requirement as upper bounds for the corresponding versions in
testifylint's root `go.mod`. Check both versions after dependency resolution and keep
compatible versions if an upgrade exceeds either bound.

1. Keep the minimum Go version unless the code or a required dependency needs a newer
   release. Choose a version of `golang.org/x/tools` that supports the target Go toolchain,
   including its patch release. If an upgrade is needed, use the version from the selected
   golangci-lint release and raise the minimum Go version only as far as required.
2. Set `toolchain` in `go.mod` to the verified local Go version, including the patch.
   In `.github/workflows/ci.yml` and `.github/workflows/release.yml`, set `GO_VERSION`
   to the corresponding minor series using a caret range (e.g. `^1.27`). In the CI
   workflow, set `GOLANGCI_LINT_VERSION` to the full installed release tag.
3. To update `golang.org/x/tools`, replace `TOOLS_VERSION` with the selected tag
   (including the `v` prefix) and run this from the repository root.

   ```sh
   go get golang.org/x/tools@TOOLS_VERSION
   ```

   For a broader dependency update, run `go get -u ./... go@MIN_GO_VERSION toolchain@goTOOLCHAIN_VERSION`
   with the required minimum and verified local Go versions.

   Review `go.mod` and `go.sum` to confirm that the selected dependencies respect the
   minimum Go version and the golangci-lint integration bounds.
   For a toolchain-only update, keep dependency changes limited to those the upgrade requires.
   The test module under `analyzer/testdata/src` is outside the scope of this skill.
   It is updated through a separate process (TBD).
4. Whenever the Go version is raised, review the project source for simplifications made
   possible by new language features, standard-library APIs, and changes in
   `golang.org/x/tools`. Read the relevant [Go release notes](https://go.dev/doc/devel/release)
   and use `go fix -diff ./...` as an additional source of suggestions. Review the
   code manually as well. Apply changes that genuinely simplify the implementation
   while preserving behavior and the minimum Go version. Verify any behavior-sensitive
   changes with regression tests and summarize the findings, including useful
   opportunities that were deferred.
5. Run `task` from the repository root. It tidies modules, formats Go files, runs the linter
   with fixes, regenerates analyzer fixtures as needed, and runs tests. Inspect the diff,
   address diagnostics caused by the upgrade, and rerun `task` after fixes. Report the
   resulting Go and linter versions, any change to the minimum Go version, and the checks run.
6. Run `go run . ./testdata/smoke` from the repository root, even for Go patch updates.
   The CLI must exit successfully without diagnostics. This mirrors the `go_install` check
   in CI and verifies that `golang.org/x/tools` can load imports with the selected Go
   toolchain. Running `-h` and analyzer tests alone does not exercise this code path.
   If the check fails, resolve the incompatibility and rerun both `task` and the smoke test.
7. Commit all changes from the upgrade together in one commit. Include the exact Go
   and golangci-lint versions, including patches, in the commit subject. Use the format
   `Update Go to X.Y.Z and golangci-lint to vA.B.C`.
