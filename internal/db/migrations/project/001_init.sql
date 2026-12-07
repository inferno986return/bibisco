-- Per-project SQLite schema for Bibis-go (STRICT tables, foreign_keys=ON, WAL, FTS5)

CREATE TABLE IF NOT EXISTS project_meta (
    id                 INTEGER PRIMARY KEY CHECK (id = 1),
    project_uuid       TEXT NOT NULL,
    name               TEXT NOT NULL,
    author             TEXT NOT NULL DEFAULT '',
    language           TEXT NOT NULL DEFAULT 'en-us',
    bibisgo_version    TEXT NOT NULL DEFAULT '0.1.0',
    word_count_mode    TEXT NOT NULL DEFAULT 'hyphenated-contracted-possessive-1-word',
    last_scenetime_tag TEXT NOT NULL DEFAULT '',
    created_at         TEXT NOT NULL,
    updated_at         TEXT NOT NULL
) STRICT;

CREATE TABLE IF NOT EXISTS architecture (
    type        TEXT PRIMARY KEY CHECK (type IN ('premise', 'fabula', 'setting')),
    html        TEXT NOT NULL DEFAULT '',
    status      TEXT NOT NULL DEFAULT 'todo' CHECK (status IN ('todo', 'tocomplete', 'done')),
    words       INTEGER NOT NULL DEFAULT 0,
    characters  INTEGER NOT NULL DEFAULT 0,
    updated_at  TEXT NOT NULL
) STRICT;

CREATE TABLE IF NOT EXISTS strands (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    name        TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    position    INTEGER NOT NULL,
    status      TEXT NOT NULL DEFAULT 'todo' CHECK (status IN ('todo', 'tocomplete', 'done')),
    words       INTEGER NOT NULL DEFAULT 0,
    characters  INTEGER NOT NULL DEFAULT 0,
    updated_at  TEXT NOT NULL
) STRICT;

CREATE TABLE IF NOT EXISTS chapters (
    id                INTEGER PRIMARY KEY AUTOINCREMENT,
    title             TEXT NOT NULL,
    position          INTEGER NOT NULL,
    status            TEXT NOT NULL DEFAULT 'todo' CHECK (status IN ('todo', 'tocomplete', 'done')),
    words             INTEGER NOT NULL DEFAULT 0,
    characters        INTEGER NOT NULL DEFAULT 0,
    reason_html       TEXT NOT NULL DEFAULT '',
    reason_status     TEXT NOT NULL DEFAULT 'todo' CHECK (reason_status IN ('todo', 'tocomplete', 'done')),
    reason_words      INTEGER NOT NULL DEFAULT 0,
    reason_characters INTEGER NOT NULL DEFAULT 0,
    reason_updated_at TEXT NOT NULL DEFAULT '',
    notes_html        TEXT NOT NULL DEFAULT '',
    notes_words       INTEGER NOT NULL DEFAULT 0,
    notes_characters  INTEGER NOT NULL DEFAULT 0,
    notes_updated_at  TEXT NOT NULL DEFAULT '',
    updated_at        TEXT NOT NULL
) STRICT;

CREATE TABLE IF NOT EXISTS locations (
    id            INTEGER PRIMARY KEY AUTOINCREMENT,
    location      TEXT NOT NULL,
    nation        TEXT NOT NULL DEFAULT '',
    state         TEXT NOT NULL DEFAULT '',
    city          TEXT NOT NULL DEFAULT '',
    description   TEXT NOT NULL DEFAULT '',
    profile_image TEXT NOT NULL DEFAULT '',
    position      INTEGER NOT NULL,
    status        TEXT NOT NULL DEFAULT 'todo' CHECK (status IN ('todo', 'tocomplete', 'done')),
    words         INTEGER NOT NULL DEFAULT 0,
    characters    INTEGER NOT NULL DEFAULT 0,
    updated_at    TEXT NOT NULL
) STRICT;

CREATE TABLE IF NOT EXISTS main_characters (
    id                  INTEGER PRIMARY KEY AUTOINCREMENT,
    name                TEXT NOT NULL,
    profile_image       TEXT NOT NULL DEFAULT '',
    position            INTEGER NOT NULL,
    status              TEXT NOT NULL DEFAULT 'todo' CHECK (status IN ('todo', 'tocomplete', 'done')),
    words               INTEGER NOT NULL DEFAULT 0,
    characters          INTEGER NOT NULL DEFAULT 0,
    life_before_html    TEXT NOT NULL DEFAULT '',
    life_before_status  TEXT NOT NULL DEFAULT 'todo' CHECK (life_before_status IN ('todo', 'tocomplete', 'done')),
    life_before_words   INTEGER NOT NULL DEFAULT 0,
    life_before_chars   INTEGER NOT NULL DEFAULT 0,
    conflict_html       TEXT NOT NULL DEFAULT '',
    conflict_status     TEXT NOT NULL DEFAULT 'todo' CHECK (conflict_status IN ('todo', 'tocomplete', 'done')),
    conflict_words      INTEGER NOT NULL DEFAULT 0,
    conflict_chars      INTEGER NOT NULL DEFAULT 0,
    evolution_html      TEXT NOT NULL DEFAULT '',
    evolution_status    TEXT NOT NULL DEFAULT 'todo' CHECK (evolution_status IN ('todo', 'tocomplete', 'done')),
    evolution_words     INTEGER NOT NULL DEFAULT 0,
    evolution_chars     INTEGER NOT NULL DEFAULT 0,
    updated_at          TEXT NOT NULL
) STRICT;

CREATE TABLE IF NOT EXISTS character_interview_sections (
    character_id      INTEGER NOT NULL REFERENCES main_characters(id) ON DELETE CASCADE,
    section_key       TEXT NOT NULL CHECK (section_key IN (
                          'personaldata', 'physionomy', 'behaviors',
                          'sociology', 'psychology', 'ideas'
                      )),
    freetext_enabled  INTEGER NOT NULL DEFAULT 0 CHECK (freetext_enabled IN (0, 1)),
    freetext_html     TEXT NOT NULL DEFAULT '',
    freetext_words    INTEGER NOT NULL DEFAULT 0,
    freetext_chars    INTEGER NOT NULL DEFAULT 0,
    status            TEXT NOT NULL DEFAULT 'todo' CHECK (status IN ('todo', 'tocomplete', 'done')),
    PRIMARY KEY (character_id, section_key)
) STRICT;

CREATE TABLE IF NOT EXISTS character_interview_answers (
    character_id    INTEGER NOT NULL,
    section_key     TEXT NOT NULL,
    question_index  INTEGER NOT NULL,
    answer_html     TEXT NOT NULL DEFAULT '',
    words           INTEGER NOT NULL DEFAULT 0,
    characters      INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (character_id, section_key, question_index),
    FOREIGN KEY (character_id, section_key)
        REFERENCES character_interview_sections(character_id, section_key) ON DELETE CASCADE
) STRICT;

CREATE TABLE IF NOT EXISTS secondary_characters (
    id            INTEGER PRIMARY KEY AUTOINCREMENT,
    name          TEXT NOT NULL,
    description   TEXT NOT NULL DEFAULT '',
    profile_image TEXT NOT NULL DEFAULT '',
    position      INTEGER NOT NULL,
    status        TEXT NOT NULL DEFAULT 'todo' CHECK (status IN ('todo', 'tocomplete', 'done')),
    words         INTEGER NOT NULL DEFAULT 0,
    characters    INTEGER NOT NULL DEFAULT 0,
    updated_at    TEXT NOT NULL
) STRICT;

CREATE TABLE IF NOT EXISTS scenes (
    id                 INTEGER PRIMARY KEY AUTOINCREMENT,
    chapter_id         INTEGER NOT NULL REFERENCES chapters(id) ON DELETE CASCADE,
    title              TEXT NOT NULL,
    position           INTEGER NOT NULL,
    active_revision_no INTEGER NOT NULL DEFAULT 1,
    status             TEXT NOT NULL DEFAULT 'todo' CHECK (status IN ('todo', 'tocomplete', 'done')),
    words              INTEGER NOT NULL DEFAULT 0,
    characters         INTEGER NOT NULL DEFAULT 0,
    updated_at         TEXT NOT NULL
) STRICT;

CREATE TABLE IF NOT EXISTS scene_revisions (
    id                  INTEGER PRIMARY KEY AUTOINCREMENT,
    scene_id            INTEGER NOT NULL REFERENCES scenes(id) ON DELETE CASCADE,
    revision_no         INTEGER NOT NULL,
    html                TEXT NOT NULL DEFAULT '',
    words               INTEGER NOT NULL DEFAULT 0,
    characters          INTEGER NOT NULL DEFAULT 0,
    location_id         INTEGER REFERENCES locations(id) ON DELETE SET NULL,
    pov_type            TEXT NOT NULL DEFAULT '',
    pov_character_kind  TEXT NOT NULL DEFAULT '' CHECK (pov_character_kind IN ('', 'main', 'secondary')),
    pov_character_id    INTEGER,
    scene_time          TEXT NOT NULL DEFAULT '',
    time_gregorian      INTEGER NOT NULL DEFAULT 1 CHECK (time_gregorian IN (0, 1)),
    created_at          TEXT NOT NULL,
    updated_at          TEXT NOT NULL,
    UNIQUE (scene_id, revision_no)
) STRICT;

CREATE TABLE IF NOT EXISTS scene_revision_characters (
    revision_id     INTEGER NOT NULL REFERENCES scene_revisions(id) ON DELETE CASCADE,
    character_kind  TEXT NOT NULL CHECK (character_kind IN ('main', 'secondary')),
    character_id    INTEGER NOT NULL,
    PRIMARY KEY (revision_id, character_kind, character_id)
) STRICT;

CREATE TABLE IF NOT EXISTS scene_revision_strands (
    revision_id INTEGER NOT NULL REFERENCES scene_revisions(id) ON DELETE CASCADE,
    strand_id   INTEGER NOT NULL REFERENCES strands(id) ON DELETE CASCADE,
    PRIMARY KEY (revision_id, strand_id)
) STRICT;

CREATE TABLE IF NOT EXISTS entity_images (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    entity_type TEXT NOT NULL CHECK (entity_type IN ('main_character', 'secondary_character', 'location')),
    entity_id   INTEGER NOT NULL,
    name        TEXT NOT NULL,
    filename    TEXT NOT NULL UNIQUE,
    position    INTEGER NOT NULL,
    created_at  TEXT NOT NULL
) STRICT;

CREATE TABLE IF NOT EXISTS project_dictionary (
    word       TEXT PRIMARY KEY,
    created_at TEXT NOT NULL
) STRICT;

CREATE TABLE IF NOT EXISTS backups (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    filename   TEXT NOT NULL,
    created_at TEXT NOT NULL
) STRICT;

CREATE VIRTUAL TABLE IF NOT EXISTS search_fts USING fts5(
    entity_type UNINDEXED,
    entity_id   UNINDEXED,
    sub_key     UNINDEXED,
    title,
    plain_text,
    tokenize = 'unicode61 remove_diacritics 2'
);

CREATE INDEX IF NOT EXISTS idx_scenes_chapter_pos ON scenes(chapter_id, position);
CREATE INDEX IF NOT EXISTS idx_revisions_scene_no ON scene_revisions(scene_id, revision_no);
CREATE INDEX IF NOT EXISTS idx_entity_images_lookup ON entity_images(entity_type, entity_id, position);
