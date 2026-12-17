/** Utilidades de desenho compartilhadas pelos gráficos de linha. */

export type Ponto = { x: number; y: number };

/**
 * Curva suave que passa por todos os pontos sem "inventar" picos ou vales entre eles
 * (interpolação monotônica de Fritsch-Carlson). Fica bonita e não engana quem lê.
 */
export function caminhoSuave(pontos: Ponto[]): string {
  if (pontos.length === 0) return "";
  if (pontos.length === 1) return `M${pontos[0].x},${pontos[0].y}`;

  const n = pontos.length;
  const inclinacoes: number[] = [];
  for (let i = 0; i < n - 1; i++) {
    inclinacoes.push((pontos[i + 1].y - pontos[i].y) / (pontos[i + 1].x - pontos[i].x));
  }
  const tangentes: number[] = [inclinacoes[0]];
  for (let i = 1; i < n - 1; i++) {
    const a = inclinacoes[i - 1];
    const b = inclinacoes[i];
    tangentes.push(a * b <= 0 ? 0 : (a + b) / 2);
  }
  tangentes.push(inclinacoes[n - 2]);
  // Limita as tangentes para a curva não passar do ponto
  for (let i = 0; i < n - 1; i++) {
    if (inclinacoes[i] === 0) {
      tangentes[i] = 0;
      tangentes[i + 1] = 0;
      continue;
    }
    const a = tangentes[i] / inclinacoes[i];
    const b = tangentes[i + 1] / inclinacoes[i];
    const soma = a * a + b * b;
    if (soma > 9) {
      const fator = 3 / Math.sqrt(soma);
      tangentes[i] = fator * a * inclinacoes[i];
      tangentes[i + 1] = fator * b * inclinacoes[i];
    }
  }

  let caminho = `M${pontos[0].x},${pontos[0].y}`;
  for (let i = 0; i < n - 1; i++) {
    const p0 = pontos[i];
    const p1 = pontos[i + 1];
    const dx = (p1.x - p0.x) / 3;
    caminho += ` C${p0.x + dx},${p0.y + tangentes[i] * dx} ${p1.x - dx},${p1.y - tangentes[i + 1] * dx} ${p1.x},${p1.y}`;
  }
  return caminho;
}

/**
 * Separa o último trecho da curva (hoje, que ainda não acabou) para desenhá-lo tracejado.
 * As tangentes vêm da curva inteira, então as duas partes se encontram sem quina.
 */
export function separarUltimoTrecho(caminho: string, penultimo: Ponto): [string, string] {
  const corte = caminho.lastIndexOf(" C");
  if (corte < 0) return [caminho, ""];
  return [caminho.slice(0, corte), `M${penultimo.x},${penultimo.y}${caminho.slice(corte)}`];
}

/** Escolhe um topo "redondo" para o eixo (6 mil em vez de 5.050) e as marcas até ele. */
export function escalaBonita(maximo: number, quantidade = 4) {
  if (maximo <= 0) return { topo: 1000, marcas: [0, 250, 500, 750, 1000] };
  const bruto = maximo / quantidade;
  const potencia = 10 ** Math.floor(Math.log10(bruto));
  const passo = [1, 2, 2.5, 5, 10].map((m) => m * potencia).find((p) => p >= bruto) ?? bruto;
  const topo = Math.ceil(maximo / passo) * passo;
  const marcas = Array.from({ length: Math.round(topo / passo) + 1 }, (_, i) => i * passo);
  return { topo, marcas };
}
