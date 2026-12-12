import type { CSSProperties } from "react";

import type { Contagem } from "../api";
import { juntarPorNome, numero, porcento } from "../formatar";

type Props = {
  titulo: string;
  itens: Contagem[] | null;
  nome: (bruto: string) => string;
  /** Todos os cliques do link, para a porcentagem de cada item */
  total: number;
};

/** Os mais clicados, com uma barra proporcional ao primeiro e a fatia de cada um no total. */
export function Ranking({ titulo, itens, nome, total }: Props) {
  const lista = juntarPorNome(itens ?? [], nome);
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
              <span>{item.nome}</span>
              <b>{numero(item.cliques)}</b>
              <small>{porcento(item.cliques, total)}</small>
            </li>
          ))}
        </ol>
      )}
    </section>
  );
}
