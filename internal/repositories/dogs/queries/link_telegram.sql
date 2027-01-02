UPDATE dogs_clients
SET
    telegram_user_id = @telegram_user_id,
    updated_at = NOW()
WHERE access_token = @access_token
RETURNING
    id,
    name,
    phone,
    email,
    access_token,
    telegram_user_id,
    created_at,
    updated_at
