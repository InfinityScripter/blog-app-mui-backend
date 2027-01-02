UPDATE dogs_booking_slots
SET
    is_active = @is_active,
    updated_at = NOW()
WHERE id = @id
RETURNING
    id,
    starts_at,
    ends_at,
    is_active,
    created_at,
    updated_at
