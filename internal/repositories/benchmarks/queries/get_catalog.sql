-- Embedding models have no place in a comparison of assistants.
SELECT id, vendor, name, version, released, open
FROM (
  SELECT
    1 AS priority,
    'release-' || slug AS id,
    vendor,
    model AS name,
    version,
    to_char(released_at AT TIME ZONE 'UTC', 'YYYY-MM-DD') AS released,
    FALSE AS open
  FROM model_releases
  UNION ALL
  SELECT
    2,
    id,
    vendor,
    name,
    '',
    release_date,
    capabilities ? 'open-weights'
  FROM llm_timeline_models
) AS models
WHERE name NOT ILIKE '%embedding%'
ORDER BY priority, released DESC, id
