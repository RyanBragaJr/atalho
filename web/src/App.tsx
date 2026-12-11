import { Inicio } from "./paginas/Inicio";
import { Indisponivel, NaoEncontrado } from "./paginas/Avisos";
import { MeusLinks } from "./paginas/MeusLinks";
import { Painel } from "./paginas/Painel";
import { Previa } from "./paginas/Previa";
import { Link } from "./Link";
import { useCaminho } from "./rotas";

// O mesmo alfabeto do Go (codigo.go): sem 0, O, I e l, que se confundem
const CODIGO = "([1-9A-HJ-NP-Za-km-z]{7})";

function Tela({ caminho }: { caminho: string }) {
  if (caminho === "/") return <Inicio />;
  if (caminho === "/meus-links") return <MeusLinks />;
  let achado = caminho.match(new RegExp(`^/painel/${CODIGO}$`));
  if (achado) return <Painel key={achado[1]} codigo={achado[1]} />;
  achado = caminho.match(new RegExp(`^/${CODIGO}\\+$`));
  if (achado) return <Previa key={achado[1]} codigo={achado[1]} />;
  // O Go só entrega esta página em /{código} quando o link expirou ou foi desativado (410)
  if (new RegExp(`^/${CODIGO}$`).test(caminho)) return <Indisponivel />;
  return <NaoEncontrado />;
}

export default function App() {
  const caminho = useCaminho();
  return (
    <>
      <header className="topo">
        <nav className="topo-conteudo" aria-label="Principal">
          <Link href="/" className="marca">
            <svg viewBox="0 0 32 32" aria-hidden="true">
              <path d="M13 19l6-6M11.5 15.5l-2 2a3.5 3.5 0 0 0 5 5l2-2M20.5 16.5l2-2a3.5 3.5 0 0 0-5-5l-2 2" />
            </svg>
            atalho
          </Link>
          <Link href="/" className="aba" aria-current={caminho === "/" ? "page" : undefined}>
            Encurtar
          </Link>
          <Link href="/meus-links" className="aba" aria-current={caminho === "/meus-links" ? "page" : undefined}>
            Meus links
          </Link>
        </nav>
      </header>
      <main className="pagina">
        <Tela caminho={caminho} />
      </main>
    </>
  );
}
