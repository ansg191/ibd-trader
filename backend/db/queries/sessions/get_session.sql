SELECT token, user_subject, access_token, expires_at
FROM sessions
WHERE token = $1;