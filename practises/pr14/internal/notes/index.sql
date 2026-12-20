CREATE INDEX notes_title_gin ON notes USING gin(to_tsvector('simple',title));
CREATE INDEX notes_page ON notes(created_at DESC,id DESC);
ANALYZE notes;
