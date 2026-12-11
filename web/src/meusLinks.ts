// "Meus links": a lista fica só neste navegador. Não há conta: quem tem o token gerencia o link.
import type { LinkCriado } from "./api";

export type MeuLink = LinkCriado & { criado_em: string; desativado?: boolean };

const CHAVE = "atalho:links";

type Armazem = Pick<Storage, "getItem" | "setItem">;

export function lerLinks(armazem: Armazem = localStorage): MeuLink[] {
  try {
    const lidos = JSON.parse(armazem.getItem(CHAVE) ?? "[]");
    return Array.isArray(lidos) ? lidos : [];
  } catch {
    return []; // alguém mexeu no localStorage à mão: melhor uma lista vazia que a tela quebrada
  }
}

function gravar(links: MeuLink[], armazem: Armazem) {
  armazem.setItem(CHAVE, JSON.stringify(links));
}

/** O mais novo vai para o topo. */
export function guardarLink(link: MeuLink, armazem: Armazem = localStorage) {
  gravar([link, ...lerLinks(armazem).filter((l) => l.codigo !== link.codigo)], armazem);
}

export function marcarDesativado(codigo: string, armazem: Armazem = localStorage) {
  gravar(
    lerLinks(armazem).map((l) => (l.codigo === codigo ? { ...l, desativado: true } : l)),
    armazem,
  );
}

/** Tira da lista e devolve o link, para o "Desfazer" pôr de volta no mesmo lugar. */
export function esquecerLink(codigo: string, armazem: Armazem = localStorage) {
  const links = lerLinks(armazem);
  const posicao = links.findIndex((l) => l.codigo === codigo);
  gravar(
    links.filter((l) => l.codigo !== codigo),
    armazem,
  );
  return { link: links[posicao], posicao };
}

export function restaurarLink(link: MeuLink, posicao: number, armazem: Armazem = localStorage) {
  const links = lerLinks(armazem);
  links.splice(posicao, 0, link);
  gravar(links, armazem);
}

export const acharLink = (codigo: string, armazem: Armazem = localStorage) =>
  lerLinks(armazem).find((l) => l.codigo === codigo);
