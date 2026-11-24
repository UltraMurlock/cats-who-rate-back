CREATE TABLE categories (
    id              INTEGER         GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name            TEXT            NOT NULL,
    created_at      TIMESTAMPTZ     NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ     NOT NULL DEFAULT now(),
    deleted_at      TIMESTAMPTZ
);

CREATE UNIQUE INDEX categories_name_active_idx ON categories (name) WHERE deleted_at IS NULL;

CREATE TABLE restaurants (
    id              INTEGER         GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    category_id     INTEGER         NOT NULL REFERENCES categories (id),
    name            TEXT            NOT NULL,
    address         TEXT            NOT NULL,
    created_at      TIMESTAMPTZ     NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ     NOT NULL DEFAULT now(),
    deleted_at      TIMESTAMPTZ     
);

CREATE INDEX restaurants_category_id_idx ON restaurants (category_id);

CREATE TABLE visits (
    id              INTEGER         GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    restaurant_id   INTEGER         NOT NULL REFERENCES restaurants (id),
    date            TIMESTAMPTZ     NOT NULL,
    created_at      TIMESTAMPTZ     NOT NULL DEFAULT now(),
    deleted_at      TIMESTAMPTZ     
);

CREATE INDEX visits_restaurant_id_idx ON visits (restaurant_id);

CREATE TABLE ratings (
    id              INTEGER         GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id         INTEGER         NOT NULL REFERENCES users (id),
    restaurant_id   INTEGER         NOT NULL REFERENCES restaurants (id),
    score           SMALLINT        NOT NULL CHECK (score BETWEEN 1 AND 10),
    created_at      TIMESTAMPTZ     NOT NULL DEFAULT now(),
    deleted_at      TIMESTAMPTZ       
);

CREATE INDEX ratings_user_id_idx ON ratings (user_id);
CREATE INDEX ratings_restaurant_id_idx ON ratings (restaurant_id);
