import { useEffect, useState } from "react";

import { desativarLink, ErroApi } from "../api";
import { BotaoCopiar } from "../BotaoCopiar";
import { dataHora, situacao } from "../formatar";
import { esquecerLink, lerLinks, marcarDesativado, restaurarLink, type MeuLink } from "../meusLinks";
import { Link } from "../Link";

export function MeusLinks() {
  const [links, setLinks] = useState(() => lerLinks());
  const [confirmando, setConfirmando] = useState<string | null>(null);
  const [desfazer, setDesfazer] = useState<{ link: MeuLink; posicao: number } | null>(null);
  const [erro, setErro] = useState("");

  // O aviso de "Desfazer" some sozinho depois de alguns segundos
  useEffect(() => {
    if (!desfazer) return;
    const relogio = setTimeout(() => setDesfazer(null), 6000);
    return () => clearTimeout(relogio);
  }, [desfazer]);

  async function desativar(link: MeuLink) {
    setErro("");
    try {
      await desativarLink(link.codigo, link.token);
      marcarDesativado(link.codigo);
      setLinks(lerLinks());
    } catch (e) {
      setErro(e instanceof ErroApi && e.status === 401 ? "O token deste link não confere." : "Não deu para desativar.");
    } finally {
      setConfirmando(null);
    }
  }

  function esquecer(codigo: string) {
    setDesfazer(esquecerLink(codigo));
    setLinks(lerLinks());
  }

  function voltar() {
    if (!desfazer) return;
    restaurarLink(desfazer.link, desfazer.posicao);
    setLinks(lerLinks());
    setDesfazer(null);
  }

  return (
    <>
      <section className="chamada chamada-pequena">
        <h1>Meus links</h1>
        <p>Ficam só neste navegador. Quem tem o token de um link vê os cliques e pode desativá-lo.</p>
      </section>

      <p className="erro" role="alert">
        {erro}
      </p>

      {links.length === 0 ? (
        <section className="cartao vazio">
          <p>Nenhum link por aqui ainda.</p>
          <Link href="/" className="botao botao-principal">
            Criar o primeiro
          </Link>
        </section>
      ) : (
        <ul className="lista-links">
          {links.map((link) => {
            const estado = situacao(link);
            return (
              <li key={link.codigo} className="cartao item-link">
                <div className="item-topo">
                  <a className="link-curto" href={link.link_curto} target="_blank" rel="noreferrer">
                    {link.link_curto.replace(/^https?:\/\//, "")}
                  </a>
                  <span className={`selo ${estado.ativo ? "" : "selo-inativo"}`}>{estado.texto}</span>
                </div>
                <p className="destino" title={link.url}>
                  {link.url}
                </p>
                <p className="nota">Criado em {dataHora(link.criado_em)}</p>
                <div className="acoes">
                  <Link href={`/painel/${link.codigo}`} className="botao botao-principal">
                    Ver cliques
                  </Link>
                  <BotaoCopiar texto={link.link_curto} />
                  <Link href={`/${link.codigo}+`} className="botao">
                    Prévia
                  </Link>
                  {estado.ativo &&
                    (confirmando === link.codigo ? (
                      <button type="button" className="botao botao-perigo" onClick={() => desativar(link)}>
                        Confirmar: desativar
                      </button>
                    ) : (
                      <button type="button" className="botao" onClick={() => setConfirmando(link.codigo)}>
                        Desativar
                      </button>
                    ))}
                  <button type="button" className="botao botao-discreto" onClick={() => esquecer(link.codigo)}>
                    Tirar da lista
                  </button>
                </div>
              </li>
            );
          })}
        </ul>
      )}

      {desfazer && (
        <div className="aviso-flutuante" role="status">
          <span>Link tirado da lista.{situacao(desfazer.link).ativo && " Ele segue funcionando."}</span>
          <button type="button" className="botao botao-discreto" onClick={voltar}>
            Desfazer
          </button>
        </div>
      )}
    </>
  );
}
