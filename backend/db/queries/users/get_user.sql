SELECT subject, ibd_username, ibd_password, encryption_key
FROM users
WHERE subject = $1;