import type { v2Settings } from "../en/v2Settings.ts";

// pt-BR. Typed against the English keys: a key missing here fails tsc.
export const ptBrV2Settings = {
  "settings.v2.sub.general":
    "Idioma, aparência, verificação de duplicados e o que os novos downloads fazem",
  "settings.v2.sub.protocols":
    "Ative ou desative cada protocolo e defina o limite de velocidade e as metas de semeadura",
  "settings.v2.sub.storage":
    "Pastas, categorias, regras de ordenação, a pasta monitorada e o que é limpo",
  "settings.v2.sub.pp":
    "O que acontece com um download depois de concluído: reparo, extração e senhas",
  "settings.v2.sub.arr":
    "Conecte seus apps de mídia pelas APIs do SABnzbd e do qBittorrent",
  "settings.v2.sub.notify":
    "Onde o Gonzo avisa o que aconteceu: canais, eventos, alertas de cota, webhooks e push",
  "settings.v2.sub.plugins":
    "Instale plugins, veja o que cada um pode fazer e decida em quais confiar",
  "settings.v2.sub.rss": "Feeds que adicionam downloads sozinhos",
  "settings.v2.sub.users": "Contas, cotas, chaves de API e tokens",
  "settings.v2.sub.network":
    "DNS, proxies, certificados, portas e os endpoints de métricas",
  "settings.v2.sub.backup":
    "Faça backup e restaure a configuração, ou traga de outro cliente",
  "settings.v2.sub.about": "A versão em uso e se há uma mais nova",
  "settings.v2.sub.plugin": "As configurações deste plugin",
  "settings.v2.unsaved.title": "Alterações não salvas",
  "settings.v2.unsaved.save": "Salvar alterações",
  "settings.v2.unsaved.discard": "Descartar alterações",
  "settings.v2.unsaved.section": "Esta seção",
  "settings.v2.leave.title": "Sair sem salvar?",
  "settings.v2.leave.body": "Estes têm alterações não salvas: {names}.",
  "settings.v2.leave.stay": "Ficar aqui",
  "settings.v2.leave.leave": "Sair sem salvar",
  "settings.v2.protocols.title": "Protocolos",
  "settings.v2.protocols.sub":
    "Um protocolo desativado não aceita novas tarefas e as tarefas dele na fila esperam",
  "settings.v2.protocols.col.protocol": "Protocolo",
  "settings.v2.protocols.col.limit": "Limite de velocidade atual",
  "settings.v2.protocols.col.state": "Estado",
  "settings.v2.protocols.use": "Usar {name}",
  "settings.v2.protocols.switchedOn": "{name} ativado",
  "settings.v2.protocols.switchedOff":
    "{name} desativado, as tarefas dele na fila estão pausadas",
  "settings.v2.protocols.loadError": "Não foi possível carregar os protocolos",
  "settings.v2.orphans.title": "Arquivos remanescentes",
  "settings.v2.orphans.sub": "Arquivos que nenhuma tarefa possui",
  "settings.v2.orphans.find": "Procurar remanescentes",
  "settings.v2.orphans.body":
    "Uma simulação lista os arquivos nas pastas de incompletos e temporários e nas pastas de publicação interrompida que nenhuma tarefa possui. Nada é removido até que você marque e confirme.",
} satisfies Record<keyof typeof v2Settings, string>;
