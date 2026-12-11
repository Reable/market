CREATE EXTENSION IF NOT EXISTS pgcrypto;

INSERT INTO users (email, name, password_hash)
SELECT
    'user' || i || '@test.com',
    'Name' || i || ' Surname' || i,
    crypt('root' || i, gen_salt('bf', 10))
FROM generate_series(1, :count) AS i
    ON CONFLICT (email) DO NOTHING;