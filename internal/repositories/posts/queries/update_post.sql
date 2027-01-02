-- The name of the photographer belongs to the old picture, so a new picture clears it.
UPDATE posts
SET publish           = COALESCE(@publish, publish),
    title             = COALESCE(@title, title),
    description       = COALESCE(@description, description),
    content           = COALESCE(@content, content),
    cover_url         = COALESCE(@cover_url, cover_url),
    cover_credit_name = CASE WHEN COALESCE(@cover_url, cover_url) = cover_url THEN cover_credit_name END,
    cover_credit_url  = CASE WHEN COALESCE(@cover_url, cover_url) = cover_url THEN cover_credit_url END,
    tags              = COALESCE(@tags, tags),
    meta_title        = COALESCE(@meta_title, meta_title),
    meta_description  = COALESCE(@meta_description, meta_description),
    meta_keywords     = COALESCE(@meta_keywords, meta_keywords),
    favorite_person   = COALESCE(@favorite_person, favorite_person),
    author            = COALESCE(@author, author),
    updated_at        = NOW()
WHERE id = @id
RETURNING id, publish, title, description, content, cover_url, cover_credit_name, cover_credit_url, tags, meta_title,
          meta_description, meta_keywords, total_views, total_shares, total_comments, total_favorites, favorite_person,
          comments, user_id, author, created_at, updated_at
