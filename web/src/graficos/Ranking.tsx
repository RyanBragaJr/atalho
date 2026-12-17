import { useId, useRef, useState, type CSSProperties, type KeyboardEvent } from "react";

import type { Contagem } from "../api";
import { juntarPorNome, numero, porcento } from "../formatar";

export type Aba = {
  titulo: string;
  itens: Contagem[] | null;
  nome: (bruto: string) => string;
};

type Props = {
  abas: Aba[];
  /** Todos os cliques do link, para a porcentagem de cada item */
  total: number;
};

// Setas, Home e End trocam de aba, como pede o padrão de abas do WAI-ARIA
const TECLAS: Record<string, (atual: number, quantas: number) => number> = {
  ArrowRight: (atual, quantas) => (atual + 1) % quantas,
  ArrowLeft: (atual, quantas) => (atual - 1 + quantas) % quantas,
  Home: () => 0,
  End: (_, quantas) => quantas - 1,
};

/** Os mais clicados por origem, país, estado e navegador, um de cada vez, num cartão só. */
export function Rankings({ abas, total }: Props) {
  const [ativa, setAtiva] = useState(0);
  const botoes = useRef<(HTMLButtonElement | null)[]>([]);
  const id = useId();

  const teclar = (evento: KeyboardEvent, atual: number) => {
    const ir = TECLAS[evento.key];
    if (!ir) return;
    evento.preventDefault();
    const proxima = ir(atual, abas.length);
    setAtiva(proxima);
    botoes.current[proxima]?.focus();
  };

  return (
    <section className="cartao bloco rankings">
      {/* Lido como "Cliques por, Origem": o título continua no nome da aba */}
      <div className="rankings-topo">
        <h2 id={`${id}-titulo`}>Cliques por</h2>
        <div className="abas" role="tablist" aria-labelledby={`${id}-titulo`}>
          {abas.map((aba, i) => (
            <button
              key={aba.titulo}
              ref={(botao) => {
                botoes.current[i] = botao;
              }}
              type="button"
              role="tab"
              id={`${id}-aba-${i}`}
              aria-controls={`${id}-painel-${i}`}
              aria-selected={i === ativa}
              tabIndex={i === ativa ? 0 : -1}
              onClick={() => setAtiva(i)}
              onKeyDown={(evento) => teclar(evento, i)}
            >
              {aba.titulo}
            </button>
          ))}
        </div>
      </div>

      {/* Todos os painéis ocupam a mesma célula: o cartão fica da altura do maior e não pula ao trocar de aba */}
      <div className="paineis-abas">
        {abas.map((aba, i) => (
          <div
            key={aba.titulo}
            role="tabpanel"
            id={`${id}-painel-${i}`}
            aria-labelledby={`${id}-aba-${i}`}
            className={i === ativa ? "ativo" : undefined}
            tabIndex={i === ativa ? 0 : -1}
            inert={i !== ativa}
          >
            <Lista itens={aba.itens} nome={aba.nome} total={total} />
          </div>
        ))}
      </div>
    </section>
  );
}

/** A barra de cada linha é proporcional ao primeiro colocado; a porcentagem é sobre todos os cliques. */
function Lista({ itens, nome, total }: Omit<Aba, "titulo"> & { total: number }) {
  const lista = juntarPorNome(itens ?? [], nome);
  const maior = Math.max(...lista.map((i) => i.cliques), 1);
  if (lista.length === 0) return <p className="nota">Ainda sem cliques.</p>;
  return (
    <ol className="ranking">
      {lista.map((item) => (
        <li key={item.nome} style={{ "--parte": `${(item.cliques / maior) * 100}%` } as CSSProperties}>
          <span>{item.nome}</span>
          <b>{numero(item.cliques)}</b>
          <small>{porcento(item.cliques, total)}</small>
          <i className="ranking-barra" aria-hidden="true" />
        </li>
      ))}
    </ol>
  );
}
