import type { ReactNode } from "react";

export type FatiaRosca = { chave: string; valor: number; cor: string; nome: string };

type Props = {
  fatias: FatiaRosca[];
  /** Índice da fatia em destaque (mouse ou foco na legenda), ou null */
  ativa: number | null;
  aoAtivar: (indice: number | null) => void;
  /** O que aparece no meio da rosca */
  centro: ReactNode;
  rotulo: string;
};

const RAIO = 48;
const ESPESSURA = 13;
const CIRCUNFERENCIA = 2 * Math.PI * RAIO;
// 1 unidade do desenho = 2px no tamanho final: o vão de 2px entre as fatias
const VAO = 1;

/** Rosca de fatias com um vão entre elas. Começa no topo e anda no sentido do relógio. */
export function Rosca({ fatias, ativa, aoAtivar, centro, rotulo }: Props) {
  const total = fatias.reduce((soma, f) => soma + f.valor, 0);
  const comprimentos = fatias.map((f) => (total > 0 ? (f.valor / total) * CIRCUNFERENCIA : 0));
  const inicios = comprimentos.map((_, i) => comprimentos.slice(0, i).reduce((s, c) => s + c, 0));

  return (
    <div className="rosca" onPointerLeave={() => aoAtivar(null)}>
      <svg viewBox="0 0 120 120" role="img" aria-label={rotulo}>
        <circle cx="60" cy="60" r={RAIO} className="rosca-trilho" strokeWidth={ESPESSURA} fill="none" />
        {total > 0 &&
          fatias.map((fatia, indice) => {
            const visivel = Math.max(comprimentos[indice] - (fatias.length > 1 ? VAO : 0), 0.5);
            const inicio = inicios[indice];
            return (
              <circle
                key={fatia.chave}
                cx="60"
                cy="60"
                r={RAIO}
                fill="none"
                stroke={fatia.cor}
                strokeWidth={ativa === indice ? ESPESSURA + 3 : ESPESSURA}
                strokeDasharray={`${visivel} ${CIRCUNFERENCIA - visivel}`}
                strokeDashoffset={-inicio}
                transform="rotate(-90 60 60)"
                className={`rosca-fatia ${ativa !== null && ativa !== indice ? "apagada" : ""}`}
                onPointerEnter={() => aoAtivar(indice)}
              />
            );
          })}
      </svg>
      <div className="rosca-centro">{centro}</div>
    </div>
  );
}
