// Tipos e chamadas da API do atalho (mesmos nomes do JSON que o Go devolve).

export type LinkCriado = {
  codigo: string;
  link_curto: string;
  url: string;
  expira_em: string | null;
  token: string;
};

export type InfoLink = {
  codigo: string;
  url: string;
  criado_em: string;
  expira_em: string | null;
  ativo: boolean;
};

export type Contagem = { nome: string; cliques: number };
export type Dia = { dia: string; cliques: number; visitantes: number };
export type Hora = { hora: number; cliques: number };

export type Estatisticas = {
  cliques: number;
  visitantes: number;
  bots: number;
  por_dia: Dia[] | null;
  por_hora: Hora[] | null;
  paises: Contagem[] | null;
  estados: Contagem[] | null;
  dispositivos: Contagem[] | null;
  navegadores: Contagem[] | null;
  origens: Contagem[] | null;
};

/** Erro com o status HTTP, para a tela saber se foi 401, 404... */
export class ErroApi extends Error {
  status: number;
  constructor(status: number, mensagem: string) {
    super(mensagem);
    this.status = status;
  }
}

async function chamar<T>(caminho: string, opcoes: RequestInit = {}): Promise<T> {
  const resposta = await fetch(caminho, opcoes);
  if (!resposta.ok) {
    const corpo = await resposta.json().catch(() => null);
    throw new ErroApi(resposta.status, corpo?.erro ?? `erro ${resposta.status}`);
  }
  return resposta.status === 204 ? (undefined as T) : resposta.json();
}

const comToken = (token: string) => ({ Authorization: `Bearer ${token}` });

export const criarLink = (url: string, validadeDias: number) =>
  chamar<LinkCriado>("/api/links", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ url, validade_dias: validadeDias }),
  });

export const buscarInfo = (codigo: string) => chamar<InfoLink>(`/api/links/${codigo}`);

export const buscarEstatisticas = (codigo: string, token: string) =>
  chamar<Estatisticas>(`/api/links/${codigo}/estatisticas`, { headers: comToken(token) });

export const desativarLink = (codigo: string, token: string) =>
  chamar<void>(`/api/links/${codigo}/desativar`, { method: "POST", headers: comToken(token) });
