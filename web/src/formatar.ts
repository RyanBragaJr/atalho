import type { Dia } from "./api";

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
