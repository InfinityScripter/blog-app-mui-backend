UPDATE users
SET personal_data_consent_at = NOW(), personal_data_consent_version = @version, updated_at = NOW()
WHERE id = @id
