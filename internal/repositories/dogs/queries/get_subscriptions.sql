SELECT
    endpoint,
    p256dh,
    auth
FROM dogs_push_subscriptions
WHERE client_id = @client_id
