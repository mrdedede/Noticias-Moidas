CREATE TABLE articles (
    link        TEXT PRIMARY KEY,
    outlet      TEXT NOT NULL,
    title       TEXT NOT NULL,
    description TEXT,
    published   INTEGER,
    content_hash TEXT,
    date_source TEXT NOT NULL DEFAULT 'feed',
    fetched_at  INTEGER NOT NULL
);
