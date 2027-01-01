SELECT
  id,
  slug,
  vendor,
  name,
  release_date,
  context_tokens,
  params,
  highlight,
  description,
  capabilities,
  source_url,
  wiki_url,
  fun_fact,
  created_at,
  updated_at
FROM llm_timeline_models
ORDER BY release_date, id
