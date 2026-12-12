import type { Contagem, Dia } from "./api";

const FUSO = "America/Sao_Paulo"; // o mesmo fuso que o Go usa para separar os dias

/** Hoje, no fuso de São Paulo, como "2026-12-11" (o en-CA escreve as datas assim). */
export const hojeEmSaoPaulo = (agora = new Date()) =>
  new Intl.DateTimeFormat("en-CA", { timeZone: FUSO }).format(agora);

/**
 * O banco só devolve os dias que tiveram clique. O gráfico precisa de todos:
 * os que faltam entram com zero, para a linha não pular de um dia para outro.
 */
export function preencherDias(dias: Dia[], hoje: string, quantidade = 30): Dia[] {
  const porData = new Map(dias.map((d) => [d.dia, d]));
  const [ano, mes, dia] = hoje.split("-").map(Number);
  return Array.from({ length: quantidade }, (_, i) => {
    // Date.UTC evita que o horário de verão do computador pule ou repita um dia
    const data = new Date(Date.UTC(ano, mes - 1, dia - (quantidade - 1 - i))).toISOString().slice(0, 10);
    return porData.get(data) ?? { dia: data, cliques: 0, visitantes: 0 };
  });
}

/** "11 dez." a partir de "2026-12-11". */
export function diaCurto(data: string) {
  const [ano, mes, dia] = data.split("-").map(Number);
  return new Intl.DateTimeFormat("pt-BR", { day: "numeric", month: "short", timeZone: "UTC" }).format(
    new Date(Date.UTC(ano, mes - 1, dia)),
  );
}

export const dataHora = (iso: string) =>
  new Intl.DateTimeFormat("pt-BR", { dateStyle: "medium", timeStyle: "short", timeZone: FUSO }).format(new Date(iso));

export const numero = (valor: number) => new Intl.NumberFormat("pt-BR").format(valor);

/** 0,4% vira "<1%", para um item pequeno não parecer zero. */
export function porcento(parte: number, total: number) {
  const valor = (parte / total) * 100;
  return valor > 0 && valor < 1 ? "<1%" : `${Math.round(valor)}%`;
}

/** Quanto o período mudou em relação ao anterior: 0,12 é 12% a mais. Sem cliques antes, não há base para comparar. */
export const variacao = (atual: number, anterior: number) => (anterior === 0 ? null : (atual - anterior) / anterior);

/** Os dias em CSV, para abrir numa planilha. */
export const csvDosDias = (dias: Dia[]) =>
  ["dia,cliques,visitantes", ...dias.map((d) => `${d.dia},${d.cliques},${d.visitantes}`)].join("\n");

/** Situação do link em palavras: "Ativo", "Expira em 3 dias", "Expirou", "Desativado". */
export function situacao(link: { expira_em: string | null; desativado?: boolean; ativo?: boolean }, agora = new Date()) {
  if (link.desativado || link.ativo === false) {
    if (link.expira_em && new Date(link.expira_em) <= agora) return { texto: "Expirou", ativo: false };
    return { texto: "Desativado", ativo: false };
  }
  if (!link.expira_em) return { texto: "Ativo", ativo: true };
  const horas = (new Date(link.expira_em).getTime() - agora.getTime()) / 3_600_000;
  if (horas <= 0) return { texto: "Expirou", ativo: false };
  if (horas < 24) return { texto: `Expira em ${Math.ceil(horas)} h`, ativo: true };
  const dias = Math.ceil(horas / 24);
  return { texto: `Expira em ${dias} ${dias === 1 ? "dia" : "dias"}`, ativo: true };
}

const nomesDePais = new Intl.DisplayNames(["pt-BR"], { type: "region" });

/** "BR" vira "Brasil"; vazio é o clique sem país (IP privado ou fora da base). */
export function nomeDoPais(codigo: string) {
  if (!codigo) return "Desconhecido";
  try {
    return nomesDePais.of(codigo) ?? codigo;
  } catch {
    return codigo;
  }
}

const SITES: Record<string, string> = {
  "instagram.com": "Instagram",
  "facebook.com": "Facebook",
  "t.co": "X (Twitter)",
  "x.com": "X (Twitter)",
  "twitter.com": "X (Twitter)",
  "google.com": "Google",
  "google.com.br": "Google",
  "bing.com": "Bing",
  "linkedin.com": "LinkedIn",
  "lnkd.in": "LinkedIn",
  "youtube.com": "YouTube",
  "tiktok.com": "TikTok",
  "whatsapp.com": "WhatsApp",
  "reddit.com": "Reddit",
  "github.com": "GitHub",
};

/** "l.instagram.com" vira "Instagram"; um site fora da lista só perde o "www.". Vazio é quem digitou o link ou veio de um app. */
export function nomeDaOrigem(host: string) {
  if (!host) return "Direto ou app";
  const dominio = host.replace(/^(www|l|lm|m|web|out)\./, "");
  return SITES[dominio] ?? dominio;
}

/** Junta as linhas que ganham o mesmo nome (l.instagram.com e www.instagram.com são "Instagram") e põe a maior em cima. */
export function juntarPorNome(itens: Contagem[], nome: (bruto: string) => string): Contagem[] {
  const somas = new Map<string, number>();
  for (const item of itens) {
    const chave = nome(item.nome);
    somas.set(chave, (somas.get(chave) ?? 0) + item.cliques);
  }
  return [...somas].map(([chave, cliques]) => ({ nome: chave, cliques })).sort((a, b) => b.cliques - a.cliques);
}
