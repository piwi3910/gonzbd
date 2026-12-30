import type { activity } from "../en/activity.ts";

// Brazilian Portuguese. Typed against the English keys: a key missing here fails tsc.
export const ptBRActivity = {
  "activity.hooks.loadFailed":
    "Não foi possível carregar o registro de atividades",
  "activity.hooks.markFailed": "Não foi possível marcar as entradas como lidas",
  "activity.hooks.logFailed": "Não foi possível carregar o log",
  "activity.hooks.levelFailed": "Não foi possível alterar o nível do log",
  "activity.retry.added":
    "{name} falhou; outra versão foi adicionada como {to}",
  "activity.retry.none": "{name} falhou; nenhuma outra versão foi adicionada",
  "activity.retry.openNew": "Abrir o novo trabalho",
  "activity.retry.reason.no_indexers":
    "Nenhum indexador está configurado para pesquisar",
  "activity.retry.reason.indexers_failed": "Nenhum indexador respondeu",
  "activity.retry.reason.no_results": "Os indexadores não encontraram nada",
  "activity.retry.reason.no_match": "Nenhum resultado era a mesma versão",
  "activity.retry.reason.search_failed": "A pesquisa falhou",
  "activity.retry.reason.result_expired":
    "O resultado expirou antes de poder ser adicionado",
  "activity.retry.reason.torrents_off": "O BitTorrent não está ativado aqui",
  "activity.retry.reason.fetch_failed": "Não foi possível obter o torrent",
  "activity.retry.reason.duplicate": "Essa versão já é um trabalho",
  "activity.retry.reason.route_refused":
    "O roteamento da categoria recusou o torrent",
  "activity.retry.reason.add_refused": "O Gonzo recusou adicionar a versão",
  "activity.retry.reason.add_failed": "Falha ao adicionar a versão",
  "activity.retry.reason.interrupted": "O Gonzo parou durante a pesquisa",
  "activity.retry.reason.shutting_down": "O Gonzo estava sendo encerrado",
  "activity.retry.reason.protocol_tried":
    "Esta versão já foi tentada nesse protocolo",
  "activity.source.all": "Todas as origens",
  "activity.source.job": "Tarefa",
  "activity.source.server": "Servidor",
  "activity.source.storage": "Armazenamento",
  "activity.source.scheduler": "Agendador",
  "activity.source.settings": "Configurações",
  "activity.source.audit": "Auditoria",
  "activity.source.notification": "Notificação",
  "activity.source.queue": "Fila",
  "activity.source.rss": "RSS",
  "activity.source.backup": "Backup",
  "activity.source.plugin": "Plugin",
  "activity.day.today": "Hoje · {date}",
  "activity.day.yesterday": "Ontem · {date}",
  "activity.event.jobAdded": "Tarefa adicionada",
  "activity.event.jobFailed": "Tarefa com falha",
  "activity.event.jobNotImported": "Saída não importada",
  "activity.event.jobHeld": "Tarefa retida",
  "activity.event.jobCompleted": "Tarefa concluída",
  "activity.event.diskLow": "Disco abaixo do limite",
  "activity.event.serverDown": "Servidor fora do ar",
  "activity.event.quotaLow": "Cota do servidor",
  "activity.event.queueFinished": "Fila concluída",
  "activity.event.queuePaused": "Fila pausada",
  "activity.event.queueResumed": "Fila retomada",
  "activity.event.updateAvailable": "Atualização disponível",
  "activity.event.backupUploadFailed": "Falha no envio do backup",
  "activity.group.chat": "Chat",
  "activity.group.push": "Push",
  "activity.group.email": "E-mail",
  "activity.group.homeMedia": "Casa e mídia",
  "activity.group.other": "Outros",
  "activity.channel.email": "E-mail (SMTP)",
  "activity.channel.ntfy": "Tópico {topic} em {host}",
  "activity.channel.webhookSigned":
    "POST de JSON para qualquer URL, assinado com HMAC-SHA256",
  "activity.channel.webhook": "POST de JSON para qualquer URL",
  "activity.channel.email.summary": "SMTP via {host}, para {to}",
  "activity.channel.apprise": "POST para um endpoint da API do Apprise",
  "activity.row.markRead.aria": "Marcar como lida: {title}",
  "activity.tabs.all": "Todas",
  "activity.tabs.unread": "Não lidas",
  "activity.tabs.warnings": "Avisos",
  "activity.tabs.errors": "Erros",
  "activity.tabs.audit": "Auditoria",
  "activity.page.eyebrow": "Sistema",
  "activity.page.title": "Registro de atividades",
  "activity.page.sub":
    "Tudo o que o Gonzo fez e tudo o que foi feito nele, das mais recentes para as mais antigas. Segredos são ocultados",
  "activity.page.follow": "Acompanhar ao vivo",
  "activity.page.markAllRead": "Marcar tudo como lido",
  "activity.page.export": "Exportar",
  "activity.list.aria": "Atividade",
  "activity.list.loading": "Carregando o registro de atividades",
  "activity.list.loadEarlier": "Carregar eventos anteriores",
  "activity.filters.search": "Pesquisar eventos",
  "activity.filters.source": "Origem",
  "activity.empty.title": "Nada aconteceu ainda",
  "activity.empty.noMatch": "Nenhuma entrada corresponde",
  "activity.empty.body":
    "Tarefas concluídas, servidores fora do ar, alterações de configurações e logins aparecem aqui.",
  "activity.empty.noMatchBody":
    "Altere a aba, a origem ou a pesquisa para ver mais.",
  "activity.logs.title": "Logs brutos",
  "activity.logs.sub": "JSON estruturado, com segredos ocultados",
  "activity.logs.level": "Nível",
  "activity.logs.empty": "Ainda não há linhas de log neste nível.",
  "activity.logs.debugHint":
    "As linhas de depuração só são mantidas enquanto o log de depuração está ativado.",
  "activity.logs.download": "Baixar logs",
  "activity.logs.debugUntil": "Depuração até {time} · Parar",
  "activity.logs.debug15": "Depurar por 15 min",
  "activity.bell.label": "Notificações",
  "activity.bell.labelUnread": "Notificações, {count} não lidas",
  "activity.bell.panel.aria": "Atividade mais recente",
  "activity.bell.empty": "Nada ainda.",
  "activity.bell.list.aria": "Entradas mais recentes",
  "activity.bell.open": "Abrir o registro de atividades",
  "activity.bell.view": "Ver atividade",
  "activity.event.debridPremium": "Premium do debrid terminando",
  "activity.event.seedingGoal": "Meta de semeadura atingida",
  "activity.event.killSwitch": "Kill switch de torrents",
  "activity.coded.seedingGoal.title": "{name} atingiu sua meta de semeadura",
  "activity.coded.seedingGoal.ratio": "Razão {ratio} atingida.",
  "activity.coded.seedingGoal.time": "Semeado por {minutes} min.",
  "activity.coded.killSwitch.down":
    "Rede de torrents fora do ar: os torrents estão pausados",
  "activity.coded.killSwitch.up":
    "A rede de torrents voltou: os torrents continuam",
  "activity.coded.killSwitch.reason.noInterface":
    "Nenhuma interface de rede foi escolhida.",
  "activity.coded.killSwitch.reason.interfacesUnreadable":
    "Não foi possível listar as interfaces de rede.",
  "activity.coded.killSwitch.reason.interfaceDown":
    "A interface {interface} está desativada.",
  "activity.coded.killSwitch.reason.interfaceNoAddress":
    "A interface {interface} não tem endereço.",
  "activity.coded.killSwitch.reason.interfaceMissing":
    "A interface {interface} não existe.",
  "activity.coded.killSwitch.reason.noProxy":
    "Nenhum proxy SOCKS5 foi definido.",
  "activity.coded.killSwitch.reason.proxyInvalid":
    "O endereço do proxy SOCKS5 é inválido.",
  "activity.coded.killSwitch.reason.proxyUnreachable":
    "O proxy SOCKS5 não responde.",
  "activity.coded.killSwitch.reason.unknown":
    "O caminho de rede não pode ser usado.",
  "activity.coded.debridPremium.ending":
    "{name}: o premium termina em {days, plural, one {# dia} other {# dias}}",
  "activity.coded.debridPremium.today": "{name}: o premium termina hoje",
  "activity.coded.debridPremium.ended": "{name}: o premium terminou",
  "activity.coded.debridPremium.detail":
    "Conta {service} {name}, premium até {date}. Renove-a para que os downloads continuem passando por esta conta.",
  "activity.coded.source.down":
    "{kind, select, debrid {Conta debrid} remote {Fonte remota} http {Site} other {Fonte}} {name}: fora do ar",
  "activity.coded.source.up":
    "{kind, select, debrid {Conta debrid} remote {Fonte remota} http {Site} other {Fonte}} {name}: voltou a funcionar",
  "activity.coded.source.reason.tokenRefused":
    "O serviço recusou o token de API.",
  "activity.coded.source.reason.premiumExpired": "O premium terminou.",
  "activity.coded.source.reason.serviceDown": "O serviço está falhando.",
  "activity.coded.source.reason.unreachable":
    "Não foi possível acessar a fonte.",
  "activity.coded.source.reason.unknown": "Não está funcionando.",
  "activity.event.sourceDown": "Fonte fora do ar ou recuperada",
} satisfies Record<keyof typeof activity, string>;
