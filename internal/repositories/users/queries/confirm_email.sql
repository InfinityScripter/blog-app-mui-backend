UPDATE users
SET is_email_verified = TRUE, email_verification_code = NULL, email_verification_expires = NULL, updated_at = NOW()
WHERE id = @id
