INSERT INTO ratings (symbol, composite, eps, rel_str, group_rel_str, smr, acc_dis, chart_analysis, price)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
RETURNING id;