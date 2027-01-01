# blog-app-mui-backend

The API of [aifirst.us.com](https://aifirst.us.com) (the blog) and of teacher.dog (booking of dog training).
Go, PostgreSQL, contract first: every operation starts in `api/*.yaml`.

Read the rule for the files that you change before the first edit:

| You change | Read |
|---|---|
| any `.go` file | [.claude/rules/go-style.md](.claude/rules/go-style.md) |
| `api/*.yaml`, handlers, middleware | [.claude/rules/http-api.md](.claude/rules/http-api.md) |
| SQL, repositories, migrations | [.claude/rules/database.md](.claude/rules/database.md) |
| tests | [.claude/rules/testing.md](.claude/rules/testing.md) |
| `deploy/`, `.github/workflows/`, a variable in `config/` | [docs/deploy.md](docs/deploy.md) |

Skills with step-by-step routes: `add-endpoint`, `contract-tests`, `backend-review` in `.claude/skills/`.

## Layout

```
api/                     OpenAPI specs, one file per domain. definitions.yaml has shared schemas
cmd/app/                 entry point
config/                  config.yaml and config_vars.<environment>.yaml
deploy/                  release.sh switches the server to a release, smoke.sh looks at production from outside
docs/                    how the service works, the guide for the owner
internal/
  apperr/                failures that the client may see
  clients/<service>/     remote services. rest/ is the common HTTP client
  commands/              maintenance tasks: app <command>, one file per command
  config/                reads the configuration
  converters/            entity -> API type, when more than one handler needs it
  entities/              domain types, no HTTP and no SQL text
  generated/             made by `make update`, never edit by hand
  handlers/<domain>/     one file and one struct per operation
  logger/                creates the zap logger
  middleware/            access, limits, flags, validation: all driven by the spec
  repositories/<domain>/ SQL in queries/*.sql and the code that runs it
  requestctx/            actor, request id and response headers in the context
  response/              JSON for failures
  services/<domain>/     business logic
  setup/                 creates components once and connects them, one file per domain
  timestamp/             date format of the API
  utils/                 pure functions
  workers/               periodic jobs and work that goes on after an answer
migrations/postgresql/   SQL migrations per database
public/                  bundled pictures
testsuite/               contract tests in Python
```

## Commands

```
make update          # regenerate the API code from specs and the mocks from interfaces
make build           # bin/app
make run             # start locally on :7272 with the variables from .env, if there is one
make db-up           # PostgreSQL 16 in Docker with both databases
make lint            # go vet and golangci-lint
make format          # the same linters with automatic fixes
make test-unit       # tests without a database
make test            # all Go tests, they need `make db-up` or TEST_DATABASE_URL
make test-testsuite  # contract tests against bin/app, they need the same server
make test-deploy     # deploy/release.sh with fakes instead of systemd
make check           # lint and all Go tests
```

## Facts that the code does not show

- The contract is public. The site, the news bot and teacher.dog use it. Do not rename JSON keys, do not change a status
  code and do not drop a field without a change on their side.
- A push to `main` deploys to production. Work in a branch and open a pull request. CI runs every check from above.
- A deploy returns the previous version with its own environment when the new one does not work. So the previous version
  must work with the new tables.
- A new variable goes to `config/config.yaml` and `.env.example`, a test compares them. The service starts without it,
  because the file on the server is changed by hand.
- The news bot signs requests with `Authorization: Bearer $BOT_API_TOKEN` and acts as the admin `OWNER_EMAIL`.
  An operation that must stay closed for it has `reject-service-token: true`.
- teacher.dog is a separate product: its own database, its own admin session (`auth: dogs-admin`), its own flag.
  A failure there must not break the blog.
- Personal data is collected only while the flag `pdCollection` is on. New forms with personal data need the same gate.
- This repository is public, and a failed deploy prints the log of the service and the errors of `app check`. Logs never
  contain bodies, tokens, e-mails, query strings or real paths. An error about the environment never repeats a secret value.
- A weakness that production still has goes to the owner in private. Never describe it in a file, a comment or a commit.
- `README.md` and `docs/` are for people, in plain Russian. Everything for agents and comments in code are in English.
