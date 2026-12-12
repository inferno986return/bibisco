-- OCEAN (Big Five) Personality Profile for main characters
CREATE TABLE IF NOT EXISTS character_ocean_profiles (
    character_id            INTEGER PRIMARY KEY REFERENCES main_characters(id) ON DELETE CASCADE,
    openness                INTEGER NOT NULL DEFAULT 50 CHECK (openness BETWEEN 0 AND 100),
    conscientiousness       INTEGER NOT NULL DEFAULT 50 CHECK (conscientiousness BETWEEN 0 AND 100),
    extraversion            INTEGER NOT NULL DEFAULT 50 CHECK (extraversion BETWEEN 0 AND 100),
    agreeableness           INTEGER NOT NULL DEFAULT 50 CHECK (agreeableness BETWEEN 0 AND 100),
    neuroticism             INTEGER NOT NULL DEFAULT 50 CHECK (neuroticism BETWEEN 0 AND 100),
    openness_note           TEXT NOT NULL DEFAULT '',
    conscientiousness_note  TEXT NOT NULL DEFAULT '',
    extraversion_note       TEXT NOT NULL DEFAULT '',
    agreeableness_note      TEXT NOT NULL DEFAULT '',
    neuroticism_note        TEXT NOT NULL DEFAULT '',
    updated_at              TEXT NOT NULL DEFAULT ''
) STRICT;
