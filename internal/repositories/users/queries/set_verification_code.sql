UPDATE users
SET email_verification_code = @code, email_verification_expires = @expires, updated_at = NOW()
WHERE id = @id
