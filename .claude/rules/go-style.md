---
description: How Go code is written in this service
globs: ["**/*.go"]
---

# Go style

- Go 1.27. Use the modern standard library: `slices`, `maps`, `min`/`max`, `for range n`, `errors.AsType`, `new(value)`,
  `sync.WaitGroup.Go`, `strings.SplitSeq`, `testing/synctest`. Do not write helpers that the standard library has.
- Prefer the standard library over a new dependency. Explain a new module in the pull request.
- Every error that leaves a repository or a client says where it came from: `fmt.Errorf("posts repository: get post: %w", err)`.
  A service passes errors on, it adds text only when it knows more.
- A failure for the client is `apperr.NotFound("Post not found")` and its neighbours. Any other error is a 500 without details.
- Compare errors with `errors.Is` and `errors.AsType`, never by text.
- A constructor is `New(...)`. It takes interfaces and values, it does not read the environment.
- An interface lives next to its implementation and is what `New` returns. Put `//go:generate go tool mockgen ...` above it.
- No global variables except `//go:embed` texts, compiled patterns and sentinel errors. No `init()`.
- Constants instead of numbers and strings that need an explanation.
- Exported names have a comment in simple English that starts with the name. Comment inside a function only when the reason
  is not visible in the code. Never describe the change itself.
- Blank lines separate steps. `make format` arranges them and the imports.
- Goroutines have an owner that the shutdown waits for. Most work fits `workers.Pool`, do not start goroutines next to it:
  - `Add` is a periodic job.
  - `Do` runs a task after the answer. It has its own context with a minute of time, a failure goes to the log.
  - `Detach` gives a context for a request that must finish after the client has left. It ends when the service stops.
  - `Hold` makes the shutdown wait for a request that must come to its end, like the newsletter.
  - A service with its own rules for the end, like `translation`, has `Wait` and goes to `background` in `setup`.
- Dates are `time.Time` inside and `timestamp.Timestamp` in the API.
