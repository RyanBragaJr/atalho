# Product

<!-- impeccable:product-schema 1 -->

## Platform

web

## Users

- **Primeiro, quem avalia o portfólio do Ryan.** Recrutadores e professores abrem o repositório, leem o README, olham as capturas e às vezes rodam o projeto. Eles querem saber, em poucos minutos, se o autor sabe construir um back-end de verdade e terminar um produto.
- **Depois, quem usa de verdade.** O próprio Ryan e amigos encurtam links e acompanham de onde vêm os cliques: Instagram, WhatsApp, LinkedIn, por país, aparelho e horário.

## Product Purpose

O atalho é um encurtador de URL com analytics:
- cria o link curto e redireciona com cache;
- mostra de onde vêm os cliques sem guardar o IP de quem clicou.

Não há conta. Quem cria o link recebe um token, que fica no navegador e abre o painel. Sucesso é o projeto provar, sozinho, quatro coisas:
- back-end forte;
- privacidade levada a sério;
- produto caprichado;
- testes e qualidade.

## Positioning

- **Sem conta e sem senha:** o token de cada link é a única chave, e o banco guarda só o SHA-256 dele.
- **Privacidade por construção:**
  - o IP só passa pela memória;
  - país e estado saem de um arquivo local da DB-IP;
  - o visitante único é um hash com sal diário que nunca é gravado (técnica do Plausible);
  - os cliques com mais de 12 meses são apagados.
- **Um binário só:** Go com a interface React embutida (`go:embed`), sem nginx e sem Redis. O desempenho está medido e publicado no README.

## Operating Context

- Roda no computador pelo Docker Compose. O atalho fica em `127.0.0.1:8092` e nenhuma porta abre para a rede.
- O caminho de quem avalia: README → capturas em `docs/` → `docker compose up` → `cmd/demo` grava cliques fictícios para o painel ficar cheio.
- O caminho de quem usa: tela inicial (colar o link, escolher a validade) → Meus links → o painel de cada link.
- O `+` no fim do link curto mostra para onde ele leva. Também há API REST, com exemplos em PowerShell no README.

## Capabilities and Constraints

- **Telas:** Início, Meus links, Painel (`/painel/{codigo}`) e a prévia do destino (`/{codigo}+`).
- **Painel:**
  - cliques e visitantes por dia em 7, 30 ou 90 dias, com variação contra o período anterior;
  - aparelhos, horário de pico, origens, países, estados e navegadores;
  - CSV;
  - desativar o link.
- **CSP `default-src 'self'`:** nada de terceiros, nem fonte, nem script, nem imagem externa. O token mora no `localStorage`, e um script de fora seria o jeito mais fácil de roubá-lo.
- **Gráficos:** SVG feitos à mão, sem biblioteca de gráficos.
- **Língua:** interface só em português do Brasil.
- **Limite por IP:** por minuto, 10 links criados, 120 redirecionamentos e 60 consultas à API. Acima disso a resposta é 429 com `Retry-After`.
- **Validade:** 1, 7 ou 30 dias, ou nunca. Link expirado ou desativado responde 410.
- **Escolhas com custo, de propósito:**
  - até 1 s de cliques pode se perder se o processo morrer;
  - fila cheia descarta o clique, com aviso no log;
  - o CGNAT do 4G pode bater no limite por IP.
- **Em aberto:** nada decidido sobre publicar na internet. Hoje o atalho é só local.

## Brand Commitments

- O nome é **atalho**, em minúsculas.
- Voz: português direto, frases curtas, sem jargão de marketing. Diz o custo das escolhas com honestidade ("Duas escolhas têm custo, e foram de propósito").
- O crédito da DB-IP (CC BY 4.0) é obrigatório onde aparecem países e estados.

## Evidence on Hand

- **Capturas** em `docs/`: `painel.png`, `inicio.png`, `meus-links.png` e `previa.png`, com números fictícios gravados pelo `cmd/demo`.
- **Desempenho medido** (README): 188 mil redirecionamentos por segundo com cache, e gravação em lote com `COPY`.
- **Testes e CI:** testes Go com race detector, 30 s de fuzzing na validação de URL e govulncheck. A interface tem testes vitest.
- **O que não existe e não deve ser inventado:** usuários reais, depoimentos, métricas de uso em produção e um endereço público.

## Product Principles

1. **Provar com o produto, não com frases.** Cada afirmação do README tem código, teste ou medida por trás.
2. **Privacidade não se negocia por conveniência.** Nada de serviço de terceiros, de IP gravado ou de rastreio.
3. **Um arquivo, nenhuma dependência à toa.** A biblioteca padrão vem antes de framework, e SVG à mão vem antes de biblioteca de gráfico.
4. **Custos explícitos.** Toda troca que perde algo é escrita e justificada.
5. **Acabamento conta.** A interface é parte da prova: clara, rápida e acessível.

## Accessibility & Inclusion

Prática atual, a manter:
- contraste de pelo menos 4,5:1 no texto;
- tudo pelo teclado, incluindo as abas com setas, Home e End;
- `prefers-reduced-motion` desliga as animações;
- gráficos com dica e tabela/CSV como alternativa;
- cores dos gráficos conferidas para daltonismo.
