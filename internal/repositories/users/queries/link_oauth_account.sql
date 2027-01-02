UPDATE users
SET google_id = CASE WHEN @provider = 'google' THEN @provider_user_id ELSE google_id END,
    yandex_id = CASE WHEN @provider = 'yandex' THEN @provider_user_id ELSE yandex_id END,
    name = COALESCE(NULLIF(name, ''), @name),
    avatar_url = COALESCE(NULLIF(avatar_url, ''), @avatar_url),
    is_email_verified = TRUE,
    updated_at = NOW()
WHERE id = @id
