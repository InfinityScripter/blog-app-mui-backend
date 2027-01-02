SELECT
    id,
    starts_at,
    ends_at,
    is_active,
    created_at,
    updated_at
FROM dogs_booking_slots
ORDER BY starts_at DESC
