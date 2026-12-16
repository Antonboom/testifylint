# Release checklist

## Manual validation on Go repositories

1. Run `task install` from the `testifylint` repository root to build and install the
   release candidate locally. Keep a separate binary of the previous release for comparison.
2. Select repositories from the list below. Record the Go version and the revision of
   each checkout so both binaries run against the same code and environment.
3. From each project or module directory, run both binaries with the same arguments.
   Cover the default configuration, all checkers, and the changed checkers in isolation.
   For example, for an `error-is-as` change, run the following with each binary.

   ```sh
   testifylint ./...
   testifylint --enable-all ./...
   testifylint --disable-all --enable=error-is-as ./...
   ```

4. Compare the diagnostics and inspect added, removed, or changed reports. Investigate
   unexpected results, crashes, and package-loading errors before publishing the release.
   Record the revisions, flags, and findings with the release validation results.

### Candidate repositories

- argo-cd
- argo-rollouts
- cockroach
- consul
- FerretDB
- golang
- golangci-lint
- grafana
- jaeger
- kubernetes
- opentelemetry-go-contrib
- prometheus
- telepresence
- traefik

## Verify the published release

The [Release workflow](.github/workflows/release.yml) runs GoReleaser on pushes of tags
matching `v*`. A release tag consists of `v` followed by a valid
[SemVer version](https://semver.org/), such as `v1.2.3`.

Check that the workflow succeeded and that the release includes GitHub's automatically
generated release notes. The [GoReleaser configuration](.goreleaser.yml) selects
GitHub-generated notes with `changelog.use: github-native`. See
[previous releases](https://github.com/Antonboom/testifylint/releases) for examples.
