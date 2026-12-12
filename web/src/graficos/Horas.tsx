import type { CSSProperties } from "react";

import type { Hora } from "../api";
import { numero } from "../formatar";

/** Cliques por hora do relógio, somando todos os dias. A barra mais alta, o pico, ganha a cor cheia. */
export function Horas({ horas }: { horas: Hora[] }) {
  const porHora = new Map(horas.map((h) => [h.hora, h.cliques]));
  const valores = Array.from({ length: 24 }, (_, h) => porHora.get(h) ?? 0);
  const maior = Math.max(...valores, 1);
  const pico = valores.indexOf(Math.max(...valores));

  return (
    <section className="cartao bloco bloco-grafico">
      <div>
        <h2>Horário de pico</h2>
        <p className="nota">
          Mais cliques das {pico}h às {(pico + 1) % 24}h (horário de Brasília)
        </p>
      </div>
      <div className="barras">
        <div className="horas" role="img" aria-label={`Cliques por hora do dia; o pico é das ${pico}h às ${(pico + 1) % 24}h`}>
          {valores.map((v, h) => (
            <span
              key={h}
              className={h === pico ? "pico" : undefined}
              style={{ "--altura": `${(v / maior) * 100}%` } as CSSProperties}
              title={`${h}h: ${numero(v)} ${v === 1 ? "clique" : "cliques"}`}
            />
          ))}
        </div>
        <div className="eixo-x" style={{ "--n": 24 } as CSSProperties} aria-hidden="true">
          {valores.map((_, h) => (
            <span key={h}>{h % 6 === 0 ? `${h}h` : ""}</span>
          ))}
        </div>
      </div>
    </section>
  );
}
