SELECT topic, COUNT(*) AS photos
FROM cover_reserve
GROUP BY topic
