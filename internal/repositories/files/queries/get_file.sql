SELECT
  id,
  filename,
  originalname,
  mimetype,
  user_id,
  data
FROM files
WHERE id = @id
