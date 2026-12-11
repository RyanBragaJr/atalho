-- +goose Up
-- expira_em vazio quer dizer que o link não expira. Link desativado responde 410 e para de contar cliques.
ALTER TABLE links
    ADD COLUMN expira_em  timestamptz,
    ADD COLUMN desativado boolean NOT NULL DEFAULT false;

-- +goose Down
ALTER TABLE links
    DROP COLUMN expira_em,
    DROP COLUMN desativado;
