-- One account may be linked to several clients, the one that was linked or booked last comes first.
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
ORDER BY updated_at DESC
LIMIT 1
