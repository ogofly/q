CREATE TABLE records (
    id TEXT PRIMARY KEY,
    title TEXT NOT NULL DEFAULT '',
    created_by TEXT NOT NULL REFERENCES users(id),
    created_at INTEGER NOT NULL,
    updated_by TEXT NOT NULL REFERENCES users(id),
    updated_at INTEGER NOT NULL
);

CREATE INDEX records_created ON records(created_at);

CREATE TABLE record_objects (
    record_id TEXT NOT NULL REFERENCES records(id) ON DELETE CASCADE,
    object_id TEXT NOT NULL REFERENCES objects(id) ON DELETE CASCADE,
    PRIMARY KEY (record_id, object_id)
);

CREATE INDEX record_objects_object ON record_objects(object_id);

CREATE TABLE record_kv (
    record_id TEXT NOT NULL REFERENCES records(id) ON DELETE CASCADE,
    pos INTEGER NOT NULL,
    k TEXT NOT NULL DEFAULT '',
    v TEXT NOT NULL DEFAULT '',
    color TEXT,
    PRIMARY KEY (record_id, pos)
);

CREATE TABLE photos (
    id TEXT PRIMARY KEY,
    record_id TEXT NOT NULL REFERENCES records(id) ON DELETE CASCADE,
    pos INTEGER NOT NULL,
    filename TEXT NOT NULL,
    mime TEXT NOT NULL,
    size INTEGER NOT NULL,
    sha256 TEXT NOT NULL,
    created_at INTEGER NOT NULL
);

CREATE INDEX photos_record ON photos(record_id, pos);

CREATE TABLE submissions (
    idempotency_key TEXT PRIMARY KEY,
    record_id TEXT NOT NULL REFERENCES records(id) ON DELETE CASCADE,
    created_at INTEGER NOT NULL
);
