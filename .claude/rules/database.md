---
description: SQL, repositories and migrations
globs: ["**/*.sql", "internal/repositories/**", "migrations/**"]
---

# Database

- One query is one file `internal/repositories/<domain>/queries/<verb>_<what>.sql`, embedded with `//go:embed`.
  Keywords in capitals, one column list per line when it is long, named parameters `@like_this`.
- Never build SQL from strings that come from outside. An optional filter is `(@tag = '' OR ...)`. When the plan needs
  different queries, write different files.
- Run queries with `postgres.Get`, `Select`, `Value`, `Values`, `Exec`. Rows map to structs with `db` tags by name, so list
  columns, never `SELECT *`.
- `repositories.ErrNotFound` means no row, `repositories.ErrDuplicate` means a unique index. A service turns them into `apperr`.
- Several writes that belong together run in `db.DoInTransaction`, with the context that the callback receives.
- JSONB columns map to Go structs, maps and slices directly.
- A repository does not know about HTTP, other repositories or flags.

## Migrations

- `migrations/postgresql/<database>/migrations/V0005__what_changes.sql`. The service applies new files at start, each in a
  transaction, and writes them to the journal `schema_migrations`.
- Applied files are frozen. A correction is a new file. There are no down migrations.
- A migration must work on production data. List it in `migrations.yml` as best-effort only when the service works without
  it, and put the script that repairs the data into `docs/sql/`.
- The previous version of the service keeps running during a deploy and after a rollback, so first add, later remove.
