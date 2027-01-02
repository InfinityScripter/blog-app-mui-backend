SELECT id, publish, title, description, content, cover_url, cover_credit_name, cover_credit_url, tags, meta_title,
       meta_description, meta_keywords, total_views, total_shares, total_comments, total_favorites, favorite_person,
       comments, user_id, author, created_at, updated_at
FROM posts
WHERE (@user_id = '' OR user_id = @user_id)
  AND (@publish = '' OR publish = @publish)
  AND (@tag = '' OR tags @> TO_JSONB(ARRAY [@tag::text]))
  AND (@exclude_tag = '' OR NOT tags @> TO_JSONB(ARRAY [@exclude_tag::text]))
  AND (@title = '' OR STRPOS(LOWER(title), LOWER(@title)) > 0)
  AND (@ids::text[] IS NULL OR id = ANY (@ids))
ORDER BY created_at DESC, id
LIMIT @limit OFFSET @offset
