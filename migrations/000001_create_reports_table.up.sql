CREATE TABLE IF NOT EXISTS reports (
    id TEXT PRIMARY KEY,
    source_id TEXT NOT NULL,
    source_ref TEXT NOT NULL,
    category TEXT,
    severity INTEGER,
    payload TEXT NOT NULL,
    created_at DATETIME NOT NULL,
    reviewed_at DATETIME,
    resolved_at DATETIME,
    status INTEGER
);
