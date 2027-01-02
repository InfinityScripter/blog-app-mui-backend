SELECT COUNT(*)
FROM posts
WHERE (@user_id = '' OR user_id = @user_id)
  AND (@publish = '' OR publish = @publish)
  AND (@tag = '' OR tags @> TO_JSONB(ARRAY [@tag::text]))
  AND (@exclude_tag = '' OR NOT tags @> TO_JSONB(ARRAY [@exclude_tag::text]))
  AND (@title = '' OR STRPOS(LOWER(title), LOWER(@title)) > 0)
  AND (@ids::text[] IS NULL OR id = ANY (@ids))
