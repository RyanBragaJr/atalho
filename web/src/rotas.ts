// Quatro telas não pedem uma biblioteca de rotas: o endereço vem do history e o popstate avisa quando muda.
import { useSyncExternalStore } from "react";

function assinar(avisar: () => void) {
  addEventListener("popstate", avisar);
  return () => removeEventListener("popstate", avisar);
}

export const useCaminho = () => useSyncExternalStore(assinar, () => location.pathname);

export function navegar(caminho: string) {
  history.pushState(null, "", caminho);
  dispatchEvent(new PopStateEvent("popstate"));
  scrollTo(0, 0);
}
