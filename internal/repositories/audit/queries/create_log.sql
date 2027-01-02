INSERT INTO audit_logs (id, action, actor_id, actor_role, target_type, target_id, metadata, ip, request_id)
VALUES (@id, @action, @actor_id, @actor_role, @target_type, @target_id, @metadata, @ip, @request_id)
