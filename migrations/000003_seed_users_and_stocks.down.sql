BEGIN;

DELETE FROM stocks
WHERE symbol IN (
    'RELIANCE',
    'TCS',
    'INFY',
    'HDFCBANK',
    'ICICIBANK'
);

DELETE FROM users
WHERE email IN (
    'aarav@example.com',
    'priya@example.com',
    'rohan@example.com'
);

COMMIT;
