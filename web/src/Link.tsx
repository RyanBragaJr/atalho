import type { AnchorHTMLAttributes, MouseEvent } from "react";

import { navegar } from "./rotas";

/** Um <a> de verdade (abre em nova aba com Ctrl+clique), mas que troca de tela sem recarregar. */
export function Link(props: AnchorHTMLAttributes<HTMLAnchorElement> & { href: string }) {
  function aoClicar(evento: MouseEvent<HTMLAnchorElement>) {
    if (evento.button !== 0 || evento.metaKey || evento.ctrlKey || evento.shiftKey || evento.altKey) return;
    evento.preventDefault();
    navegar(props.href);
  }
  return <a {...props} onClick={aoClicar} />;
}
