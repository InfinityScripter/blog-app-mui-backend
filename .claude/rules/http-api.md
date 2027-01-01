---
description: Specs, handlers and access rules
globs: ["api/*.yaml", "internal/handlers/**", "internal/middleware/**", "internal/setup/**"]
---

# HTTP API

Spec first: edit `api/<domain>.yaml`, run `make update`, then write the handler. Generated code is committed, never edited.

## Spec

- `operationId` is the path and the method without `/api`: `GET /api/admin/audit-logs` is `AdminAuditLogsGet`.
- Every object is a named schema in `components.schemas`. An inline object becomes an anonymous struct that is hard to use.
- Required fields go to `required`. A field that may be `null` is `nullable: true` and still required. A field that may be
  absent is not in `required`.
- Dates use `./definitions.yaml#/components/schemas/Timestamp`.
- Successful answers are listed by status. Failures are one line: `default: {$ref: './definitions.yaml#/components/responses/Error'}`.
- Body rules (`minLength`, `maximum`, `enum`, `pattern`) live in the spec. The middleware checks them before the handler.
  `x-error-message` next to a schema replaces the standard text of the failure. A missing field and a wrong type keep the standard text.
- A query parameter that old clients may fill with garbage is `type: string`, the handler decides what to do with it.

## x-middlewares

Every operation has this block. Without `auth` the service does not start.

| Key | Meaning |
|---|---|
| `auth` | `none`, `optional`, `user`, `admin`, `dogs-admin` |
| `reject-service-token` | the news bot gets 403 |
| `csrf` | with `auth: none`: an operation that works with the session cookies needs the header `X-CSRF-Token` |
| `feature` | a flag from `entities.Flag`; while it is off the operation answers 404 |
| `rate-limit` | `{name, requests, window}` per IP address |
| `max-body-bytes` | instead of the common 1 MB |
| `write-timeout` | for a slow operation, instead of `http_server.write_timeout` |

Order of checks: flag, rate limit, access, query, body. Keys live in `internal/middleware/policy.go`.

Before them every request passes `newRouter` in `internal/setup/system.go`. `ValidText` there protects queries of the
database: a path with a zero byte or broken UTF-8 is a 400, in a query string such symbols are replaced. A handler
does not check them again. It does not read JSON bodies.

## Handler

One operation is one file and one struct: `internal/handlers/<domain>/<path>_<method>.go`, `type AdminAuditLogsGetHandler struct`,
`New...Handler(...)`, `Process(ctx, request) (response, error)`.

- A handler translates: request -> service call -> response. It has no SQL, no HTTP clients and no business decisions.
- Return the typed answer for success and a plain `error` for a failure. Do not build failure JSON in a handler.
- Who sends the request: `requestctx.Actor(ctx)`. Cookies and response headers: `requestctx.Cookie`, `requestctx.Header`.
- A business action writes to the audit trail: `auditService.Record(ctx, entities.AuditEvent{...})` after success.
- Connect handlers in `internal/setup/<domain>.go`.
