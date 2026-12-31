import type { v2Users } from "../en/v2Users.ts";

// Typed against the English keys: a key missing here fails tsc.
export const ptBRV2Users = {
  "v2users.plugins.network.granted":
    "O acesso à rede foi concedido a {count, plural, one {# host} other {# hosts}}.",
  "v2users.plugins.network.none": "Nenhum acesso à rede concedido.",
  "v2users.plugins.unsigned.on": "Plugins não assinados são permitidos",
  "v2users.plugins.unsigned.off": "Plugins não assinados são recusados",
  "v2users.plugins.policy.title": "Política de plugins",
  "v2users.plugins.policy.sub":
    "Os plugins rodam isolados e somente com as permissões que você aprovou",
  "v2users.import.title": "Importar de outro aplicativo",
  "v2users.import.sub":
    "Somente configurações: servidores, chaves, categorias e pastas. A fila, os downloads parciais e o histórico nunca são importados.",
  "v2users.import.qbittorrent":
    "qBittorrent.conf e categories.json: categorias, caminhos de salvamento, limites de velocidade e de semeadura",
  "v2users.import.nzbget":
    "nzbget.conf: servidores, categorias, pastas e limite de velocidade",
  "v2users.import.transmission":
    "settings.json: pastas, limites de velocidade e o agendamento de velocidade alternativa",
  "v2users.import.jdownloader":
    "A pasta cfg: pasta de download, limite de velocidade e downloads simultâneos",
  "v2users.import.go": "Importar",
  "v2users.import.goAria": "Importar do {client}",
} satisfies Record<keyof typeof v2Users, string>;
