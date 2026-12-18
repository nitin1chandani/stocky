BEGIN;

INSERT INTO stocks (symbol, name)
VALUES
    ('SBIN',       'State Bank of India'),
    ('BHARTIARTL', 'Bharti Airtel Ltd'),
    ('ITC',        'ITC Ltd'),
    ('LT',         'Larsen & Toubro Ltd'),
    ('HINDUNILVR', 'Hindustan Unilever Ltd');

COMMIT;
