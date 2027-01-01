INSERT INTO refresh_tokens (id, user_id, token_hash, family_id, expires_at, user_agent)
VALUES (@id, @user_id, @token_hash, @family_id, @expires_at, @user_agent)
