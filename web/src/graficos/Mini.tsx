import { caminhoSuave } from "./curvas";

/** Minilinha dos cartões de número: só a forma dos dias, sem eixo. Começa do zero, como o gráfico grande. */
export function Mini({ valores, cor }: { valores: number[]; cor: string }) {
  const maior = Math.max(...valores, 1);
  const linha = caminhoSuave(valores.map((v, i) => ({ x: (i / (valores.length - 1)) * 100, y: 30 - (v / maior) * 28 })));
  return (
    <svg className="mini" viewBox="0 0 100 30" preserveAspectRatio="none" aria-hidden="true">
      <path d={`${linha} L100,30 L0,30 Z`} fill={cor} opacity="0.12" />
      <path d={linha} fill="none" stroke={cor} strokeWidth="1.5" strokeLinejoin="round" vectorEffect="non-scaling-stroke" />
    </svg>
  );
}
