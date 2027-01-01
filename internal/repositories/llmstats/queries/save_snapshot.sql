INSERT INTO llm_stats_snapshots (id, bundle, generated_at, pushed_at)
VALUES (@id, @bundle, @generated_at, NOW())
ON CONFLICT (id) DO UPDATE
SET bundle = EXCLUDED.bundle,
    generated_at = EXCLUDED.generated_at,
    pushed_at = EXCLUDED.pushed_at
RETURNING pushed_at
