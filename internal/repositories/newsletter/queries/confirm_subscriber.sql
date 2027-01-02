UPDATE subscribers
SET
  status = 'confirmed',
  confirmed_at = NOW(),
  confirm_token = NULL,
  confirm_expires_at = NULL
WHERE confirm_token = @token
RETURNING
  id,
  email,
  status,
  created_at,
  confirmed_at
