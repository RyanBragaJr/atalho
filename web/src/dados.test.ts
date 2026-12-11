import { describe, expect, it } from "vitest";

import { esquecerLink, guardarLink, lerLinks, marcarDesativado, restaurarLink, type MeuLink } from "./meusLinks";
import { hojeEmSaoPaulo, nomeDoPais, preencherDias, situacao } from "./formatar";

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
