DELETE FROM subscribers
WHERE confirm_token = @token AND status = 'pending'
