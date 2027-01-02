UPDATE users
SET name = '',
    password_hash = NULL,
    password_reset_code = NULL,
    password_reset_expires = NULL,
    email_verification_code = NULL,
    email_verification_expires = NULL,
    updated_at = NOW()
WHERE id = @id
