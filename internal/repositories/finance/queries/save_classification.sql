UPDATE finance_operations AS operation
SET
  flow = classified.flow,
  bucket = classified.bucket,
  income_source = classified.income_source
FROM UNNEST(@id::TEXT[], @flow::TEXT[], @bucket::TEXT[], @income_source::TEXT[])
  AS classified (id, flow, bucket, income_source)
WHERE operation.id = classified.id
  AND (operation.flow, operation.bucket, operation.income_source)
    IS DISTINCT FROM (classified.flow, classified.bucket, classified.income_source)
