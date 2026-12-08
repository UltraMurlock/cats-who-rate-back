CREATE TABLE comments (
    id              INTEGER         GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id         INTEGER         NOT NULL REFERENCES users (id),
    restaurant_id   INTEGER         NOT NULL REFERENCES restaurants (id),
    text            TEXT            NOT NULL,
    is_edited       BOOLEAN         NOT NULL DEFAULT false,
    created_at      TIMESTAMPTZ     NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ     NOT NULL DEFAULT now(),
    deleted_at      TIMESTAMPTZ
);

CREATE INDEX comments_restaurant_created_idx ON comments (restaurant_id, created_at DESC) WHERE deleted_at IS NULL;