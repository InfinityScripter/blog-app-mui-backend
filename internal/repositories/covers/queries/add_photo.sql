INSERT INTO cover_reserve (url, topic, credit_name, credit_url, download_location)
SELECT @url, @topic, @credit_name, @credit_url, @download_location
WHERE NOT EXISTS (SELECT 1 FROM posts WHERE cover_url = @url)
ON CONFLICT (url) DO NOTHING
