import type { tabstatus } from "../en/tabstatus.ts";

// Brazilian Portuguese. Typed against the English keys: a key missing here fails tsc.
export const ptBRTabstatus = {
  "tabstatus.queued": "{count} na fila",
  "tabstatus.paused": "Pausado",
  "tabstatus.section.title": "Aba do navegador e ícone do app",
  "tabstatus.section.description":
    "O que o gonzbd mostra enquanto esta página está em segundo plano",
  "tabstatus.pref":
    "Mostrar o status dos downloads na aba do navegador e no ícone do app",
  "tabstatus.pref.hint":
    "A velocidade, o número de tarefas e o progresso no título da aba, um anel de progresso no ícone da aba e, no app instalado, o número de tarefas no ícone da barra de tarefas ou do dock. Guardado neste navegador para a sua conta",
} satisfies Record<keyof typeof tabstatus, string>;
