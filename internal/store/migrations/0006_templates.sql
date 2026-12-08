CREATE TABLE templates (
    scope TEXT PRIMARY KEY,
    common TEXT NOT NULL DEFAULT '[]',
    recent TEXT NOT NULL DEFAULT '[]',
    updated_at INTEGER NOT NULL
);
