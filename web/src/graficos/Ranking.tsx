import type { CSSProperties } from "react";

import type { Contagem } from "../api";
import { numero } from "../formatar";

/** Os mais clicados, com uma barra proporcional ao primeiro. */
export function Ranking({ titulo, itens, nome }: { titulo: string; itens: Contagem[] | null; nome: (bruto: string) => string }) {
  const lista = itens ?? [];
  const maior = Math.max(...lista.map((i) => i.cliques), 1);
  return (
    <section className="cartao bloco">
      <h2>{titulo}</h2>
      {lista.length === 0 ? (
        <p className="nota">Ainda sem cliques.</p>
      ) : (
        <ol className="ranking">
          {lista.map((item) => (
            <li key={item.nome} style={{ "--parte": `${(item.cliques / maior) * 100}%` } as CSSProperties}>
              <span>{nome(item.nome)}</span>
              <b>{numero(item.cliques)}</b>
            </li>
          ))}
        </ol>
      )}
    </section>
  );
}
