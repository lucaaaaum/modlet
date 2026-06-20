CREATE TABLE IF NOT EXISTS reports (
    id TEXT PRIMARY KEY,
    source_id TEXT NOT NULL,
    source_ref TEXT NOT NULL,
    category TEXT,
    severity INTEGER,
    payload TEXT NOT NULL,
    created_at TEXT NOT NULL,
    reviewed_at TEXT,
    resolved_at TEXT,
    status INTEGER
);
