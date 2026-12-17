BEGIN;

INSERT INTO ledger_accounts (code, name, account_type)
VALUES
    ('COMPANY_CASH',         'Company Cash',         'ASSET'),
    ('STOCK_REWARD_EXPENSE', 'Stock Reward Expense', 'EXPENSE'),
    ('BROKERAGE_EXPENSE',    'Brokerage Expense',    'EXPENSE'),
    ('STT_EXPENSE',          'STT Expense',          'EXPENSE'),
    ('GST_EXPENSE',          'GST Expense',          'EXPENSE'),
    ('EXCHANGE_FEE_EXPENSE', 'Exchange Fee Expense', 'EXPENSE'),
    ('SEBI_FEE_EXPENSE',     'SEBI Fee Expense',     'EXPENSE'),
    ('STAMP_DUTY_EXPENSE',   'Stamp Duty Expense',   'EXPENSE');

COMMIT;