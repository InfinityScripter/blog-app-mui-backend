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
WHERE telegram_user_id = @telegram_user_id
