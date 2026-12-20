# testifylint

- Before implementing an issue, read its description, comments, and related issues to
  understand the history and constraints of the request.
- For checker changes, follow [CONTRIBUTING.md](CONTRIBUTING.md), including the test
  and pull request conventions.
- For release validation, follow [RELEASE_CHECKLIST.md](RELEASE_CHECKLIST.md).
- Write the library name as `` `testify` `` in documentation, issue comments, and
  pull request descriptions.

## Preparing a pull request

When asked to prepare or open a PR, follow the
[pull request conventions in CONTRIBUTING.md](CONTRIBUTING.md#pull-request-conventions).

1. Identify the base branch and review the full diff from the merge base to the branch
   tip. Check `git status` for pending changes and make sure the PR includes the intended
   changes and any relevant generated test fixtures.
2. Draft the title and body from the reviewed diff and linked issue. Use the branch naming
   and issue-linking conventions in `CONTRIBUTING.md`.
3. If asked to open the PR, push the branch to the appropriate remote and open it against
   the intended base. Check for an existing PR for that branch before creating one.
   Return the PR URL once it is available. End the workflow there, without waiting for CI.

## Code Review Rules

- Check whether a new checker duplicates or could extend an existing rule.
- Flag unnecessary checker complexity. When a change introduces a helper, check its
  responsibility and whether an existing helper covers the same behavior.
- Verify that the checker resolves function, method, and type identity using Go type
  information. Flag matches that depend on the spelling of an equivalent expression,
  such as the local alias for a `testify` import.
- Check for overlapping diagnostics and suggested fixes. When rules compete for the same
  expression, verify the registry priority and look for a test that exercises the overlap.
- Check that tests use public `testify` signatures and cover diagnostic cases, valid calls,
  and boundary values. Review golden output for suggested fixes. If an issue-specific
  regression adds unrelated setup to a shared test, look for a dedicated scenario named
  with the issue number.
