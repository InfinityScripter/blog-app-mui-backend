INSERT INTO benchmark_attempts (
  checked_at,
  status,
  published,
  last_published_at,
  fetched_at,
  families,
  added,
  sources,
  error
)
VALUES (
  @checked_at,
  @status,
  @published,
  @last_published_at,
  @fetched_at,
  @families,
  @added,
  @sources,
  @error
)
