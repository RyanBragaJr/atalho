# atalho

Encurtador de URL com analytics, escrito em Go. Projeto de portfólio em construção: esta é a fase 2 de 4. Ele já cria o link curto, redireciona com cache e registra os cliques.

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
- Os links mais usados ficam num cache em memória (LRU) por 10 minutos. Código que não existe também fica, por 1 minuto e num cache separado: quem tenta adivinhar códigos não chega ao banco nem expulsa os links de verdade.
- Cada clique entra numa fila (um canal do Go) e o redirecionamento responde sem esperar o banco. Uma goroutine grava em lote, com `COPY`, a cada 500 cliques ou 1 segundo, o que vier primeiro.
- Ao desligar, o atalho termina os pedidos em andamento e grava o que sobrou na fila.
- A imagem Docker tem só o binário, sem shell, rodando como usuário comum.

Duas escolhas têm custo, e foram de propósito. Se o processo morrer de repente, perde-se até 1 segundo de cliques. E se a fila de 10 mil encher, o clique é descartado e avisado no log, em vez de segurar quem clicou.

Não há Redis porque há um servidor só: o cache no próprio processo evita uma ida à rede. Com várias instâncias, ele passaria a valer a pena.

## Desempenho

Teste de carga com o [hey](https://github.com/rakyll/hey), 50 conexões, com o servidor e o teste na mesma máquina (Ryzen 9 7900X, PostgreSQL no Docker):

| | Sem cache e sem contar cliques (fase 1) | Com cache e contando cliques |
|---|---|---|
| Redirecionamentos por segundo | 22 mil | 160 mil |
| Metade responde em até | 2,2 ms | 0,2 ms |
| 99% respondem em até | 4,2 ms | 1,6 ms |

- Dentro do servidor, sem a rede, um redirecionamento caiu de 486 µs para 2,5 µs.
- A 30 mil cliques por segundo, todos foram gravados. No limite de 160 mil, o banco não acompanha e a fila descarta parte dos cliques.
- Gravar um clique por vez custa 1.325 µs; em lotes de 500, 16 µs por clique.

## Testes

```powershell
go test ./...
```

Os testes do banco precisam de um Postgres de verdade, por exemplo o do compose:

```powershell
$env:ATALHO_BANCO_TESTE = "postgres://atalho:atalho@127.0.0.1:5442/atalho?sslmode=disable"; go test ./...
```

Com a mesma variável definida, os benchmarks da seção de desempenho rodam assim:

```powershell
go test -run '^$' -bench . ./internal/links
```

O CI também roda o detector de condição de corrida, 30 segundos de fuzzing na validação de URL e o govulncheck.

## Próximas fases

3. Analytics com privacidade: país, estado, aparelho e origem dos cliques, sem guardar o IP.
4. Interface web com o painel de estatísticas.

## Licença

Todos os direitos reservados. O código está aqui só para consulta, como portfólio: não pode ser usado, copiado, modificado nem distribuído sem autorização por escrito. Veja o [LICENSE](LICENSE).
