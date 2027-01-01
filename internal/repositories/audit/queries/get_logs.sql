SELECT id, action, actor_id, actor_role, target_type, target_id, metadata, ip, request_id, created_at
FROM audit_logs
WHERE (@action = '' OR action = @action)
  AND (@actor_id = '' OR actor_id = @actor_id)
  AND (@target_type = '' OR target_type = @target_type)
ORDER BY created_at DESC
LIMIT @limit OFFSET @offset
