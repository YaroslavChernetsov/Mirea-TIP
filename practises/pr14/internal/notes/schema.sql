CREATE EXTENSION IF NOT EXISTS pg_stat_statements;
CREATE TABLE notes (
 id bigserial PRIMARY KEY,
 title text NOT NULL,
 content text NOT NULL,
 created_at timestamptz NOT NULL DEFAULT now()
);
INSERT INTO notes(title,content,created_at)
SELECT CASE WHEN i % 500=0 THEN 'redis ' ELSE 'note ' END || i,
       repeat('x',64), timestamptz '2026-01-01 00:00:00+00' + (i/5)*interval '1 second'
FROM generate_series(1,50000) i;
ANALYZE notes;
