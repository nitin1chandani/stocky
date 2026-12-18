BEGIN;

DELETE FROM stock_prices
WHERE stock_id IN (
    SELECT id FROM stocks
    WHERE symbol IN ('SBIN', 'BHARTIARTL', 'ITC', 'LT', 'HINDUNILVR')
);

DELETE FROM stocks
WHERE symbol IN (
    'SBIN',
    'BHARTIARTL',
    'ITC',
    'LT',
    'HINDUNILVR'
);

COMMIT;
