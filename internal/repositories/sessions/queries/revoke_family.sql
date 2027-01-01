UPDATE refresh_tokens
SET revoked_at = NOW()
WHERE family_id = (SELECT family_id FROM refresh_tokens WHERE token_hash = @token_hash) AND revoked_at IS NULL
