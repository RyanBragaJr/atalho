-- +goose Up
-- SHA-256 do token de gestão. Os links das fases 1 e 2 ficam sem: as estatísticas deles não abrem para ninguém.
ALTER TABLE links ADD COLUMN token_hash bytea;

-- Nada aqui identifica quem clicou: o IP e o User-Agent completos nunca chegam ao banco.
-- pais é o código ISO (BR), origem é só o domínio de onde a pessoa veio,
-- e visitante é um resumo que muda todo dia (vazio nos cliques gravados antes desta migração).
ALTER TABLE cliques
    ADD COLUMN pais        text    NOT NULL DEFAULT '',
    ADD COLUMN estado      text    NOT NULL DEFAULT '',
    ADD COLUMN dispositivo text    NOT NULL DEFAULT '',
    ADD COLUMN navegador   text    NOT NULL DEFAULT '',
    ADD COLUMN origem      text    NOT NULL DEFAULT '',
    ADD COLUMN bot         boolean NOT NULL DEFAULT false,
    ADD COLUMN visitante   bigint;

-- +goose Down
ALTER TABLE cliques
    DROP COLUMN pais,
    DROP COLUMN estado,
    DROP COLUMN dispositivo,
    DROP COLUMN navegador,
    DROP COLUMN origem,
    DROP COLUMN bot,
    DROP COLUMN visitante;
ALTER TABLE links DROP COLUMN token_hash;
