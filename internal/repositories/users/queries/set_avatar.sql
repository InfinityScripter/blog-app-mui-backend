UPDATE users
SET avatar_url = @avatar_url, updated_at = NOW()
WHERE id = @id
