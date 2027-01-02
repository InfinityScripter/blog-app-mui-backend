SELECT COUNT(*)
FROM model_releases
WHERE @vendor = '' OR vendor = @vendor
