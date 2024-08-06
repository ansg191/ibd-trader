SELECT ibd_tokens.id, token, encrypted_key, kms_key_name, expires_at
FROM ibd_tokens
         INNER JOIN keys ON encryption_key = keys.id
WHERE expires_at > NOW()
  AND degraded = FALSE
ORDER BY random()
LIMIT 1;
