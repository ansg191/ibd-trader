UPDATE users
SET ibd_username   = $2,
    ibd_password   = $3,
    encryption_key = $4
WHERE subject = $1;