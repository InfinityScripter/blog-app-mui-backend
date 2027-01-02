UPDATE users
SET failed_login_attempts = 0, updated_at = NOW()
WHERE id = @id
