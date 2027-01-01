SELECT
    COUNT(*) FILTER (WHERE action = 'bot.relevance_kept') AS kept,
    COUNT(*) FILTER (WHERE action = 'bot.relevance_shadow_dropped') AS shadow_dropped,
    COUNT(*) FILTER (WHERE action = 'bot.relevance_dropped') AS dropped
FROM audit_logs
WHERE action LIKE 'bot.relevance%'
  AND created_at >= NOW() - make_interval(days => @days)
