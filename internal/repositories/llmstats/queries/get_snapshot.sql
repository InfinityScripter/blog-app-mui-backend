SELECT bundle, pushed_at
FROM llm_stats_snapshots
WHERE id = @id
