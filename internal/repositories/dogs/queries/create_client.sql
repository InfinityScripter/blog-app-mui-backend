INSERT INTO dogs_clients (id, name, phone, phone_normalized, email, access_token)
VALUES (@id, @name, @phone, @phone_normalized, @email, @new_access_token)
RETURNING id
