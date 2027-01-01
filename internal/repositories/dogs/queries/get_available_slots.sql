SELECT
    id,
    starts_at,
    ends_at,
    is_active,
    created_at,
    updated_at
FROM dogs_booking_slots AS s
WHERE is_active
  AND starts_at >= @from
  AND (@to::TIMESTAMPTZ IS NULL OR starts_at < @to)
  AND NOT EXISTS (
    SELECT 1
    FROM dogs_booking_requests AS r
    WHERE r.slot_id = s.id
      AND r.status IN ('pending', 'confirmed')
  )
ORDER BY starts_at
