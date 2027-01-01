DELETE FROM subscribers
WHERE status = 'pending' AND confirm_expires_at < NOW()
