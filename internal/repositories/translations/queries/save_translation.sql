INSERT INTO post_translations AS stored (post_id, lang, title, description, content, source_hash, status, scope, updated_at)
VALUES (@post_id, @lang, @title, @description, @content, @source_hash, @status, @scope, NOW())
ON CONFLICT (post_id, lang) DO UPDATE SET
  title = EXCLUDED.title,
  description = EXCLUDED.description,
  content = EXCLUDED.content,
  source_hash = EXCLUDED.source_hash,
  status = EXCLUDED.status,
  scope = EXCLUDED.scope,
  updated_at = NOW()
-- A good translation of the same text stays when the new one failed or has no content.
WHERE stored.status <> 'ok'
  OR stored.source_hash <> EXCLUDED.source_hash
  OR (EXCLUDED.status = 'ok' AND (EXCLUDED.scope = 'full' OR stored.scope = 'summary'))
