import { describe, expect, it } from "vitest";

import { caminhoSuave, separarUltimoTrecho } from "./graficos/curvas";
import { esquecerLink, guardarLink, lerLinks, marcarDesativado, restaurarLink, type MeuLink } from "./meusLinks";
import {
  csvDosDias,
  hojeEmSaoPaulo,
  juntarPorNome,
  nomeDaOrigem,
  nomeDoPais,
  porcento,
  preencherDias,
  situacao,
  variacao,
} from "./formatar";

function armazemFalso() {
  const dados = new Map<string, string>();
  return { getItem: (k: string) => dados.get(k) ?? null, setItem: (k: string, v: string) => void dados.set(k, v) };
}

const link = (codigo: string): MeuLink => ({
  codigo,
  link_curto: `http://atalho.test/${codigo}`,
  url: "https://exemplo.com",
  expira_em: null,
  token: "segredo",
  criado_em: "2026-12-11T12:00:00Z",
});

describe("meus links", () => {
  it("guarda o mais novo no topo, sem repetir", () => {
    const armazem = armazemFalso();
    guardarLink(link("A"), armazem);
    guardarLink(link("B"), armazem);
    guardarLink(link("A"), armazem);
    expect(lerLinks(armazem).map((l) => l.codigo)).toEqual(["A", "B"]);
  });

  it("esquece e desfaz no mesmo lugar", () => {
    const armazem = armazemFalso();
    ["C", "B", "A"].forEach((c) => guardarLink(link(c), armazem));
    const { link: esquecido, posicao } = esquecerLink("B", armazem);
    expect(lerLinks(armazem).map((l) => l.codigo)).toEqual(["A", "C"]);
    restaurarLink(esquecido, posicao, armazem);
    expect(lerLinks(armazem).map((l) => l.codigo)).toEqual(["A", "B", "C"]);
  });

  it("marca como desativado", () => {
    const armazem = armazemFalso();
    guardarLink(link("A"), armazem);
    marcarDesativado("A", armazem);
    expect(lerLinks(armazem)[0].desativado).toBe(true);
  });

  it("aguenta lixo no localStorage", () => {
    const armazem = armazemFalso();
    armazem.setItem("atalho:links", "{quebrado");
    expect(lerLinks(armazem)).toEqual([]);
    armazem.setItem("atalho:links", '{"nao": "lista"}');
    expect(lerLinks(armazem)).toEqual([]);
  });
});

describe("dias do gráfico", () => {
  it("completa os dias sem clique com zero e termina hoje", () => {
    const dias = preencherDias([{ dia: "2026-12-10", cliques: 5, visitantes: 3 }], "2026-12-11", 3);
    expect(dias).toEqual([
      { dia: "2026-12-09", cliques: 0, visitantes: 0 },
      { dia: "2026-12-10", cliques: 5, visitantes: 3 },
      { dia: "2026-12-11", cliques: 0, visitantes: 0 },
    ]);
  });

  it("atravessa a virada do mês e do ano", () => {
    expect(preencherDias([], "2027-01-01", 2).map((d) => d.dia)).toEqual(["2026-12-31", "2027-01-01"]);
    expect(preencherDias([], "2028-03-01", 2).map((d) => d.dia)).toEqual(["2028-02-29", "2028-03-01"]);
  });

  it("usa o dia de São Paulo, não o de Londres", () => {
    // 01h30 em UTC ainda é dia 10 em São Paulo (UTC-3)
    expect(hojeEmSaoPaulo(new Date("2026-12-11T01:30:00Z"))).toBe("2026-12-10");
  });
});

describe("situação do link", () => {
  const agora = new Date("2026-12-11T12:00:00Z");
  it.each([
    [{ expira_em: null }, "Ativo"],
    [{ expira_em: "2026-12-14T12:00:00Z" }, "Expira em 3 dias"],
    [{ expira_em: "2026-12-12T11:00:00Z" }, "Expira em 23 h"],
    [{ expira_em: "2026-12-10T12:00:00Z" }, "Expirou"],
    [{ expira_em: null, desativado: true }, "Desativado"],
    [{ expira_em: "2026-12-10T12:00:00Z", ativo: false }, "Expirou"],
  ])("%j → %s", (link, texto) => {
    expect(situacao(link, agora).texto).toBe(texto);
  });
});

it("traduz o código do país", () => {
  expect(nomeDoPais("BR")).toBe("Brasil");
  expect(nomeDoPais("")).toBe("Desconhecido");
});

describe("números do painel", () => {
  it("calcula a variação e não divide por zero", () => {
    expect(variacao(112, 100)).toBeCloseTo(0.12);
    expect(variacao(50, 100)).toBe(-0.5);
    expect(variacao(10, 0)).toBeNull();
  });

  it("escreve a porcentagem sem mostrar 0% para quem tem clique", () => {
    expect(porcento(1, 3)).toBe("33%");
    expect(porcento(1, 500)).toBe("<1%");
    expect(porcento(0, 10)).toBe("0%");
  });

  it("monta o CSV dos dias", () => {
    expect(csvDosDias([{ dia: "2026-12-10", cliques: 5, visitantes: 3 }])).toBe("dia,cliques,visitantes\n2026-12-10,5,3");
  });
});

describe("origens", () => {
  it.each([
    ["", "Direto ou app"],
    ["l.instagram.com", "Instagram"],
    ["t.co", "X (Twitter)"],
    ["www.google.com.br", "Google"],
    ["www.exemplo.com.br", "exemplo.com.br"],
  ])("%j → %s", (host, nome) => {
    expect(nomeDaOrigem(host)).toBe(nome);
  });

  it("junta as linhas que ganham o mesmo nome e reordena", () => {
    const itens = [
      { nome: "", cliques: 5 },
      { nome: "l.instagram.com", cliques: 4 },
      { nome: "www.instagram.com", cliques: 3 },
    ];
    expect(juntarPorNome(itens, nomeDaOrigem)).toEqual([
      { nome: "Instagram", cliques: 7 },
      { nome: "Direto ou app", cliques: 5 },
    ]);
  });
});

describe("curva do gráfico", () => {
  it("separa o trecho de hoje sem perder nem repetir nenhum pedaço", () => {
    const pontos = [
      { x: 0, y: 10 },
      { x: 10, y: 5 },
      { x: 20, y: 8 },
    ];
    const inteira = caminhoSuave(pontos);
    const [ateOntem, hoje] = separarUltimoTrecho(inteira, pontos[1]);
    expect(hoje.startsWith("M10,5 C")).toBe(true);
    expect(ateOntem + hoje.slice("M10,5".length)).toBe(inteira);
  });

  it("sem trecho para separar, devolve a curva inteira", () => {
    expect(separarUltimoTrecho("M0,0", { x: 0, y: 0 })).toEqual(["M0,0", ""]);
  });
});
