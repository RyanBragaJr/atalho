-- +goose Up
CREATE TABLE cliques (
    id      bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    link_id bigint      NOT NULL REFERENCES links (id) ON DELETE CASCADE,
    em      timestamptz NOT NULL
);
CREATE INDEX cliques_link_em ON cliques (link_id, em);

-- +goose Down
DROP TABLE cliques;
