WITH changed AS (
    UPDATE dogs_booking_requests
    SET
        status = 'cancelled',
        updated_at = NOW()
    WHERE id = @id
      AND client_id = @client_id
      AND status IN ('pending', 'confirmed')
    RETURNING *
)
SELECT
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
FROM changed AS r
JOIN dogs_clients AS c ON c.id = r.client_id
JOIN dogs_booking_slots AS s ON s.id = r.slot_id
