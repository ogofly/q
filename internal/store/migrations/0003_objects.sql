CREATE TABLE categories (
    name TEXT PRIMARY KEY,
    kind TEXT NOT NULL DEFAULT '',
    default_fields TEXT NOT NULL DEFAULT '[]',
    record_types TEXT NOT NULL DEFAULT '[]',
    common INTEGER NOT NULL DEFAULT 0,
    last_used_at INTEGER NOT NULL DEFAULT 0,
    created_at INTEGER NOT NULL
);

CREATE TABLE objects (
    id TEXT PRIMARY KEY,
    kind TEXT NOT NULL CHECK (kind IN ('item', 'case', 'unknown')),
    category TEXT NOT NULL DEFAULT '',
    name TEXT NOT NULL DEFAULT '',
    tag_id TEXT UNIQUE,
    closed INTEGER NOT NULL DEFAULT 0,
    created_by TEXT NOT NULL REFERENCES users(id),
    created_at INTEGER NOT NULL,
    updated_by TEXT NOT NULL REFERENCES users(id),
    updated_at INTEGER NOT NULL
);

CREATE INDEX objects_kind ON objects(kind);
CREATE INDEX objects_category ON objects(category, updated_at);
CREATE INDEX objects_updated ON objects(updated_at);

CREATE TABLE object_kv (
    object_id TEXT NOT NULL REFERENCES objects(id) ON DELETE CASCADE,
    pos INTEGER NOT NULL,
    k TEXT NOT NULL DEFAULT '',
    v TEXT NOT NULL DEFAULT '',
    color TEXT,
    source_record_id TEXT,
    PRIMARY KEY (object_id, pos)
);
