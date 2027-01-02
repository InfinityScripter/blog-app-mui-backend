SELECT comments
FROM posts
WHERE id = @id
    FOR UPDATE
