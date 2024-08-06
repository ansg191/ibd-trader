UPDATE ibd_tokens
SET degraded = $1
WHERE id = $2;