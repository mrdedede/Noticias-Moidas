CREATE TABLE articles (
    link        TEXT PRIMARY KEY,
    outlet      TEXT NOT NULL,
    title       TEXT NOT NULL,
    description TEXT,
    published   INTEGER,
    fetched_at  INTEGER NOT NULL
);