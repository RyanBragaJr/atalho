import { useState, type FormEvent } from "react";

import { criarLink, type LinkCriado } from "../api";
import { BotaoCopiar } from "../BotaoCopiar";
import { situacao } from "../formatar";
import { guardarLink } from "../meusLinks";
import { Link } from "../Link";

const VALIDADES = [
  { dias: 0, nome: "Nunca" },
  { dias: 1, nome: "1 dia" },
  { dias: 7, nome: "7 dias" },
  { dias: 30, nome: "30 dias" },
];

export function Inicio() {
  const [url, setUrl] = useState("");
  const [validade, setValidade] = useState(0);
  const [enviando, setEnviando] = useState(false);
  const [erro, setErro] = useState("");
  const [criado, setCriado] = useState<LinkCriado | null>(null);

  async function encurtar(evento: FormEvent) {
    evento.preventDefault();
    setEnviando(true);
    setErro("");
    try {
      const link = await criarLink(url.trim(), validade);
      guardarLink({ ...link, criado_em: new Date().toISOString() });
      setCriado(link);
      setUrl("");
    } catch (e) {
      setErro(e instanceof Error ? e.message : "Não deu para criar o link.");
    } finally {
      setEnviando(false);
    }
  }

  return (
    <>
      <section className="chamada">
        <h1>Encurte um link e veja de onde vêm os cliques</h1>
        <p>Sem conta e sem rastrear ninguém: o atalho conta os cliques sem guardar IP nem navegador.</p>
      </section>

      <form className="cartao formulario" onSubmit={encurtar}>
        <label className="campo">
          <span>Link para encurtar</span>
          <input
            type="url"
            required
            inputMode="url"
            autoComplete="url"
            placeholder="https://..."
            value={url}
            onChange={(e) => setUrl(e.target.value)}
          />
        </label>

        <fieldset className="campo">
          <legend>Expira em</legend>
          <div className="segmentos">
            {VALIDADES.map((v) => (
              <label key={v.dias}>
                <input type="radio" name="validade" checked={validade === v.dias} onChange={() => setValidade(v.dias)} />
                <span>{v.nome}</span>
              </label>
            ))}
          </div>
        </fieldset>

        <button type="submit" className="botao botao-principal" disabled={enviando}>
          {enviando ? "Encurtando..." : "Encurtar"}
        </button>
        <p className="erro" role="alert">
          {erro}
        </p>
      </form>

      {criado && (
        <section className="cartao resultado" aria-live="polite">
          <p className="rotulo">Seu link curto</p>
          <div className="linha-link">
            <a className="link-curto" href={criado.link_curto} target="_blank" rel="noreferrer">
              {criado.link_curto.replace(/^https?:\/\//, "")}
            </a>
            <BotaoCopiar texto={criado.link_curto} className="botao botao-principal" />
          </div>
          <p className="destino">
            Leva para {criado.url} · {situacao(criado).texto}
          </p>
          <div className="acoes">
            <Link href={`/painel/${criado.codigo}`} className="botao">
              Ver cliques
            </Link>
            <Link href="/meus-links" className="botao">
              Meus links
            </Link>
          </div>
          <p className="nota">
            O token que abre as estatísticas ficou salvo só neste navegador, em Meus links. Sem ele, ninguém vê os
            números deste link, nem você em outro aparelho.
          </p>
        </section>
      )}
    </>
  );
}
