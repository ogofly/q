CREATE TABLE todos (
    id TEXT PRIMARY KEY,
    text TEXT NOT NULL,
    to_user TEXT NOT NULL REFERENCES users(id),
    created_by TEXT NOT NULL REFERENCES users(id),
    created_at INTEGER NOT NULL,
    due TEXT NOT NULL DEFAULT '',
    action TEXT NOT NULL DEFAULT '',
    target_object_id TEXT REFERENCES objects(id) ON DELETE SET NULL,
    done INTEGER NOT NULL DEFAULT 0,
    done_by TEXT REFERENCES users(id),
    done_at INTEGER
);

CREATE INDEX todos_to ON todos(to_user, done);
CREATE INDEX todos_created ON todos(created_by, done);

CREATE TABLE todo_objects (
    todo_id TEXT NOT NULL REFERENCES todos(id) ON DELETE CASCADE,
    object_id TEXT NOT NULL REFERENCES objects(id) ON DELETE CASCADE,
    PRIMARY KEY (todo_id, object_id)
);

CREATE INDEX todo_objects_object ON todo_objects(object_id);

CREATE TABLE watches (
    object_id TEXT NOT NULL REFERENCES objects(id) ON DELETE CASCADE,
    user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    created_at INTEGER NOT NULL,
    PRIMARY KEY (object_id, user_id)
);
