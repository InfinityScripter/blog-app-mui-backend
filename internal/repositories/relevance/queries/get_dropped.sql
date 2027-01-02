SELECT
    COALESCE(metadata->>'title', '(no title)') AS title,
    COALESCE(metadata->>'stage', '?') AS stage,
    COALESCE(metadata->>'score', '-') AS score,
    COALESCE(metadata->>'reason', '') AS reason
FROM audit_logs
WHERE action IN ('bot.relevance_shadow_dropped', 'bot.relevance_dropped')
  AND created_at >= NOW() - make_interval(days => @days)
ORDER BY COALESCE(metadata->>'stage', '') = 'llm' DESC, created_at DESC
LIMIT @limit
