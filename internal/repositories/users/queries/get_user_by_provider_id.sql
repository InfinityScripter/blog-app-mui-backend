SELECT id, name, email, password_hash, google_id, yandex_id, avatar_url, is_email_verified, email_verification_code,
       email_verification_expires, password_reset_code, password_reset_expires, last_login, failed_login_attempts,
       is_locked, role, personal_data_consent_at, personal_data_consent_version, created_at, updated_at
FROM users
WHERE (@provider = 'google' AND google_id = @provider_user_id)
   OR (@provider = 'yandex' AND yandex_id = @provider_user_id)
