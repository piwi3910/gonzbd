import type { settingsA } from "../en/settingsA.ts";

// Brazilian Portuguese. Typed against the English keys: a key missing here fails tsc.
export const ptBRSettingsA = {
  "settings.general.title": "Geral",
  "settings.general.description":
    "Como esta instalação se chama e como informa a hora",
  "settings.general.what": "as configurações gerais",
  "settings.general.save": "Salvar configurações gerais",
  "settings.general.saved": "Configurações gerais salvas",
  "settings.general.baseUrlRestart":
    "A URL base passa a valer depois que o Gonzo reiniciar",
  "settings.general.restartTitle": "Reinicie o Gonzo para aplicar a URL base",
  "settings.general.restartBody":
    "O Gonzo está servindo em {running} agora; a URL base salva é {saved}.",
  "settings.general.instanceName": "Nome da instância",
  "settings.general.instanceName.hint": "Exibido no título da aba do navegador",
  "settings.general.timeZone": "Fuso horário",
  "settings.general.timeZone.hint":
    "O fuso horário do Agendador: regras de agendamento, férias e o backup noturno também o usam. Vale imediatamente",
  "settings.general.timeZone.now": "Hora atual no fuso horário",
  "settings.general.useHost": "Usar o fuso horário do host do contêiner",
  "settings.general.useHost.hint":
    "Seguir o fuso do host ou do contêiner (a variável TZ, senão /etc/localtime) em vez de escolher um. Agora é {zone}",
  "settings.general.startPaused": "Iniciar novos downloads pausados",
  "settings.general.startPaused.hint":
    "Os downloads adicionados pelo aplicativo web, pela extensão do navegador ou pela API nativa ficam esperando na fila até você retomá-los, a menos que a requisição diga o contrário. Downloads adicionados pelas APIs compatíveis com SABnzbd e qBittorrent, feeds RSS e a pasta monitorada continuam começando na hora",
  "settings.general.allowUnsignedPlugins": "Permitir plugins não assinados",
  "settings.general.allowUnsignedPlugins.hint":
    "Desativado: um plugin só pode ser instalado ou atualizado a partir de um pacote assinado com uma chave confiável. Os plugins já instalados continuam funcionando",
  "settings.general.baseUrl": "URL base",
  "settings.general.baseUrl.provisioned":
    "Definida com GONZO_BASE_URL ou no arquivo de configuração; altere lá",
  "settings.general.baseUrl.hint":
    "O caminho em que o Gonzo é servido, como /gonzo. Vazio serve na raiz. Vale após reiniciar",
  "settings.general.speedUnits": "Unidades de velocidade",
  "settings.general.speedUnits.hint":
    "Toda velocidade é exibida e digitada em bytes (KiB/s, MiB/s, GiB/s) ou em bits (Kbit/s, Mbit/s, Gbit/s), conforme a sua linha é vendida. 1 Mbit/s são 1.000.000 de bits por segundo. Escolha sua, salva assim que você a seleciona",
  "settings.general.speedUnits.bytes": "Bytes (MiB/s)",
  "settings.general.speedUnits.bits": "Bits (Mbit/s)",
  "settings.general.speedUnits.saved": "Unidades de velocidade salvas",
  "settings.general.language": "Idioma",
  "settings.general.language.hint":
    "O idioma da interface. Automático segue o seu navegador. Escolha sua, salva assim que você a seleciona. As mensagens que o servidor escreve, como o motivo detalhado de uma falha de tarefa, continuam em inglês",
  "settings.general.language.auto": "Automático (navegador)",
  "settings.general.language.saved": "Idioma salvo",
  "settings.panes.general": "Geral",
  "settings.panes.downloads": "Downloads",
  "settings.panes.storage": "Armazenamento e categorias",
  "settings.panes.pp": "Pós-processamento",
  "settings.panes.integrations": "Acesso à API",
  "settings.panes.notifications": "Notificações",
  "settings.panes.webhooks": "Integrações de terceiros",
  "settings.panes.app": "App para celular e desktop",
  "settings.panes.metrics": "Métricas",
  "settings.panes.watch": "Pasta monitorada",
  "settings.panes.rss": "Feeds RSS",
  "settings.panes.users": "Usuários",
  "settings.panes.network": "Rede e proxy",
  "settings.panes.backup": "Backup e importação",
  "settings.panes.appearance": "Aparência",
  "settings.panes.about": "Sobre e atualizações",
  "settings.panes.settings": "Configurações",
  "settings.panes.group.core": "Essencial",
  "settings.panes.group.connect": "Conexão",
  "settings.panes.group.security": "Segurança",
  "settings.panes.group.system": "Sistema",
  "settings.common.loadingWhat": "Carregando {what}",
  "settings.common.couldNotLoad": "Não foi possível carregar {what}",
  "settings.common.notAvailableYet": "{title} ainda não está disponível",
  "settings.aboutPane.checkOff": "A verificação está desligada",
  "settings.aboutPane.notChecked": "Ainda não verificado",
  "settings.aboutPane.firstCheck": "A primeira verificação ocorre em breve",
  "settings.aboutPane.available": "A versão {latest} está disponível",
  "settings.aboutPane.upToDate": "Você está atualizado ({version})",
  "settings.aboutPane.noInfo": "Ainda não há informações de lançamento",
  "settings.aboutPane.releaseNotes": "Notas da versão",
  "settings.aboutPane.lastChecked": "Última verificação {when}",
  "settings.aboutPane.lastCheckedFailed":
    "Última verificação {when}; não foi possível alcançar o servidor de lançamentos",
  "settings.aboutPane.what": "os detalhes da versão",
  "settings.aboutPane.checkOn": "Verificação de atualizações ativada",
  "settings.aboutPane.checkTurnedOff": "Verificação de atualizações desativada",
  "settings.aboutPane.alertTitle": "O Gonzo {latest} está disponível",
  "settings.aboutPane.alertBody": "Você está executando a {version}.",
  "settings.aboutPane.backUpNow": "Fazer backup agora",
  "settings.aboutPane.backUpPassphrase": "Backup com frase secreta",
  "settings.aboutPane.installsNothing":
    "O Gonzo não instala nada sozinho. Faça o backup primeiro e depois reimplante a nova imagem por conta própria.",
  "settings.aboutPane.version.title": "Versão",
  "settings.aboutPane.version.description": "A build em execução agora",
  "settings.aboutPane.commit": "Commit",
  "settings.aboutPane.buildDate": "Data da build",
  "settings.aboutPane.goVersion": "Versão do Go",
  "settings.aboutPane.platform": "Plataforma",
  "settings.aboutPane.data.title": "Créditos dos dados",
  "settings.aboutPane.data.description":
    "Dados que acompanham o Gonzo, com o crédito que a licença deles exige.",
  "settings.aboutPane.geoCredit": "Geolocalização de IP por {source}",
  "settings.aboutPane.geo": "IP para país",
  "settings.aboutPane.geo.hint":
    "Situa os pares de torrent em um país sem consultar um serviço externo. Licença CC BY 4.0.",
  "settings.aboutPane.geoBuilt": "Banco de dados de {month}",
  "settings.aboutPane.geoMissing": "Não incluído nesta versão",
  "settings.aboutPane.updates.title": "Atualizações",
  "settings.aboutPane.updates.description":
    "Saiba quando um novo lançamento é publicado",
  "settings.aboutPane.check": "Verificar novos lançamentos",
  "settings.aboutPane.check.hint":
    "Desligado por padrão. Quando ligado, o Gonzo consulta os lançamentos do projeto no GitHub uma vez por dia, pelo proxy de saída se houver um. A requisição leva apenas gonzo/<version>; nada sobre você ou esta instalação. Ative o evento Atualização disponível em Notificações para ser avisado",
  "settings.aboutPane.latest": "Último lançamento",
  "settings.appearancePane.theme.system": "Sistema",
  "settings.appearancePane.theme.light": "Claro",
  "settings.appearancePane.theme.dark": "Escuro",
  "settings.appearancePane.density.comfortable": "Confortável",
  "settings.appearancePane.density.compact": "Compacta",
  "settings.appearancePane.saved": "Aparência salva",
  "settings.appearancePane.title": "Aparência",
  "settings.appearancePane.description":
    "Como o Gonzo aparece para você. Cada usuário mantém a sua",
  "settings.appearancePane.save": "Salvar aparência",
  "settings.appearancePane.footerNote": "Salvo na sua conta",
  "settings.appearancePane.theme": "Tema",
  "settings.appearancePane.theme.hint":
    "Sistema segue a configuração de claro ou escuro deste dispositivo",
  "settings.appearancePane.density": "Densidade",
  "settings.appearancePane.density.hint":
    "Compacta cabe mais linhas em uma tela",
  "settings.appearancePane.showResources":
    "Mostrar CPU e memória na barra superior",
  "settings.appearancePane.showResources.hint":
    "Ao lado da velocidade de download, em telas largas; abre os Diagnósticos",
  "settings.appearancePane.showTorrentFiles":
    "Escolher os arquivos ao adicionar um torrent",
  "settings.appearancePane.showTorrentFiles.hint":
    "A janela Adicionar download mostra os arquivos de um torrent, ou de um link magnet assim que seus metadados chegam. Desativado, todos os arquivos são adicionados, exceto os que as regras de extensões indesejadas deixam de fora, como faz uma adição pela API.",
  "settings.appSection.qrTooLong": "O endereço é longo demais para um QR code.",
  "settings.appSection.loadFailed":
    "Não foi possível carregar as configurações de push",
  "settings.appSection.pushOn": "O push está ligado neste dispositivo",
  "settings.appSection.pushOnBody": "{device} receberá notificações.",
  "settings.appSection.pushOff": "O push está desligado neste dispositivo",
  "settings.appSection.turnOnFailed": "Não foi possível ligar o push",
  "settings.appSection.turnOffFailed": "Não foi possível desligar o push",
  "settings.appSection.testSent":
    "Teste enviado para {count, plural, one {# dispositivo} other {# dispositivos}}",
  "settings.appSection.testPartial":
    "O teste chegou a {sent} de {total} dispositivos",
  "settings.appSection.testPartialBody":
    "Um dispositivo que continua inacessível é removido quando o serviço de push dele informa que expirou.",
  "settings.appSection.testFailed": "O push de teste falhou",
  "settings.appSection.removed": "{device} removido",
  "settings.appSection.removeFailed": "Não foi possível remover {device}",
  "settings.appSection.quietSaved": "Horário silencioso salvo",
  "settings.appSection.quietOff": "Horário silencioso desligado",
  "settings.appSection.noDevice":
    "Nenhum dispositivo inscrito. Ligue para receber notificações aqui.",
  "settings.appSection.devicesSubscribed":
    "{count, plural, one {# dispositivo inscrito} other {# dispositivos inscritos}} · {names}",
  "settings.appSection.title": "App para celular e desktop",
  "settings.appSection.description":
    "Instale o Gonzo pelo navegador; sem loja de apps",
  "settings.appSection.install": "Instalar como app",
  "settings.appSection.install.hint":
    "Abra esta página no celular e escolha Adicionar à Tela de Início",
  "settings.appSection.showQr": "Mostrar QR code",
  "settings.appSection.push": "Notificações push",
  "settings.appSection.sendTest": "Enviar teste",
  "settings.appSection.pushAria": "Push",
  "settings.appSection.quiet": "Horário silencioso",
  "settings.appSection.quiet.hint":
    "Sem push entre estes horários, exceto falhas",
  "settings.appSection.thisDevice": "{device} (este dispositivo)",
  "settings.appSection.lastPush": "último push {time}",
  "settings.appSection.lastPushFailed": "o último push falhou: {error}",
  "settings.appSection.noAnswer": "sem resposta",
  "settings.appSection.noPushYet": "nenhum push enviado ainda",
  "settings.appSection.removeDevice": "Remover {device}",
  "settings.appSection.qr.description":
    "Escaneie com a câmera do celular e escolha Adicionar à Tela de Início.",
  "settings.appSection.qr.aria": "QR code de {address}",
  "settings.appSection.notHttps":
    "Este endereço não é HTTPS, então um celular o instala como um favorito e não pode receber push. Abra o Gonzo por HTTPS para ter o app completo.",
  "settings.backupKeyCard.copied": "Chave de backup copiada",
  "settings.backupKeyCard.couldNotCopy": "Não foi possível copiar",
  "settings.backupKeyCard.couldNotShow":
    "Não foi possível mostrar a chave de backup",
  "settings.backupKeyCard.copyByHand":
    "Selecione a chave e copie-a manualmente.",
  "settings.backupKeyCard.title": "Chave de backup",
  "settings.backupKeyCard.keyId": "ID da chave {id}",
  "settings.backupKeyCard.download": "Baixar",
  "settings.backupKeyCard.keepCopy": "Guarde uma cópia em outro lugar",
  "settings.backupKeyCard.keepCopy.body":
    "Guarde esta chave fora deste servidor, em um gerenciador de senhas, por exemplo. Os backups protegidos com ela não podem ser restaurados em outra máquina, nem depois de perder a pasta de estado, sem ela.",
  "settings.backupKeyCard.sub":
    "Todo backup contém os segredos, criptografados com a chave de backup desta instância",
  "settings.backupKeyCard.showButton": "Mostrar chave de backup",
  "settings.backupKeyCard.keyIdNote": "ID da chave",
  "settings.backupKeyCard.note":
    "Guarde uma cópia da chave em outro lugar que não este servidor. Sem ela, os segredos de um backup não podem ser restaurados em outra máquina, nem depois de perder a pasta de estado. Um backup protegido com uma frase secreta precisa dessa frase secreta.",
  "settings.backup.kind.manual": "Manual",
  "settings.backup.kind.nightly": "Noturno",
  "settings.backup.kind.before_upgrade": "Antes da atualização",
  "settings.backup.kind.before_import": "Antes da importação",
  "settings.backup.kind.before_restore": "Antes da restauração",
  "settings.backup.today": "Hoje {time}",
  "settings.backup.yesterday": "Ontem {time}",
  "settings.backup.dayTime": "{date} {time}",
  "settings.backup.andMore": "{shown} e mais {count}",
  "settings.backup.cmp.counts": "{backup} no backup · {now} agora",
  "settings.backup.cmp.wouldBeRemoved": "{names} seriam removidos",
  "settings.backup.cmp.wouldComeBack": "{names} voltariam",
  "settings.backup.cmp.keysChanged":
    "{backup} no backup · {now} agora: {changed} mudariam",
  "settings.backup.cmp.catsChanged":
    "{backup} no backup · {now} agora, {changed} alteradas",
  "settings.backup.cmp.history": "{backup} linhas no backup · {now} agora",
  "settings.backup.cmp.servers": "Servidores",
  "settings.backup.cmp.categories": "Categorias",
  "settings.backup.cmp.apiKeys": "Chaves de API",
  "settings.backup.cmp.historyLabel": "Histórico",
  "settings.backupPane.step.check": "Verificar arquivo",
  "settings.backupPane.step.compare": "Comparar",
  "settings.backupPane.step.restore": "Restaurar",
  "settings.backupPane.step.recheck": "Reverificar fila",
  "settings.backupPane.passphrase.tooShort": "Use pelo menos {min} caracteres.",
  "settings.backupPane.passphrase.mismatch":
    "As duas frases secretas não são iguais.",
  "settings.backupPane.passphrase.title": "Proteger com uma frase secreta",
  "settings.backupPane.passphrase.confirm": "Fazer backup com frase secreta",
  "settings.backupPane.passphrase.note":
    "As senhas dos servidores e as chaves de API deste backup são criptografadas com uma chave gerada a partir desta frase secreta, no lugar da chave de backup desta instância, para que o backup possa ser restaurado em outra máquina. O Gonzo não a guarda: sem ela, esses segredos não podem ser recuperados. Todo o resto do backup não é criptografado.",
  "settings.backupPane.passphrase": "Frase secreta",
  "settings.backupPane.passphrase.repeat": "Repita a frase secreta",
  "settings.backupPane.made": "Backup feito",
  "settings.backupPane.madeSealed":
    "{name} (segredos protegidos com a sua frase secreta)",
  "settings.backupPane.failed": "O backup falhou",
  "settings.backupPane.couldNotDownload": "Não foi possível baixar",
  "settings.backupPane.deleted": "Backup excluído",
  "settings.backupPane.couldNotDelete": "Não foi possível excluir",
  "settings.backupPane.restored": "Backup restaurado",
  "settings.backupPane.title": "Backups",
  "settings.backupPane.sub":
    "Configurações, servidores, chaves, categorias, agendamentos e histórico, com os segredos criptografados pela chave de backup desta instância. Nunca os downloads em si.",
  "settings.backupPane.sealInstead": "Proteger com uma frase secreta",
  "settings.backupPane.backUpNow": "Fazer backup agora",
  "settings.backupPane.what": "os backups",
  "settings.backupPane.empty":
    "Nenhum backup ainda. Fazer backup agora cria o primeiro.",
  "settings.backupPane.newestFirst": "Backups, os mais recentes primeiro",
  "settings.backupPane.col.file": "Arquivo",
  "settings.backupPane.col.made": "Feito",
  "settings.backupPane.col.size": "Tamanho",
  "settings.backupPane.col.kind": "Tipo",
  "settings.backupPane.col.actions": "Ações",
  "settings.backupPane.downloadFile": "Baixar {name}",
  "settings.backupPane.restoreFile": "Restaurar {name}",
  "settings.backupPane.deleteFile": "Excluir {name}",
  "settings.backupPane.restoreTitle": "Restaurar {name}?",
  "settings.backupPane.restoreMeta": "Feito {when} · Gonzo v{version}",
  "settings.backupPane.restoreButton": "Restaurar",
  "settings.backupPane.checking": "Verificando o arquivo…",
  "settings.backupPane.cannotRestore": "Este backup não pode ser restaurado",
  "settings.backupPane.pauseTitle": "Os downloads pausam durante a restauração",
  "settings.backupPane.pauseBody":
    "Cerca de {seconds} segundos. As tarefas que estão na fila agora são mantidas e reverificadas depois; os arquivos no disco não são tocados. Um backup do estado atual é feito antes.",
  "settings.backupPane.plainTitle": "Este backup contém segredos",
  "settings.backupPane.plainBody":
    "As senhas dos servidores e as chaves de API estão no arquivo como texto simples, sem criptografia. Ele foi feito por um Gonzo mais antigo. A restauração substitui as que estão em uso agora.",
  "settings.backupPane.secretsBackTitle": "Os segredos também voltam",
  "settings.backupPane.secretsBackBody":
    "Eles são criptografados com a chave de backup desta instância, então as senhas dos servidores e as chaves de API são restauradas sem perguntar.",
  "settings.backupPane.keyForSecrets": "Chave de backup dos segredos",
  "settings.backupPane.keyForSecrets.placeholder":
    "Cole a chave de backup, ou deixe vazio para restaurar tudo menos os segredos",
  "settings.backupPane.passForSecrets": "Frase secreta dos segredos",
  "settings.backupPane.passForSecrets.placeholder":
    "Deixe vazio para restaurar tudo menos os segredos",
  "settings.backupPane.restoring":
    "Restaurando. Os downloads ficam pausados até terminar.",
  "settings.backupPane.doneTitle": "Restaurado",
  "settings.backupPane.doneBody":
    "Um backup do estado anterior está {previous}. {count, plural, one {# tarefa da fila foi reverificada} other {# tarefas da fila foram reverificadas}}{pause, select, paused {; os downloads continuam pausados como estavam.} resumed {; os downloads foram retomados.} other {.}}{secrets, select, restored { As senhas dos servidores e as chaves de API foram restauradas do backup.} kept { As senhas dos servidores e as chaves de API em uso antes foram mantidas.} other {}}",
  "settings.backupPane.keptWord": "mantido",
  "settings.backupPane.deleteTitle": "Excluir {name}?",
  "settings.backupPane.deleteButton": "Excluir backup",
  "settings.backupPane.deleteBody":
    "O arquivo é removido deste servidor. Os arquivos baixados não são afetados.",
  "settings.backupPane.auto.what": "as configurações de backup automático",
  "settings.backupPane.auto.timeError":
    "Use HH:MM em 24 horas, por exemplo 12:00.",
  "settings.backupPane.auto.daysError":
    "Digite um número inteiro de dias, 1 ou mais.",
  "settings.backupPane.auto.folderError":
    "Use um caminho absoluto, que comece com /.",
  "settings.backupPane.auto.saved": "Backups automáticos salvos",
  "settings.backupPane.auto.title": "Backups automáticos",
  "settings.backupPane.auto.saveAria": "Salvar backups automáticos",
  "settings.backupPane.auto.nightly": "Toda noite às",
  "settings.backupPane.auto.nightly.hint":
    "Deixe vazio para não fazer backup noturno. Também é feito antes de toda importação e restauração",
  "settings.backupPane.auto.timeAria": "Hora do backup",
  "settings.backupPane.auto.keep": "Manter por",
  "settings.backupPane.auto.keep.hint":
    "Dias em que um backup noturno é mantido; os backups manuais ficam até você excluí-los",
  "settings.backupPane.auto.daysAria": "Dias a manter",
  "settings.backupPane.auto.folder": "Pasta",
  "settings.backupPane.auto.folder.hint":
    "No volume de estado, a menos que você escolha outra",
  "settings.backupPane.auto.folderAria": "Pasta de backup",
  "settings.backupPane.import.none": "Nenhuma importação ainda.",
  "settings.backupPane.import.rolledBack": "revertida",
  "settings.backupPane.import.rollbackKept": "cópia de reversão mantida",
  "settings.backupPane.import.noRollback": "não pode mais ser revertida",
  "settings.backupPane.import.last":
    "Última importação {when} · {servers} servidores, {keys} chaves, {categories} categorias · {state}",
  "settings.backupPane.import.loadFailed":
    "Não foi possível carregar a última importação.",
  "settings.backupPane.import.title": "Importar do SABnzbd",
  "settings.backupPane.import.sub":
    "Servidores, chaves, categorias e caminhos; nunca a fila ou o histórico",
  "settings.backupPane.import.open": "Abrir importação",
  "settings.categoriesCard.noCap": "Sem limite",
  "settings.categoriesCard.custom": "Personalizado…",
  "settings.categoriesCard.aliases.tooMany":
    "Uma categoria aceita no máximo 50 aliases.",
  "settings.categoriesCard.aliases.tooLong":
    '"{alias}…" tem mais de 100 caracteres.',
  "settings.categoriesCard.aliases.twice": '"{alias}" está listado duas vezes.',
  "settings.categoriesCard.couldNotReorder": "Não foi possível reordenar",
  "settings.categoriesCard.nameRequired":
    "Digite um nome para a categoria, como tv ou movies.",
  "settings.categoriesCard.nameExists":
    "Já existe uma categoria com este nome. Edite-a pela lista.",
  "settings.categoriesCard.capError":
    "Digite uma velocidade em {unit}, como {example}.",
  "settings.categoriesCard.saved": "Categoria {name} salva",
  "settings.categoriesCard.deleted": "Categoria {name} excluída",
  "settings.categoriesCard.moved":
    "{count, plural, one {# tarefa movida} other {# tarefas movidas}} para {target}.",
  "settings.categoriesCard.movedDefault":
    "{count, plural, one {# tarefa movida} other {# tarefas movidas}} para a categoria padrão.",
  "settings.categoriesCard.couldNotDelete": "Não foi possível excluir {name}",
  "settings.categoriesCard.what": "as categorias",
  "settings.categoriesCard.title": "Categorias",
  "settings.categoriesCard.sub":
    "A ordem define a precedência quando uma tarefa corresponde a várias; arraste para reordenar. Os apps que usam a API escolhem uma categoria pelo nome.",
  "settings.categoriesCard.add": "Adicionar categoria",
  "settings.categoriesCard.byPrecedence": "Categorias em ordem de precedência",
  "settings.categoriesCard.col.order": "Ordem",
  "settings.categoriesCard.col.category": "Categoria",
  "settings.categoriesCard.col.folder": "Pasta",
  "settings.categoriesCard.col.priority": "Prioridade",
  "settings.categoriesCard.col.pp": "Pós-processamento",
  "settings.categoriesCard.col.cap": "Limite de velocidade",
  "settings.categoriesCard.col.unpack": "Extração",
  "settings.categoriesCard.col.actions": "Ações",
  "settings.categoriesCard.defaultChip": "* padrão",
  "settings.categoriesCard.completeFolder": "(pasta de concluídos)",
  "settings.categoriesCard.directUnpack": "Extração direta",
  "settings.categoriesCard.editCategory": "Editar a categoria {name}",
  "settings.categoriesCard.deleteCategory": "Excluir a categoria {name}",
  "settings.categoriesCard.newCategory": "Nova categoria",
  "settings.categoriesCard.editTitle": "Editar categoria · {name}",
  "settings.categoriesCard.defaultWord": "padrão",
  "settings.categoriesCard.editor.description":
    "Vale para novas tarefas; as tarefas em andamento mantêm as configurações delas",
  "settings.categoriesCard.moveUp": "Mover para cima",
  "settings.categoriesCard.moveDown": "Mover para baixo",
  "settings.categoriesCard.saveAria": "Salvar categoria",
  "settings.categoriesCard.name": "Nome",
  "settings.categoriesCard.name.defaultHint":
    "A categoria padrão não pode ser renomeada nem excluída",
  "settings.categoriesCard.name.hint":
    "Uma categoria não pode ser renomeada; exclua-a e adicione uma nova",
  "settings.categoriesCard.outputFolder": "Pasta de saída",
  "settings.categoriesCard.outputFolder.hint": "Dentro da pasta de concluídos",
  "settings.categoriesCard.defaultPriority": "Prioridade padrão",
  "settings.categoriesCard.capLabel": "Limite de velocidade desta categoria",
  "settings.categoriesCard.capHint": "O limite global continua valendo",
  "settings.categoriesCard.customCap":
    "Limite de velocidade personalizado ({unit})",
  "settings.categoriesCard.pp": "Pós-processamento",
  "settings.categoriesCard.encrypted": "Arquivos compactados criptografados",
  "settings.categoriesCard.duplicates": "Duplicados",
  "settings.categoriesCard.followDefault": "Seguir o padrão ({value})",
  "settings.categoriesCard.debrid": "Enviar torrents ao debrid",
  "settings.categoriesCard.debrid.none": "Não usar debrid",
  "settings.categoriesCard.debrid.hint":
    "Os torrents e links magnet desta categoria vão para esta conta debrid em vez de serem recusados.",
  "settings.categoriesCard.torbox": "TorBox Usenet",
  "settings.categoriesCard.torbox.hint":
    "Envia o NZB e o nome dele para o TorBox, que o busca e disponibiliza os arquivos por HTTPS. O fallback só faz isso quando os seus servidores não conseguem concluir o trabalho ou nenhum está configurado.",
  "settings.categoriesCard.torbox.off": "Desligado",
  "settings.categoriesCard.torbox.fallback": "Fallback",
  "settings.categoriesCard.torbox.always": "Sempre",
  "settings.categoriesCard.torboxAccount": "Conta TorBox",
  "settings.categoriesCard.torboxAccount.auto": "Automática",
  "settings.categoriesCard.debridUncached": "Se não estiver em cache",
  "settings.categoriesCard.debridUncached.hint":
    "O que acontece com um torrent desta categoria quando o serviço debrid não o tem em cache.",
  "settings.categoriesCard.debridUnknown": "Se o serviço não souber dizer",
  "settings.categoriesCard.debridUnknown.hint":
    "O mesmo quando o serviço não tem verificação de cache (Real-Debrid, AllDebrid), a verificação falha ou o torrent não tem hash de informação. Nunca segura o download.",
  "settings.categoriesCard.debridPolicy.debrid": "Enviar ao debrid mesmo assim",
  "settings.categoriesCard.debridPolicy.torrent":
    "Baixar com o cliente BitTorrent",
  "settings.categoriesCard.debridPolicy.refuse": "Recusar",
  "settings.categoriesCard.debridPolicy.asUncached":
    "Tratar como fora do cache",
  "settings.categoriesCard.debridPolicy.custom":
    "Ordem personalizada (definida pela API)",
  "settings.categoriesCard.matchNames": "Corresponder nomes",
  "settings.categoriesCard.matchNames.hint":
    "Usado quando uma tarefa chega sem categoria",
  "settings.categoriesCard.aliasesLabel": "Aliases",
  "settings.categoriesCard.aliases.hint":
    "Outros nomes para esta categoria, como a categoria ou o número de um indexador. Use * para qualquer texto e ? para um caractere; maiúsculas e minúsculas são ignoradas. O nome exato da categoria vence, depois a primeira categoria da lista com um alias correspondente.",
  "settings.categoriesCard.direct": "Extração direta",
  "settings.categoriesCard.direct.hint":
    "Extrai os arquivos compactados enquanto o restante é baixado; termina antes em tarefas grandes, usa mais E/S de disco",
  "settings.categoriesCard.direct.followHint":
    "Segue o padrão do painel Pós-processamento. Extrai os arquivos compactados enquanto o restante é baixado; termina antes em tarefas grandes, usa mais E/S de disco",
  "settings.categoriesCard.deobfuscate": "Renomear arquivos ofuscados",
  "settings.categoriesCard.deobfuscate.hint":
    "Restaura os nomes reais a partir dos cabeçalhos dos arquivos compactados, do assunto do NZB e do tipo de arquivo",
  "settings.categoriesCard.deobfuscate.followHint":
    "Segue o padrão do painel Pós-processamento. Restaura os nomes reais a partir dos cabeçalhos dos arquivos compactados, do assunto do NZB e do tipo de arquivo",
  "settings.categoriesCard.samples": "Remover arquivos de amostra",
  "settings.categoriesCard.samples.hint":
    "Exclui arquivos de amostra e de prova muito menores que o vídeo principal",
  "settings.categoriesCard.samples.followHint":
    "Segue o padrão do painel Pós-processamento. Exclui arquivos de amostra e de prova muito menores que o vídeo principal",
  "settings.categoriesCard.hardlink":
    "Criar hard links dos arquivos concluídos durante o download",
  "settings.categoriesCard.hardlink.notPossible":
    "Não é possível agora: {reason}",
  "settings.categoriesCard.hardlink.hint":
    "Cria links dos arquivos verificados que não são arquivos compactados na pasta da tarefa em Concluídos enquanto o restante é baixado; removidos de novo se a tarefa falhar",
  "settings.categoriesCard.hardlink.followHint":
    "Segue o padrão do painel Pós-processamento. Cria links dos arquivos verificados que não são arquivos compactados na pasta da tarefa em Concluídos enquanto o restante é baixado; removidos de novo se a tarefa falhar",
  "settings.categoriesCard.sbl":
    "Sempre começar antes das categorias de prioridade menor",
  "settings.categoriesCard.deleteTitle": "Excluir a categoria {name}?",
  "settings.categoriesCard.deleteButton": "Excluir categoria",
  "settings.categoriesCard.deleteBody":
    "Os downloads já concluídos não são tocados. Os downloads na fila ou ativos desta categoria passam para:",
  "settings.categoriesCard.moveTo": "Mover os downloads da fila para",
  "settings.categoriesCard.defaultCategory": "Categoria padrão",
  "settings.clientKeysBox.couldNotCopy": "Não foi possível copiar",
  "settings.clientKeysBox.copied": "Chave copiada",
  "settings.clientKeysBox.copyByHand":
    "Selecione a chave e copie-a manualmente.",
  "settings.clientKeysBox.newKeyFor": "Nova chave para {name}",
  "settings.clientKeysBox.keyFor": "Chave de {name}",
  "settings.clientKeysBox.shownOnce":
    "Copie agora. Ela é exibida apenas uma vez; o Gonzo guarda só um hash e não pode mostrá-la de novo.",
  "settings.clientKeysBox.copyKey": "Copiar chave",
  "settings.clientKeysBox.apiKey": "Chave de API",
  "settings.clientKeysBox.rotatedHint":
    "A chave antiga deixou de funcionar. Entregue esta ao app.",
  "settings.clientKeysBox.newHint":
    "Entregue esta chave ao app como a chave de API dele.",
  "settings.clientKeysBox.nameRequired":
    "Dê um nome ao app que usará esta chave",
  "settings.clientKeysBox.new.title": "Nova chave",
  "settings.clientKeysBox.new.description":
    "Uma chave por app, para que cada um possa ser desligado ou renovado separadamente.",
  "settings.clientKeysBox.create": "Criar chave",
  "settings.clientKeysBox.app": "App",
  "settings.clientKeysBox.app.placeholder": "Ferramenta ou app",
  "settings.clientKeysBox.can": "Pode",
  "settings.clientKeysBox.couldNotEnable": "Não foi possível ativar {name}",
  "settings.clientKeysBox.couldNotDisable": "Não foi possível desativar {name}",
  "settings.clientKeysBox.revokedToast": "A chave de {name} foi revogada",
  "settings.clientKeysBox.title": "Chaves de API por app",
  "settings.clientKeysBox.sub":
    "Uma chave por cliente, para que um app nunca possa remover o que outro adicionou. Cada chave só vê e altera as próprias tarefas, a menos que tenha acesso total.",
  "settings.clientKeysBox.newKey": "Nova chave",
  "settings.clientKeysBox.what": "as chaves de API",
  "settings.clientKeysBox.empty":
    "Nenhuma chave por app ainda. Nova chave cria a primeira.",
  "settings.clientKeysBox.col.app": "App",
  "settings.clientKeysBox.col.key": "Chave",
  "settings.clientKeysBox.col.can": "Pode",
  "settings.clientKeysBox.col.lastUsed": "Último uso",
  "settings.clientKeysBox.col.on": "Ativa",
  "settings.clientKeysBox.col.actions": "Ações",
  "settings.clientKeysBox.neverUsed": "nunca usada",
  "settings.clientKeysBox.enable": "Ativar {name}",
  "settings.clientKeysBox.rotate": "Renovar {name}",
  "settings.clientKeysBox.revoke": "Revogar {name}",
  "settings.clientKeysBox.rotateTitle": "Renovar a chave de {name}?",
  "settings.clientKeysBox.rotateButton": "Renovar chave",
  "settings.clientKeysBox.rotateBody":
    "A chave atual deixa de funcionar imediatamente. {name} precisa receber a nova.",
  "settings.clientKeysBox.revokeTitle": "Revogar a chave de {name}?",
  "settings.clientKeysBox.revokeButton": "Revogar chave",
  "settings.clientKeysBox.revokeBody":
    "A chave deixa de funcionar imediatamente e não pode ser recuperada; crie uma nova chave se {name} precisar de acesso de novo.",
  "settings.apiTokensBox.copied": "{what} copiado",
  "settings.apiTokensBox.couldNotCopy": "Não foi possível copiar",
  "settings.apiTokensBox.copyByHand":
    "Selecione o {what} e copie-o manualmente.",
  "settings.apiTokensBox.whatToken": "Token",
  "settings.apiTokensBox.whatTokenLower": "token",
  "settings.apiTokensBox.tokenTitle": "Token {name}",
  "settings.apiTokensBox.shownOnce":
    "Copie agora. Ele é exibido apenas uma vez; o Gonzo guarda só um hash e não pode mostrá-lo de novo.",
  "settings.apiTokensBox.copyToken": "Copiar token",
  "settings.apiTokensBox.apiToken": "Token de API",
  "settings.apiTokensBox.bearerHint":
    "Envie-o como Authorization: Bearer, nunca no endereço.",
  "settings.apiTokensBox.tryIt": "Experimente",
  "settings.apiTokensBox.nameRequired": "Dê um nome a quem usará este token",
  "settings.apiTokensBox.new.title": "Novo token",
  "settings.apiTokensBox.new.description":
    "Um token age como você e nunca faz mais do que a sua função permite.",
  "settings.apiTokensBox.create": "Criar token",
  "settings.apiTokensBox.name": "Nome",
  "settings.apiTokensBox.name.placeholder": "Script ou ferramenta",
  "settings.apiTokensBox.can": "Pode",
  "settings.apiTokensBox.viewerHint":
    "Um visualizador só pode criar tokens de leitura.",
  "settings.apiTokensBox.expires": "Expira",
  "settings.apiTokensBox.revokedToast": "O token {name} foi revogado",
  "settings.apiTokensBox.title": "Tokens de API pessoais",
  "settings.apiTokensBox.sub":
    "Para scripts e ferramentas que chamam a API nativa como você. Cada token tem um escopo e pode ser revogado separadamente.",
  "settings.apiTokensBox.everyone": "Tokens de todos",
  "settings.apiTokensBox.newToken": "Novo token",
  "settings.apiTokensBox.what": "os tokens de API",
  "settings.apiTokensBox.emptyEveryone":
    "Ninguém criou um token ainda. Novo token cria o primeiro.",
  "settings.apiTokensBox.emptyMine":
    "Você ainda não tem tokens. Novo token cria o primeiro.",
  "settings.apiTokensBox.col.name": "Nome",
  "settings.apiTokensBox.col.user": "Usuário",
  "settings.apiTokensBox.col.token": "Token",
  "settings.apiTokensBox.col.can": "Pode",
  "settings.apiTokensBox.col.lastUsed": "Último uso",
  "settings.apiTokensBox.col.expires": "Expira",
  "settings.apiTokensBox.col.actions": "Ações",
  "settings.apiTokensBox.limitedTo": "limitado a {scope}",
  "settings.apiTokensBox.neverUsed": "nunca usado",
  "settings.apiTokensBox.expired": "expirado",
  "settings.apiTokensBox.revoke": "Revogar {name}",
  "settings.apiTokensBox.revokeTitle": "Revogar {name}?",
  "settings.apiTokensBox.revokeButton": "Revogar token",
  "settings.apiTokensBox.revokeBody":
    "O token deixa de funcionar imediatamente, e qualquer fluxo de eventos que ele tenha aberto também. Ele não pode ser recuperado; crie um novo token se algo ainda precisar de acesso.",
  "settings.destinations.kind.folder": "Pasta ou montagem",
  "settings.destinations.kind.folder.hint":
    "Uma pasta em que o Gonzo pode gravar: um disco local, ou um compartilhamento NFS ou SMB montado no contêiner",
  "settings.destinations.kind.sftp": "SFTP",
  "settings.destinations.kind.sftp.hint":
    "Transferência de arquivos por SSH, chave do host fixada",
  "settings.destinations.kind.ftp": "FTP / FTPS",
  "settings.destinations.kind.ftp.hint": "FTP simples, ou FTP sobre TLS",
  "settings.destinations.kind.smb": "SMB",
  "settings.destinations.kind.smb.hint":
    "Um compartilhamento Windows ou Samba, SMB 2 e 3",
  "settings.destinations.kind.s3": "Armazenamento S3",
  "settings.destinations.kind.s3.hint":
    "AWS, MinIO, Backblaze B2, Wasabi, Cloudflare R2 e outros armazenamentos compatíveis com S3",
  "settings.destinations.kind.webdav": "WebDAV",
  "settings.destinations.kind.webdav.hint":
    "Uma coleção WebDAV por http ou https",
  "settings.destinations.err.name": "Dê um nome ao destino.",
  "settings.destinations.err.number":
    "Digite um número inteiro, ou deixe vazio para não ter limite.",
  "settings.destinations.err.path":
    "Use um caminho absoluto, que comece com /.",
  "settings.destinations.err.bucket": "Digite o nome do bucket.",
  "settings.destinations.err.accessKey": "Digite a chave de acesso.",
  "settings.destinations.err.secretKey": "Digite a chave secreta.",
  "settings.destinations.err.url":
    "Digite o endereço, por exemplo https://dav.example.com/backups.",
  "settings.destinations.err.host":
    "Digite o nome do host ou o endereço do servidor.",
  "settings.destinations.err.port": "A porta fica entre 1 e 65535.",
  "settings.destinations.err.share": "Digite o nome do compartilhamento.",
  "settings.destinations.err.username": "Digite o nome de usuário.",
  "settings.destinations.err.password":
    "Digite a senha, ou use uma chave privada.",
  "settings.destinations.err.privateKey": "Cole a chave privada.",
  "settings.destinations.keepsBoth":
    "Mantém os {count} mais recentes ou os de menos de {days} dias",
  "settings.destinations.keepsCount": "Mantém os {count} mais recentes",
  "settings.destinations.keepsDays": "Mantém os de menos de {days} dias",
  "settings.destinations.keepsAll": "Mantém tudo",
  "settings.destinations.notUploaded": "Ainda não enviado",
  "settings.destinations.uploaded": "Enviado",
  "settings.destinations.failed": "Falhou",
  "settings.destinationsCard.fetched": "Backup baixado",
  "settings.destinationsCard.fetchedBody":
    "{name} está na lista de backups; verifique-o e restaure.",
  "settings.destinationsCard.couldNotDownload": "Não foi possível baixar",
  "settings.destinationsCard.remote.title": "Backups em {name}",
  "settings.destinationsCard.remote.description":
    "Baixe um para a lista de backups e depois restaure-o como de costume.",
  "settings.destinationsCard.couldNotList":
    "Não foi possível listar os backups de lá",
  "settings.destinationsCard.connecting": "Conectando a {name}…",
  "settings.destinationsCard.noneStored":
    "Nenhum backup do Gonzo está guardado neste destino ainda.",
  "settings.destinationsCard.remote.newestFirst":
    "Backups em {name}, os mais recentes primeiro",
  "settings.destinationsCard.col.file": "Arquivo",
  "settings.destinationsCard.col.made": "Feito",
  "settings.destinationsCard.col.size": "Tamanho",
  "settings.destinationsCard.col.kind": "Tipo",
  "settings.destinationsCard.col.actions": "Ações",
  "settings.destinationsCard.restore": "Restaurar",
  "settings.destinationsCard.download": "Baixar",
  "settings.destinationsCard.restoreFile": "Restaurar {name}",
  "settings.destinationsCard.downloadFile": "Baixar {name}",
  "settings.destinationsCard.uploadStarted": "Envio iniciado",
  "settings.destinationsCard.uploadStartedBody":
    "O backup mais recente está sendo copiado para {name}.",
  "settings.destinationsCard.couldNotUpload": "Não foi possível enviar",
  "settings.destinationsCard.removed": "Destino removido",
  "settings.destinationsCard.couldNotRemove": "Não foi possível remover",
  "settings.destinationsCard.title": "Destinos remotos",
  "settings.destinationsCard.sub":
    "Todo backup é copiado para cá depois de gravado, para que um disco perdido não leve os backups junto.",
  "settings.destinationsCard.add": "Adicionar destino",
  "settings.destinationsCard.what": "os destinos",
  "settings.destinationsCard.empty":
    "Nenhum destino remoto. Adicione um destino SFTP, FTP, SMB, S3, WebDAV ou de pasta montada para manter cópias fora deste servidor.",
  "settings.destinationsCard.col.destination": "Destino",
  "settings.destinationsCard.col.type": "Tipo",
  "settings.destinationsCard.col.lastUpload": "Último envio",
  "settings.destinationsCard.off": "Desligado",
  "settings.destinationsCard.uploadNewest":
    "Enviar o backup mais recente para {name}",
  "settings.destinationsCard.backupsOn": "Backups em {name}",
  "settings.destinationsCard.edit": "Editar {name}",
  "settings.destinationsCard.remove": "Remover {name}",
  "settings.destinationsCard.removeTitle": "Remover {name}?",
  "settings.destinationsCard.removeButton": "Remover destino",
  "settings.destinationsCard.removeBody":
    "O Gonzo deixa de copiar backups para lá. Os backups já guardados no destino não são excluídos.",
  "settings.destinationEditor.step.connect": "Conectar e entrar",
  "settings.destinationEditor.step.write": "Gravar um arquivo de teste",
  "settings.destinationEditor.step.read": "Lê-lo de volta",
  "settings.destinationEditor.step.delete": "Excluí-lo",
  "settings.destinationEditor.hostKeyFirst":
    "Teste a conexão primeiro: a chave do host que ela mostra é fixada.",
  "settings.destinationEditor.added": "Destino adicionado",
  "settings.destinationEditor.savedToast": "Destino salvo",
  "settings.destinationEditor.addTitle": "Adicionar destino",
  "settings.destinationEditor.editTitle": "Editar destino · {name}",
  "settings.destinationEditor.couldNotSave":
    "Não foi possível salvar o destino",
  "settings.destinationEditor.name": "Nome",
  "settings.destinationEditor.name.placeholder": "NAS, bucket externo",
  "settings.destinationEditor.type": "Tipo",
  "settings.destinationEditor.folder": "Pasta",
  "settings.destinationEditor.folder.hint":
    "Para NFS, monte a exportação no contêiner (um volume do Docker ou do Kubernetes) e escolha a montagem aqui",
  "settings.destinationEditor.host": "Host",
  "settings.destinationEditor.port": "Porta",
  "settings.destinationEditor.share": "Compartilhamento",
  "settings.destinationEditor.domain": "Domínio",
  "settings.destinationEditor.optional": "Opcional",
  "settings.destinationEditor.userName": "Nome de usuário",
  "settings.destinationEditor.userName.ftpHint": "Vazio para um login anônimo",
  "settings.destinationEditor.dirInShare": "Diretório no compartilhamento",
  "settings.destinationEditor.dir": "Diretório",
  "settings.destinationEditor.dir.hint": "Criado quando não existe",
  "settings.destinationEditor.signInWith": "Entrar com",
  "settings.destinationEditor.auth.password": "Senha",
  "settings.destinationEditor.auth.key": "Chave privada",
  "settings.destinationEditor.password": "Senha",
  "settings.destinationEditor.password.stored":
    "Guardada; digite uma nova para substituí-la",
  "settings.destinationEditor.keyPassphrase": "Frase secreta da chave",
  "settings.destinationEditor.keyPassphrase.hint":
    "Somente quando a chave é criptografada",
  "settings.destinationEditor.privateKey": "Chave privada",
  "settings.destinationEditor.privateKey.stored":
    "Guardada; cole uma nova chave para substituí-la",
  "settings.destinationEditor.privateKey.hint":
    "Guardada como segredo e nunca mais exibida",
  "settings.destinationEditor.pinned": "Chave do host fixada",
  "settings.destinationEditor.forget": "Esquecer",
  "settings.destinationEditor.notPinned":
    "Ainda não fixada. Teste a conexão: a chave que o servidor mostra é fixada, e uma chave diferente é recusada a partir de então.",
  "settings.destinationEditor.security": "Segurança",
  "settings.destinationEditor.tls.none": "Nenhuma (FTP simples)",
  "settings.destinationEditor.tls.explicit": "TLS explícito (AUTH TLS)",
  "settings.destinationEditor.tls.implicit": "TLS implícito (FTPS, porta 990)",
  "settings.destinationEditor.tls.plainHint":
    "O FTP simples envia a senha sem criptografia",
  "settings.destinationEditor.tls.checkedHint":
    "O certificado é verificado com as raízes do sistema",
  "settings.destinationEditor.endpoint": "Endpoint",
  "settings.destinationEditor.endpoint.hint":
    "Vazio para a AWS. MinIO, Backblaze B2, Wasabi e Cloudflare R2 têm o seu próprio",
  "settings.destinationEditor.region": "Região",
  "settings.destinationEditor.region.hint": "auto para o Cloudflare R2",
  "settings.destinationEditor.bucket": "Bucket",
  "settings.destinationEditor.prefix": "Prefixo",
  "settings.destinationEditor.prefix.hint":
    "Os backups ficam sob este prefixo de chave",
  "settings.destinationEditor.accessKey": "Chave de acesso",
  "settings.destinationEditor.secretKey": "Chave secreta",
  "settings.destinationEditor.pathStyle": "Endereçamento em estilo de caminho",
  "settings.destinationEditor.address": "Endereço",
  "settings.destinationEditor.address.hint":
    "A coleção em que os backups são mantidos; criada quando não existe",
  "settings.destinationEditor.certPin": "Fixação de certificado",
  "settings.destinationEditor.certPin.placeholder":
    "SHA-256 do certificado do servidor",
  "settings.destinationEditor.certPin.hint":
    "Opcional: confiar apenas neste certificado, para um servidor com certificado autoassinado",
  "settings.destinationEditor.skipVerify": "Não verificar o certificado",
  "settings.destinationEditor.skipVerify.hint":
    "Qualquer pessoa na rede poderá então ler o tráfego",
  "settings.destinationEditor.keepNewest": "Manter os mais recentes",
  "settings.destinationEditor.noLimit": "Sem limite",
  "settings.destinationEditor.keepNewest.hint": "Backups",
  "settings.destinationEditor.keepFor": "Manter por",
  "settings.destinationEditor.keepFor.hint":
    "Dias. Com os dois definidos, um backup é mantido quando qualquer um dos dois o mantém",
  "settings.destinationEditor.retention.proxy":
    "A retenção exclui apenas os arquivos de backup do próprio Gonzo ali, nunca o mais recente nem o backup feito antes de uma atualização. Este destino passa pelo proxy de saída.",
  "settings.destinationEditor.retention.folder":
    "A retenção exclui apenas os arquivos de backup do próprio Gonzo ali, nunca o mais recente nem o backup feito antes de uma atualização. Uma pasta é gravada diretamente.",
  "settings.destinationEditor.retention.direct":
    "A retenção exclui apenas os arquivos de backup do próprio Gonzo ali, nunca o mais recente nem o backup feito antes de uma atualização. Este destino conecta diretamente; o proxy de saída não se aplica.",
  "settings.destinationEditor.enabled": "Ativado",
  "settings.destinationEditor.beforeUpgrade":
    "Enviar também o backup feito antes de uma atualização",
  "settings.destinationEditor.testing": "Testando…",
  "settings.destinationEditor.testConnection": "Testar conexão",
  "settings.destinationEditor.testResult": "Resultado do teste de conexão",
  "settings.destinationEditor.works":
    "O destino funciona: um arquivo de teste foi gravado, lido de volta e excluído.",
  "settings.destinationEditor.hostKeyPinned":
    "A chave do host {key} está fixada.",
  "settings.destinationEditor.hostKeyShown": "Chave do host {key}.",
  "settings.destinationEditor.hostKeyChanged":
    "A chave do host do servidor mudou",
  "settings.destinationEditor.hostKeyChanged.body":
    "Ele apresentou uma chave diferente da fixada. Se você reinstalou o servidor, fixe a nova chave; caso contrário, alguém pode estar interceptando a conexão.",
  "settings.destinationEditor.pinNewKey": "Fixar a nova chave",
  "settings.destinationEditor.certNotTrusted": "Certificado não confiável",
  "settings.destinationEditor.certNotTrusted.body":
    "O certificado do servidor tem o SHA-256 {fingerprint}. Se for o que você espera, fixe-o para confiar nele.",
  "settings.destinationEditor.pinCert": "Fixar este certificado",
  "settings.downloadsPane.couldNotLoad": "Não foi possível carregar",
  "settings.downloadsPane.couldNotLoadLimit":
    "Não foi possível carregar o limite",
  "settings.downloadsPane.limitError":
    "Digite um número, 0 ou mais. 0 significa sem limite.",
  "settings.downloadsPane.limitRemoved": "Limite de banda removido",
  "settings.downloadsPane.limitSaved": "Limite de banda salvo",
  "settings.downloadsPane.bandwidth.title": "Limite de banda",
  "settings.downloadsPane.bandwidth.description":
    "O máximo que todos os downloads juntos podem usar. Uma regra do agendamento ou o botão de pausa muda isso por um tempo; o agendamento volta a assumir na próxima hora dele.",
  "settings.downloadsPane.bandwidth.save": "Salvar limite de banda",
  "settings.speedLimits.title": "Limites por protocolo",
  "settings.speedLimits.description":
    "Cada protocolo pode ter um limite abaixo do limite global acima, que vale para todos juntos: um limite maior é reduzido a ele, e um protocolo sem limite fica sujeito a ele. O upload do BitTorrent não é um download, então o limite global não o restringe. 0 significa sem limite.",
  "settings.speedLimits.alt": "{name}, alternativa",
  "settings.speedLimits.altGlobal": "Limite global, alternativa",
  "settings.speedLimits.altOn": "Velocidades alternativas",
  "settings.speedLimits.altOn.hint":
    "Enquanto estiverem ativadas, os valores alternativos substituem os normais onde estão definidos (acima de 0). Uma regra do agendamento pode ativá-las em um horário do dia.",
  "settings.speedLimits.hint": "Vale para cada valor acima.",
  "settings.speedLimits.save": "Salvar os limites por protocolo",
  "settings.speedLimits.saved": "Limites por protocolo salvos",
  "settings.speedLimits.couldNotLoad":
    "Não foi possível carregar os limites por protocolo",
  "settings.downloadsPane.limit": "Limite",
  "settings.downloadsPane.limit.hint": "0 significa sem limite.",
  "settings.downloadsPane.unit": "Unidade",
  "settings.downloadsPane.cancelSaved": "Comportamento de cancelamento salvo",
  "settings.downloadsPane.cancel.title": "Quando um download é cancelado",
  "settings.downloadsPane.cancel.save": "Salvar comportamento de cancelamento",
  "settings.downloadsPane.files": "Arquivos baixados",
  "settings.downloadsPane.files.hint":
    "Vale quando a requisição de cancelamento não escolhe. Os downloads concluídos nunca são tocados.",
  "settings.downloadsPane.files.retain": "Manter os arquivos já baixados",
  "settings.downloadsPane.files.delete": "Excluir os arquivos já baixados",
  "settings.downloadsPane.delayError":
    "Digite um número inteiro de minutos, de 0 a 1440.",
  "settings.downloadsPane.delayOff":
    "Postagens muito novas não são mais retidas",
  "settings.downloadsPane.delaySaved": "Atraso de propagação salvo",
  "settings.downloadsPane.delay.title": "Reter postagens muito novas",
  "settings.downloadsPane.delay.description":
    "Uma tarefa cujo artigo mais novo foi postado há menos que este tempo espera na fila, para que todos os servidores o tenham antes de o download começar. A fila mostra quando ela começa. A prioridade Forçada e Forçar início pulam a espera.",
  "settings.downloadsPane.delay.save": "Salvar atraso de propagação",
  "settings.downloadsPane.delay": "Atraso de propagação (minutos)",
  "settings.downloadsPane.delay.hint": "0 não retém nada",
  "settings.downloadsPane.jobsError": "Digite um número inteiro de 1 a 8.",
  "settings.downloadsPane.jobsSaved": "Tarefas baixadas ao mesmo tempo salvas",
  "settings.downloadsPane.jobs.title": "Tarefas baixadas ao mesmo tempo",
  "settings.downloadsPane.jobs.description":
    "Quantas tarefas são baixadas ao mesmo tempo, na ordem da fila. Só contam as tarefas que usam conexões: uma tarefa que não recebeu nenhum dado por alguns segundos está parada e deixa de contar até voltar a pegar, de modo que sempre há até este número de tarefas produtivas. Seja qual for o número, a próxima tarefa também começa sozinha quando as conexões de um servidor ficam ociosas por alguns segundos porque as tarefas em execução não têm mais nada a buscar nele, então uma tarefa lenta ou parada nunca bloqueia a fila. Os limites de conexão do servidor valem para todas as tarefas juntas, e a tarefa à frente na fila recebe as conexões primeiro.",
  "settings.downloadsPane.jobs.save": "Salvar tarefas ao mesmo tempo",
  "settings.downloadsPane.jobs": "Tarefas baixadas ao mesmo tempo",
  "settings.downloadsPane.jobs.hint": "1 a 8; 1 é o padrão",
  "settings.downloadsPane.hopelessSaved": "Salvo",
  "settings.downloadsPane.hopeless.title":
    "Tarefas que não podem ser concluídas",
  "settings.downloadsPane.hopeless.description":
    "Quando faltam em todos os servidores mais artigos do que os dados de recuperação da tarefa conseguem reparar, a tarefa é interrompida e falha imediatamente em vez de baixar o restante. Os arquivos baixados até então são mantidos para uma nova tentativa.",
  "settings.downloadsPane.hopeless":
    "Fazer falhar as tarefas que não podem ser concluídas",
  "settings.downloadsPane.hopeless.hint":
    "Ligado por padrão, como o fail_hopeless_jobs do SABnzbd. Até 5 artigos ausentes nunca interrompem uma tarefa.",
  "settings.downloadsPane.wholeError": "Digite um número inteiro, 0 ou mais.",
  "settings.downloadsPane.retentionSaved": "Retenção do histórico salva",
  "settings.downloadsPane.retention.title": "Retenção do histórico",
  "settings.downloadsPane.retention.description":
    "As entradas antigas são removidas do Histórico automaticamente. Os arquivos baixados na sua pasta de concluídos nunca são excluídos. 0 mantém tudo.",
  "settings.downloadsPane.retention.save": "Salvar retenção do histórico",
  "settings.downloadsPane.keepDays": "Manter entradas por (dias)",
  "settings.downloadsPane.keepDays.hint": "As mais antigas são removidas",
  "settings.downloadsPane.keepCount": "Manter no máximo (entradas)",
  "settings.downloadsPane.keepCount.hint": "As mais antigas saem primeiro",
  "settings.downloadsPane.web.title": "Downloads de arquivos web",
  "settings.downloadsPane.web.description":
    "Links adicionados como arquivos web são baixados por HTTP ou HTTPS, em várias partes ao mesmo tempo quando o servidor permite. O limite de banda acima também vale para eles.",
  "settings.downloadsPane.web.save": "Salvar configurações de arquivos web",
  "settings.downloadsPane.web.saved": "Configurações de arquivos web salvas",
  "settings.downloadsPane.web.conns": "Conexões por host",
  "settings.downloadsPane.web.conns.hint":
    "Abertas ao mesmo tempo com um host, somando todas as tarefas.",
  "settings.downloadsPane.web.connsError":
    "Digite um número inteiro de 1 a 16.",
  "settings.downloadsPane.sites.title": "Logins de sites de arquivos web",
  "settings.downloadsPane.sites.description":
    "Cabeçalhos e um cookie enviados a um site quando um arquivo web é baixado dele, por exemplo um cabeçalho Authorization. Vão apenas para esse site. Aqui são mostrados mascarados; mascarar não é criptografar.",
  "settings.downloadsPane.sites.none": "Nenhum site tem login.",
  "settings.downloadsPane.sites.summary":
    "Cabeçalhos: {headers} · Cookie: {cookie, select, yes {definido} other {nenhum}}",
  "settings.downloadsPane.sites.remove": "Remover",
  "settings.downloadsPane.sites.removeAria": "Remover o login de {host}",
  "settings.downloadsPane.sites.removed": "Login removido",
  "settings.downloadsPane.sites.saved": "Login salvo",
  "settings.downloadsPane.sites.host": "Site",
  "settings.downloadsPane.sites.host.hint":
    "Um nome de host como files.example.org, com a porta se não for a padrão. Salvar um site de novo substitui o login dele.",
  "settings.downloadsPane.sites.hostError": "Digite o nome de host do site.",
  "settings.downloadsPane.sites.headers": "Cabeçalhos",
  "settings.downloadsPane.sites.headers.hint": "Um por linha, como Nome: valor",
  "settings.downloadsPane.sites.headerError":
    "Escreva cada cabeçalho como Nome: valor.",
  "settings.downloadsPane.sites.cookie": "Cookie",
  "settings.downloadsPane.sites.cookie.hint": "Por exemplo session=abc123",
  "settings.downloadsPane.sites.save": "Salvar login",
  "settings.debridRules.title": "Regras de roteamento",
  "settings.debridRules.description":
    "As regras decidem, em ordem, para onde vai um download. Vale a primeira regra que combina; um download que nenhuma regra alcança segue a configuração da sua categoria.",
  "settings.debridRules.none":
    "Ainda não há regras. Cada download segue a configuração da sua categoria.",
  "settings.debridRules.matchesAll": "Combina com todo download",
  "settings.debridRules.off": "desativada",
  "settings.debridRules.up": "Para cima",
  "settings.debridRules.down": "Para baixo",
  "settings.debridRules.edit": "Editar",
  "settings.debridRules.remove": "Remover",
  "settings.debridRules.upAria": "Mover a regra {name} para cima",
  "settings.debridRules.downAria": "Mover a regra {name} para baixo",
  "settings.debridRules.editAria": "Editar a regra {name}",
  "settings.debridRules.removeAria": "Remover a regra {name}",
  "settings.debridRules.add": "Adicionar uma regra",
  "settings.debridRules.formAria": "Regra de roteamento",
  "settings.debridRules.name": "Nome",
  "settings.debridRules.nameError": "Dê um nome à regra.",
  "settings.debridRules.numberError":
    "Tamanhos e esperas são números a partir de 0.",
  "settings.debridRules.enabled": "A regra está ativa",
  "settings.debridRules.categories": "Categorias",
  "settings.debridRules.list.hint":
    "Separados por vírgulas. Vazio combina com tudo.",
  "settings.debridRules.minSize": "Tamanho mínimo (GiB)",
  "settings.debridRules.maxSize": "Tamanho máximo (GiB)",
  "settings.debridRules.size.hint":
    "Vazio ou 0 significa sem limite. Um download de tamanho desconhecido não combina com um limite de tamanho.",
  "settings.debridRules.indexers": "Indexadores ou feeds",
  "settings.debridRules.trackers": "Trackers",
  "settings.debridRules.trackers.hint":
    "Nomes de host separados por vírgulas; um subdomínio também combina.",
  "settings.debridRules.kinds": "Tipo de download",
  "settings.debridRules.kind.torrent_file": "Arquivo .torrent",
  "settings.debridRules.kind.magnet": "Link magnet",
  "settings.debridRules.kind.hoster_link":
    "Link para um hospedeiro de arquivos",
  "settings.debridRules.send": "Enviar para",
  "settings.debridRules.send.follow": "A conta da categoria",
  "settings.debridRules.send.accounts": "Estas contas debrid",
  "settings.debridRules.send.direct": "Nenhuma conta debrid (direto)",
  "settings.debridRules.account": "Conta {n}",
  "settings.debridRules.noAccount": "Nenhuma",
  "settings.debridRules.onlyCached": "Somente se estiver em cache",
  "settings.debridRules.onlyCached.hint":
    "Usar a conta só para o que o serviço tem em cache; o resto segue as etapas abaixo ou o cliente BitTorrent.",
  "settings.debridRules.routes": "Etapas",
  "settings.debridRules.routes.follow": "As etapas da categoria",
  "settings.debridRules.wait":
    "Espera máxima para um item fora do cache (minutos)",
  "settings.debridRules.wait.hint":
    "Depois disso a tarefa passa para a próxima etapa, ou falha se não houver mais nenhuma. Com 0 vale o padrão abaixo.",
  "settings.debridRules.saveRule": "Salvar regra",
  "settings.debridRules.cancel": "Cancelar",
  "settings.debridRules.saved": "Regras de roteamento salvas",
  "settings.debridRules.defaultWait": "Espera máxima padrão (minutos)",
  "settings.debridRules.defaultWait.hint":
    "Para um item que o serviço precisa buscar por conta própria. Com 0, espera o quanto o serviço levar.",
  "settings.debridRules.saveWait": "Salvar a espera padrão",
  "settings.debridRules.testTitle": "Testar um download de exemplo",
  "settings.debridRules.sample.category": "Categoria de exemplo",
  "settings.debridRules.sample.size": "Tamanho de exemplo (GiB)",
  "settings.debridRules.sample.indexer": "Indexador de exemplo",
  "settings.debridRules.sample.tracker": "Tracker de exemplo",
  "settings.debridRules.test": "Testar as regras",
  "settings.debridRules.testBad": "Não foi possível testar as regras",
  "settings.debridRules.result.rule": "Regra {position}: {name}",
  "settings.debridRules.result.category":
    "Nenhuma regra combina: vale a configuração da categoria.",
  "settings.debridRules.result.none":
    "Nenhuma regra combina e nenhuma conta debrid se aplica.",
  "settings.debridRules.result.accounts": "Contas: {list}",
  "settings.debridRules.result.wait": "espera no máximo {minutes} min",
  "settings.debridRules.cache.any": "Qualquer",
  "settings.debridRules.cache.cached": "Em cache",
  "settings.debridRules.cache.not_cached": "Fora do cache",
  "settings.debridRules.cache.unknown": "Não dá para saber",
  "settings.debridRules.route.debrid": "enviado ao serviço debrid",
  "settings.debridRules.route.torrent": "Cliente BitTorrent",
  "settings.debridRules.route.refuse": "recusado",
  "settings.debrid.title": "Contas debrid",
  "settings.debrid.description":
    "Um serviço debrid busca um torrent, link magnet ou link de hospedagem do lado dele e dá ao Gonzo links HTTPS para baixar. Nenhuma porta de entrada é necessária e os pares nunca veem o seu endereço. O que você baixa é de sua responsabilidade e está sujeito aos termos de cada serviço.",
  "settings.debrid.none": "Ainda não há contas debrid.",
  "settings.debrid.name": "Nome",
  "settings.debrid.service": "Serviço",
  "settings.debrid.token": "Token de API",
  "settings.debrid.token.hint":
    "Copie-o da página da conta do serviço. Ele é guardado como segredo: exibido mascarado, mantido fora dos logs e do diagnóstico e incluído em um backup apenas na entrada protegida.",
  "settings.debrid.nameError": "Digite um nome para a conta.",
  "settings.debrid.tokenError": "Digite o token de API.",
  "settings.debrid.save": "Adicionar conta",
  "settings.debrid.saved": "Conta debrid adicionada",
  "settings.debrid.removed": "Conta debrid removida",
  "settings.debrid.remove": "Remover",
  "settings.debrid.removeAria": "Remover a conta debrid {name}",
  "settings.debrid.test": "Testar",
  "settings.debrid.testAria": "Testar a conta debrid {name}",
  "settings.debrid.testToken": "Testar token",
  "settings.debrid.testOk": "{service} aceitou o token",
  "settings.debrid.testBody": "Conta {user}. {plan}",
  "settings.debrid.testPremium": "Premium até {date}.",
  "settings.debrid.testPremiumOpen": "Premium.",
  "settings.debrid.testFree": "Nenhuma assinatura premium ativa.",
  "settings.debrid.testBad": "O token não foi aceito",
  "settings.clientKeysBox.owner": "Pertence a",
  "settings.clientKeysBox.owner.none": "Ninguém: uma chave global",
  "settings.clientKeysBox.owner.hint":
    "As tarefas que esta chave adiciona são dessa pessoa, e ela vê apenas as tarefas dessa pessoa.",
  "settings.clientKeysBox.owner.noneHint":
    "Uma chave global vê todas as tarefas e adiciona tarefas do sistema.",
  "settings.clientKeysBox.ownedBy": "Pertence a {name}",
  "settings.torrentNet.title": "Rede de torrents",
  "settings.torrentNet.description":
    "De onde sai o tráfego de torrents. Pares e trackers veem o endereço de onde ele vem. Vincule-o a uma interface VPN ou a um proxy SOCKS5 para manter seu endereço fora do enxame; se esse caminho cair, os torrents param na hora (kill switch).",
  "settings.torrentNet.mode": "Rota",
  "settings.torrentNet.mode.direct": "Rota padrão (endereço exposto)",
  "settings.torrentNet.mode.interface": "Interface de rede (VPN)",
  "settings.torrentNet.mode.socks5": "Proxy SOCKS5",
  "settings.torrentNet.directWarning":
    "O tráfego de torrents usa a rota padrão desta máquina e expõe o endereço dela a cada par e tracker. Escolha uma interface ou um proxy, ou execute o Gonzo atrás de um contêiner VPN.",
  "settings.torrentNet.interface": "Interface",
  "settings.torrentNet.interface.choose": "Escolha uma interface",
  "settings.torrentNet.interface.up": "ativa",
  "settings.torrentNet.interface.down": "inativa",
  "settings.torrentNet.interface.saved": "{name} (não encontrada aqui)",
  "settings.torrentNet.interface.hint":
    "Sockets, conexões com pares, DHT e trackers são vinculados ao endereço desta interface. Se ela cair ou perder o endereço, os torrents param.",
  "settings.torrentNet.proxy": "Endereço SOCKS5",
  "settings.torrentNet.proxy.hint":
    "Pares e trackers HTTP passam pelo proxy. DHT, uTP e trackers UDP ficam desligados e nada escuta conexões de entrada neste modo. A senha é guardada como segredo e mostrada mascarada.",
  "settings.torrentNet.status.direct":
    "O tráfego de torrents usa a rota padrão (endereço exposto).",
  "settings.torrentNet.status.up": "Vinculado a {route}.",
  "settings.torrentNet.status.down":
    "Kill switch ativo: os torrents estão pausados. {reason}. Eles continuam sozinhos quando o caminho voltar.",
  "settings.torrentNet.port": "Porta de escuta",
  "settings.torrentNet.port.hint":
    "TCP e UDP, de 1024 a 65535. Encaminhe-a você mesmo no roteador ou na VPN, ou ative abaixo o mapeamento automático.",
  "settings.torrentNet.port.provisioned":
    "Definida por GONZO_TORRENT_PORT no contêiner. Publique esta porta nos dois lados do mapeamento, TCP e UDP (por exemplo 51413:51413 e 51413:51413/udp); altere-a lá.",
  "settings.torrentNet.portMapping": "Mapear a porta com UPnP e NAT-PMP",
  "settings.torrentNet.portMapping.hint":
    "Desligado por padrão. Só para a rota padrão; com interface ou proxy não tem efeito.",
  "settings.torrentNet.checkPort": "Verificar porta",
  "settings.torrentNet.check.listening":
    "A porta {port} está aberta nesta máquina: o cliente de torrents escuta nela.",
  "settings.torrentNet.check.free":
    "A porta {port} está livre e pode ser usada. O cliente inicia com o primeiro torrent.",
  "settings.torrentNet.check.in_use":
    "A porta {port} está em uso por outro programa.",
  "settings.torrentNet.check.no_listener":
    "No modo SOCKS5 nada escuta, então não há porta para verificar.",
  "settings.torrentNet.check.path_down":
    "O caminho de rede está fora, então nada está vinculado.",
  "settings.torrentNet.check.cannot_bind":
    "A porta {port} não pode ser vinculada aqui.",
  "settings.torrentNet.check.external":
    "Esta verificação não chama nenhum serviço externo, então não sabe dizer se a porta está aberta pela internet. Para isso use o teste pela internet.",
  "settings.torrentNet.check.inbound":
    "{count} conexões de entrada de pares foram vistas.",
  "settings.torrentNet.external": "Testar pela internet",
  "settings.torrentNet.external.hint":
    "Pede a um serviço externo que se conecte à sua porta. Nada é enviado até você pressionar o botão.",
  "settings.torrentNet.external.socks5":
    "Indisponível no modo SOCKS5: nada escuta.",
  "settings.torrentNet.external.service": "Serviço de teste da porta",
  "settings.torrentNet.external.service.hint":
    "Endereço de um serviço externo que se conecta à sua porta. {placeholder} marca onde vai a porta. Vazio usa o padrão.",
  "settings.torrentNet.external.confirm.title": "Testar a porta pela internet?",
  "settings.torrentNet.external.confirm.body":
    "Para testar a porta, o Gonzo pede a {host}, um serviço externo, que se conecte ao seu endereço público na porta {port}. {host} fica sabendo seu endereço público e essa porta. A requisição sai pelo mesmo caminho do tráfego de torrent. Nada é enviado antes da sua confirmação, e você será perguntado de novo se o serviço mudar.",
  "settings.torrentNet.external.confirm.ok": "Testar com {host}",
  "settings.torrentNet.external.open":
    "A porta {port} está aberta pela internet. Endereço testado: {address}.",
  "settings.torrentNet.external.closed":
    "A porta {port} está fechada pela internet. Endereço testado: {address}. Verifique o redirecionamento de portas no roteador ou na VPN.",
  "settings.torrentNet.external.notTested": "Não foi possível testar: {reason}",
  "settings.torrentNet.external.reason.socks5": "no modo SOCKS5 nada escuta.",
  "settings.torrentNet.external.reason.path_down":
    "o caminho de rede está fora ({detail}).",
  "settings.torrentNet.external.reason.not_running":
    "nenhum torrent está em execução, então nada ocupa a porta. Inicie um torrent e teste de novo.",
  "settings.torrentNet.external.reason.bad_url":
    "o endereço do serviço não é utilizável.",
  "settings.torrentNet.external.reason.unreached":
    "não foi possível alcançar {host}.",
  "settings.torrentNet.external.reason.bad_answer":
    "{host} deu uma resposta que o Gonzo não entende.",
  "settings.torrentNet.save": "Salvar a rede de torrents",
  "settings.torrentNet.saved": "Rede de torrents salva",
  "settings.categoriesCard.seedRatio": "Limite de razão de semeadura",
  "settings.categoriesCard.seedRatio.hint":
    "Os torrents concluídos desta categoria param de semear nesta razão (enviado / tamanho) e a cópia de semeadura é removida. 0 é sem limite; vazio segue a configuração de Downloads.",
  "settings.categoriesCard.seedRatio.error":
    "Informe uma razão de 0 a 1000 ou deixe vazio",
  "settings.categoriesCard.seedMinutes":
    "Limite de tempo de semeadura (minutos)",
  "settings.categoriesCard.seedMinutes.hint":
    "Os torrents concluídos desta categoria param de semear depois deste tempo desde a publicação. 0 é sem limite; vazio segue a configuração de Downloads.",
  "settings.categoriesCard.seedMinutes.error":
    "Informe minutos inteiros ou deixe vazio",
  "settings.categoriesCard.seedFollow": "Configuração de Downloads",
  "settings.downloadsPane.seeding.title": "Semeadura de torrents",
  "settings.downloadsPane.seeding.description":
    "Um torrent concluído é publicado como qualquer download e continua enviando a partir dos próprios arquivos até atingir um limite; então esses arquivos são removidos. A cópia publicada nunca é tocada. Uma categoria pode definir limites próprios.",
  "settings.downloadsPane.seeding.enabled":
    "Manter os torrents concluídos semeando",
  "settings.downloadsPane.seeding.enabled.hint":
    "Desligado: um torrent concluído é publicado e parado.",
  "settings.downloadsPane.seeding.ratio": "Limite de razão",
  "settings.downloadsPane.seeding.ratio.hint":
    "Parar nesta razão (enviado / tamanho). 0 é sem limite.",
  "settings.downloadsPane.seeding.minutes":
    "Limite de tempo de semeadura (minutos)",
  "settings.downloadsPane.seeding.minutes.hint":
    "Parar depois deste tempo desde a publicação. 0 é sem limite.",
  "settings.downloadsPane.seeding.save": "Salvar as configurações de semeadura",
  "settings.downloadsPane.seeding.saved": "Configurações de semeadura salvas",
  "settings.downloadsPane.seeding.ratioError": "Informe uma razão de 0 a 1000",
  "settings.downloadsPane.seeding.minutesError": "Informe minutos inteiros",
  "settings.debrid.state.ok": "Funcionando",
  "settings.debrid.state.unknown": "Ainda não verificado",
  "settings.debrid.state.refused": "Token recusado",
  "settings.debrid.state.expired": "Sem premium",
  "settings.debrid.state.down": "Serviço com falhas",
  "settings.debrid.state.rateLimited": "Limite de requisições",
  "settings.debrid.state.full": "Todos os slots em uso",
  "settings.debrid.premiumUntil":
    "Premium até {date}: {days, plural, one {falta # dia} other {faltam # dias}}.",
  "settings.debrid.premiumEnded": "O premium terminou em {date}.",
  "settings.debrid.premiumNone": "Nenhum premium ativo.",
  "settings.debrid.premiumSoon": "O premium termina em breve",
  "settings.debrid.slotsUsed": "{used} de {slots} slots em uso",
  "settings.debrid.slotsRunning":
    "{used, plural, one {# tarefa em andamento} other {# tarefas em andamento}} nesta conta",
  "settings.debrid.backoff": "O Gonzo tentará esta conta de novo às {time}.",
  "settings.debrid.errors": "Erros recentes",
  "settings.debrid.slots": "Slots",
  "settings.debrid.slots.hint":
    "Quantas tarefas podem rodar ao mesmo tempo nesta conta; 0 não define limite do Gonzo. Uma conta cheia é ignorada quando uma categoria com várias contas escolhe uma.",
  "settings.debrid.slotsAria": "Slots da conta debrid {name}",
  "settings.debrid.slotsError": "Digite um número inteiro de 0 a 1000.",
  "settings.categoriesCard.debrid.fallback": "Conta reserva {n}",
  "settings.categoriesCard.debrid.fallback.hint":
    "Uma tarefa vai para a primeira conta que funciona e tem um slot livre. Se uma conta falhar antes de o download começar, a tarefa passa para a próxima.",
  "settings.categoriesCard.debrid.fallback.remove":
    "Remover esta conta reserva",
  "settings.categoriesCard.debrid.fallback.add": "Adicionar uma conta reserva",
  "settings.categoriesCard.debrid.fallback.pick": "Escolha uma conta",
  "settings.debrid.premiumUnknown":
    "O serviço não informa quando o premium termina.",
  "settings.panes.protocols": "Protocolos",
  "settings.panes.arr": "Sonarr e Radarr",
  "settings.panes.notify": "Notificações e webhooks",
} satisfies Record<keyof typeof settingsA, string>;
