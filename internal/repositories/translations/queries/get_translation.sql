SELECT post_id, lang, title, description, content, source_hash, status, scope, updated_at
FROM post_translations
WHERE post_id = @post_id AND lang = @lang
