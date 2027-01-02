UPDATE dogs_clients
SET
    name = @name,
    phone = @phone,
    email = COALESCE(@email, email),
    updated_at = NOW()
WHERE access_token = @access_token
  AND phone_normalized = @phone_normalized
RETURNING id
