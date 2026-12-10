-- +goose Up
CREATE TABLE links (
    id          bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    codigo      text        NOT NULL UNIQUE,
    url_destino text        NOT NULL,
    criado_em   timestamptz NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE links;
