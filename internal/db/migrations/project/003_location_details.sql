-- Fine-grained location attributes and hierarchical sub-locations
ALTER TABLE locations ADD COLUMN parent_id        INTEGER REFERENCES locations(id) ON DELETE SET NULL;
ALTER TABLE locations ADD COLUMN address          TEXT NOT NULL DEFAULT '';
ALTER TABLE locations ADD COLUMN postal_code      TEXT NOT NULL DEFAULT '';
ALTER TABLE locations ADD COLUMN phone            TEXT NOT NULL DEFAULT '';
ALTER TABLE locations ADD COLUMN coordinates      TEXT NOT NULL DEFAULT '';
ALTER TABLE locations ADD COLUMN what3words       TEXT NOT NULL DEFAULT '';
ALTER TABLE locations ADD COLUMN building_purpose TEXT NOT NULL DEFAULT '';
ALTER TABLE locations ADD COLUMN setting_type     TEXT NOT NULL DEFAULT '' CHECK (setting_type IN ('', 'interior', 'exterior', 'both'));

CREATE INDEX IF NOT EXISTS idx_locations_parent_id ON locations(parent_id, position);
