INSERT INTO keys (kms_key_name, encrypted_key)
VALUES ($1, $2)
RETURNING id;