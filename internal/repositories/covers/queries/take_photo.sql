-- A row can be deleted only once, so two posts never get the same photo.
-- A photo may already be on a post that a person wrote, such photos stay in the reserve.
DELETE
FROM cover_reserve
WHERE url = (SELECT url
             FROM cover_reserve
             WHERE NOT EXISTS (SELECT 1 FROM posts WHERE cover_url = cover_reserve.url)
             ORDER BY topic = @topic DESC, created_at
             LIMIT 1 FOR UPDATE SKIP LOCKED)
RETURNING url, topic, credit_name, credit_url, download_location
