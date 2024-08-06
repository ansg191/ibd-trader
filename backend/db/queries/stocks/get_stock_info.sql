SELECT r.symbol,
       s.name,
       ca.raw_analysis,
       r.composite,
       r.eps,
       r.rel_str,
       r.group_rel_str,
       r.smr,
       r.acc_dis,
       r.price
FROM ratings r
         INNER JOIN stocks s on r.symbol = s.symbol
         INNER JOIN chart_analysis ca on r.chart_analysis = ca.id
WHERE r.id = $1;