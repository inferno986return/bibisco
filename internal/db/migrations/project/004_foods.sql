-- Food & Drink worldbuilding entries (non-premium original Bibis-go feature)
CREATE TABLE IF NOT EXISTS foods (
    id                 INTEGER PRIMARY KEY AUTOINCREMENT,
    name               TEXT NOT NULL,
    category           TEXT NOT NULL DEFAULT '',
    origin             TEXT NOT NULL DEFAULT '',
    sensory_notes      TEXT NOT NULL DEFAULT '',
    story_significance TEXT NOT NULL DEFAULT '',
    recipe_notes       TEXT NOT NULL DEFAULT '',
    description        TEXT NOT NULL DEFAULT '',
    position           INTEGER NOT NULL,
    status             TEXT NOT NULL DEFAULT 'todo' CHECK (status IN ('todo', 'tocomplete', 'done')),
    words              INTEGER NOT NULL DEFAULT 0,
    characters         INTEGER NOT NULL DEFAULT 0,
    updated_at         TEXT NOT NULL
) STRICT;

CREATE INDEX IF NOT EXISTS idx_foods_pos ON foods(position, id);
