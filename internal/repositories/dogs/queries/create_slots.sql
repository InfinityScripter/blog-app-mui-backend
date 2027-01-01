-- Of two slots of one request with the same time the first one wins.
WITH added AS (
    SELECT DISTINCT ON (starts_at)
        id,
        starts_at,
        ends_at,
        place
    FROM UNNEST(@ids::TEXT[], @starts_at::TIMESTAMPTZ[], @ends_at::TIMESTAMPTZ[])
        WITH ORDINALITY AS slots(id, starts_at, ends_at, place)
    ORDER BY starts_at, place
)

INSERT INTO dogs_booking_slots (id, starts_at, ends_at)
SELECT
    added.id,
    added.starts_at,
    added.ends_at
FROM added
-- The unique index on the time may be missing: old data can block its migration, and then only this condition is left.
WHERE NOT EXISTS (SELECT 1 FROM dogs_booking_slots AS existing WHERE existing.starts_at = added.starts_at)
ORDER BY added.place
ON CONFLICT DO NOTHING
RETURNING
    id,
    starts_at,
    ends_at,
    is_active,
    created_at,
    updated_at
