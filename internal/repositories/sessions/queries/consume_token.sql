UPDATE refresh_tokens
SET revoked_at = NOW()
WHERE token_hash = @token_hash AND revoked_at IS NULL
RETURNING id, user_id, token_hash, family_id, expires_at, user_agent
