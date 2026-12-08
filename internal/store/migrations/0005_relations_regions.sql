CREATE TABLE relations (
    a TEXT NOT NULL REFERENCES objects(id) ON DELETE CASCADE,
    b TEXT NOT NULL REFERENCES objects(id) ON DELETE CASCADE,
    created_at INTEGER NOT NULL,
    PRIMARY KEY (a, b),
    CHECK (a < b)
);

CREATE TABLE object_pins (
    object_id TEXT NOT NULL REFERENCES objects(id) ON DELETE CASCADE,
    pos INTEGER NOT NULL,
    k TEXT NOT NULL,
    v TEXT NOT NULL,
    source_record_id TEXT REFERENCES records(id) ON DELETE SET NULL,
    PRIMARY KEY (object_id, pos)
);

CREATE TABLE photo_regions (
    id TEXT PRIMARY KEY,
    photo_id TEXT NOT NULL REFERENCES photos(id) ON DELETE CASCADE,
    source TEXT NOT NULL CHECK (source IN ('barcode', 'ocr', 'manual')),
    x REAL NOT NULL,
    y REAL NOT NULL,
    w REAL NOT NULL,
    h REAL NOT NULL,
    code_type TEXT NOT NULL DEFAULT '',
    value TEXT NOT NULL DEFAULT '',
    confidence REAL,
    created_by TEXT NOT NULL REFERENCES users(id),
    created_at INTEGER NOT NULL
);

CREATE INDEX photo_regions_photo ON photo_regions(photo_id);
