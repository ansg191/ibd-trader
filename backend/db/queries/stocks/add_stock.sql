INSERT INTO stocks (symbol, name, ibd_url)
VALUES ($1, $2, $3)
ON CONFLICT (symbol)
    DO UPDATE SET name    = $2,
                  ibd_url = $3;