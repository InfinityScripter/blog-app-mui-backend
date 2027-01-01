UPDATE users
SET password_hash = @password_hash,
    password_reset_code = NULL,
    password_reset_expires = NULL,
    failed_login_attempts = 0,
    is_locked = FALSE,
    updated_at = NOW()
WHERE id = @id
