import { useState } from "react";

export function BotaoCopiar({ texto, className = "botao" }: { texto: string; className?: string }) {
  const [copiado, setCopiado] = useState(false);
  async function copiar() {
    await navigator.clipboard.writeText(texto);
    setCopiado(true);
    setTimeout(() => setCopiado(false), 1600);
  }
  return (
    <button type="button" className={className} onClick={copiar}>
      <span aria-live="polite">{copiado ? "Copiado!" : "Copiar"}</span>
    </button>
  );
}
