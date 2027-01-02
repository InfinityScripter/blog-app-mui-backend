---
name: add-endpoint
description: Add or change an operation of the API, from the spec to contract tests. Use for "add an endpoint", "new field in the answer", "change access to a route".
---

# Add or change an operation

1. **Find a neighbour.** Open an operation of the same kind and follow it: `internal/handlers/settings` is the reference
   for a flag, `internal/handlers/audit` for a list with filters.
2. **Spec.** Edit `api/<domain>.yaml` by the rule `http-api`. A new file is picked up by the Makefile on its own.
3. **Generate.** `make update`. The build now fails until the handler exists.
4. **Data.** A migration if the schema changes, then the query file, the repository method and its test (rule `database`).
5. **Service.** Business rules with unit tests on mocks.
6. **Handler.** One file per operation. Connect it in `internal/setup/<domain>.go`; a new domain also goes to `domains.go`.
7. **Contract tests.** `testsuite/tests/test_<domain>.py`: success, every refusal, rows in the database.
8. **Types of the site.** When the site uses the operation, run `npm run typings:api` in `blog-app-mui-frontend`.
9. **Setting.** A new variable goes to `config/config.yaml` and `.env.example`. Tell the owner to add it on the server
   before the merge.
10. `make check && make test-testsuite`.

Common mistakes:

- The limit or the access check is written in the handler. It belongs to `x-middlewares`.
- A new required field in a request breaks the news bot, which is released separately. New request fields are optional.
- `null` and an absent field are mixed up. The site checks for `null`, look at the old answer first.
