UPDATE users
SET password_reset_code = @code, password_reset_expires = @expires, updated_at = NOW()
WHERE id = @id
