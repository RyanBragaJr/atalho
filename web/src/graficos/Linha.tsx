// Adaptado do gráfico de fluxo do IMoney: cliques e visitantes por dia, um eixo só.
import { useState, type CSSProperties } from "react";

import type { Dia } from "../api";
import { diaCurto, numero } from "../formatar";
import { caminhoSuave, escalaBonita, separarUltimoTrecho } from "./curvas";

const LARGURA = 600;
const ALTURA = 200;

const SERIES = [
  { chave: "cliques", nome: "Cliques", cor: "var(--serie-1)" },
  { chave: "visitantes", nome: "Visitantes", cor: "var(--serie-2)" },
] as const;

/** `pico` é o índice do dia com mais cliques, marcado com um anel. */
export function Linha({ dias, pico }: { dias: Dia[]; pico?: number }) {
  const [ativo, setAtivo] = useState<number | null>(null);
  const n = dias.length;
  // No mínimo 4: com 1 clique, o eixo seria 0; 0,25; 0,5... e clique não vem em pedaços
  const { topo: topoFinal, marcas: marcasFinais } = escalaBonita(Math.max(...dias.map((d) => d.cliques), 4));
  const xDe = (i: number) => ((i + 0.5) / n) * LARGURA;
  const yDe = (valor: number) => ALTURA - (valor / topoFinal) * ALTURA;
  const diaAtivo = ativo !== null ? dias[ativo] : null;
  const total = dias.reduce((soma, d) => soma + d.cliques, 0);
  // Uns 4 ou 5 rótulos em qualquer período, contados de hoje para trás e, a partir de 30 dias, em semanas cheias
  const passo = n <= 7 ? 2 : 7 * Math.ceil(n / 35);

  return (
    <div className="fluxo" style={{ "--n": n } as CSSProperties}>
      <div className="eixo-y" aria-hidden="true">
        <span className="medida">{numero(topoFinal)}</span>
        {marcasFinais.map((marca) => (
          <span key={marca} style={{ "--pos": `${(marca / topoFinal) * 100}%` } as CSSProperties}>
            {numero(marca)}
          </span>
        ))}
      </div>

      <div className="plot" role="img" aria-label={`${numero(total)} cliques nos últimos ${n} dias`} onPointerLeave={() => setAtivo(null)}>
        {marcasFinais.slice(1).map((marca) => (
          <span key={marca} className="linha-grade" style={{ "--pos": `${(marca / topoFinal) * 100}%` } as CSSProperties} />
        ))}

        <svg className="desenho" viewBox={`0 0 ${LARGURA} ${ALTURA}`} preserveAspectRatio="none" aria-hidden="true">
          {SERIES.map((serie) => {
            const pontos = dias.map((d, i) => ({ x: xDe(i), y: yDe(d[serie.chave]) }));
            const linha = caminhoSuave(pontos);
            // Hoje ainda não acabou: o último trecho vai tracejado, para a descida do fim não parecer queda de verdade
            const [ateOntem, hoje] = separarUltimoTrecho(linha, pontos[n - 2] ?? pontos[0]);
            const traco = {
              fill: "none",
              stroke: serie.cor,
              strokeWidth: 2,
              strokeLinecap: "round",
              strokeLinejoin: "round",
              vectorEffect: "non-scaling-stroke",
            } as const;
            return (
              <g key={serie.chave}>
                <path d={`${linha} L${xDe(n - 1)},${ALTURA} L${xDe(0)},${ALTURA} Z`} fill={serie.cor} opacity="0.1" />
                <path d={ateOntem} {...traco} />
                {hoje && <path d={hoje} {...traco} strokeDasharray="4 6" />}
              </g>
            );
          })}
        </svg>

        {pico !== undefined && (
          <span
            className="ponto-ativo ponto-pico"
            style={{ "--x": `${((pico + 0.5) / n) * 100}%`, "--y": `${(dias[pico].cliques / topoFinal) * 100}%`, "--cor": "var(--serie-1)" } as CSSProperties}
          />
        )}

        {diaAtivo && ativo !== null && (
          <>
            <span className="mira" style={{ "--x": `${((ativo + 0.5) / n) * 100}%` } as CSSProperties} />
            {SERIES.map((serie) => (
              <span
                key={serie.chave}
                className="ponto-ativo"
                style={{ "--x": `${((ativo + 0.5) / n) * 100}%`, "--y": `${(diaAtivo[serie.chave] / topoFinal) * 100}%`, "--cor": serie.cor } as CSSProperties}
              />
            ))}
            <div
              className="dica-grafico"
              style={(ativo < n / 2 ? { left: `calc(${((ativo + 1) / n) * 100}% + 4px)` } : { right: `calc(${((n - ativo) / n) * 100}% + 4px)` }) as CSSProperties}
            >
              <strong className="dica-titulo">
                {diaCurto(diaAtivo.dia)}
                {ativo === n - 1 && " · até agora"}
              </strong>
              {SERIES.map((serie) => (
                <span key={serie.chave} className="dica-linha">
                  <i style={{ background: serie.cor }} />
                  <b>{numero(diaAtivo[serie.chave])}</b>
                  <span>{serie.nome}</span>
                </span>
              ))}
            </div>
          </>
        )}

        {/* Faixas invisíveis: o dia inteiro é a área do mouse */}
        <div className="faixas" aria-hidden="true">
          {dias.map((d, i) => (
            <span key={d.dia} onPointerEnter={() => setAtivo(i)} />
          ))}
        </div>
      </div>

      <div className="eixo-x" aria-hidden="true">
        {dias.map((d, i) => (
          <span key={d.dia}>{(n - 1 - i) % passo === 0 ? diaCurto(d.dia) : ""}</span>
        ))}
      </div>
    </div>
  );
}
