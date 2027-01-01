SELECT
  checked_at,
  status,
  published,
  last_published_at,
  fetched_at,
  families,
  added,
  sources,
  error,
  alerted_at
FROM benchmark_attempts
ORDER BY checked_at DESC
LIMIT @limit
