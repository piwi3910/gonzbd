import type { servers } from "../en/servers.ts";

// Brazilian Portuguese. Typed against the English keys: a key missing here fails tsc.
export const ptBRServers = {
  "servers.page.sub":
    "{servers, plural, one {# servidor} other {# servidores}} · {conns} conexões permitidas · ajuste automático {tuner, select, on {ligado} other {desligado}} · artigos ausentes são tentados de novo nos servidores de reserva por prioridade",
  "servers.page.import": "Importar do SABnzbd",
  "servers.page.testAll": "Testar todos",
  "servers.page.add": "Adicionar servidor",
  "servers.page.empty.title": "Nenhum servidor ainda",
  "servers.page.empty.description":
    "Adicione seu provedor Usenet para começar a baixar.",
  "servers.page.error.delete": "Não foi possível excluir {name}: {error}",
  "servers.page.error.deleteAccount":
    "Não foi possível excluir a conta {name}: {error}",
  "servers.page.error.change": "Não foi possível alterar {name}: {error}",
  "servers.page.delete.server.title": "Excluir este servidor?",
  "servers.page.delete.server.confirm": "Excluir servidor",
  "servers.page.delete.server.body":
    "será removido. As tarefas já baixadas não são afetadas.",
  "servers.page.delete.account.title": "Excluir esta conta?",
  "servers.page.delete.account.confirm": "Excluir conta",
  "servers.page.delete.account.bodyBefore": "A conta",
  "servers.page.delete.account.bodyAfter":
    "será removida. Os servidores dela permanecem e cada um passa a usar o próprio limite de conexões.",
  "servers.serverCard.primary": "Principal",
  "servers.serverCard.fallback": "Reserva",
  "servers.serverCard.noTls": "Sem TLS",
  "servers.serverCard.priority": "Prioridade {n}",
  "servers.serverCard.required": "Obrigatório",
  "servers.serverCard.optional": "Opcional",
  "servers.serverCard.group": "Grupo {name}",
  "servers.serverCard.skipped": "Ignorado",
  "servers.serverCard.down": "Fora do ar",
  "servers.replies.title": "Respostas do servidor",
  "servers.replies.line": "Erros: {top} ×{count} na última hora",
  "servers.replies.lineMore":
    "Erros: {top} ×{count} na última hora, e {more, plural, one {# outra resposta} other {# outras respostas}}",
  "servers.replies.details": "Detalhes",
  "servers.replies.hide": "Ocultar",
  "servers.replies.col.reply": "Resposta",
  "servers.replies.col.what": "O que significa",
  "servers.replies.col.hour": "Última hora",
  "servers.replies.col.total": "Desde o início",
  "servers.replies.col.last": "Visto por último",
  "servers.replies.erroring": "Erros",
  "servers.replies.kind.not_found": "não encontrado",
  "servers.replies.kind.removed": "removido",
  "servers.replies.kind.error": "erro",
  "servers.replies.kind.connection": "conexão",
  "servers.replies.explain.400":
    "O servidor está sendo desligado ou pediu para tentar mais tarde (serviço temporariamente indisponível).",
  "servers.replies.explain.411":
    "O servidor não tem o artigo (grupo de notícias ou artigo inexistente).",
  "servers.replies.explain.423":
    "O servidor não tem o artigo (nenhum artigo com esse número).",
  "servers.replies.explain.430":
    "O servidor não tem o artigo: ele expirou ou nunca foi recebido.",
  "servers.replies.explain.451":
    "Removido por razões legais: o provedor retirou o artigo (um takedown). Outro provedor ainda pode tê-lo.",
  "servers.replies.explain.480": "O servidor pede um login antes de responder.",
  "servers.replies.explain.481":
    "O servidor recusou o nome de usuário ou a senha.",
  "servers.replies.explain.482":
    "O login foi recusado: a conta está bloqueada ou a autenticação está fora de sequência.",
  "servers.replies.explain.502":
    "O servidor recusou a conexão ou o login: conexões demais para a conta, ou a conta não tem permissão.",
  "servers.replies.explain.503":
    "O servidor não pode atender agora (falha do programa ou um recurso que ele não suporta).",
  "servers.replies.explain.other":
    "O servidor respondeu com um código que o Gonzo não conhece; o texto dele é exibido.",
  "servers.replies.explain.timeout":
    "O servidor não respondeu a tempo (tempo limite esgotado).",
  "servers.replies.explain.reset":
    "A conexão foi redefinida ou interrompida pelo servidor ou pela rede.",
  "servers.replies.explain.refused":
    "O servidor recusou a conexão: verifique o host e a porta.",
  "servers.replies.explain.tls":
    "A conexão segura (TLS) falhou: verifique o certificado e a configuração de TLS.",
  "servers.replies.explain.dns": "Não foi possível resolver o nome do host.",
  "servers.replies.explain.eof":
    "O servidor encerrou a conexão no meio de uma resposta.",
  "servers.serverCard.healthy": "Saudável",
  "servers.serverCard.enable": "Ativar {name}",
  "servers.serverCard.speed": "Velocidade",
  "servers.serverCard.latency": "Latência p95",
  "servers.serverCard.ms": "{n} ms",
  "servers.serverCard.missing": "Ausentes",
  "servers.serverCard.recovered": "Recuperados",
  "servers.serverCard.articles": "{n} art.",
  "servers.serverCard.today": "Hoje",
  "servers.serverCard.connections": "Conexões",
  "servers.serverCard.connections.tuner": "Conexões · ajuste: {word}",
  "servers.serverCard.connections.fallback":
    "Conexões · usado só para artigos ausentes",
  "servers.serverCard.quotaUsed": "A cota está esgotada.",
  "servers.serverCard.forecast":
    "{when} · {days} dias restantes a {rate} por dia",
  "servers.serverCard.forecast.renews": "Renova antes de acabar",
  "servers.serverCard.forecast.runsOut": "Esgota {date}",
  "servers.serverCard.test.aria": "Testar {name}",
  "servers.serverCard.edit.aria": "Editar {name}",
  "servers.serverCard.tuningLog": "Log de ajuste",
  "servers.serverCard.tuningLog.aria": "Log de ajuste de {name}",
  "servers.serverCard.more": "Mais para {name}",
  "servers.serverCard.requiredNote":
    "Ele é obrigatório: os downloads ficam pausados até ele responder.",
  "servers.model.cost.block": "Custo do bloco · {amount}",
  "servers.model.cost.blockFor": "Custo do bloco · {amount} por {size}",
  "servers.model.cost.blockUsed": "{perGb} / GiB · {used} usados",
  "servers.model.cost.monthly": "Custo mensal · {amount}",
  "servers.model.cost.fullQuota": "{perGb} / GiB na cota completa",
  "servers.model.tuner.starting": "iniciando",
  "servers.model.tuner.probing": "sondando",
  "servers.model.tuner.holding": "mantendo",
  "servers.model.tuner.settled": "estabilizado",
  "servers.model.tuner.idle": "aguardando trabalho",
  "servers.model.tuner.pinned": "fixado",
  "servers.model.tuner.at": "{word} em {n}",
  "servers.model.decision.start": "iniciar",
  "servers.model.decision.cap": "limitar",
  "servers.model.decision.pin": "fixar",
  "servers.model.decision.auto": "auto",
  "servers.model.decision.grow": "aumentar",
  "servers.model.decision.shrink": "reduzir",
  "servers.model.decision.hold": "manter",
  "servers.model.down.retryNow": "Tentando novamente agora.",
  "servers.model.down.retryIn": "Próxima tentativa em {time}.",
  "servers.model.down.failed": "A conexão falhou",
  "servers.model.down.askedNow": "Consultado de novo agora.",
  "servers.model.down.askedAt": "Consultado de novo às {at}, em {time}.",
  "servers.model.down.skipped":
    "Servidor opcional, ignorado desde {since} após {failures, plural, one {# falha} other {# falhas}}. {when}",
  "servers.model.down.body":
    "Fora do ar desde {since} após {failures, plural, one {# falha} other {# falhas}}. {retry} Verifique o nome de usuário e a senha, ou a validade da conta.",
  "servers.model.quota.block": "Cota de blocos · sem renovação",
  "servers.model.quota": "Cota",
  "servers.model.quota.period":
    "{period, select, daily {Cota diária} weekly {Cota semanal} other {Cota mensal}}",
  "servers.model.quota.periodReset":
    "{period, select, daily {Cota diária} weekly {Cota semanal} other {Cota mensal}} · renova {reset}",
  "servers.testAlert.dns": "Servidor não encontrado",
  "servers.testAlert.tcp": "Não foi possível conectar",
  "servers.testAlert.proxy": "O proxy falhou",
  "servers.testAlert.tls": "A conexão segura falhou",
  "servers.testAlert.auth": "A autenticação falhou",
  "servers.testAlert.failed": "O teste falhou",
  "servers.testAlert.error": "Não foi possível executar o teste",
  "servers.testAlert.testing": "Testando a conexão…",
  "servers.testAlert.connected": "Conectado",
  "servers.testAlert.connectedIn": "Conectado em {ms} ms",
  "servers.testAlert.pipelining.ok":
    "Pipelining: suportado (profundidade usada: {depth}).",
  "servers.testAlert.pipelining.no":
    "Pipelining: não suportado (profundidade usada: {depth}).",
  "servers.endpoints.pipeline.ok": "Profundidade de pipelining {depth}",
  "servers.endpoints.pipeline.lowered":
    "Pipelining não suportado: profundidade {depth} de {configured}. {reason}",
  "servers.testAlert.noRetention": "O servidor não informa a retenção dele.",
  "servers.testAlert.retention":
    "Retenção: {days, plural, one {# dia} other {# dias}}.",
  "servers.testAlert.used":
    "Usado {family}{address}{asSet, select, yes {, como definido} other {}}",
  "servers.testAlert.familySet": "Família de endereços definida como {family}",
  "servers.testAlert.proxyUsed": "Pelo proxy SOCKS5 {proxy}",
  "servers.testAlert.noProxy": "Sem proxy",
  "servers.testAlert.certExpired": "certificado expirou em {date}",
  "servers.testAlert.certValid": "certificado válido até {date}",
  "servers.tunerCard.title": "Decisões do ajuste · {name}",
  "servers.tunerCard.sub":
    "Medido a cada {seconds} s com histerese; as substituições fixam o número",
  "servers.tunerCard.pinned.aria": "Conexões fixadas de {name}",
  "servers.tunerCard.set": "Definir",
  "servers.tunerCard.set.aria": "Fixar {name} neste número de conexões",
  "servers.tunerCard.mode.aria": "Modo de ajuste",
  "servers.tunerCard.mode.auto": "Auto",
  "servers.tunerCard.mode.pin": "Fixar",
  "servers.tunerCard.error.range": "Digite um número inteiro de 1 a {max}",
  "servers.tunerCard.error.rangeNoCeiling":
    "Digite um número inteiro de 1 até o teto",
  "servers.tunerCard.notRunning":
    "O ajuste adaptativo não está em execução para este servidor.",
  "servers.tunerCard.disabled":
    "O ajuste fica em pausa enquanto este servidor estiver desativado.",
  "servers.tunerCard.none": "Nenhuma decisão de ajuste ainda.",
  "servers.tunerCard.table.aria": "Decisões de ajuste de {name}",
  "servers.tunerCard.col.time": "Hora",
  "servers.tunerCard.col.connections": "Conexões",
  "servers.tunerCard.col.decision": "Decisão",
  "servers.tunerCard.col.reason": "Motivo",
  "servers.tunerCard.col.goodput": "Goodput",
  "servers.tunerCard.fewer": "Mostrar menos",
  "servers.tunerCard.older": "Mostrar {count} mais antigas",
  "servers.accountsCard.title": "Contas compartilhadas",
  "servers.accountsCard.sub":
    "As entradas que compartilham uma conta do provedor dividem a franquia de conexões dela",
  "servers.accountsCard.new": "Nova conta",
  "servers.accountsCard.none":
    "Nenhuma conta compartilhada. Dê a duas entradas de uma mesma conta de provedor a mesma franquia adicionando-as a uma conta.",
  "servers.accountsCard.meter": "{name} · {members}",
  "servers.accountsCard.noServers": "nenhum servidor ainda",
  "servers.accountsCard.connections": "{used} / {max} conexões",
  "servers.accountsCard.edit": "Editar a conta {name}",
  "servers.accountsCard.error.name": "O nome da conta é obrigatório",
  "servers.accountsCard.error.max":
    "Uma conta precisa de um limite de conexões compartilhado de pelo menos 1",
  "servers.accountsCard.name": "Nome da conta",
  "servers.accountsCard.shared": "Conexões compartilhadas",
  "servers.accountsCard.shared.hint": "Todas as entradas dela juntas",
  "servers.accountsCard.members": "Servidores desta conta",
  "servers.accountsCard.addFirst": "Adicione um servidor primeiro.",
  "servers.accountsCard.save": "Salvar conta",
  "servers.form.error.host": "O nome do host é obrigatório",
  "servers.form.error.port": "A porta deve estar entre 1 e 65535",
  "servers.form.error.maxConns": "É necessária pelo menos uma conexão",
  "servers.form.error.pipelineDepth":
    "A profundidade do pipeline deve ser de pelo menos 1",
  "servers.form.error.priority": "A prioridade deve ser um número inteiro",
  "servers.form.error.retention": "A retenção não pode ser negativa",
  "servers.form.error.providerGroup":
    "O nome do grupo tem no máximo 64 caracteres",
  "servers.form.error.proxy":
    "Use um endereço socks5://, por exemplo socks5://proxy.lan:1080",
  "servers.form.error.accountName": "O nome da conta é obrigatório",
  "servers.form.error.accountMax":
    "Uma conta precisa de um limite de conexões compartilhado de pelo menos 1",
  "servers.form.error.costNegative": "O custo não pode ser negativo",
  "servers.form.error.currency":
    "A moeda deve ser um código de três letras, como USD",
  "servers.form.error.quotaNegative": "A cota não pode ser negativa",
  "servers.form.error.quotaPeriod":
    "Escolha diária, semanal ou mensal para uma cota",
  "servers.form.error.weekday": "O dia da semana deve ser de domingo a sábado",
  "servers.form.error.monthDay": "O dia do mês deve estar entre 1 e 28",
  "servers.serverForm.error.save": "Não foi possível salvar o servidor",
  "servers.serverForm.edit": "Editar {name}",
  "servers.serverForm.description":
    "Salvo apenas após um teste bem-sucedido, a menos que você salve mesmo assim",
  "servers.serverForm.saveChanges": "Salvar alterações",
  "servers.serverForm.saveServer": "Salvar servidor",
  "servers.serverForm.saveAnyway": "Salvar mesmo assim",
  "servers.serverForm.name": "Nome de exibição",
  "servers.serverForm.host": "Host",
  "servers.serverForm.port": "Porta",
  "servers.serverForm.tls": "TLS com validação de certificado",
  "servers.serverForm.username": "Nome de usuário",
  "servers.serverForm.password": "Senha",
  "servers.serverForm.password.stored":
    "Há uma senha salva. Ela não pode ser exibida novamente. Digite uma nova para substituí-la; deixe como está para mantê-la.",
  "servers.serverForm.password.hint":
    "Guardada neste servidor e oculta na interface; ocultar não é criptografar.",
  "servers.serverForm.password.show": "Mostrar",
  "servers.serverForm.password.hide": "Ocultar",
  "servers.serverForm.maxConns": "Máx. de conexões",
  "servers.serverForm.maxConns.hint":
    "Um teto; o ajuste automático encontra o melhor número",
  "servers.serverForm.pipelineDepth": "Profundidade do pipeline",
  "servers.serverForm.ipVersion": "Família de endereços",
  "servers.serverForm.ipVersion.hint":
    "Automático usa a que o sistema preferir. Escolha uma quando a outra tiver uma rota com defeito",
  "servers.serverForm.ipVersion.auto": "Automático",
  "servers.serverForm.ipVersion.v4": "Somente IPv4",
  "servers.serverForm.ipVersion.v6": "Somente IPv6",
  "servers.serverForm.proxy": "Proxy SOCKS5",
  "servers.serverForm.proxy.placeholder":
    "Usar o proxy dos servidores de notícias",
  "servers.serverForm.proxy.hint":
    "socks5://[usuário:senha@]host:porta. Vazio usa o proxy dos servidores de notícias das Configurações, se definido. O TLS continua de ponta a ponta",
  "servers.serverForm.role": "Função",
  "servers.serverForm.account": "Conta do provedor",
  "servers.serverForm.account.hint":
    "Compartilhe uma franquia com outras entradas da mesma conta",
  "servers.serverForm.account.own": "Uma conta própria",
  "servers.serverForm.account.new": "Nova conta compartilhada…",
  "servers.serverForm.group": "Grupo do provedor",
  "servers.serverForm.group.hint":
    "As entradas com o mesmo grupo são um só provedor: um artigo que uma delas informa como ausente não é pedido às outras. As entradas de uma conta compartilhada já estão agrupadas.",
  "servers.serverForm.whenDown": "Quando está inacessível",
  "servers.serverForm.whenDown.hint":
    "Obrigatório pausa os downloads até ele voltar a responder. Opcional o ignora por um período de espera após falhas de conexão repetidas.",
  "servers.serverForm.whenDown.normal": "Contornar",
  "servers.serverForm.whenDown.required": "Obrigatório: pausar os downloads",
  "servers.serverForm.whenDown.optional": "Opcional: ignorar por um tempo",
  "servers.serverForm.quota": "Cota",
  "servers.serverForm.quota.placeholder": "Sem cota",
  "servers.serverForm.retention": "Retenção (dias)",
  "servers.serverForm.retention.hint":
    "Os artigos mais antigos são pedidos a este servidor depois dos outros; 0 significa desconhecida ou ilimitada",
  "servers.serverForm.skipRetention":
    "Ignorar artigos mais antigos que a retenção",
  "servers.serverForm.skipRetention.hint":
    "Desligado, a retenção só decide a ordem. Ligado, este servidor nunca é consultado sobre um artigo mais antigo que a retenção dele, então não são feitas requisições que não podem dar certo. Exige uma retenção acima de 0.",
  "servers.serverForm.quotaUnit": "Unidade da cota",
  "servers.serverForm.quotaPeriod": "Período da cota",
  "servers.serverForm.period.none": "Sem cota",
  "servers.serverForm.period.block": "Bloco (sem renovação)",
  "servers.serverForm.period.daily": "Diária",
  "servers.serverForm.period.weekly": "Semanal",
  "servers.serverForm.period.monthly": "Mensal",
  "servers.serverForm.resetsOn": "Renova em",
  "servers.serverForm.resetsDay": "Renova no dia do mês",
  "servers.serverForm.resetsDay.hint": "1 a 28",
  "servers.serverForm.priority": "Prioridade",
  "servers.serverForm.priority.hint":
    "Os números menores são tentados primeiro",
  "servers.serverForm.cost": "Custo",
  "servers.serverForm.cost.placeholder": "Sem custo",
  "servers.serverForm.currency": "Moeda",
  "servers.serverForm.costPer": "O custo é",
  "servers.serverForm.costPer.block": "Pago uma vez pela cota",
  "servers.serverForm.costPer.month": "Pago todo mês",
  "servers.endpoints.primaryLabel": "Rótulo deste endereço",
  "servers.endpoints.label": "Rótulo",
  "servers.endpoints.label.hint":
    "Por exemplo US ou EU. Exibido ao lado do endereço nas estatísticas",
  "servers.endpoints.row": "Endereço alternativo {n}",
  "servers.endpoints.add": "Adicionar um endereço alternativo",
  "servers.endpoints.hint":
    "Outro nome de host ou porta da mesma conta, por exemplo a outra região. Usado quando este falha ou vai mal, dentro do mesmo limite de conexões",
  "servers.endpoints.makePrimary": "Tornar principal",
  "servers.endpoints.makePrimary.aria":
    "Tornar principal: endereço alternativo {n}",
  "servers.endpoints.moveUp": "Mover o endereço alternativo {n} para cima",
  "servers.endpoints.moveDown": "Mover o endereço alternativo {n} para baixo",
  "servers.endpoints.remove": "Remover o endereço alternativo {n}",
  "servers.endpoints.mode": "Como os endereços são usados",
  "servers.endpoints.mode.failover": "Failover",
  "servers.endpoints.mode.failover.hint":
    "Todas as conexões usam o primeiro endereço saudável. Quando ele falha ou vai claramente pior, as conexões passam para o próximo, e voltam quando o primeiro responde a sondagens por um tempo",
  "servers.endpoints.mode.balance": "Balanceamento de carga",
  "servers.endpoints.mode.balance.hint":
    "As conexões são distribuídas entre os endereços saudáveis conforme o que cada um entrega e a frequência de erros. Um endereço com problemas não recebe nenhuma até que uma sondagem tenha sucesso",
  "servers.endpoints.tuning": "Deixar o ajuste reordenar os endereços",
  "servers.endpoints.tuning.hint":
    "Quando uma alternativa é constantemente mais estável que a primeira ou tem uma velocidade de transferência claramente maior, o ajuste a move para a frente e registra o motivo. Você pode desfazer, o que também mantém a ordem como está",
  "servers.endpoints.spools": "Os endereços guardam artigos diferentes",
  "servers.endpoints.spools.hint":
    "Desligado para regiões de um mesmo provedor: um artigo que um endereço diz estar ausente não é pedido aos outros. Ligue quando forem armazenamentos separados",
  "servers.endpoints.ceiling":
    "O limite de conexões e o limite compartilhado da conta contam todos os endereços juntos, também enquanto as conexões passam de um para outro",
  "servers.endpoints.state.down": "Fora do ar",
  "servers.endpoints.state.using": "Em uso",
  "servers.endpoints.state.balancing": "Em rodízio",
  "servers.endpoints.state.standby": "Em espera",
  "servers.endpoints.weight": "Parcela {pct}",
  "servers.endpoints.downSince":
    "Fora do ar desde {since}: {error}. Próxima sondagem {next}, {ok} seguidas com sucesso",
  "servers.endpoints.fig.connections": "Conexões",
  "servers.endpoints.fig.data": "Dados",
  "servers.endpoints.fig.articles": "Artigos",
  "servers.endpoints.fig.answers":
    "{ok} encontrados, {missing} ausentes, {failed} com falha",
  "servers.endpoints.fig.articles.title":
    "{pct} das respostas eram de ausentes",
  "servers.endpoints.fig.latency": "Latência p95",
  "servers.endpoints.stats.aria": "Endereços de {name}",
  "servers.endpoints.stats.failover": "Endereços, failover",
  "servers.endpoints.stats.balance": "Endereços, balanceamento de carga",
  "servers.serverCard.endpoints.failover": "{n} endereços, failover",
  "servers.serverCard.endpoints.balance": "{n} endereços, balanceados",
  "servers.form.error.endpointLabel": "O rótulo tem no máximo 32 caracteres",
  "servers.form.error.endpointTwice": "Este endereço está listado duas vezes",
  "servers.replies.col.endpoint": "Endereço",
  "servers.testAlert.endpoints.allOk": "Todos os {n} endereços conectam",
  "servers.testAlert.endpoints.failed": "{bad} de {n} endereços não conectam",
  "servers.testAlert.endpoints.row.ok":
    "conectado em {ms} ms, {tls}. {message}",
  "servers.testAlert.endpoints.noTls": "sem TLS",
  "servers.endpointTuner.title": "Ordem dos endereços de {name}",
  "servers.endpointTuner.sub":
    "O ajuste só move um endereço para a frente depois que ele foi constantemente melhor que o primeiro por pelo menos 15 minutos (três amostras): menos erros, mais estável ou uma velocidade de transferência claramente maior. Cada mudança lista seus números",
  "servers.endpointTuner.none": "O ajuste não alterou a ordem dos endereços",
  "servers.endpointTuner.locked":
    "A ordem está travada: o ajuste a deixa como está",
  "servers.endpointTuner.table.aria":
    "Mudanças na ordem dos endereços de {name}",
  "servers.endpointTuner.col.order": "Nova ordem",
  "servers.endpointTuner.figure":
    "{name}: {requests} requisições, {errors} erros, {speed} por conexão, fora do ar {downs} vezes",
  "servers.endpointTuner.undone": "Desfeito",
  "servers.endpointTuner.undo": "Desfazer",
  "servers.endpointTuner.undo.aria":
    "Desfazer a última reordenação dos endereços de {name}",
  "servers.hours.title": "Horários do provedor de {name}",
  "servers.hours.sub":
    "O Gonzo compara cada dia da semana e hora com as outras horas do servidor nas últimas 4 semanas. Dias da semana e horas estão no fuso horário do agendamento, {zone}",
  "servers.hours.server": "Servidor",
  "servers.hours.mode.label": "Horários do provedor de {name}",
  "servers.hours.mode.off": "Desligado",
  "servers.hours.mode.suggest": "Apenas sugerir",
  "servers.hours.mode.apply": "Aplicar",
  "servers.hours.mode.hint.off":
    "Desligado: os horários deste servidor não são analisados e nada é alterado",
  "servers.hours.mode.hint.suggest":
    "Apenas sugerir: os horários ruins são mostrados aqui e nada é alterado",
  "servers.hours.mode.hint.apply":
    "Aplicar: em um horário ruim, este servidor perde prioridade para artigos novos e os outros servidores são usados primeiro; cada mudança é registrada e pode ser desfeita",
  "servers.hours.hold": "Reter este servidor nos horários ruins",
  "servers.hours.hold.hint":
    "Em vez de apenas reduzir a prioridade dele. Um servidor retido ainda é consultado sobre os artigos que nenhum outro servidor tem, e nunca é retido quando nenhum outro servidor pode assumir o lugar dele",
  "servers.hours.notEnough.title": "Ainda não há dados suficientes",
  "servers.hours.notEnough.body":
    "{days} dias de histórico até agora. O Gonzo precisa de cerca de 3 semanas, e de pelo menos 6 combinações de dia da semana e hora com 3 ou mais observações cada, antes de marcar qualquer coisa",
  "servers.hours.now.none":
    "{day} {hour} não é um horário ruim para este servidor",
  "servers.hours.now.lowered":
    "{day} {hour} é um horário ruim: este servidor tem a prioridade reduzida até ele acabar",
  "servers.hours.now.held":
    "{day} {hour} é um horário ruim: este servidor fica retido até ele acabar",
  "servers.hours.now.wouldLower":
    "{day} {hour} é um horário ruim. Com Aplicar, este servidor teria a prioridade reduzida",
  "servers.hours.now.wouldHold":
    "{day} {hour} é um horário ruim. Com Aplicar, este servidor seria retido",
  "servers.hours.now.blocked":
    "{day} {hour} é um horário ruim, mas nada é alterado: nenhum outro servidor poderia assumir neste horário",
  "servers.hours.grid.region": "Mapa de dia da semana por hora de {name}",
  "servers.hours.grid.aria":
    "Horários do provedor de {name}, dia da semana por hora em {zone}. As setas movem, Enter seleciona uma hora",
  "servers.hours.corner": "Dia da semana e hora",
  "servers.hours.legend.aria": "O que as células significam",
  "servers.hours.kind.none": "Sem dados",
  "servers.hours.kind.ok": "Normal",
  "servers.hours.kind.slow": "Lento",
  "servers.hours.kind.failing": "Com falhas",
  "servers.hours.kind.both": "Lento e com falhas",
  "servers.hours.glyph.slow": "L",
  "servers.hours.glyph.failing": "F",
  "servers.hours.glyph.both": "LF",
  "servers.hours.cell.detail":
    "{speed} contra um típico de {typical}, {failed} dos artigos falharam, observado {n} vezes",
  "servers.hours.cell.aria": "{day} {hour}: {state}. {detail}",
  "servers.hours.detail.none":
    "Selecione uma hora no mapa para ver os números dela",
  "servers.hours.detail.title": "{day}, {from} a {to}",
  "servers.hours.detail.noData":
    "O servidor entregou pouco demais nesta hora, nas últimas 4 semanas, para dizer algo",
  "servers.hours.detail.speed": "Velocidade durante a transferência",
  "servers.hours.detail.fail": "Artigos com falha",
  "servers.hours.detail.obs": "Observado",
  "servers.hours.detail.vs": "{value} (típico {typical})",
  "servers.hours.detail.obsValue": "{n} vezes em 4 semanas",
  "servers.hours.detail.fine":
    "Não marcado: esta hora é parecida com as outras horas do servidor",
  "servers.hours.rule.button": "Transformar em regra do agendador",
  "servers.hours.rule.aria":
    "Transformar em regra do agendador: {day}, {from} a {to} de {name}",
  "servers.hours.rule.hint":
    "Adiciona uma regra que desliga o servidor em {day}, {from} a {to}",
  "servers.hours.rule.added":
    "Regra do agendador “{name}” adicionada. Edite ou remova em Configurações, Agendamento",
  "servers.hours.marked.title": "Horas marcadas como piores",
  "servers.hours.marked.none":
    "Nenhuma combinação de dia da semana e hora está marcada como claramente pior para este servidor",
  "servers.hours.marked.aria": "Horas marcadas como piores para {name}",
  "servers.hours.col.when": "Dia da semana e hora",
  "servers.hours.col.kind": "Tipo",
  "servers.hours.col.change": "Mudança",
  "servers.hours.log.title": "Mudanças feitas pelo ajuste",
  "servers.hours.log.none":
    "O ajuste não alterou nada nos horários deste servidor",
  "servers.hours.log.aria": "Mudanças nos horários do provedor de {name}",
  "servers.hours.change.lower": "Prioridade reduzida",
  "servers.hours.change.hold": "Retido",
  "servers.hours.change.restore": "Encerrado",
  "servers.hours.undone": "Desfeito",
  "servers.hours.undo": "Desfazer",
  "servers.hours.undo.aria":
    "Desfazer a mudança nos horários do provedor de {name}; o servidor passa para apenas sugerir",
  "sources.add": "Adicionar fonte",
  "sources.add.nzb": "Servidor Usenet",
  "sources.add.debrid": "Conta Debrid",
  "sources.add.remote": "Fonte remota",
  "sources.add.http": "Login de um site",
  "sources.col.source": "Fonte",
  "sources.col.kind": "Protocolo",
  "sources.col.state": "Estado",
  "sources.col.speed": "Velocidade",
  "sources.col.conns": "Conexões ou peers",
  "sources.col.quota": "Cota",
  "sources.col.error": "Último erro",
  "sources.col.enabled": "Ativa",
  "sources.detail": "Fonte selecionada",
  "sources.empty.title": "Ainda não há fontes",
  "sources.empty.description":
    "Adicione um servidor Usenet, uma conta Debrid ou uma fonte remota para o Gonzo ter de onde baixar.",
  "sources.empty.filtered": "Nenhuma fonte corresponde a estes filtros",
  "sources.filter.all": "Todas",
  "sources.filter.kind": "Protocolo",
  "sources.filter.state": "Estado",
  "sources.quota.bytes": "{used} de {limit}",
  "sources.quota.slots": "{used} de {limit} vagas",
  "sources.rename": "Renomear",
  "sources.rename.invalid": "O nome está vazio ou é longo demais.",
  "sources.rename.label": "Nome",
  "sources.settings.title": "Configurações do protocolo",
  "sources.settings.sub":
    "Limites compartilhados, ordem e regras de um protocolo inteiro",
  "sources.stat.of": "de {total} funcionam",
  "sources.stat.peers": "{n} peers",
  "sources.stat.problems": "{slow} lentas · {down} fora do ar",
  "sources.stat.remote": "Remotas e web",
  "sources.stat.servers": "{n} servidores · {conns} conexões",
  "sources.stat.sources": "Fontes",
  "sources.stat.working": "{n} funcionam",
  "sources.sub": "{up} de {total} fontes funcionam",
  "sources.switch": "Ligar ou desligar {name}",
  "sources.table": "Fontes",
  "sources.torrentNetwork": "Rede de torrents",
  "sources.reason.switched_off": "Desligada",
  "sources.reason.unavailable":
    "Esta versão não tem cliente para este protocolo",
  "sources.reason.server_down":
    "Fora do ar após {failures} falhas, nova tentativa às {time}",
  "sources.reason.erroring": "{n} erros na última hora",
  "sources.reason.high_latency": "Respostas lentas (p95 {ms} ms)",
  "sources.reason.other": "Veja a fonte para detalhes",
  "sources.reason.path_down":
    "O caminho de rede está fora do ar, os torrents ficam retidos",
  "sources.reason.premium_expired": "O premium acabou",
  "sources.reason.protocol_disabled":
    "{protocol} está desligado nas configurações de protocolos",
  "sources.reason.rate_limited": "Limitada até {time}",
  "sources.reason.service_down":
    "O serviço está fora do ar, nova tentativa às {time}",
  "sources.reason.slots_full": "{used} de {limit} vagas em uso",
  "sources.reason.token_refused": "O serviço recusou o token",
  "sources.reason.unreachable": "Inacessível",
  "sources.error.auth_failed": "Login recusado",
  "sources.error.connection_lost": "Conexão perdida",
  "sources.error.connection_refused": "Conexão recusada",
  "sources.error.dns_failed": "Falha na resolução do nome",
  "sources.error.failed": "Falhou",
  "sources.error.path_down": "Caminho de rede fora do ar",
  "sources.error.rate_limited": "Limitada por taxa",
  "sources.error.timeout": "Tempo esgotado",
  "sources.error.tls_failed": "TLS falhou",
} satisfies Record<keyof typeof servers, string>;
