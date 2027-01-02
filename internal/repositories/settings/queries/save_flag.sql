INSERT INTO app_settings (key, value, updated_at)
VALUES (@key, @value, NOW())
ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value, updated_at = NOW()
