SELECT
    id,
    name,
    phone,
    email,
    access_token,
    telegram_user_id,
    created_at,
    updated_at
FROM dogs_clients
WHERE access_token = @access_token
