INSERT INTO dogs_push_subscriptions (id, client_id, endpoint, p256dh, auth)
VALUES (@id, @client_id, @endpoint, @p256dh, @auth)
ON CONFLICT (endpoint) DO UPDATE
SET
    client_id = EXCLUDED.client_id,
    p256dh = EXCLUDED.p256dh,
    auth = EXCLUDED.auth
