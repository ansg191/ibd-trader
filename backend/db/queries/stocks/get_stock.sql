SELECT symbol, name, ibd_url
FROM stocks
WHERE symbol = $1;