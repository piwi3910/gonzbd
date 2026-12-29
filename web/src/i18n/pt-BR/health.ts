import type { health } from "../en/health.ts";

// Brazilian Portuguese. Typed against the English keys: a key missing here fails tsc.
export const ptBRHealth = {
  "shell.update.title": "Atualização disponível",
  "shell.update.reload": "Recarregar",
  "shell.update.body":
    "Uma nova versão do Gonzo está pronta. Recarregue para usá-la; os downloads continuam em andamento.",
  "settings.appSection.install.installed":
    "O Gonzo está instalado neste dispositivo",
  "settings.appSection.install.ios":
    "Toque em Compartilhar no Safari e escolha Adicionar à Tela de Início",
  "settings.appSection.install.prompt":
    "Adiciona o Gonzo aos apps deste dispositivo, com janela própria",
  "settings.appSection.installButton": "Instalar app",
  "settings.appSection.install.started": "O Gonzo está sendo instalado",
  "settings.appSection.install.failed": "Não foi possível instalar o app",
  "diagnostics.health.title": "Integridade do sistema",
  "diagnostics.health.sub":
    "Configurações que entram em conflito, expõem dados ou seguram os downloads",
  "diagnostics.health.attention": "{count} para verificar",
  "diagnostics.health.ok": "Nenhum problema",
  "diagnostics.health.checked": "Disco e relógio verificados {ago}",
  "diagnostics.health.recheck": "Verificar novamente",
  "diagnostics.health.checking": "Verificando…",
  "diagnostics.health.findings.aria": "Achados",
  "diagnostics.health.nothing": "Nada a corrigir. Foram verificados: {checks}.",
  "diagnostics.health.fine": "Tudo certo: {checks}.",
  "diagnostics.health.pending":
    "As verificações de disco e relógio ainda não foram executadas. Elas terminam em alguns segundos após o início.",
  "diagnostics.health.badge":
    "{count, plural, one {# problema de integridade} other {# problemas de integridade}}",
  "diagnostics.health.badge.title":
    "Abrir as verificações de integridade do sistema em Diagnósticos",
  "diagnostics.health.severity.info": "Nota",
  "diagnostics.health.severity.warning": "Aviso",
  "diagnostics.health.severity.error": "Erro",
  "diagnostics.health.check.servers": "servidores",
  "diagnostics.health.check.servers_tls": "criptografia dos servidores",
  "diagnostics.health.check.servers_setup": "configurações dos servidores",
  "diagnostics.health.check.folders_writable": "gravação nas pastas",
  "diagnostics.health.check.folders_distinct": "pastas sem sobreposição",
  "diagnostics.health.check.disk_speed": "taxa de gravação em disco",
  "diagnostics.health.check.folders_filesystem":
    "um único sistema de arquivos para publicar",
  "diagnostics.health.check.hardlinks_filesystem": "hard links",
  "diagnostics.health.check.connections_for_line": "conexões para a linha",
  "diagnostics.health.check.clock": "relógio",
  "diagnostics.health.check.tls_verify": "verificação de certificados",
  "diagnostics.health.check.destinations_tls":
    "verificações de certificado do backup",
  "diagnostics.health.fix.servers": "Abrir Servidores",
  "diagnostics.health.fix.storage": "Abrir configurações de armazenamento",
  "diagnostics.health.fix.pp": "Abrir configurações de pós-processamento",
  "diagnostics.health.fix.backup": "Abrir destinos de backup",
  "diagnostics.health.fix.general": "Abrir configurações gerais",
  "diagnostics.health.fix.network": "Abrir configurações de rede",
  "diagnostics.health.fix.speed": "Executar um teste de velocidade do servidor",
  "diagnostics.health.folder.incomplete": "pasta de incompletos",
  "diagnostics.health.folder.complete": "pasta de concluídos",
  "diagnostics.health.folder.temp": "pasta temporária",
  "diagnostics.health.folderAt": "a {folder} ({path})",
  "diagnostics.health.folderPair": "{a} e {b}",
  "diagnostics.health.folderError": "{folder}: {error}",
  "diagnostics.health.connections":
    "{count, plural, one {# conexão} other {# conexões}}",
  "diagnostics.health.servers_none.title": "Nenhum servidor configurado",
  "diagnostics.health.servers_none.detail":
    "Sem um servidor de notícias, nada pode ser baixado. Adicione o servidor do seu provedor Usenet.",
  "diagnostics.health.servers_all_off.title": "Nenhum servidor está ativado",
  "diagnostics.health.servers_all_off.detail":
    "Todos os servidores estão desativados ou sem conexões, então as tarefas na fila não podem ser baixadas.",
  "diagnostics.health.servers_only_fallback.title":
    "Somente servidores de reserva estão ativados",
  "diagnostics.health.servers_only_fallback.detail":
    "Os servidores de reserva só são consultados sobre artigos que os servidores principais não conseguiram fornecer. Ative ou adicione um servidor principal.",
  "diagnostics.health.servers_no_tls.title": "Nem todos os servidores usam TLS",
  "diagnostics.health.servers_no_tls.detail":
    "{names} {count, plural, one {se conecta} other {se conectam}} sem TLS, então o nome de usuário, a senha e todos os artigos trafegam na rede sem criptografia. Ative o TLS e use a porta TLS do provedor, geralmente 563.",
  "diagnostics.health.server_no_username.title":
    "Um servidor não tem nome de usuário",
  "diagnostics.health.server_no_username.detail":
    "{names} {count, plural, one {não tem} other {não têm}} nome de usuário. A maioria dos provedores exige um; sem ele, a conexão normalmente falha.",
  "diagnostics.health.server_few_connections.title":
    "Um servidor permite poucas conexões",
  "diagnostics.health.server_few_connections.detail":
    "{names} {count, plural, one {permite} other {permitem}} menos de {limit} conexões. Isso é adequado para uma franquia pequena; com uma maior, aumente o valor para que a linha possa ser usada por completo. O teto não é uma meta: o Gonzo decide quantas usar.",
  "diagnostics.health.server_low_retention.title":
    "Um servidor tem retenção baixa",
  "diagnostics.health.server_low_retention.detail":
    "{names} {count, plural, one {está configurado} other {estão configurados}} com menos de {days} dias de retenção. A menos que a omissão esteja ativada, o valor apenas ordena os servidores, mas as postagens mais antigas têm menos chance de estar lá.",
  "diagnostics.health.backup_no_verify.title":
    "Um destino de backup não verifica o certificado",
  "diagnostics.health.backup_no_verify.detail":
    "{names} {count, plural, one {aceita} other {aceitam}} qualquer certificado, então qualquer pessoa no caminho poderia ler ou substituir os backups enviados para lá. Fixe a impressão digital do certificado ou use um certificado em que o sistema confie e depois ative a verificação novamente.",
  "diagnostics.health.tls_verify_off.title":
    "A verificação de certificados está desativada",
  "diagnostics.health.tls_verify_off.detail":
    "Os certificados não são verificados para {names} (Configurações, Rede). Alguém no caminho poderia ler ou substituir essas chamadas. Fixe o certificado do destino ou instale um confiável e reative a verificação.",
  "diagnostics.health.folders_overlap.title": "Pastas sobrepostas",
  "diagnostics.health.folders_overlap.detail":
    "{pairs}: a mesma pasta, ou uma está dentro da outra. A limpeza de uma pode então alcançar os arquivos da outra; dê a cada uma a sua própria pasta.",
  "diagnostics.health.folder_unwritable.title":
    "Não é possível gravar em uma pasta",
  "diagnostics.health.folder_unwritable.detail":
    "{items}. As tarefas não conseguem baixar nem publicar ali. Verifique se ela existe e se o usuário do Gonzo pode gravar nela.",
  "diagnostics.health.folder_very_slow.title": "A {folder} grava muito devagar",
  "diagnostics.health.folder_very_slow.detail":
    "Uma gravação curta com sincronização em {path} ocorreu a {rate}. Os downloads não podem ser gravados mais rápido que isso. Aponte a pasta para um disco local ou SSD; um compartilhamento de rede ou um cartão SD é a causa usual.",
  "diagnostics.health.folder_slow.title": "A {folder} grava devagar",
  "diagnostics.health.folder_slow.detail":
    "Uma gravação curta com sincronização em {path} ocorreu a {rate}. Se os downloads ficarem abaixo da velocidade da sua linha, execute o teste de disco na página Diagnósticos.",
  "diagnostics.health.folder_slow.detailLine":
    "Uma gravação curta com sincronização em {path} ocorreu a {rate}, enquanto a velocidade medida da linha é {line}. Se os downloads ficarem abaixo da velocidade da sua linha, execute o teste de disco na página Diagnósticos.",
  "diagnostics.health.folders_split_filesystem.title":
    "As pastas de incompletos e de concluídos estão em sistemas de arquivos diferentes",
  "diagnostics.health.folders_split_filesystem.detail":
    "As tarefas concluídas não podem ser movidas para o lugar com uma renomeação. O Gonzo as copia, confere a cópia e então as publica, o que leva mais tempo e cerca de mais uma tarefa de espaço livre. Coloque as duas pastas em um único sistema de arquivos para publicar com uma renomeação.",
  "diagnostics.health.hardlinks_split_filesystem.title":
    "Os hard links estão ativados, mas as pastas estão em sistemas de arquivos diferentes",
  "diagnostics.health.hardlinks_split_filesystem.detail":
    "Criar hard links dos arquivos verificados na pasta de saída exige que as duas pastas estejam em um único sistema de arquivos, então a configuração não tem efeito aqui ({error}). Coloque as pastas em um único sistema de arquivos ou desative os hard links.",
  "diagnostics.health.connections_too_few.title":
    "Conexões insuficientes para a velocidade da linha",
  "diagnostics.health.connections_too_few.detail":
    "A velocidade medida da linha é {line}. Com {total} permitidas e {basis}, são necessárias cerca de {need} para preenchê-la. Aumente a franquia se o provedor lhe der mais, ou aceite que os downloads fiquem abaixo da linha.",
  "diagnostics.health.connections_too_few.assumed":
    "considerando que uma conexão carrega cerca de {rate} (uma suposição; um teste de velocidade do servidor mede isso)",
  "diagnostics.health.connections_too_few.measured":
    "um teste de servidor mediu cerca de {rate} por conexão",
  "diagnostics.health.clock_unknown.title":
    "Não foi possível comparar o relógio",
  "diagnostics.health.clock_unknown.detail":
    "Nenhum servidor ou endereço web respondeu com a hora ({error}), então o relógio não foi verificado.",
  "diagnostics.health.clock_off.title": "O relógio está desajustado",
  "diagnostics.health.clock_far_off.title": "O relógio está muito desajustado",
  "diagnostics.health.clock.detailAhead":
    "O relógio desta máquina está {offset} adiantado em relação a {source}. Certificados, agendamentos e as datas dos itens RSS dependem dele; configure a sincronização de horário (NTP) no host.",
  "diagnostics.health.clock.detailBehind":
    "O relógio desta máquina está {offset} atrasado em relação a {source}. Certificados, agendamentos e as datas dos itens RSS dependem dele; configure a sincronização de horário (NTP) no host.",
  "diagnostics.speed.title": "Testes de velocidade",
  "diagnostics.speed.sub":
    "Meça um servidor, os discos e a rede sob demanda. Um teste roda por vez, cada um é limitado em tempo e bytes, e cada um pode ser cancelado.",
  "diagnostics.speed.running": "Em execução",
  "diagnostics.speed.idle": "Ocioso",
  "diagnostics.speed.cancel": "Cancelar o teste",
  "diagnostics.speed.pause": "Pausar os downloads durante o teste",
  "diagnostics.speed.pause.hint":
    "Os downloads são retomados quando ele termina. Desligado, nada é pausado e os números incluem o que os downloads em andamento usam.",
  "diagnostics.speed.running.server": "Baixando artigos do servidor…",
  "diagnostics.speed.running.disk": "Gravando nas pastas…",
  "diagnostics.speed.running.network": "Baixando o arquivo de teste…",
  "diagnostics.speed.running.serverPaused":
    "Baixando artigos do servidor (downloads pausados)…",
  "diagnostics.speed.running.diskPaused":
    "Gravando nas pastas (downloads pausados)…",
  "diagnostics.speed.running.networkPaused":
    "Baixando o arquivo de teste (downloads pausados)…",
  "diagnostics.speed.server.title": "Servidor de notícias",
  "diagnostics.speed.server.note":
    "Conecta como o teste de conexão e depois baixa até 40 artigos de uma tarefa recente em até 4 conexões, por no máximo 10 segundos.",
  "diagnostics.speed.server.pick": "Servidor",
  "diagnostics.speed.server.off": "{name} (desativado)",
  "diagnostics.speed.server.test": "Testar servidor",
  "diagnostics.speed.disk.title": "Discos",
  "diagnostics.speed.disk.note":
    "Grava e sincroniza até 32 MB em um arquivo temporário nas pastas de incompletos e de concluídos, e depois o exclui.",
  "diagnostics.speed.disk.test": "Testar discos",
  "diagnostics.speed.network.title": "Rede",
  "diagnostics.speed.network.note":
    "Baixa um arquivo de teste público pelo proxy de saída, no máximo 64 MB. Deixe o endereço vazio para pular este teste.",
  "diagnostics.speed.network.url": "Endereço do arquivo de teste",
  "diagnostics.speed.network.url.none":
    "Nenhum endereço definido: o teste de rede é ignorado.",
  "diagnostics.speed.network.test": "Testar rede",
  "diagnostics.speed.network.skipped":
    "Nenhum endereço de arquivo de teste definido, então o teste de rede foi ignorado. Digite o endereço de um arquivo para baixar ou deixe o teste de fora.",
  "diagnostics.speed.state.done": "Concluído",
  "diagnostics.speed.state.failed": "Falhou",
  "diagnostics.speed.state.cancelled": "Cancelado",
  "diagnostics.speed.state.skipped": "Ignorado",
  "diagnostics.speed.state.ago": "{state} {ago}",
  "diagnostics.speed.state.paused": "{state}, os downloads estavam pausados",
  "diagnostics.speed.kv.download": "Download",
  "diagnostics.speed.kv.perConnection": "Por conexão ({count})",
  "diagnostics.speed.kv.articles": "Artigos",
  "diagnostics.speed.kv.articlesValue": "{articles} em {seconds}, {size}",
  "diagnostics.speed.kv.articlesMissing":
    "{articles} em {seconds}, {size}, {missing} ausentes",
  "diagnostics.speed.kv.connect": "Conectar e entrar",
  "diagnostics.speed.kv.write": "Gravação, {folder}",
  "diagnostics.speed.kv.writeError": "não é possível gravar: {error}",
  "diagnostics.speed.kv.writeValue": "{rate}, sincronização {ms} ms",
  "diagnostics.speed.kv.firstByte": "Primeiro byte",
  "diagnostics.speed.kv.firstByteValue": "{ms} ms",
  "diagnostics.speed.kv.firstByteProxy": "{ms} ms, via {proxy}",
  "diagnostics.speed.kv.transferred": "Transferido",
  "diagnostics.speed.kv.transferredValue": "{size} em {seconds}",
  "diagnostics.speed.kv.transferredCapped":
    "{size} em {seconds} (parou no limite)",
  "diagnostics.speed.seconds": "{seconds} s",
  "diagnostics.speed.running.http": "Buscando o endereço…",
  "diagnostics.speed.running.httpPaused":
    "Buscando o endereço (downloads pausados)…",
  "diagnostics.speed.running.remote": "Lendo da fonte remota…",
  "diagnostics.speed.running.remotePaused":
    "Lendo da fonte remota (downloads pausados)…",
  "diagnostics.speed.http.title": "Endereço web",
  "diagnostics.speed.http.note":
    "Busca o endereço informado como um download web faz: pelo proxy, pelas regras de endereço e pelos logins salvos dele. Lê no máximo 64 MB em 15 segundos, não grava nada e não entra nas estatísticas. Nenhum endereço é escolhido por você.",
  "diagnostics.speed.http.url": "Endereço a buscar",
  "diagnostics.speed.http.test": "Testar endereço",
  "diagnostics.speed.remote.title": "Fonte remota",
  "diagnostics.speed.remote.note":
    "Lê o maior arquivo da pasta da fonte, no máximo 64 MB em 15 segundos, usando uma das transferências da fonte. Nada é gravado e nada entra nas estatísticas.",
  "diagnostics.speed.remote.none": "Nenhuma fonte remota configurada.",
  "diagnostics.speed.remote.pick": "Fonte remota",
  "diagnostics.speed.remote.test": "Testar fonte",
  "diagnostics.speed.unsupported":
    "Serviços debrid e BitTorrent não têm teste de velocidade: um número honesto exige um arquivo ou um enxame que você mesmo escolha.",
  "diagnostics.speed.kv.target": "Testado",
  "diagnostics.speed.note.no_articles":
    "Não havia artigos para baixar; só a conexão foi medida.",
  "diagnostics.speed.note.no_job":
    "Ainda não há no histórico nenhuma tarefa com artigos, então só a conexão foi medida. Adicione uma tarefa e execute o teste de novo.",
  "diagnostics.speed.code.not_supported":
    "Não há teste de velocidade para {protocol}.",
  "diagnostics.speed.code.target_required": "Escolha o que testar.",
  "diagnostics.speed.code.target_invalid": "O endereço deve ser http ou https.",
  "diagnostics.speed.code.no_such_target":
    "Esse servidor ou essa fonte não existe mais.",
  "diagnostics.speed.code.invalid": "A solicitação não pode ser executada.",
  "diagnostics.speed.code.busy":
    "Um teste de velocidade já está em andamento. Espere terminar ou cancele-o.",
  "diagnostics.speed.code.slots_busy":
    "Os downloads estão usando todas as conexões que este protocolo permite, então o teste não foi executado. Tente de novo quando terminarem.",
  "diagnostics.speed.code.unavailable": "Este teste não está disponível.",
  "diagnostics.speed.code.connect_failed":
    "Não foi possível conectar: {reason}.",
  "diagnostics.speed.code.no_articles":
    "Nenhum artigo pôde ser baixado: {reason}.",
  "diagnostics.speed.code.fetch_failed": "A busca falhou: {reason}.",
  "diagnostics.speed.code.http_status": "O servidor respondeu {status}.",
  "diagnostics.speed.code.empty": "Nada foi recebido.",
  "diagnostics.speed.code.no_file":
    "A fonte remota não tem nenhum arquivo para ler.",
  "diagnostics.speed.code.failed": "O teste falhou.",
  "diagnostics.speed.reason.timeout": "a conexão expirou",
  "diagnostics.speed.reason.dns_failed": "o nome do host não foi encontrado",
  "diagnostics.speed.reason.connection_refused": "a conexão foi recusada",
  "diagnostics.speed.reason.tls_failed": "a conexão segura falhou",
  "diagnostics.speed.reason.connection_lost": "a conexão foi perdida",
  "diagnostics.speed.reason.auth_failed": "o login foi recusado",
  "diagnostics.speed.reason.blocked_address":
    "endereços privados estão bloqueados (veja os ajustes de downloads web)",
  "diagnostics.speed.reason.articles_missing":
    "o servidor não tem mais os artigos",
  "diagnostics.speed.reason.failed": "ocorreu um erro",
} satisfies Record<keyof typeof health, string>;
