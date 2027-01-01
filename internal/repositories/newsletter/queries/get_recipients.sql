SELECT
  id,
  email,
  unsubscribe_token
FROM subscribers
WHERE status = 'confirmed'
