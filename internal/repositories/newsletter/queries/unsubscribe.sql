UPDATE subscribers
SET status = 'unsubscribed'
WHERE unsubscribe_token = @token
RETURNING email
