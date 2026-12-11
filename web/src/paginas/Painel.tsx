import { useState } from "react";

import { buscarEstatisticas, buscarInfo, ErroApi } from "../api";
import { BotaoCopiar } from "../BotaoCopiar";
import { hojeEmSaoPaulo, nomeDoPais, numero, preencherDias, situacao } from "../formatar";
import { Linha } from "../graficos/Linha";
import { Ranking } from "../graficos/Ranking";
import { Rosca } from "../graficos/Rosca";
import { acharLink } from "../meusLinks";
import { Link } from "../Link";
import { useCarregar } from "../useCarregar";

const DISPOSITIVOS: Record<string, { nome: string; cor: string }> = {
  celular: { nome: "Celular", cor: "var(--serie-1)" },
  computador: { nome: "Computador", cor: "var(--serie-2)" },
  tablet: { nome: "Tablet", cor: "var(--serie-3)" },
  outro: { nome: "Outro", cor: "var(--serie-4)" },
};

const semNome = (rotulo: string) => (nome: string) => nome || rotulo;

export function Painel({ codigo }: { codigo: string }) {
  const meu = acharLink(codigo);
  const { dados, erro } = useCarregar(
    () => (meu ? Promise.all([buscarInfo(codigo), buscarEstatisticas(codigo, meu.token)]) : Promise.reject(new ErroApi(401, ""))),
    codigo,
  );
  const [fatia, setFatia] = useState<number | null>(null);

  if (!meu || (erro instanceof ErroApi && erro.status === 401)) {
    return (
      <section className="aviso-grande">
        <h1>Sem acesso a este painel</h1>
        <p>
          Os números de um link só abrem com o token dele, que fica no navegador onde o link foi criado. Abra o painel por
          lá, em Meus links.
        </p>
        <Link href="/meus-links" className="botao botao-principal">
          Meus links
        </Link>
      </section>
    );
  }
  if (erro) return <p className="erro">{erro instanceof ErroApi && erro.status === 404 ? "Este link não existe." : "Não deu para carregar os números."}</p>;
  if (!dados) return <p className="carregando">Carregando...</p>;

  const [info, estatisticas] = dados;
  const estado = situacao(info);
  const dias = preencherDias(estatisticas.por_dia ?? [], hojeEmSaoPaulo());
  const fatias = (estatisticas.dispositivos ?? []).map((d) => ({
    chave: d.nome,
    valor: d.cliques,
    nome: DISPOSITIVOS[d.nome]?.nome ?? d.nome,
    cor: DISPOSITIVOS[d.nome]?.cor ?? "var(--serie-4)",
  }));
  const totalDispositivos = fatias.reduce((soma, f) => soma + f.valor, 0);

  return (
    <>
      <section className="cabecalho-painel">
        <div className="item-topo">
          <h1 className="link-curto">{meu.link_curto.replace(/^https?:\/\//, "")}</h1>
          <span className={`selo ${estado.ativo ? "" : "selo-inativo"}`}>{estado.texto}</span>
        </div>
        <p className="destino" title={meu.url}>
          {meu.url}
        </p>
        <div className="acoes">
          <BotaoCopiar texto={meu.link_curto} />
          <Link href={`/${codigo}+`} className="botao">
            Prévia
          </Link>
        </div>
      </section>

      <section className="numeros" aria-label="Resumo">
        <div className="cartao numero">
          <span>Cliques</span>
          <strong>{numero(estatisticas.cliques)}</strong>
        </div>
        <div className="cartao numero">
          <span>Visitantes</span>
          <strong>{numero(estatisticas.visitantes)}</strong>
          <small>a mesma pessoa conta uma vez por dia</small>
        </div>
        <div className="cartao numero">
          <span>Robôs ignorados</span>
          <strong>{numero(estatisticas.bots)}</strong>
          <small>prévias do WhatsApp, buscadores...</small>
        </div>
      </section>

      <section className="cartao bloco">
        <div className="bloco-titulo">
          <h2>Últimos 30 dias</h2>
          <ul className="legenda-series">
            <li>
              <i className="serie-1" />
              Cliques
            </li>
            <li>
              <i className="serie-2" />
              Visitantes
            </li>
          </ul>
        </div>
        <Linha dias={dias} />
      </section>

      <div className="grade-blocos">
        <section className="cartao bloco">
          <h2>Dispositivos</h2>
          {totalDispositivos === 0 ? (
            <p className="nota">Ainda sem cliques.</p>
          ) : (
            <div className="dispositivos">
              <Rosca
                fatias={fatias}
                ativa={fatia}
                aoAtivar={setFatia}
                rotulo="Cliques por dispositivo"
                centro={
                  <>
                    <strong>{numero(fatia === null ? totalDispositivos : fatias[fatia].valor)}</strong>
                    <span className="rosca-rotulo">{fatia === null ? "cliques" : fatias[fatia].nome}</span>
                  </>
                }
              />
              <ul className="legenda">
                {fatias.map((f, i) => (
                  <li key={f.chave} onPointerEnter={() => setFatia(i)} onPointerLeave={() => setFatia(null)}>
                    <i style={{ background: f.cor }} />
                    <span>{f.nome}</span>
                    <b>{Math.round((f.valor / totalDispositivos) * 100)}%</b>
                  </li>
                ))}
              </ul>
            </div>
          )}
        </section>
        <Ranking titulo="Países" itens={estatisticas.paises} nome={nomeDoPais} />
        <Ranking titulo="Estados" itens={estatisticas.estados} nome={semNome("Desconhecido")} />
        <Ranking titulo="Navegadores" itens={estatisticas.navegadores} nome={(n) => (n === "outro" ? "Outro" : n)} />
        <Ranking titulo="De onde vieram" itens={estatisticas.origens} nome={semNome("Direto ou app")} />
      </div>

      <p className="creditos">
        Países e estados: <a href="https://db-ip.com" target="_blank" rel="noreferrer">IP Geolocation by DB-IP</a> (CC BY 4.0).
        O IP nunca é gravado: serve só para achar o lugar e para o limite de pedidos, e fica apenas na memória.
      </p>
    </>
  );
}
