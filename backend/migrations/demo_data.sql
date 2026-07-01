-- Demo data for the financial account system.
-- Safe to run multiple times: customer/account/task/rule rows are upserted,
-- and demo transactions are inserted only when their transaction_no is absent.

USE railway;
SET NAMES utf8mb4;

INSERT INTO customers (created_at, updated_at, name, email, phone, kyc_status, risk_level, external_id)
VALUES
  (NOW(), NOW(), '星河科技有限公司', 'finance@galaxy-tech.example', '13800010001', 'verified', 'normal', 'DEMO-CUST-001'),
  (NOW(), NOW(), '海棠贸易有限公司', 'ops@haitang-trade.example', '13800010002', 'verified', 'normal', 'DEMO-CUST-002'),
  (NOW(), NOW(), '北辰供应链', 'cashier@beichen-supply.example', '13800010003', 'verified', 'watch', 'DEMO-CUST-003'),
  (NOW(), NOW(), '澜舟资本', 'settlement@lanzhou-capital.example', '13800010004', 'verified', 'vip', 'DEMO-CUST-004'),
  (NOW(), NOW(), '测试黑名单客户', 'risk@example.invalid', '13800019999', 'verified', 'blocked', 'DEMO-CUST-005')
ON DUPLICATE KEY UPDATE
  updated_at = VALUES(updated_at),
  name = VALUES(name),
  email = VALUES(email),
  phone = VALUES(phone),
  kyc_status = VALUES(kyc_status),
  risk_level = VALUES(risk_level);

INSERT INTO accounts (created_at, updated_at, customer_id, account_no, name, type, status)
VALUES
  (NOW(), NOW(), (SELECT id FROM customers WHERE external_id = 'DEMO-CUST-001'), 'DEMO-CNY-001', '星河科技 CNY 运营户', 'operating', 'active'),
  (NOW(), NOW(), (SELECT id FROM customers WHERE external_id = 'DEMO-CUST-001'), 'DEMO-USD-001', '星河科技 USD 结算户', 'settlement', 'active'),
  (NOW(), NOW(), (SELECT id FROM customers WHERE external_id = 'DEMO-CUST-002'), 'DEMO-CNY-002', '海棠贸易 CNY 基本户', 'cash', 'active'),
  (NOW(), NOW(), (SELECT id FROM customers WHERE external_id = 'DEMO-CUST-003'), 'DEMO-CNY-003', '北辰供应链 CNY 资金户', 'cash', 'active'),
  (NOW(), NOW(), (SELECT id FROM customers WHERE external_id = 'DEMO-CUST-004'), 'DEMO-CNY-004', '澜舟资本 CNY 托管户', 'custody', 'active'),
  (NOW(), NOW(), (SELECT id FROM customers WHERE external_id = 'DEMO-CUST-004'), 'DEMO-USD-004', '澜舟资本 USD 托管户', 'custody', 'active'),
  (NOW(), NOW(), (SELECT id FROM customers WHERE external_id = 'DEMO-CUST-005'), 'DEMO-CNY-005', '黑名单演示账户', 'cash', 'active')
ON DUPLICATE KEY UPDATE
  updated_at = VALUES(updated_at),
  customer_id = VALUES(customer_id),
  name = VALUES(name),
  type = VALUES(type),
  status = VALUES(status);

INSERT INTO account_balances (created_at, updated_at, account_id, currency, available_amount, frozen_amount, version)
VALUES
  (NOW(), NOW(), (SELECT id FROM accounts WHERE account_no = 'DEMO-CNY-001'), 'CNY', 25876000, 320000, 1),
  (NOW(), NOW(), (SELECT id FROM accounts WHERE account_no = 'DEMO-USD-001'), 'USD', 1254300, 0, 1),
  (NOW(), NOW(), (SELECT id FROM accounts WHERE account_no = 'DEMO-CNY-002'), 'CNY', 18439000, 780000, 1),
  (NOW(), NOW(), (SELECT id FROM accounts WHERE account_no = 'DEMO-CNY-003'), 'CNY', 7365000, 0, 1),
  (NOW(), NOW(), (SELECT id FROM accounts WHERE account_no = 'DEMO-CNY-004'), 'CNY', 90455000, 1200000, 1),
  (NOW(), NOW(), (SELECT id FROM accounts WHERE account_no = 'DEMO-USD-004'), 'USD', 4428000, 0, 1),
  (NOW(), NOW(), (SELECT id FROM accounts WHERE account_no = 'DEMO-CNY-005'), 'CNY', 50000, 0, 1)
ON DUPLICATE KEY UPDATE
  updated_at = VALUES(updated_at),
  available_amount = VALUES(available_amount),
  frozen_amount = VALUES(frozen_amount);

INSERT INTO risk_rules (created_at, updated_at, name, type, enabled, currency, limit_amount, subject, description)
SELECT NOW(), NOW(), 'CNY 单笔转账限额 50 万', 'limit', true, 'CNY', 50000000, '', '超过 50 万元的单笔 CNY 交易需要人工复核'
WHERE NOT EXISTS (SELECT 1 FROM risk_rules WHERE name = 'CNY 单笔转账限额 50 万');

INSERT INTO risk_rules (created_at, updated_at, name, type, enabled, currency, limit_amount, subject, description)
SELECT NOW(), NOW(), 'USD 单笔转账限额 10 万', 'limit', true, 'USD', 10000000, '', '超过 10 万美元的单笔交易需要人工复核'
WHERE NOT EXISTS (SELECT 1 FROM risk_rules WHERE name = 'USD 单笔转账限额 10 万');

INSERT INTO risk_rules (created_at, updated_at, name, type, enabled, currency, limit_amount, subject, description)
SELECT NOW(), NOW(), '黑名单账户拦截', 'blacklist', true, '', 0, CAST((SELECT id FROM accounts WHERE account_no = 'DEMO-CNY-005') AS CHAR), '演示黑名单账户，资金类操作会被风控拦截'
WHERE NOT EXISTS (SELECT 1 FROM risk_rules WHERE name = '黑名单账户拦截');

SET @a_cny_001 = (SELECT id FROM accounts WHERE account_no = 'DEMO-CNY-001');
SET @a_usd_001 = (SELECT id FROM accounts WHERE account_no = 'DEMO-USD-001');
SET @a_cny_002 = (SELECT id FROM accounts WHERE account_no = 'DEMO-CNY-002');
SET @a_cny_003 = (SELECT id FROM accounts WHERE account_no = 'DEMO-CNY-003');
SET @a_cny_004 = (SELECT id FROM accounts WHERE account_no = 'DEMO-CNY-004');
SET @a_usd_004 = (SELECT id FROM accounts WHERE account_no = 'DEMO-USD-004');

INSERT INTO transactions (created_at, updated_at, transaction_no, type, status, from_account_id, to_account_id, amount, currency, idempotency_key, reason)
SELECT NOW(), NOW(), 'DEMO-TRX-0001', 'deposit', 'succeeded', NULL, @a_cny_001, 8800000, 'CNY', 'demo:deposit:0001', '客户充值入金'
WHERE NOT EXISTS (SELECT 1 FROM transactions WHERE transaction_no = 'DEMO-TRX-0001');

INSERT INTO transactions (created_at, updated_at, transaction_no, type, status, from_account_id, to_account_id, amount, currency, idempotency_key, reason)
SELECT NOW(), NOW(), 'DEMO-TRX-0002', 'transfer', 'succeeded', @a_cny_001, @a_cny_002, 1260000, 'CNY', 'demo:transfer:0002', '供应链货款结算'
WHERE NOT EXISTS (SELECT 1 FROM transactions WHERE transaction_no = 'DEMO-TRX-0002');

INSERT INTO transactions (created_at, updated_at, transaction_no, type, status, from_account_id, to_account_id, amount, currency, idempotency_key, reason)
SELECT NOW(), NOW(), 'DEMO-TRX-0003', 'withdraw', 'succeeded', @a_cny_002, NULL, 530000, 'CNY', 'demo:withdraw:0003', '客户提现出金'
WHERE NOT EXISTS (SELECT 1 FROM transactions WHERE transaction_no = 'DEMO-TRX-0003');

INSERT INTO transactions (created_at, updated_at, transaction_no, type, status, from_account_id, to_account_id, amount, currency, idempotency_key, reason)
SELECT NOW(), NOW(), 'DEMO-TRX-0004', 'transfer', 'succeeded', @a_cny_004, @a_cny_003, 2180000, 'CNY', 'demo:transfer:0004', '托管资金划转'
WHERE NOT EXISTS (SELECT 1 FROM transactions WHERE transaction_no = 'DEMO-TRX-0004');

INSERT INTO transactions (created_at, updated_at, transaction_no, type, status, from_account_id, to_account_id, amount, currency, idempotency_key, reason)
SELECT NOW(), NOW(), 'DEMO-TRX-0005', 'deposit', 'succeeded', NULL, @a_usd_004, 750000, 'USD', 'demo:deposit:0005', '美元账户入金'
WHERE NOT EXISTS (SELECT 1 FROM transactions WHERE transaction_no = 'DEMO-TRX-0005');

INSERT INTO transactions (created_at, updated_at, transaction_no, type, status, from_account_id, to_account_id, amount, currency, idempotency_key, reason)
SELECT NOW(), NOW(), 'DEMO-TRX-0006', 'transfer', 'succeeded', @a_usd_004, @a_usd_001, 185000, 'USD', 'demo:transfer:0006', '跨境结算付款'
WHERE NOT EXISTS (SELECT 1 FROM transactions WHERE transaction_no = 'DEMO-TRX-0006');

INSERT INTO ledger_journals (created_at, updated_at, transaction_id, journal_no, description)
SELECT NOW(), NOW(), id, CONCAT('DEMO-JRN-', RIGHT(transaction_no, 4)), reason
FROM transactions
WHERE transaction_no LIKE 'DEMO-TRX-%'
  AND NOT EXISTS (SELECT 1 FROM ledger_journals WHERE ledger_journals.transaction_id = transactions.id);

INSERT INTO ledger_entries (created_at, updated_at, journal_id, account_id, direction, amount, currency, memo)
SELECT NOW(), NOW(), j.id, COALESCE(t.from_account_id, t.to_account_id), 'debit', t.amount, t.currency, t.type
FROM transactions t
JOIN ledger_journals j ON j.transaction_id = t.id
WHERE t.transaction_no LIKE 'DEMO-TRX-%'
  AND NOT EXISTS (SELECT 1 FROM ledger_entries e WHERE e.journal_id = j.id AND e.direction = 'debit');

INSERT INTO ledger_entries (created_at, updated_at, journal_id, account_id, direction, amount, currency, memo)
SELECT NOW(), NOW(), j.id, COALESCE(t.to_account_id, t.from_account_id), 'credit', t.amount, t.currency, t.type
FROM transactions t
JOIN ledger_journals j ON j.transaction_id = t.id
WHERE t.transaction_no LIKE 'DEMO-TRX-%'
  AND NOT EXISTS (SELECT 1 FROM ledger_entries e WHERE e.journal_id = j.id AND e.direction = 'credit');

INSERT INTO reconciliation_tasks (created_at, updated_at, task_no, business_day, status, matched, mismatched, remark)
VALUES
  (NOW(), NOW(), 'DEMO-RECON-20260701-CNY', '2026-07-01', 'matched', 128, 0, 'CNY 日终对账平衡'),
  (NOW(), NOW(), 'DEMO-RECON-20260701-USD', '2026-07-01', 'mismatched', 42, 1, 'USD 渠道手续费尾差待复核'),
  (NOW(), NOW(), 'DEMO-RECON-20260702-CNY', '2026-07-02', 'pending', 0, 0, '待执行')
ON DUPLICATE KEY UPDATE
  updated_at = VALUES(updated_at),
  status = VALUES(status),
  matched = VALUES(matched),
  mismatched = VALUES(mismatched),
  remark = VALUES(remark);

INSERT INTO audit_logs (created_at, updated_at, action, resource, resource_id, ip, user_agent, detail)
SELECT NOW(), NOW(), 'login', 'auth', 'demo:login', '127.0.0.1', 'Demo SQL Seed', '{"email":"admin@example.com","result":"success"}'
WHERE NOT EXISTS (SELECT 1 FROM audit_logs WHERE resource_id = 'demo:login');

INSERT INTO audit_logs (created_at, updated_at, action, resource, resource_id, detail)
SELECT NOW(), NOW(), 'funds_operation', 'transfer', 'demo:transfer:0002', '{"amount":1260000,"currency":"CNY","status":"succeeded"}'
WHERE NOT EXISTS (SELECT 1 FROM audit_logs WHERE resource_id = 'demo:transfer:0002');

INSERT INTO audit_logs (created_at, updated_at, action, resource, resource_id, detail)
SELECT NOW(), NOW(), 'risk_blocked', 'risk_rule', 'demo:risk:blocklist', '{"reason":"account is blacklisted","status":"blocked"}'
WHERE NOT EXISTS (SELECT 1 FROM audit_logs WHERE resource_id = 'demo:risk:blocklist');
