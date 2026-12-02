CREATE TABLE IF NOT EXISTS experiments (
    id TEXT PRIMARY KEY NOT NULL,
    created_at TEXT NOT NULL,
    model_version TEXT NOT NULL,
    scenario TEXT NOT NULL,
    steps INTEGER NOT NULL,
    epsilon REAL NOT NULL,
    seed INTEGER NOT NULL,
    result_json TEXT NOT NULL
);
