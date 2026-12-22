import type { dscp } from "../en/dscp.ts";

// Brazilian Portuguese. Typed against the English keys: a key missing here fails tsc.
export const ptBRDscp = {
  "dscp.title": "Marcação de tráfego (DSCP)",
  "dscp.description":
    "Marque o que o gonzbd envia com um valor DSCP por tipo de tráfego, para que um roteador que enfileira por classe possa dar prioridade baixa aos downloads sem comparar portas ou endereços. Apenas os pacotes que o gonzbd envia são marcados; marcar os dados que chegam depende do roteador (veja a documentação).",
  "dscp.enable": "Marcar o tráfego",
  "dscp.enable.hint":
    "Desligado por padrão: enquanto estiver desligado, o gonzbd não define nenhuma opção de socket. Uma alteração vale para novas conexões, sem reiniciar; as conexões abertas mantêm o valor com que foram criadas. CS1 (prioridade baixa) é sugerido para downloads.",
  "dscp.class.usenet": "Downloads do Usenet",
  "dscp.class.usenet.hint":
    "Todas as conexões com servidores de notícias, inclusive endpoints alternativos. Com um proxy, só a conexão que o gonzbd abre com o proxy é marcada.",
  "dscp.class.download": "Outros downloads de saída",
  "dscp.class.download.hint":
    "Busca de arquivos NZB por endereço e, depois, as demais fontes de download.",
  "dscp.class.api": "Chamadas a indexadores e integrações",
  "dscp.class.api.hint": "Chamadas a indexadores e integrações, e webhooks.",
  "dscp.class.web": "Interface web e respostas da API",
  "dscp.class.web.hint":
    "O que o gonzbd serve aos navegadores e aos apps que usam sua API.",
  "dscp.value.none": "Sem marcação",
  "dscp.value.number": "Número (0 a 63)",
  "dscp.number.aria": "{class}: número DSCP de 0 a 63",
  "dscp.number.invalid": "Digite um número inteiro de 0 a 63",
  "dscp.save": "Salvar marcação de tráfego",
  "dscp.saved": "Marcação de tráfego salva",
  "dscp.footerNote": "As novas conexões usam uma alteração imediatamente",
  "dscp.loadFailed": "Não foi possível carregar a marcação de tráfego",
  "dscp.status.off": "Desligada",
  "dscp.status.pending": "Aguardando uma conexão",
  "dscp.status.ok": "Marcado",
  "dscp.status.refused": "Recusado pelo sistema",
  "dscp.refused.detail":
    "O sistema informou: {error}. O gonzbd continua funcionando, sem marcação.",
  "diagnostics.dscp.title": "Marcação de tráfego (DSCP)",
  "diagnostics.dscp.sub":
    "Se cada tipo de tráfego está marcado e se o sistema aceitou a marca.",
  "diagnostics.dscp.off":
    "A marcação está desligada. Ligue em Configurações, Rede.",
  "diagnostics.dscp.value": "Valor",
  "diagnostics.dscp.counts": "{marked} marcados, {refused} recusados",
  "diagnostics.dscp.settings": "Configurações",
} satisfies Record<keyof typeof dscp, string>;
