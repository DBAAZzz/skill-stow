-- Current UTC day (partial), last 7 and 30 UTC dates including today.
SELECT date('now') AS utc_day,
       count(*) FILTER (WHERE day = date('now')) AS dau,
       count(DISTINCT installation) FILTER (WHERE day >= date('now','-6 days')) AS wau,
       count(DISTINCT installation) AS mau
FROM activity WHERE day >= date('now','-29 days');

-- Daily active installations, most recent day first.
SELECT day, count(*) AS dau FROM activity
WHERE day >= date('now','-29 days') GROUP BY day ORDER BY day DESC;

-- Attribute each installation to its most recently observed version.
WITH ranked AS (
    SELECT version, row_number() OVER (PARTITION BY installation ORDER BY day DESC) AS position
    FROM activity WHERE day >= date('now','-29 days')
)
SELECT version, count(*) AS active_30d FROM ranked
WHERE position = 1 GROUP BY version ORDER BY active_30d DESC;

-- Exact-day retention. Use 30 fully observed cohorts per horizon, excluding today.
WITH first_seen AS (
    SELECT installation, day AS first_day FROM activity WHERE first_seen = 1
), horizons(n) AS (VALUES (1), (7), (30))
SELECT n AS days_after_first_seen, count(f.installation) AS eligible,
       count(r.installation) AS returned,
       round(100.0 * count(r.installation) / nullif(count(f.installation), 0), 1) AS retention_pct
FROM horizons
LEFT JOIN first_seen f ON f.first_day BETWEEN date('now', '-' || (n+30) || ' days')
                                          AND date('now', '-' || (n+1) || ' days')
LEFT JOIN activity r ON r.installation = f.installation AND r.day = date(f.first_day, '+' || n || ' days')
GROUP BY n ORDER BY n;
