# atalho

Encurtador de URL com analytics, escrito em Go. Projeto de portfólio em construção: esta é a fase 3 de 4. Ele já cria o link curto, redireciona com cache e mostra as estatísticas de cada link sem guardar o IP de quem clicou.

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

Criar um link:

```powershell
$link = Invoke-RestMethod -Method Post -Uri http://127.0.0.1:8092/api/links -ContentType application/json -Body '{"url": "https://www.fiap.com.br"}'
```

A resposta traz o código, o link curto e o token de gestão:

```json
{"codigo": "aB3xK9p", "link_curto": "http://127.0.0.1:8092/aB3xK9p", "url": "https://www.fiap.com.br", "token": "7WZQ4XK2M5LDJ3PRB6NTYVH2CA"}
```

Abrir o `link_curto` no navegador leva ao destino. O token aparece só nessa resposta: é ele que abre as estatísticas do link, no lugar de uma conta com senha.

```powershell
Invoke-RestMethod -Uri "http://127.0.0.1:8092/api/links/$($link.codigo)/estatisticas" -Headers @{Authorization = "Bearer $($link.token)"}
```

Vêm os cliques, os visitantes únicos e os robôs, o total de cada dia e os rankings de países, estados, aparelhos, navegadores e origens.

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
- A imagem Docker tem só o binário, sem shell, rodando como usuário comum.

Duas escolhas têm custo, e foram de propósito. Se o processo morrer de repente, perde-se até 1 segundo de cliques. E se a fila de 10 mil encher, o clique é descartado e avisado no log, em vez de segurar quem clicou.

Não há Redis porque há um servidor só: o cache no próprio processo evita uma ida à rede. Com várias instâncias, ele passaria a valer a pena.

## Privacidade

O atalho conta visitas sem saber quem as fez.

- O IP e o User-Agent completos ficam só na memória, por até 1 segundo na fila. Não vão para o banco nem para o log.
- País e estado saem de um arquivo da DB-IP no próprio servidor: o IP de quem clicou não é enviado a nenhum serviço.
- Do User-Agent ficam o tipo de aparelho e a família do navegador. Do Referer fica só o domínio (`l.instagram.com`), sem o caminho e os parâmetros, que podem ter dados da pessoa.
- O visitante único é um SHA-256 de um sal sorteado, do IP, do User-Agent e do link. O sal troca à meia-noite e nunca é gravado. Sem ele, nem quem tiver o banco consegue testar os 4 bilhões de IPv4 até achar o de alguém, nem ligar as visitas de dias diferentes. É a técnica do Plausible.
- Todo dia, os cliques com mais de 12 meses são apagados. Os de um link também somem quando ele é apagado.
- Robôs que se anunciam, como o Google, o curl e os que montam a prévia do link no WhatsApp, no Telegram e no LinkedIn, são contados à parte.
- As estatísticas só abrem com o token do link. O banco guarda só o SHA-256 dele, e a comparação leva o mesmo tempo acerte ou erre.

O que fica de fora, de propósito:
- Reiniciar o atalho sorteia outro sal, e quem voltar no mesmo dia conta como visitante novo.
- O IP é o da conexão. Atrás de um proxy, seria preciso ler o `X-Forwarded-For`, e só o escrito pelo proxy confiável.
- Um robô que finge ser navegador passa como gente.

## Desempenho

Teste de carga com o [hey](https://github.com/rakyll/hey), 50 conexões, com o servidor e o teste na mesma máquina (Ryzen 9 7900X, PostgreSQL no Docker):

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

## Próxima fase

4. Interface web: criar links, "Meus links" e o painel de estatísticas.

## Créditos

[IP Geolocation by DB-IP](https://db-ip.com). Os dados de geolocalização são da DB-IP, sob a licença [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/), e não fazem parte do código deste repositório.

## Licença

Todos os direitos reservados. O código está aqui só para consulta, como portfólio: não pode ser usado, copiado, modificado nem distribuído sem autorização por escrito. Veja o [LICENSE](LICENSE).
