import type { history } from "../en/history.ts";

// Brazilian Portuguese. Typed against the English keys: a key missing here fails tsc.
export const ptBRHistory = {
  "history.details.cannotRerunBody.link":
    "{text} Tente o download novamente ou adicione o link de novo.",
  "history.details.cannotRerunBody.remote":
    "{text} Tente o download novamente ou adicione o arquivo de novo.",
  "history.details.cannotRerunBody.torrent":
    "{text} Tente o download novamente ou adicione o torrent de novo.",
  "history.details.droppedMirrors": "Espelhos descartados",
  "history.details.retryHint.debrid":
    "Tentar de novo pede os arquivos ao serviço outra vez e continua do que está no disco. ",
  "history.details.retryHint.http":
    "Tentar de novo baixa o arquivo outra vez do seu endereço e continua do que está no disco se o servidor permitir retomar. ",
  "history.details.retryHint.remote":
    "Tentar de novo copia os arquivos outra vez da origem e continua do que está no disco. ",
  "history.details.retryHint.torrent":
    "Tentar de novo reconecta ao enxame e continua a partir das peças que ainda estão verificadas no disco. ",
  "history.details.seeding": "Semeadura",
  "history.details.servedBy": "Baixado de",
  "history.details.uploaded": "Enviado",
  "history.failure.articles_missing": "Artigos ausentes em todos os servidores",
  "history.failure.failed.debrid": "Falha no download via debrid",
  "history.failure.failed.http": "Falha no download da web",
  "history.failure.failed.remote": "Falha na transferência remota",
  "history.failure.failed.torrent": "Falha no download do torrent",
  "history.failure.fetch_failed.source": "Não foi possível acessar a origem",
  "history.failure.fetch_failed.torrent": "Não foi possível buscar o torrent",
  "history.failure.repair_insufficient": "Dados de reparo insuficientes",
  "history.failure.password_required": "Senha necessária",
  "history.failure.encrypted_no_password":
    "Nenhuma senha abre o arquivo compactado",
  "history.failure.unwanted_extension": "Arquivo indesejado",
  "history.failure.no_space": "Sem espaço em disco",
  "history.failure.fetch_failed": "Não foi possível buscar o NZB",
  "history.failure.verify_failed": "Falha na verificação",
  "history.failure.extract_failed": "Falha na extração",
  "history.failure.publish_failed": "Não foi possível publicar a saída",
  "history.failure.interrupted": "Interrompida",
  "history.failure.past_retention":
    "Mais antiga do que qualquer servidor guarda",
  "history.failure.failed": "Falhou",
  "history.data.loadError": "Não foi possível carregar o histórico",
  "history.failure.verify_failed.http": "O checksum não confere",
  "history.failure.verify_failed.torrent": "As peças falharam na checagem",
  "history.model.finished.today": "Hoje {time}",
  "history.model.finished.yesterday": "Ontem {time}",
  "history.model.finished.day": "{day} {time}",
  "history.model.stage.fetchSource": "Acessar a origem",
  "history.model.stage.fetchTorrent": "Buscar torrent",
  "history.model.stage.verifyChecksum": "Checksum",
  "history.model.stage.verifyTorrent": "Checagem das peças",
  "history.model.took.hm": "{h} h {m} min",
  "history.model.took.ms": "{m} min {s} s",
  "history.model.took.s": "{s} s",
  "history.model.downloadedOf": "{done} de {total}",
  "history.model.unit.s": "s",
  "history.model.unit.min": "min",
  "history.model.unit.h": "h",
  "history.model.stage.fetch": "Buscar NZB",
  "history.model.stage.download": "Download",
  "history.model.stage.verify": "Verificação",
  "history.model.stage.repair": "Reparo",
  "history.model.stage.extract": "Extração",
  "history.model.stage.publish": "Publicação",
  "history.model.outcome.completed": "Concluída",
  "history.model.outcome.repaired": "Reparada",
  "history.model.outcome.failed": "Falhou",
  "history.model.outcome.cancelled": "Cancelada",
  "history.model.outputKept": "arquivos mantidos em incompletos",
  "history.retention.days": "{count, plural, one {# dia} other {# dias}}",
  "history.retention.year": "1 ano",
  "history.retention.forever": "Para sempre",
  "history.retention.never": "Nunca",
  "history.retention.saved": "Retenção salva.",
  "history.retention.enterWhole": "Digite um número inteiro, 0 ou mais.",
  "history.retention.title": "Retenção",
  "history.retention.description":
    "As linhas do histórico são removidas; os arquivos no disco não.",
  "history.retention.keepFor": "Manter o histórico por",
  "history.retention.keepFor.hint":
    "Linhas mais antigas são removidas toda noite",
  "history.retention.keepAtMost": "Manter no máximo",
  "history.retention.keepAtMost.hint":
    "O limite que for atingido primeiro; 0 mantém todas as linhas",
  "history.retention.maxRows.aria": "Máximo de linhas",
  "history.retention.archiveAfter": "Arquivar após",
  "history.retention.archiveAfter.hint":
    "As tarefas concluídas vão para a visão de arquivo morto e saem do histórico da API do SABnzbd",
  "history.retention.keepDeleted": "Manter tarefas excluídas no arquivo morto",
  "history.retention.keepDeleted.hint":
    "Ligado: uma exclusão pela API do SABnzbd move as tarefas concluídas para o arquivo morto. Desligado: remove-as de vez",
  "history.retention.keepFailed": "Manter tarefas com falha até serem tratadas",
  "history.details.rerunStarted":
    "O pós-processamento começou de novo a partir dos arquivos baixados. Acompanhe em Downloads.",
  "history.details.stageAttempt": "{stage} · tentativa {attempt} de {total}",
  "history.details.tookDownload": "{time} de download",
  "history.details.tookPostprocess": "{time} de pós-processamento",
  "history.details.jobId": "ID da tarefa",
  "history.details.stage": "Etapa",
  "history.details.downloaded": "Baixado",
  "history.details.keptFiles": "Arquivos mantidos",
  "history.details.keptCount":
    "{count, plural, one {# arquivo} other {# arquivos}} · {size}",
  "history.details.keptCountMore":
    "{count, plural, one {# arquivo} other {# arquivos}} · {size} ou mais",
  "history.details.size": "Tamanho",
  "history.details.took": "Duração",
  "history.details.cost": "Custo",
  "history.details.added": "Adicionada",
  "history.details.finished": "Concluída",
  "history.details.archive": "Arquivo morto",
  "history.details.inArchive": "No arquivo morto",
  "history.details.output": "Saída",
  "history.details.addedBy": "Adicionada por",
  "history.details.addedByStatus": "{app} · status {status}",
  "history.details.failedAt": "Falhou em {stage} · {time}",
  "history.details.outcomeAt": "{outcome} · {time}",
  "history.details.deleteFiles": "Excluir arquivos",
  "history.details.markCompleted": "Marcar como concluída",
  "history.details.retryPostprocess": "Tentar o pós-processamento novamente",
  "history.details.retryDownload": "Tentar o download novamente",
  "history.details.removeFromHistory": "Remover do histórico",
  "history.details.noExplanation":
    "Nenhuma explicação foi registrada para esta tarefa.",
  "history.details.shortBlocks":
    "O par2 ainda está com {count, plural, one {# bloco} other {# blocos}} a menos.",
  "history.details.markedTitle": "Marcada como concluída manualmente",
  "history.details.markedBody":
    "Esta tarefa falhou e foi marcada como concluída. Os arquivos foram deixados onde estão e nenhuma conclusão foi anunciada.",
  "history.details.notImportedTitle": "Não importado",
  "history.details.notImportedBody":
    "Este download terminou e a pasta dele continua no lugar: nenhum app o recolheu. Verifique se o app que o adicionou consegue ler {path}. Se você não precisa dos arquivos, use Excluir arquivos abaixo; o Gonzo nunca os remove sozinho.",
  "history.details.cannotRerun":
    "Não é possível executar o pós-processamento novamente",
  "history.details.cannotRerunBody":
    "{text} Tente o download novamente ou adicione o NZB de novo.",
  "history.details.missingByServer": "Ausentes por servidor",
  "history.details.missingPercent": "{percent}% ausentes",
  "history.details.whatNext": "O que acontece em seguida",
  "history.details.appSeesFailure":
    "{app} vê a falha na próxima consulta e pode procurar outro lançamento. ",
  "history.details.retryReuses":
    "Tentar novamente aqui reaproveita os {size} já baixados.",
  "history.details.retryQueues":
    "Tentar novamente aqui coloca a tarefa na fila de novo; os arquivos mantidos da execução com falha são reaproveitados.",
  "history.details.stageLogs": "Logs das etapas",
  "history.details.noPostprocess":
    "Nenhum pós-processamento foi executado para esta tarefa.",
  "history.details.stageSummary": "{stage}, tentativa {attempt}: {result}",
  "history.details.stageOk": "teve sucesso",
  "history.details.stageFailed": "falhou",
  "history.details.stageUnfinished": "não terminou",
  "history.details.stageOutcome": "Resultado: {outcome}",
  "history.details.logAria": "Log de {stage}, tentativa {attempt}",
  "history.details.noOutput": "(sem saída)",
  "history.details.stateChanges": "Mudanças de estado",
  "history.details.start": "início",
  "history.page.tab.all": "Todas",
  "history.page.col.outcome": "Resultado",
  "history.page.col.size": "Tamanho",
  "history.page.col.finished": "Concluída",
  "history.page.col.took": "Duração",
  "history.page.col.output": "Saída",
  "history.page.col.actions": "Ações",
  "history.page.retryPartial":
    "{failed} de {total} {total, plural, one {tarefa não foi tentada novamente} other {tarefas não foram tentadas novamente}}",
  "history.page.retried":
    "{count, plural, one {# tarefa colocada} other {# tarefas colocadas}} na fila de novo",
  "history.page.retriedBody": "Acompanhe em Downloads.",
  "history.page.retryError": "Não foi possível tentar novamente",
  "history.page.markPartial":
    "{failed} de {total} {total, plural, one {tarefa não foi marcada} other {tarefas não foram marcadas}}",
  "history.page.marked":
    "{count, plural, one {# tarefa marcada} other {# tarefas marcadas}} como concluída",
  "history.page.markedBody":
    "Os arquivos foram deixados onde estão. Nenhuma conclusão foi anunciada.",
  "history.page.markError": "Não foi possível marcar como concluída",
  "history.page.movePartial":
    "{failed} de {total} {total, plural, one {tarefa não foi movida} other {tarefas não foram movidas}}",
  "history.page.movedToArchive":
    "{count, plural, one {# tarefa movida} other {# tarefas movidas}} para o arquivo morto",
  "history.page.movedBack":
    "{count, plural, one {# tarefa movida} other {# tarefas movidas}} de volta para o histórico",
  "history.page.moveError": "Não foi possível mover",
  "history.page.removed":
    "{count, plural, one {# tarefa removida} other {# tarefas removidas}} {source, select, archive {do arquivo morto} other {do histórico}}",
  "history.page.removeKept":
    "{count} mantidas porque os arquivos não puderam ser excluídos: {error}",
  "history.page.removeFilesDeleted":
    "Arquivos de {count, plural, one {# tarefa excluídos} other {# tarefas excluídos}}.",
  "history.page.removeFilesKept": "Os arquivos no disco foram deixados em paz.",
  "history.page.removeError": "Não foi possível remover",
  "history.page.askRemoveOne":
    "Remover esta tarefa {source, select, archive {do arquivo morto} other {do histórico}}?",
  "history.page.askRemoveMany":
    "Remover {count} tarefas {source, select, archive {do arquivo morto} other {do histórico}}?",
  "history.page.askRemoveManyText":
    "{count} tarefas serão removidas {source, select, archive {do arquivo morto} other {do histórico}}.",
  "history.page.clearFailedTitle":
    "Remover {count, plural, one {# tarefa com falha} other {# tarefas com falha}} do histórico?",
  "history.page.clearFailedText":
    "Todas as tarefas com falha em {range} são removidas do histórico.",
  "history.page.clearFailedTextFiltered":
    "Todas as tarefas com falha em {range} que correspondem à pesquisa e à categoria são removidas do histórico.",
  "history.page.clearFailedTextProtocol":
    "Todas as tarefas com falha em {range} do protocolo escolhido, e que correspondem à pesquisa e à categoria, se houver, são removidas do histórico.",
  "history.page.pathCopied": "Caminho de saída copiado",
  "history.page.pathCopyFailed": "Não foi possível copiar o caminho",
  "history.page.menu.openDetails": "Abrir detalhes",
  "history.page.menu.retryDownload": "Tentar o download novamente",
  "history.page.menu.markCompleted": "Marcar como concluída…",
  "history.page.menu.moveBack": "Mover de volta para o histórico",
  "history.page.menu.moveToArchive": "Mover para o arquivo morto",
  "history.page.menu.copyPath": "Copiar caminho de saída",
  "history.page.menu.removeFromHistory": "Remover do histórico…",
  "history.page.menu.deleteAndRemove": "Excluir arquivos e remover…",
  "history.page.allCategories": "Todas as categorias",
  "history.page.import.aria": "Status da importação",
  "history.page.import.any": "Qualquer saída",
  "history.page.import.notImported": "Não importado",
  "history.page.notImportedBadge": "Não importado · {size}",
  "history.page.notImportedHint":
    "Nenhum app recolheu este download; a saída dele ainda está em {path}",
  "history.page.anyReason": "Qualquer motivo de falha",
  "history.page.eyebrow": "Cliente de download",
  "history.page.title": "Histórico",
  "history.page.subArchive":
    "{count, plural, one {# tarefa arquivada} other {# tarefas arquivadas}} · fora do histórico da API do SABnzbd · as saídas continuam no disco",
  "history.page.subHistory":
    "{count, plural, one {# tarefa} other {# tarefas}} em {range} · as saídas continuam no disco quando o histórico é removido",
  "history.page.loading": "Carregando o histórico…",
  "history.page.view.aria": "Visão",
  "history.page.view.archive": "Arquivo morto",
  "history.page.exportCsv": "Exportar CSV",
  "history.page.clearFailed": "Limpar com falha",
  "history.page.archiveOffTitle":
    "O arquivamento de tarefas excluídas está desligado",
  "history.page.archiveOffBody":
    "Uma exclusão pela API do SABnzbd remove as tarefas de vez.",
  "history.page.archiveOffNoAge":
    " Também não há idade de arquivamento definida, então só as tarefas que você move para cá manualmente são arquivadas.",
  "history.page.archiveOffAge":
    " Só as tarefas com mais de {days, plural, one {# dia} other {# dias}}, ou movidas para cá manualmente, chegam ao arquivo morto.",
  "history.page.loadError": "Não foi possível carregar o histórico",
  "history.page.success": "{rate}% de sucesso",
  "history.page.noFinished": "nenhum download concluído ainda",
  "history.page.vsPrevious":
    "vs. {days, plural, one {# dia} other {# dias}} anteriores",
  "history.page.inRange": "neste período",
  "history.page.median": "Tempo mediano até concluir",
  "history.page.medianSub": "download {download} · pós-processamento {post}",
  "history.page.noCompleted": "nenhuma tarefa concluída",
  "history.page.delivered": "Dados entregues",
  "history.page.perDay": "{size} por dia",
  "history.page.completedJobs": "tarefas concluídas",
  "history.page.emptyArchiveTitle": "O arquivo morto está vazio",
  "history.page.emptyTitle": "Nada foi concluído ainda",
  "history.page.emptyArchiveBody":
    "As tarefas concluídas mais antigas que a idade de arquivamento vêm para cá. Defina a idade em Arquivar após ou mova uma tarefa manualmente.",
  "history.page.emptyBody":
    "Downloads concluídos, falhas e cancelamentos aparecem aqui.",
  "history.page.archivedJobs": "Tarefas arquivadas",
  "history.page.finishedJobs": "Tarefas concluídas",
  "history.page.searchArchive": "Pesquisar no arquivo morto",
  "history.page.searchHistory": "Pesquisar no histórico",
  "history.page.category.aria": "Categoria",
  "history.page.failureReason.aria": "Motivo da falha",
  "history.page.bulk.aria": "Ações para as tarefas selecionadas",
  "history.page.selected": "{count} selecionadas",
  "history.page.onlyFailedRetry":
    "Só tarefas com falha podem ser tentadas novamente",
  "history.page.retryCount": "Tentar novamente {count}",
  "history.page.onlyFailedMark":
    "Só tarefas com falha podem ser marcadas como concluídas",
  "history.page.markCount": "Marcar {count} como concluídas",
  "history.page.mark": "Marcar como concluída",
  "history.page.removeFromArchive": "Remover do arquivo morto",
  "history.page.removeFromHistory": "Remover do histórico",
  "history.page.deleteFiles": "Excluir arquivos",
  "history.page.noMatch":
    "Nenhuma tarefa concluída corresponde a estes filtros.",
  "history.page.nothingArchived": "Nada está arquivado.",
  "history.page.nothingInRange": "Nada foi concluído neste período de datas.",
  "history.page.selectAll": "Selecionar todas as exibidas",
  "history.page.select": "Selecionar {name}",
  "history.page.markedByHand": "marcada como concluída manualmente",
  "history.page.notified": "{app} notificado",
  "history.page.retryRow": "Tentar {name} novamente",
  "history.page.copyPathRow": "Copiar caminho de saída de {name}",
  "history.page.moreActions": "Mais ações para {name}",
  "history.page.keep": "Manter",
  "history.page.deleteAndRemove": "Excluir arquivos e remover",
  "history.page.alsoDelete": "Excluir também os arquivos no disco",
  "history.page.alsoDelete.hint":
    "A saída publicada da tarefa e a pasta de incompletos dela. Nada mais é tocado.",
  "history.page.markTitleOne": "Marcar esta tarefa com falha como concluída?",
  "history.page.markTitleMany":
    "Marcar {count} tarefas com falha como concluídas?",
  "history.page.keepFailed": "Manter como com falha",
  "history.page.markJobs": "{count} tarefas",
  "history.page.markBody":
    "A tarefa é informada como concluída ao app que a adicionou. Os arquivos continuam onde estão e nada é movido ou excluído. Nenhuma notificação de conclusão nem ação de integração é executada, já que o download não terminou. A alteração é registrada no log de auditoria.",
  "history.page.range.today": "hoje",
  "history.page.range.lastDays": "os últimos {days} dias",
  "history.page.range.span": "{from} a {to}",
} satisfies Record<keyof typeof history, string>;
