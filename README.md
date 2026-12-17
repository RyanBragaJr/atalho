# atalho

Encurtador de URL com analytics, escrito em Go, com a interface em React embutida no próprio binário. Cria o link curto, redireciona com cache e mostra de onde vêm os cliques sem guardar o IP de quem clicou. Não há conta: quem cria o link recebe um token, que fica no navegador e abre o painel.

![Painel de um link: cliques e visitantes por dia em 7, 30 ou 90 dias com a variação, aparelhos, cliques por origem, país, estado e navegador, e horário de pico](docs/painel.png)

<table>
  <tr>
    <td><img src="docs/inicio.png" alt="Tela inicial: o campo do link, a validade e o link curto criado"></td>
    <td><img src="docs/meus-links.png" alt="Meus links: os links criados neste navegador, com copiar, prévia e desativar"></td>
  </tr>
</table>

Os números das capturas são fictícios, gravados com o `cmd/demo`.

## Rodando

Precisa do Docker. Para saber o país e o estado de cada clique, baixe antes o banco gratuito da DB-IP (59 MB, sem cadastro), o que pede o Go instalado. Sem ele, o atalho funciona e os cliques ficam sem país.

```powershell
go run ./cmd/geoip
```

```powershell
docker compose up -d --build
```

O atalho fica em http://127.0.0.1:8092 e o PostgreSQL em 127.0.0.1:5442. Nenhuma porta abre para a rede.

## Usando

Pela interface, em http://127.0.0.1:8092: cole o link, escolha se ele expira (em 1, 7 ou 30 dias, ou nunca) e encurte. Os links criados ficam em "Meus links", só naquele navegador, com o painel de cada um. Pôr um `+` no fim do link curto (`/aB3xK9p+`) mostra para onde ele leva, sem ir até lá. Link expirado ou desativado responde 410.

A mesma coisa pela API. Criar um link (`validade_dias` é opcional: 0, 1, 7 ou 30):

```powershell
$link = Invoke-RestMethod -Method Post -Uri http://127.0.0.1:8092/api/links -ContentType application/json -Body '{"url": "https://www.fiap.com.br", "validade_dias": 7}'
```

A resposta traz o código, o link curto e o token de gestão:

```json
{"codigo": "aB3xK9p", "link_curto": "http://127.0.0.1:8092/aB3xK9p", "url": "https://www.fiap.com.br", "expira_em": "2026-12-18T19:00:00Z", "token": "7WZQ4XK2M5LDJ3PRB6NTYVH2CA"}
```

Abrir o `link_curto` no navegador leva ao destino. O token aparece só nessa resposta: é ele que abre as estatísticas do link, no lugar de uma conta com senha.

```powershell
Invoke-RestMethod -Uri "http://127.0.0.1:8092/api/links/$($link.codigo)/estatisticas" -Headers @{Authorization = "Bearer $($link.token)"}
```

Vêm os cliques, os visitantes únicos e os robôs, o total de cada dia e os rankings de países, estados, aparelhos, navegadores e origens.

Com o mesmo token, `POST /api/links/{codigo}/desativar` tira o link do ar. Já `GET /api/links/{codigo}` é público: mostra a validade, se o link está ativo e, só enquanto ele está no ar, o destino. É o que quem clicasse já descobriria.

Cada IP pode, por minuto, criar 10 links, abrir 120 links curtos e fazer 60 consultas à API. Quem passa disso recebe 429, com o cabeçalho `Retry-After` dizendo quantos segundos esperar.

No computador, todo clique chega de 127.0.0.1 ou da rede do Docker, que não têm país. Para ver as estatísticas cheias, este comando grava 3 mil cliques fictícios no link:

```powershell
$env:ATALHO_BANCO = "postgres://atalho:atalho@127.0.0.1:5442/atalho?sslmode=disable"; go run ./cmd/demo $link.codigo
```

## Como funciona

- Rotas com a biblioteca padrão do Go (`net/http`), sem framework.
- O código curto tem 7 caracteres sorteados com `crypto/rand`, então ninguém adivinha o próximo. Se o sorteio repetir um código, o banco recusa (`UNIQUE`) e o atalho sorteia outro.
- O redirecionamento usa 302, e não 301: o navegador guarda o 301 e os próximos cliques não chegariam ao servidor.
- A URL só é aceita com `http` ou `https`, sem usuário antes do `@` (truque de phishing) e sem apontar para a rede interna. O servidor nunca acessa o destino.
- Os links mais usados ficam num cache em memória (LRU) por 10 minutos. Código que não existe também fica, por 1 minuto e num cache separado: quem tenta adivinhar códigos não chega ao banco nem expulsa os links de verdade.
- Cada clique entra numa fila (um canal do Go) e o redirecionamento responde sem esperar o banco. Uma goroutine grava em lote, com `COPY`, a cada 500 cliques ou 1 segundo, o que vier primeiro.
- Ao desligar, o atalho termina os pedidos em andamento e grava o que sobrou na fila.
- A interface é React com TypeScript, compilada pelo Vite e embutida no binário com `go:embed`: um arquivo só, sem nginx. Os gráficos são SVG feitos à mão, sem biblioteca, e as rotas usam a History API do navegador.
- Desativar um link tira o código do cache na hora; senão ele seguiria redirecionando por até 10 minutos.
- O limite por IP é um balde de fichas (`golang.org/x/time/rate`): o balde começa cheio e as fichas voltam aos poucos, então uma rajada curta passa e um script sem parar é barrado. No IPv6, o limite vale para o bloco /64 inteiro, porque cada casa recebe um bloco e poderia trocar de endereço a cada pedido. Conferir custa uns 60 ns por pedido. Uma vez por minuto, o atalho esquece os IPs com o balde já cheio, para o mapa não crescer para sempre.
- As páginas saem com Content Security Policy `default-src 'self'`: o navegador só carrega o que vem do próprio atalho. Como o token fica no `localStorage`, um script de fora seria o jeito mais fácil de roubá-lo. Também não há fonte nem nada de terceiros.
- A imagem Docker é montada em três etapas (Node para a interface, Go para o binário) e no fim tem só o binário, sem shell, rodando como usuário comum.

Duas escolhas têm custo, e foram de propósito. Se o processo morrer de repente, perde-se até 1 segundo de cliques. E se a fila de 10 mil encher, o clique é descartado e avisado no log, em vez de segurar quem clicou.

O limite por IP também tem custo. No 4G, muita gente sai pelo mesmo IPv4 da operadora (CGNAT), então um link que viraliza num grupo pode passar dos 120 cliques por minuto vindos de um IP só.

Não há Redis porque há um servidor só: o cache no próprio processo evita uma ida à rede. Com várias instâncias, ele passaria a valer a pena.

## Privacidade

O atalho conta visitas sem saber quem as fez.

- O IP e o User-Agent completos ficam só na memória: por até 1 segundo na fila de cliques e, no caso do IP, também no limite por IP, até a faxina seguinte depois que o balde dele enche de novo. Não vão para o banco nem para o log.
- País e estado saem de um arquivo da DB-IP no próprio servidor: o IP de quem clicou não é enviado a nenhum serviço.
- Do User-Agent ficam o tipo de aparelho e a família do navegador. Do Referer fica só o domínio (`l.instagram.com`), sem o caminho e os parâmetros, que podem ter dados da pessoa.
- O visitante único é um SHA-256 de um sal sorteado, do IP, do User-Agent e do link. O sal troca à meia-noite e nunca é gravado. Sem ele, nem quem tiver o banco consegue testar os 4 bilhões de IPv4 até achar o de alguém, nem ligar as visitas de dias diferentes. É a técnica do Plausible.
- Todo dia, os cliques com mais de 12 meses são apagados. Os de um link também somem quando ele é apagado.
- Robôs que se anunciam, como o Google, o curl e os que montam a prévia do link no WhatsApp, no Telegram e no LinkedIn, são contados à parte.
- As estatísticas só abrem com o token do link. O banco guarda só o SHA-256 dele, e a comparação leva o mesmo tempo acerte ou erre.
- O token fica no navegador de quem criou o link, e o painel não manda o endereço da página para outros sites (`Referrer-Policy: no-referrer`).

O que fica de fora, de propósito:
- Reiniciar o atalho sorteia outro sal, e quem voltar no mesmo dia conta como visitante novo.
- O IP é o da conexão. Atrás de um proxy, seria preciso ler o `X-Forwarded-For`, e só o escrito pelo proxy confiável; senão todo mundo cairia no mesmo balde do limite.
- Um robô que finge ser navegador passa como gente.

## Desempenho

Teste de carga com o [hey](https://github.com/rakyll/hey), 50 conexões, com o servidor e o teste na mesma máquina (Ryzen 9 7900X, PostgreSQL no Docker). Foi medido antes do limite por IP, que barraria o teste no pedido 121:

| | Fase 1: sem cache, sem contar cliques | Fase 3: com cache, contando e anonimizando |
|---|---|---|
| Redirecionamentos por segundo | 22 mil | 188 mil |
| Metade responde em até | 2,2 ms | 0,2 ms |
| 99% respondem em até | 4,2 ms | 1,3 ms |

- Dentro do servidor, sem a rede, um redirecionamento caiu de 486 µs para 2,3 µs.
- Anonimizar um clique, com país, estado, aparelho e visitante, custa 1,3 µs, e roda na fila, fora do redirecionamento.
- Gravar em lotes de 500 custa 17 µs por clique; um por vez custava 1.325 µs.
- A fila grava uns 45 mil cliques por segundo. A 30 mil por segundo, todos foram gravados; a 50 mil, 91%. O resto foi descartado e avisado no log, sem atrasar ninguém.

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

O teste de geolocalização usa o arquivo de `go run ./cmd/geoip` e é pulado sem ele. O CI também roda o detector de condição de corrida, 30 segundos de fuzzing na validação de URL e o govulncheck.

A interface tem os próprios testes (Vitest), na pasta `web`:

```powershell
npm ci; npm test
```

Para mexer nela com recarga automática, rode `npm run dev` na pasta `web` com o compose ligado: o Vite repassa a `/api` para o atalho em 127.0.0.1:8092.

## Créditos

[IP Geolocation by DB-IP](https://db-ip.com). Os dados de geolocalização são da DB-IP, sob a licença [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/), e não fazem parte do código deste repositório.

## Licença

Todos os direitos reservados. O código está aqui só para consulta, como portfólio: não pode ser usado, copiado, modificado nem distribuído sem autorização por escrito. Veja o [LICENSE](LICENSE).
