UPDATE dogs_booking_requests AS r
SET reminder_sent_at = NOW()
FROM dogs_clients AS c, dogs_booking_slots AS s
WHERE c.id = r.client_id
  AND s.id = r.slot_id
  AND r.status = 'confirmed'
  AND r.reminder_sent_at IS NULL
  AND s.starts_at > @from
  AND s.starts_at <= @to
RETURNING
    r.id,
    r.service_id,
    r.dog,
    r.comment,
    r.status,
    r.source,
    r.created_at,
    r.updated_at,
    r.client_id,
    c.name AS client_name,
    c.phone AS client_phone,
    c.email AS client_email,
    c.access_token AS client_access_token,
    c.telegram_user_id AS client_telegram_user_id,
    r.slot_id,
    s.starts_at,
    s.ends_at
