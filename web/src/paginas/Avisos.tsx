import { Link } from "../Link";

function Aviso({ titulo, texto }: { titulo: string; texto: string }) {
  return (
    <section className="aviso-grande">
      <h1>{titulo}</h1>
      <p>{texto}</p>
      <Link href="/" className="botao botao-principal">
        Criar um link
      </Link>
    </section>
  );
}

export const Indisponivel = () => (
  <Aviso titulo="Este link não está mais no ar" texto="Ele expirou ou foi desativado por quem o criou." />
);

export const NaoEncontrado = () => <Aviso titulo="Página não encontrada" texto="Confira o endereço digitado." />;
