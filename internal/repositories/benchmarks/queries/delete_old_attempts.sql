DELETE FROM benchmark_attempts
WHERE checked_at NOT IN (SELECT checked_at FROM benchmark_attempts ORDER BY checked_at DESC LIMIT @keep)
