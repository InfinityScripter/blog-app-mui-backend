---
description: Which test to write and how
globs: ["**/*_test.go", "testsuite/**"]
---

# Tests

Pick the smallest test that can catch the mistake.

| What | Where |
|---|---|
| a pure function, a rule of a service | `_test.go` next to it, mocks from `mocks/`, `testify` |
| a query | `_test.go` in the repository with `postgrestest.New(t, postgrestest.Blog)` |
| the contract: path, access, JSON keys, statuses, side effects in the database | `testsuite/tests/test_<domain>.py` |

- Every operation has contract tests: success with the whole JSON, each refusal (401, 403, 404, 400) and the rows that changed.
- A fixed bug gets a test that fails without the fix.
- No test for a constant, a getter or the text of the spec.
- Table tests for many inputs, `suite` when several tests share mocks. Comments `// arrange`, `// act`, `// assert` in long tests.
- Time and goroutines: `testing/synctest`, never `time.Sleep` in real time.
- Contract tests put data in with `@pytest.mark.pgsql(..., queries=[...])` or files in `testsuite/tests/static/<test file>/`.
  Remote services answer through the `mockserver` fixture, letters arrive in the `letters` fixture.
- A published post is translated in the background, so `conftest.py` has an autouse mock that refuses every translation.
  A test about translations takes the `translator` fixture instead.
- Code that only Go has (`app <command>`, a new operation) gets `@pytest.mark.go_only('reason')` or `run_command`.
- Before you call a job done: `make check` and `make test-testsuite` are green.
