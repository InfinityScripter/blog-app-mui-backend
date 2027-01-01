INSERT INTO files (
  id,
  filename,
  originalname,
  mimetype,
  size,
  data,
  user_id
)
VALUES (
  @id,
  @filename,
  @originalname,
  @mimetype,
  @size,
  @data,
  @user_id
)
