UPDATE posts
SET total_views = total_views + 1
WHERE id = @id
RETURNING total_views
