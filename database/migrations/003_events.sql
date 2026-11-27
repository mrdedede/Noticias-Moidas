CREATE TABLE events (
    id         TEXT PRIMARY KEY,
    title      TEXT NOT NULL,
    first_seen INTEGER NOT NULL,
    last_seen  INTEGER NOT NULL
);
CREATE INDEX events_last_seen ON events(last_seen);

CREATE TABLE article_events (
    article_link    TEXT PRIMARY KEY REFERENCES articles(link),
    event_id        TEXT NOT NULL REFERENCES events(id),
    score           REAL NOT NULL,
    matcher_version INTEGER NOT NULL,
    cutoff_version  INTEGER NOT NULL REFERENCES df_versions(version)
);
CREATE INDEX article_events_event ON article_events(event_id);