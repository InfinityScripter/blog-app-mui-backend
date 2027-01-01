---
name: contract-tests
description: Write and run the Python contract tests of the API. Use for "testsuite", "contract test", "check the answer of a route", "why does the testsuite fail".
---

# Contract tests

`testsuite/` starts `bin/app` once, gives every test empty databases and talks to the service over HTTP.
The framework is the open-source `yandex-taxi-testsuite`.

```
make db-up && make test-testsuite                       # everything
testsuite/run.sh -q tests/test_posts.py -k comments     # a part
testsuite/run.sh --service-logs-pretty tests/test_x.py  # with the log of the service
```

`POSTGRES_URL` is a server where the tests may create databases. `psql` must be installed.

Fixtures from `conftest.py`:

| Fixture | Use |
|---|---|
| `service_client` | `await service_client.get('/api/...', params=..., headers=...)` |
| `auth('admin')`, `auth('user', 'user-1')` | headers of a signed-in account, creates it in the database |
| `bot_auth` | headers of the news bot |
| `create_user(...)` | only the account |
| `select('SELECT ...')` | rows as dictionaries |
| `wait_for(lambda: ...)` | background work such as the audit trail |
| `letters` | e-mails that the service sent |
| `slow_mail` | one letter takes longer than the write timeout of the service |
| `mockserver` | answers of remote services, their addresses are in `service_env` |
| `translator` | translations like `[EN] text`. Without this fixture every translation is refused |
| `run_command('seed-changelog', '--apply')` | output of `app <command>`. `exit_code=1` for a failure, `env={...}` for other variables |

`BACKEND=node NODE_BACKEND_DIR=<built old backend>` runs the same tests against the previous TypeScript version.

Write the expected JSON by hand from the spec and from what clients read, not from the output of the code.
