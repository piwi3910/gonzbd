import type { add } from "../en/add.ts";

// Brazilian Portuguese. Typed against the English keys: a key missing here fails tsc.
export const ptBRAdd = {
  "add.toast.added":
    "{count, plural, one {# download adicionado} other {# downloads adicionados}} à fila{paused, select, yes {, pausados} other {}}{refused, plural, =0 {} one {; # NZB dentro de arquivos compactados recusado como duplicado} other {; # NZBs dentro de arquivos compactados recusados como duplicados}}.",
  "add.priority.force": "Forçada",
  "add.priority.high": "Alta",
  "add.priority.normal": "Normal",
  "add.priority.low": "Baixa",
  "add.pp.downloadOnly": "Somente download",
  "add.pp.repairOnly": "Somente reparo",
  "add.pp.repairExtract": "Reparar e extrair",
  "add.pp.repairExtractDelete":
    "Reparar, extrair e excluir arquivos compactados",
  "add.ppWords.downloadOnly": "somente download",
  "add.ppWords.repair": "reparar",
  "add.ppWords.repairExtract": "reparar, extrair",
  "add.ppWords.repairExtractDelete": "reparar, extrair, excluir",
  "add.dup.alreadyDownloaded": "Já baixado {when}",
  "add.dup.alreadyQueued": "Já está na fila",
  "add.dup.byHash": "pelo hash do NZB",
  "add.dup.byName": "pelo nome",
  "add.dup.whenToday": "hoje às {time}",
  "add.dup.whenOn": "em {date}",
  "add.dup.matchesHistory":
    "{name} corresponde a uma tarefa concluída {when} {how}.",
  "add.dup.matchesQueue":
    "{name} corresponde a {job}, que está na fila ({how}).",
  "add.smart.action.refuse":
    "adicionado normalmente, porque só cópias exatas são recusadas",
  "add.smart.action.allow": "adicionado, com uma nota indicando o original",
  "add.smart.action.pause": "adicionado pausado até você decidir",
  "add.smart.action.fail": "não baixado: adicionado como com falha",
  "add.smart.action.backup": "adicionado pausado; começa se o original falhar",
  "add.smart.inHistory": "no histórico",
  "add.smart.inQueue": "na fila",
  "add.smart.note":
    "Mesmo lançamento ({detail}) que {job} ({where}). Ele será {action}.",
  "add.dialog.tooMany":
    "Uma solicitação aceita no máximo {max} arquivos e URLs; cabem mais {room}.",
  "add.dialog.urlEmpty":
    "Digite um link por linha: uma URL http ou https ou um link magnet",
  "add.dialog.urlBad": "Não é uma URL nem um link magnet: {url}",
  "add.dialog.descriptionEmpty":
    "Adicione arquivos e links de qualquer protocolo: Usenet, BitTorrent, web, arquivos remotos ou debrid",
  "add.dialog.checking": "Verificando duplicados…",
  "add.dialog.ready":
    "{count, plural, one {# arquivo pronto} other {# arquivos prontos}} · {size}",
  "add.dialog.categoryDefaultWith": "Padrão da categoria: {level}",
  "add.dialog.categoryDefault": "Padrão da categoria",
  "add.dialog.title": "Adicionar download",
  "add.kind.unsupportedNote":
    "Downloads de {kinds} ainda não têm suporte. Remova-os para adicionar o restante.",
  "add.kind.notSupported": "Ainda sem suporte",
  "add.kind.remote": "Arquivo remoto",
  "add.kind.viaDebrid": "{kind} via debrid",
  "add.row.debrid": "Enviar a um serviço debrid",
  "add.row.debrid.hint":
    "Um serviço debrid busca o link, o torrent ou o link magnet do lado dele, e o Gonzo baixa o resultado de lá.",
  "add.row.sequential": "Baixar em ordem",
  "add.row.sequential.hint":
    "Busca as partes em ordem, para que um vídeo possa ser reproduzido enquanto baixa. Pode ser mais lento.",
  "add.form.debrid": "Conta debrid",
  "add.form.debrid.byCategory": "Conforme a categoria",
  "add.form.debrid.hint":
    "A conta que busca o que é enviado ao debrid. Os torrents de uma categoria que os envia a uma conta vão para lá sem perguntar.",
  "add.kind.http": "Arquivo web",
  "add.kind.metalink": "Metalink",
  "add.url.webHint":
    "Um link para um arquivo que não é um NZB, como um arquivo compactado, uma imagem de disco ou um vídeo, começa como arquivo web. Troque na linha dele se não estiver certo.",
  "add.row.webFile": "Baixar como arquivo web",
  "add.row.webFile.hint": "Baixa o link como ele é, sem lê-lo como NZB.",
  "add.row.checksumFor.aria": "Checksum de {name}",
  "add.row.checksum.placeholder": "Checksum, opcional (sha256:…)",
  "add.kind.torrent": "Torrent",
  "add.kind.nzbUrl": "NZB por URL",
  "add.kind.nzb": "NZB",
  "add.dialog.addPaused": "Adicionar pausado",
  "add.dialog.addCount":
    "{count, plural, one {Adicionar # download} other {Adicionar # downloads}}",
  "add.dialog.couldNotAdd": "Não foi possível adicionar os downloads",
  "add.dropzone.browse": "procure",
  "add.dropzone.files.aria": "Arquivos para baixar",
  "add.url.label": "URLs e links magnet",
  "add.url.hint":
    "Um link por linha: um link web, um link magnet, o endereço de um arquivo .torrent ou um caminho remoto. Um torrent é comparado com seus trabalhos pelo info hash e um link web ou remoto pelo endereço; um link NZB só pelo nome, porque é buscado quando o trabalho é adicionado.",
  "add.url.add": "Adicionar URLs",
  "add.paste.name.placeholder": "colado",
  "add.list.aria": "Arquivos a adicionar",
  "add.row.couldNotCheck": "Não foi possível verificar: {error}",
  "add.row.healthErrorAdd": "{error}. Você ainda pode adicioná-lo.",
  "add.row.fetchedWhenAdded": "buscado ao adicionar",
  "add.row.entries":
    "{count, plural, one {# NZB, uma tarefa cada} other {# NZBs, uma tarefa cada}}",
  "add.row.checking": "verificando…",
  "add.row.categoryGuess": "categoria sugerida: {category}",
  "add.row.noGuess": "sem categoria sugerida",
  "add.row.categoryFor.aria": "Categoria de {name}",
  "add.row.categorySame": "Igual ({category})",
  "add.row.categoryAuto": "Automática",
  "add.row.priorityFor.aria": "Prioridade de {name}",
  "add.row.priorityDefault": "Padrão",
  "add.row.entriesIn.aria": "NZBs em {name}",
  "add.row.entryDuplicate": "duplicado de uma tarefa na fila ou no histórico",
  "add.row.remove.aria": "Remover o arquivo {name}",
  "add.badge.checking": "Verificando",
  "add.badge.notNzb": "Não é um NZB",
  "add.badge.addingAgain": "Adicionando de novo",
  "add.badge.repeated": "Repetido nesta lista",
  "add.badge.health": "Integridade {pct}",
  "add.badge.valid": "NZB válido",
  "add.dups.title": "{count, plural, one {# duplicado} other {# duplicados}}",
  "add.dups.addAnyway": "Adicionar mesmo assim",
  "add.dups.twice": "{name} está duas vezes nesta lista.",
  "add.dups.skippedOne":
    "Será ignorado, a menos que você adicione mesmo assim.",
  "add.dups.skippedMany":
    "Serão ignorados, a menos que você adicione mesmo assim.",
  "add.forced.title":
    "{count, plural, one {# duplicado será adicionado} other {# duplicados serão adicionados}}",
  "add.forced.skip": "Ignorar",
  "add.forced.body": "Eles são adicionados embora o mesmo download já exista.",
  "add.form.category": "Categoria",
  "add.form.categoryAuto": "Automática pelo nome",
  "add.form.categoryHint": "Automática usa a sugestão de cada arquivo",
  "add.form.postProcessing": "Pós-processamento",
  "add.form.priority": "Prioridade",
  "add.form.password": "Senha do arquivo compactado",
  "add.form.password.placeholder": "Vazio usa a senha que o NZB trouxer",
  "add.form.password.hint": "Também lida de uma tag {tag} no nome do arquivo",
  "add.advanced.title": "Avançado",
  "add.advanced.meta": "{count, plural, one {# opção} other {# opções}}",
  "add.advanced.rename": "Renomear tarefa",
  "add.advanced.renameMany":
    "A renomeação vale quando um download é adicionado",
  "add.advanced.renameOne": "Deixe vazio para usar o nome do arquivo",
  "add.advanced.outputDir": "Pasta de saída personalizada",
  "add.advanced.outputDir.placeholder": "A pasta da categoria",
  "add.advanced.outputDirUnder": "Dentro de {dir}; vale para todos os arquivos",
  "add.advanced.outputDirUnderComplete":
    "Dentro da pasta de concluídos; vale para todos os arquivos",
  "add.advanced.startPaused": "Iniciar pausado",
  "add.advanced.startPaused.hint":
    "As tarefas esperam na fila até você retomá-las",
  "add.tabs.links": "Lista de links",
  "add.links.label": "Links",
  "add.links.hint":
    "Um link http ou https por linha, até {max}. Linhas em branco e linhas que começam com # são ignoradas. Cada link vira uma tarefa própria, com as opções abaixo para todas elas.",
  "add.links.file": "Escolher um arquivo .txt",
  "add.links.file.aria": "Arquivo de texto com links",
  "add.links.fileTooLarge":
    "Esse arquivo é grande demais para uma lista de links.",
  "add.links.fileUnreadable": "Não foi possível ler o arquivo.",
  "add.links.count": "{count, plural, one {# link} other {# links}}",
  "add.links.tooMany":
    "{count} links; uma lista aceita no máximo {max}. Divida-a em duas.",
  "add.links.description.empty": "Cole links ou escolha um arquivo .txt",
  "add.links.description.ready":
    "{count, plural, one {# link pronto} other {# links prontos}}",
  "add.links.description.working":
    "Buscando e verificando {count, plural, one {# link} other {# links}}…",
  "add.links.description.done": "{added} adicionados, {skipped} ignorados",
  "add.links.addCount":
    "{count, plural, one {Adicionar # link} other {Adicionar # links}}",
  "add.links.adding": "Adicionando…",
  "add.links.back": "Voltar à lista",
  "add.links.done": "Concluído",
  "add.links.result.aria": "Resultado por link",
  "add.links.summary":
    "{added, plural, =0 {Nada foi adicionado} one {# tarefa adicionada} other {# tarefas adicionadas}}; {skipped, plural, =0 {nenhuma linha ignorada} one {# linha ignorada} other {# linhas ignoradas}} ({duplicates} duplicadas, {invalid} inválidas, {unsupported} ainda sem suporte).",
  "add.links.status.added": "Adicionado",
  "add.links.status.duplicate": "Ignorado, duplicado",
  "add.links.status.duplicateAdded": "Adicionado, duplicado",
  "add.links.status.invalid": "Inválido",
  "add.links.status.unsupported": "Ainda sem suporte",
  "add.links.unsupportedHint":
    "Links magnet e arquivos torrent precisam do downloader de torrents ou de uma conta debrid que os aceite.",
  "add.links.dup.repeat": "O mesmo link de uma linha anterior",
  "add.links.dup.refuse": "Ignorado: uma cópia de {name}",
  "add.links.dup.allow": "Adicionado mesmo assim: uma cópia de {name}",
  "add.links.dup.pause": "Adicionado pausado: uma cópia de {name}",
  "add.links.dup.fail": "Adicionado como com falha: uma cópia de {name}",
  "add.links.dup.backup": "Adicionado como reserva de {name}",
  "add.share.title": "Compartilhado com o Gonzo",
  "add.share.body":
    "Nada é adicionado até você confirmar aqui. Confira primeiro o que foi compartilhado.",
  "add.share.unsupported":
    "{count, plural, one {# item compartilhado foi deixado de fora} other {# itens compartilhados foram deixados de fora}}: o Gonzo aceita arquivos NZB e torrent e links http, https ou magnet.",
  "add.share.empty":
    "Nada do compartilhamento pôde ser adicionado: o Gonzo aceita arquivos NZB e torrent e links http, https ou magnet.",
  "add.files.loadingFile": "Lendo a lista de arquivos…",
  "add.files.loadingMagnet":
    "Aguardando a lista de arquivos do swarm. Pode levar até 3 minutos.",
  "add.files.descriptionWaiting":
    "Aguardando a lista de arquivos de um torrent…",
  "add.files.skip": "Adicionar sem escolher arquivos",
  "add.files.skipped":
    "Sem escolha de arquivos: todos são aceitos, exceto os que as regras de extensões indesejadas deixam de fora.",
  "add.files.held":
    "A rede de torrents está inativa ({reason}), então a lista de arquivos não pode ser obtida agora.",
  "add.files.timeout": "Nenhuma lista de arquivos chegou do swarm a tempo.",
  "add.files.failed": "Não foi possível ler a lista de arquivos: {error}",
  "add.files.fallback":
    "Ao adicionar, todos os arquivos são aceitos, exceto os que as regras de extensões indesejadas deixam de fora.",
  "add.files.retry": "Tentar novamente",
  "add.files.selectAll": "Selecionar tudo",
  "add.files.selectNone": "Selecionar nada",
  "add.files.summary":
    "{selected} de {total, plural, one {# arquivo} other {# arquivos}} selecionados · {selectedSize} de {totalSize}",
  "add.files.none":
    "Selecione pelo menos um arquivo para adicionar este torrent.",
  "add.files.unwanted.block":
    "{count, plural, one {# arquivo está desmarcado} other {# arquivos estão desmarcados}} porque a extensão está na lista de bloqueio ({extensions}): {names}",
  "add.files.unwanted.allow":
    "{count, plural, one {# arquivo está desmarcado} other {# arquivos estão desmarcados}} porque a extensão não está na lista de permitidos ({extensions}): {names}",
  "add.files.show": "Mostrar {name}",
  "add.files.hide": "Ocultar {name}",
  "add.files.select.aria": "Selecionar {name}",
  "add.files.tree.aria": "Arquivos de {name}",
  "add.dup.byInfoHash": "pelo info hash",
  "add.dup.byUrl": "pelo endereço",
  "add.badge.ready": "Pronto",
  "add.zone.title": "Solte arquivos ou cole qualquer coisa",
  "add.zone.formats":
    ".nzb · .torrent · magnet · http(s) · .meta4 · links ftp, sftp, webdav e s3 · até {count} itens",
  "add.zone.placeholder": "Cole links, magnets ou um NZB, um link por linha",
  "add.modes.aria": "Outras formas de adicionar",
  "add.row.routeFor.aria": "Rota de {name}",
  "add.row.route": "Rota: {route}",
  "add.route.usenet": "Usenet",
  "add.route.torbox_usenet": "TorBox Usenet",
  "add.route.debrid_cached": "Debrid, se estiver em cache",
  "add.route.torrent": "BitTorrent",
  "add.route.debrid_uncached": "Debrid, mesmo sem cache",
  "add.route.refuse": "Recusar",
  "add.route.debrid": "Debrid",
  "add.route.http": "Download da web",
  "add.route.remote": "Origem remota",
  "add.routeCached.cached": "em cache",
  "add.routeCached.not_cached": "fora do cache",
  "add.routeCached.unknown": "cache desconhecido",
  "add.routeReason.available": "Aberta",
  "add.routeReason.own_servers": "Seus próprios servidores de notícias",
  "add.routeReason.direct": "Baixado diretamente",
  "add.routeReason.torbox_fallback":
    "Usada quando faltam artigos nos seus servidores",
  "add.routeReason.torbox_always": "Sempre usada nesta categoria",
  "add.routeReason.no_debrid_account": "Nenhuma conta debrid configurada",
  "add.routeReason.cached": "O serviço tem em cache",
  "add.routeReason.not_cached": "O serviço não tem em cache",
  "add.routeReason.no_check": "O serviço não consegue verificar o cache",
  "add.routeReason.no_hash": "O torrent não tem info hash para verificar",
  "add.routeReason.check_failed": "A verificação do cache não respondeu",
  "add.routeReason.already_cached": "Já em cache no serviço",
  "add.routeReason.torrent_path_down":
    "O caminho de rede dos torrents está fora do ar",
  "add.routeReason.torrent_unavailable":
    "Nenhum baixador de torrents configurado",
  "add.routeReason.rule_direct": "Enviado direto ao serviço pela regra {rule}",
  "add.routeReason.rule": "Escolhida pela regra {rule}",
  "add.routeReason.refuse": "Esta lista termina recusando o torrent",
  "add.routeReason.list_used_up": "Todos os passos da lista foram usados",
} satisfies Record<keyof typeof add, string>;
