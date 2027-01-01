SELECT post_id, lang, title, description, '' AS content, source_hash, status, scope, updated_at
FROM post_translations
WHERE post_id = ANY(@post_ids) AND lang = @lang
