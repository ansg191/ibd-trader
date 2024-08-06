INSERT INTO sessions (token, expires_at)
VALUES ($1, CURRENT_TIMESTAMP + INTERVAL '1 hour');