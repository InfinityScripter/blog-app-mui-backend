SELECT COUNT(*)
FROM audit_logs
WHERE (@action = '' OR action = @action)
  AND (@actor_id = '' OR actor_id = @actor_id)
  AND (@target_type = '' OR target_type = @target_type)
