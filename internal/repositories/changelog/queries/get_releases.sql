SELECT
  id,
  slug,
  vendor,
  model,
  version,
  released_at,
  context_tokens,
  price_in,
  price_out,
  changes,
  verdict,
  source_url,
  source_name,
  created_at,
  updated_at
FROM model_releases
WHERE @vendor = '' OR vendor = @vendor
ORDER BY released_at DESC, id
LIMIT @limit OFFSET @offset
