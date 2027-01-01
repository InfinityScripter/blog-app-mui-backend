INSERT INTO dogs_booking_requests (
    id,
    client_id,
    slot_id,
    service_id,
    dog,
    comment,
    source,
    personal_data_consent_at,
    personal_data_consent_version
)
SELECT
    @id,
    @client_id,
    id,
    @service_id,
    @dog,
    @comment,
    @source,
    NOW(),
    @consent_version
FROM dogs_booking_slots
WHERE id = @slot_id
  AND is_active
  AND starts_at >= NOW()
