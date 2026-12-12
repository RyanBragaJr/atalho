import { useState } from "react";

import { buscarEstatisticas, buscarInfo, desativarLink, ErroApi, type Dia } from "../api";
import { BotaoCopiar } from "../BotaoCopiar";
import {
  csvDosDias,
  dataHora,
  diaCurto,
  hojeEmSaoPaulo,
  nomeDaOrigem,
  nomeDoPais,
  numero,
  porcento,
  preencherDias,
  situacao,
  variacao,
} from "../formatar";
import { Horas } from "../graficos/Horas";
import { Linha } from "../graficos/Linha";
import { Mini } from "../graficos/Mini";
import { Ranking } from "../graficos/Ranking";
import { Rosca } from "../graficos/Rosca";
import { acharLink, marcarDesativado } from "../meusLinks";
import { Link } from "../Link";
import { useCarregar } from "../useCarregar";

const DISPOSITIVOS: Record<string, { nome: string; cor: string }> = {
  celular: { nome: "Celular", cor: "var(--serie-1)" },
  computador: { nome: "Computador", cor: "var(--serie-2)" },
  tablet: { nome: "Tablet", cor: "var(--serie-3)" },
  outro: { nome: "Outro", cor: "var(--serie-4)" },
};

const PERIODOS = [7, 30, 90];

const CARTOES = [
  { chave: "cliques", nome: "Cliques", cor: "var(--serie-1)", nota: "" },
  { chave: "visitantes", nome: "Visitantes", cor: "var(--serie-2)", nota: "a mesma pessoa conta uma vez por dia" },
] as const;

const semNome = (rotulo: string) => (nome: string) => nome || rotulo;
const somar = (dias: Dia[], chave: "cliques" | "visitantes") => dias.reduce((soma, d) => soma + d[chave], 0);

export function Painel({ codigo }: { codigo: string }) {
  const meu = acharLink(codigo);
  const { dados, erro } = useCarregar(
    () => (meu ? Promise.all([buscarInfo(codigo), buscarEstatisticas(codigo, meu.token)]) : Promise.reject(new ErroApi(401, ""))),
    codigo,
  );
  const [fatia, setFatia] = useState<number | null>(null);
  const [periodo, setPeriodo] = useState(30);
  const [desativado, setDesativado] = useState(false);
  const [confirmando, setConfirmando] = useState(false);
  const [erroAcao, setErroAcao] = useState("");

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
  const estado = situacao({ expira_em: info.expira_em, ativo: info.ativo && !desativado });

  const desativar = async () => {
    setErroAcao("");
    try {
      await desativarLink(codigo, meu.token);
      marcarDesativado(codigo);
      setDesativado(true);
    } catch (e) {
      setErroAcao(e instanceof ErroApi && e.status === 401 ? "O token deste link não confere." : "Não deu para desativar.");
    } finally {
      setConfirmando(false);
    }
  };

  const cabecalho = (
    <section className="cabecalho-painel">
      <div className="item-topo">
        <h1 className="link-curto">{meu.link_curto.replace(/^https?:\/\//, "")}</h1>
        <span className={`selo ${estado.ativo ? "" : "selo-inativo"}`}>{estado.texto}</span>
      </div>
      <a className="destino" href={meu.url} target="_blank" rel="noreferrer" title={meu.url}>
        {meu.url}
      </a>
      <p className="nota">
        Criado em {dataHora(info.criado_em)} · {info.expira_em ? `Validade: ${dataHora(info.expira_em)}` : "Sem validade"}
      </p>
      <div className="acoes">
        <BotaoCopiar texto={meu.link_curto} />
        <Link href={`/${codigo}+`} className="botao">
          Prévia
        </Link>
        {estado.ativo &&
          (confirmando ? (
            <button type="button" className="botao botao-perigo" onClick={desativar}>
              Confirmar: desativar
            </button>
          ) : (
            <button type="button" className="botao" onClick={() => setConfirmando(true)}>
              Desativar
            </button>
          ))}
      </div>
      <p className="erro" role="alert">
        {erroAcao}
      </p>
    </section>
  );

  if (estatisticas.cliques === 0) {
    return (
      <>
        {cabecalho}
        <section className="cartao vazio">
          <h2>Ainda sem cliques</h2>
          <p>
            {estado.ativo
              ? "Mande o link para alguém ou poste numa rede social. Os números aparecem aqui assim que a primeira pessoa clicar."
              : "Este link não recebeu nenhum clique enquanto funcionou."}
          </p>
          {estatisticas.bots > 0 && (
            <p className="nota">{numero(estatisticas.bots)} acessos de robôs (prévias do WhatsApp, buscadores...) já foram ignorados.</p>
          )}
          {estado.ativo && <BotaoCopiar texto={meu.link_curto} className="botao botao-principal" />}
        </section>
      </>
    );
  }

  // Dois períodos seguidos: o escolhido (que termina hoje) e o anterior, para a variação
  const hoje = hojeEmSaoPaulo();
  const dias = preencherDias(estatisticas.por_dia ?? [], hoje, periodo * 2);
  const anteriores = dias.slice(0, periodo);
  const atuais = dias.slice(periodo);
  // Só compara se o link já existia no começo do período anterior. Vale a criação ou o primeiro clique, o que vier
  // antes: o demo grava cliques com data anterior à do link.
  const inicio = [hojeEmSaoPaulo(new Date(info.criado_em)), estatisticas.por_dia?.[0]?.dia ?? hoje].sort()[0];
  // shortcut: hoje entra pela metade no período atual e puxa a variação um pouco para baixo; se confundir, comparar só dias completos
  const comparar = inicio <= anteriores[0].dia;
  const pico = atuais.reduce((maior, d, i) => (d.cliques > atuais[maior].cliques ? i : maior), 0);
  const melhorDia = atuais[pico].cliques > 0 ? atuais[pico] : null;

  const fatias = (estatisticas.dispositivos ?? []).map((d) => ({
    chave: d.nome,
    valor: d.cliques,
    nome: DISPOSITIVOS[d.nome]?.nome ?? d.nome,
    cor: DISPOSITIVOS[d.nome]?.cor ?? "var(--serie-4)",
  }));
  const totalDispositivos = fatias.reduce((soma, f) => soma + f.valor, 0);

  return (
    <>
      {cabecalho}

      <div className="barra-periodo">
        <fieldset className="periodo">
          <legend className="rotulo">Período</legend>
          <div className="segmentos">
            {PERIODOS.map((p) => (
              <label key={p}>
                <input type="radio" name="periodo" checked={periodo === p} onChange={() => setPeriodo(p)} />
                <span>{p} dias</span>
              </label>
            ))}
          </div>
        </fieldset>
        <p className="nota">
          {comparar
            ? `Variação contra os ${periodo} dias anteriores`
            : `A variação aparece quando o link tiver mais de ${periodo * 2} dias`}
        </p>
        <a
          className="botao"
          href={`data:text/csv;charset=utf-8,${encodeURIComponent(csvDosDias(atuais))}`}
          download={`atalho-${codigo}-${periodo}-dias.csv`}
        >
          Baixar CSV
        </a>
      </div>

      <section className="numeros" aria-label="Resumo do período">
        {CARTOES.map((c) => {
          const valor = somar(atuais, c.chave);
          const mudanca = comparar ? variacao(valor, somar(anteriores, c.chave)) : null;
          const pontos = mudanca === null ? 0 : Math.round(mudanca * 100);
          return (
            <div key={c.chave} className="cartao numero">
              <span>{c.nome}</span>
              <div className="valor">
                <strong>{numero(valor)}</strong>
                {mudanca !== null && (
                  <em className={`tendencia ${pontos > 0 ? "sobe" : pontos < 0 ? "desce" : ""}`}>
                    {pontos > 0 ? "+" : pontos < 0 ? "−" : ""}
                    {Math.abs(pontos)}%
                  </em>
                )}
              </div>
              {c.nota && <small>{c.nota}</small>}
              <Mini valores={atuais.map((d) => d[c.chave])} cor={c.cor} />
            </div>
          );
        })}
        <div className="cartao numero numero-robos">
          <span>Robôs ignorados</span>
          <strong>{numero(estatisticas.bots)}</strong>
          <small>desde a criação: prévias do WhatsApp, buscadores...</small>
        </div>
      </section>

      <section className="cartao bloco">
        <div className="bloco-titulo">
          <div>
            <h2>Cliques por dia</h2>
            {melhorDia && (
              <p className="nota">
                Melhor dia: {diaCurto(melhorDia.dia)}, com {numero(melhorDia.cliques)} cliques
              </p>
            )}
          </div>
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
        <Linha dias={atuais} pico={melhorDia ? pico : undefined} />
      </section>

      <div className="titulo-secao">
        <h2>Desde a criação</h2>
        <p className="nota">{numero(estatisticas.cliques)} cliques no total</p>
      </div>

      <div className="grade-blocos">
        <section className="cartao bloco bloco-grafico">
          <h2>Dispositivos</h2>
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
                  <b>{porcento(f.valor, totalDispositivos)}</b>
                </li>
              ))}
            </ul>
          </div>
        </section>
        <Horas horas={estatisticas.por_hora ?? []} />
        <Ranking titulo="De onde vieram" itens={estatisticas.origens} nome={nomeDaOrigem} total={estatisticas.cliques} />
        <Ranking titulo="Países" itens={estatisticas.paises} nome={nomeDoPais} total={estatisticas.cliques} />
        <Ranking titulo="Estados" itens={estatisticas.estados} nome={semNome("Desconhecido")} total={estatisticas.cliques} />
        <Ranking
          titulo="Navegadores"
          itens={estatisticas.navegadores}
          nome={(n) => (n === "outro" ? "Outro" : n)}
          total={estatisticas.cliques}
        />
      </div>

      <p className="creditos">
        Países e estados: <a href="https://db-ip.com" target="_blank" rel="noreferrer">IP Geolocation by DB-IP</a> (CC BY 4.0).
        O IP nunca é gravado: serve só para achar o lugar e para o limite de pedidos, e fica apenas na memória.
      </p>
    </>
  );
}
