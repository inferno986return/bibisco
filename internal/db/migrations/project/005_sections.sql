-- Project Sections / Parts manager (group chapters into Acts, Parts, Books, or Front/Back Matter)
CREATE TABLE IF NOT EXISTS sections (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    title       TEXT NOT NULL,
    subtitle    TEXT NOT NULL DEFAULT '',
    description TEXT NOT NULL DEFAULT '',
    position    INTEGER NOT NULL,
    updated_at  TEXT NOT NULL
) STRICT;

ALTER TABLE chapters ADD COLUMN section_id INTEGER REFERENCES sections(id) ON DELETE SET NULL;

CREATE INDEX IF NOT EXISTS idx_sections_pos ON sections(position, id);
CREATE INDEX IF NOT EXISTS idx_chapters_section ON chapters(section_id, position);
