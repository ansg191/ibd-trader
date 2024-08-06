INSERT INTO chart_analysis (raw_analysis)
VALUES ($1)
RETURNING id;