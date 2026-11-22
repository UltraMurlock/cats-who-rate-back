CREATE TABLE users (
    id              INTEGER     PRIMARY KEY AUTOINCREMENT,
    login           TEXT        NOT NULL UNIQUE,
    display_name    TEXT        NOT NULL,
    password_hash   TEXT        NOT NULL,
    created_at      DATETIME    NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now'))
);