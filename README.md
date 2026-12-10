# atalho

Encurtador de URL com analytics, escrito em Go. Projeto de portfólio em construção: esta é a fase 1 de 4, que cria o link curto e faz o redirecionamento.

## Rodando

Precisa do Docker.

```powershell
docker compose up -d --build
```

O atalho fica em http://127.0.0.1:8092 e o PostgreSQL em 127.0.0.1:5442. Nenhuma porta abre para a rede.

## Usando

Criar um link:

```powershell
Invoke-RestMethod -Method Post -Uri http://127.0.0.1:8092/api/links -ContentType application/json -Body '{"url": "https://www.fiap.com.br"}'
```

A resposta traz o código e o link curto:

```json
{"codigo": "aB3xK9p", "link_curto": "http://127.0.0.1:8092/aB3xK9p", "url": "https://www.fiap.com.br"}
```

Abrir o `link_curto` no navegador leva ao destino.

## Como funciona

- Rotas com a biblioteca padrão do Go (`net/http`), sem framework.
- O código curto tem 7 caracteres sorteados com `crypto/rand`, então ninguém adivinha o próximo. Se o sorteio repetir um código, o banco recusa (`UNIQUE`) e o atalho sorteia outro.
- O redirecionamento usa 302, e não 301: o navegador guarda o 301 e os próximos cliques não chegariam ao servidor.
- A URL só é aceita com `http` ou `https`, sem usuário antes do `@` (truque de phishing) e sem apontar para a rede interna. O servidor nunca acessa o destino.
- A imagem Docker tem só o binário, sem shell, rodando como usuário comum.

## Testes

```powershell
go test ./...
```

Os testes do banco precisam de um Postgres de verdade, por exemplo o do compose:

```powershell
$env:ATALHO_BANCO_TESTE = "postgres://atalho:atalho@127.0.0.1:5442/atalho?sslmode=disable"; go test ./...
```

O CI também roda o detector de condição de corrida, 30 segundos de fuzzing na validação de URL e o govulncheck.

## Próximas fases

2. Desempenho: cache em memória e registro dos cliques em lote, sem atrasar o redirecionamento.
3. Analytics com privacidade: país, estado, aparelho e origem dos cliques, sem guardar o IP.
4. Interface web com o painel de estatísticas.

## Licença

Todos os direitos reservados. O código está aqui só para consulta, como portfólio: não pode ser usado, copiado, modificado nem distribuído sem autorização por escrito. Veja o [LICENSE](LICENSE).
