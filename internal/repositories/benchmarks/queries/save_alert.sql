UPDATE benchmark_attempts
SET alerted_at = @alerted_at
WHERE checked_at = @checked_at
