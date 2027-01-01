UPDATE dogs_clients
SET
    telegram_user_id = NULL,
    updated_at = NOW()
WHERE telegram_user_id = @telegram_user_id
  AND access_token <> @access_token
