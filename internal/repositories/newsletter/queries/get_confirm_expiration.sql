SELECT confirm_expires_at
FROM subscribers
WHERE confirm_token = @token
