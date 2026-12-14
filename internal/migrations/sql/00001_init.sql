-- +goose Up
-- Instance metadata: a single row identifying this yoneda installation.
-- Memory tables arrive in later migrations.
CREATE TABLE yoneda.instance (
    id          smallint    PRIMARY KEY DEFAULT 1 CHECK (id = 1),
    created_at  timestamptz NOT NULL DEFAULT now()
);
INSERT INTO yoneda.instance DEFAULT VALUES;

-- +goose Down
DROP TABLE yoneda.instance;
