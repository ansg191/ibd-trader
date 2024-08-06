SELECT ibd_tokens.id, token, encrypted_key, kms_key_name, expires_at
FROM ibd_tokens
         INNER JOIN keys ON encryption_key = keys.id
WHERE user_subject = $1
  AND expires_at > NOW()
  AND degraded = $2
ORDER BY expires_at DESC;