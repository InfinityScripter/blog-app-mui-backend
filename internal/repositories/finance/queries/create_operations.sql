INSERT INTO finance_operations
  (id, op_at, ym, pay_date, card, amount, currency, bank_category, mcc, description, cashback)
SELECT
  gen_random_uuid()::TEXT,
  op_at,
  ym,
  pay_date,
  card,
  ROUND(amount / 100.0, 2),
  currency,
  bank_category,
  mcc,
  description,
  ROUND(cashback / 100.0, 2)
FROM UNNEST(
  @op_at::TIMESTAMPTZ[],
  @ym::TEXT[],
  @pay_date::TEXT[],
  @card::TEXT[],
  @amount::BIGINT[],
  @currency::TEXT[],
  @bank_category::TEXT[],
  @mcc::TEXT[],
  @description::TEXT[],
  @cashback::BIGINT[]
) AS statement (op_at, ym, pay_date, card, amount, currency, bank_category, mcc, description, cashback)
ON CONFLICT (op_at, amount, description, card) DO NOTHING
