BEGIN;

INSERT INTO users (name, email)
VALUES
    ('Aarav Sharma', 'aarav@example.com'),
    ('Priya Patel',  'priya@example.com'),
    ('Rohan Mehta',  'rohan@example.com');

INSERT INTO stocks (symbol, name)
VALUES
    ('RELIANCE',  'Reliance Industries Ltd'),
    ('TCS',       'Tata Consultancy Services Ltd'),
    ('INFY',      'Infosys Ltd'),
    ('HDFCBANK',  'HDFC Bank Ltd'),
    ('ICICIBANK', 'ICICI Bank Ltd');

COMMIT;
