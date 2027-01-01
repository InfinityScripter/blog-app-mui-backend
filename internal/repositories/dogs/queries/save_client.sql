INSERT INTO dogs_clients (id, name, phone, phone_normalized, email, access_token)
VALUES (@id, @name, @phone, @phone_normalized, @email, @access_token)
ON CONFLICT (phone_normalized) DO UPDATE
SET
    name = EXCLUDED.name,
    phone = EXCLUDED.phone,
    email = COALESCE(EXCLUDED.email, dogs_clients.email),
    updated_at = NOW()
RETURNING id
