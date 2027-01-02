UPDATE users
SET failed_login_attempts = failed_login_attempts + 1,
    is_locked = is_locked OR failed_login_attempts + 1 >= @max_attempts,
    updated_at = NOW()
WHERE id = @id
