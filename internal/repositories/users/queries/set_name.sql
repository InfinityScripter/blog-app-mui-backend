UPDATE users
SET name = @name, updated_at = NOW()
WHERE id = @id
