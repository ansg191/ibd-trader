SELECT ibd_username, ibd_password, encrypted_key, kms_key_name
FROM users
INNER JOIN public.keys k on k.id = users.encryption_key
WHERE subject = $1;