UPDATE chart_analysis ca
SET processed  = true,
    action     = $2,
    price      = $3,
    reason     = $4,
    confidence = $5
FROM ratings r
WHERE r.id = $1
  AND r.chart_analysis = ca.id