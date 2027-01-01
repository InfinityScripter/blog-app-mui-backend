DELETE FROM benchmark_snapshots
WHERE id NOT IN (SELECT id FROM benchmark_snapshots ORDER BY id DESC LIMIT @keep)
