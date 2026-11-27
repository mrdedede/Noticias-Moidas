CREATE TABLE df_versions (
    version       INTEGER PRIMARY KEY,
    window_start  INTEGER NOT NULL,
    window_end    INTEGER NOT NULL,
    article_count INTEGER NOT NULL,
    cutoff_pct    REAL NOT NULL,
    computed_at   INTEGER NOT NULL
);

CREATE TABLE weak_tokens (
    version INTEGER NOT NULL REFERENCES df_versions(version),
    token   TEXT NOT NULL,
    PRIMARY KEY (version, token)
);
