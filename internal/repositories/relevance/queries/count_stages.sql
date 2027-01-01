SELECT COALESCE(metadata->>'stage', '?') AS stage, COUNT(*) AS decisions
FROM audit_logs
WHERE action IN ('bot.relevance_shadow_dropped', 'bot.relevance_dropped')
  AND created_at >= NOW() - make_interval(days => @days)
GROUP BY stage
ORDER BY decisions DESC, stage
