CREATE TABLE users (
    id              INTEGER     GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    login           TEXT        NOT NULL UNIQUE,
    display_name    TEXT        NOT NULL,
    password_hash   TEXT        NOT NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);
