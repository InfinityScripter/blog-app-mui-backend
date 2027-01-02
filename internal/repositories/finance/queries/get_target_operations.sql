SELECT
  id,
  op_at,
  ym,
  pay_date,
  card,
  ROUND(amount * 100)::BIGINT AS amount,
  currency,
  bank_category,
  mcc,
  description,
  ROUND(cashback * 100)::BIGINT AS cashback,
  flow,
  bucket,
  income_source
FROM finance_operations
WHERE (@bucket = '' OR (flow = 'expense' AND bucket = @bucket))
  AND (@income_source = '' OR (flow = 'income' AND income_source = @income_source))
  AND (@from = '' OR ym >= @from)
  AND (@to = '' OR ym <= @to)
ORDER BY op_at DESC, id
