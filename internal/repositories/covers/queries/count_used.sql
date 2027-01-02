SELECT cover_url AS url, COUNT(*) AS posts
FROM posts
WHERE cover_url <> ''
GROUP BY cover_url
