INSERT INTO users (id, name, email, password_hash, role, is_email_verified, email_verification_code,
                   email_verification_expires, personal_data_consent_at, personal_data_consent_version)
VALUES (@id, @name, @email, @password_hash, @role, @is_email_verified, @email_verification_code,
        @email_verification_expires, @personal_data_consent_at, @personal_data_consent_version)
