-- A confirmed subscriber stays confirmed, only the new consent is saved.
INSERT INTO subscribers (
  id,
  email,
  status,
  confirm_token,
  confirm_expires_at,
  unsubscribe_token,
  personal_data_consent_at,
  personal_data_consent_version
)
VALUES (
  @id,
  @email,
  'pending',
  @confirm_token,
  @confirm_expires_at,
  @unsubscribe_token,
  NOW(),
  @consent_version
)
ON CONFLICT (LOWER(email)) DO UPDATE SET
  status = CASE WHEN subscribers.status = 'confirmed' THEN 'confirmed' ELSE 'pending' END,
  confirm_token = CASE WHEN subscribers.status = 'confirmed' THEN subscribers.confirm_token ELSE EXCLUDED.confirm_token END,
  confirm_expires_at =
    CASE WHEN subscribers.status = 'confirmed' THEN subscribers.confirm_expires_at ELSE EXCLUDED.confirm_expires_at END,
  confirmed_at = CASE WHEN subscribers.status = 'confirmed' THEN subscribers.confirmed_at END,
  personal_data_consent_at = EXCLUDED.personal_data_consent_at,
  personal_data_consent_version = EXCLUDED.personal_data_consent_version
RETURNING
  id,
  email,
  status,
  created_at,
  confirmed_at
