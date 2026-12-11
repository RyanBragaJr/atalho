import { buscarInfo, ErroApi } from "../api";
import { dataHora, situacao } from "../formatar";
import { useCarregar } from "../useCarregar";
import { Indisponivel, NaoEncontrado } from "./Avisos";

/** /{código}+ mostra para onde o link leva antes de ir até lá. Abrir a prévia não conta clique. */
export function Previa({ codigo }: { codigo: string }) {
  const { dados: info, erro } = useCarregar(() => buscarInfo(codigo), codigo);

  if (erro) return erro instanceof ErroApi && erro.status === 404 ? <NaoEncontrado /> : <p className="erro">Não deu para carregar.</p>;
  if (!info) return <p className="carregando">Carregando...</p>;
  if (!info.ativo) return <Indisponivel />;

  return (
    <section className="cartao previa">
      <p className="rotulo">Este link leva para</p>
      <p className="destino-completo">{info.url}</p>
      <p className="nota">
        Criado em {dataHora(info.criado_em)} · {situacao(info).texto}
      </p>
      <a className="botao botao-principal" href={`/${codigo}`} rel="noreferrer">
        Seguir para o site
      </a>
    </section>
  );
}
