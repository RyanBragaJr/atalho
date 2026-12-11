import { useEffect, useState } from "react";

/** Busca dados quando a tela abre. Se a tela fechar antes da resposta, ela é ignorada. */
export function useCarregar<T>(buscar: () => Promise<T>, chave: string) {
  const [estado, setEstado] = useState<{ chave: string; dados?: T; erro?: unknown }>({ chave });
  useEffect(() => {
    let valendo = true;
    buscar().then(
      (dados) => valendo && setEstado({ chave, dados }),
      (erro) => valendo && setEstado({ chave, erro }),
    );
    return () => {
      valendo = false;
    };
    // eslint-disable-next-line react-hooks/exhaustive-deps -- a chave já diz quando buscar de novo
  }, [chave]);
  // Enquanto a resposta da chave nova não chega, não mostra os dados da anterior
  return estado.chave === chave ? estado : { chave };
}
