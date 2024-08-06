SELECT id, kms_key_name, encrypted_key, created_at
FROM keys
WHERE id = $1;