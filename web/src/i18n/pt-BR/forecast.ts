import type { forecast } from "../en/forecast.ts";

// Brazilian Portuguese. Typed against the English keys: a key missing here fails tsc.
export const ptBRForecast = {
  "forecast.class.likely": "Provavelmente será concluída",
  "forecast.class.doubtful": "Duvidosa",
  "forecast.class.unlikely": "Provavelmente não será concluída",
  "forecast.class.unknown": "Sem previsão",
  "forecast.classShort.likely": "Provável",
  "forecast.classShort.doubtful": "Duvidosa",
  "forecast.classShort.unlikely": "Improvável",
  "forecast.classShort.unknown": "Desconhecida",
  "forecast.reason.sample_missing":
    "{missing} de {sampled} artigos amostrados ausentes em todos os servidores",
  "forecast.reason.sample_complete":
    "Todos os {sampled} artigos amostrados estão em algum servidor",
  "forecast.reason.sample_unavailable":
    "Nenhum servidor pôde ser consultado sobre este NZB agora",
  "forecast.reason.not_sampled":
    "Sem amostragem: nenhum servidor foi consultado sobre este NZB; a previsão se baseia na idade, nos blocos PAR2 e no que seus servidores mediram",
  "forecast.reason.par2_short":
    "O PAR2 cobre {coverage_pct} %, mas {missing_pct} % parecem ausentes",
  "forecast.reason.par2_covers":
    "O PAR2 cobre {coverage_pct} % e {missing_pct} % parecem ausentes",
  "forecast.reason.par2_none": "Sem dados de recuperação PAR2",
  "forecast.reason.par2_unknown":
    "Há dados de recuperação PAR2, mas o tamanho deles ainda não é conhecido",
  "forecast.reason.age_rate":
    "Postado há {age}; seus servidores têm {rate_pct} % de sucesso nessa idade",
  "forecast.reason.age_old":
    "Postado há {age}; ainda não há taxa de sucesso medida para essa idade",
  "forecast.reason.no_evidence": "Ainda não há base para uma previsão",
  "forecast.age.days": "{count, plural, one {# dia} other {# dias}}",
  "forecast.age.months": "{count, plural, one {# mês} other {# meses}}",
  "forecast.age.years": "{count, plural, one {# ano} other {# anos}}",
  "forecast.reasons.aria": "Motivos da previsão de {name}",
  "forecast.note":
    "Uma estimativa feita a partir de uma pequena amostra de artigos, não uma promessa.",
  "forecast.queue.label": "Previsão de conclusão: {class}. {reason}",
  "forecast.card.title": "Previsão de conclusão",
  "forecast.card.sub":
    "Feita quando a tarefa foi adicionada, a partir de uma amostra dos artigos.",
  "forecast.card.outcome": "O que aconteceu: {what}",
  "forecast.outcome.completed": "a tarefa foi concluída",
  "forecast.outcome.failed": "a tarefa falhou",
  "forecast.outcome.cancelled": "a tarefa foi cancelada",
  "forecast.stats.title": "Precisão da previsão",
  "forecast.stats.sub":
    "Como as previsões de conclusão se compararam ao que aconteceu, para as tarefas adicionadas neste período",
  "forecast.stats.col.forecast": "Previsão",
  "forecast.stats.col.completed": "Concluídas",
  "forecast.stats.col.failed": "Com falha",
  "forecast.stats.col.cancelled": "Canceladas",
  "forecast.stats.col.pending": "Não finalizadas",
  "forecast.stats.likelyCompleted":
    "{pct} das tarefas prováveis foram concluídas ({done} de {total}).",
  "forecast.stats.unlikelyFailed":
    "{pct} das tarefas improváveis falharam ({done} de {total}).",
  "forecast.stats.noneEnded":
    "Nenhuma previsão foi comparada com um resultado neste período ainda.",
  "forecast.stats.overTime": "Ao longo do tempo",
  "forecast.stats.legend.likely": "Tarefas prováveis que foram concluídas",
  "forecast.stats.legend.unlikely": "Tarefas improváveis que falharam",
  "forecast.stats.chartAria":
    "Parcela das tarefas prováveis que foram concluídas e das improváveis que falharam, por dia",
  "forecast.stats.table": "Previsão e resultado",
  "forecast.band.lt_1d": "<1 dia",
  "forecast.band.lt_7d": "<1 semana",
  "forecast.band.lt_30d": "<1 mês",
  "forecast.band.lt_1y": "<1 ano",
  "forecast.band.lt_3y": "<3 anos",
  "forecast.band.older": "Mais antigos",
  "forecast.providers.title": "Contribuição dos provedores",
  "forecast.providers.sub":
    "Sucesso por idade do artigo e os artigos que só cada servidor forneceu",
  "forecast.providers.col.server": "Servidor",
  "forecast.providers.col.unique": "Exclusivos",
  "forecast.providers.col.backup": "Consultado como reserva",
  "forecast.providers.rate": "{rate} %",
  "forecast.providers.cellUnique": "{count} exclusivos",
  "forecast.providers.noRate": "—",
  "forecast.providers.fallback": "reserva",
  "forecast.providers.off": "desativado",
  "forecast.providers.removed": "removido",
  "forecast.providers.empty": "Nada foi medido neste período ainda.",
  "forecast.providers.footnote":
    "O sucesso é a proporção de artigos que um servidor tinha entre os que tinha ou não quando foi consultado primeiro; um tempo limite esgotado ou uma conexão interrompida não conta contra ele. Artigos exclusivos são os que um servidor forneceu depois que outro não conseguiu, então um servidor consultado primeiro que tem tudo não mostra nenhum.",
  "forecast.providers.table":
    "Sucesso do provedor e contribuição exclusiva por idade do artigo",
  "forecast.providers.drop.title": "{name} contribui pouco neste período",
  "forecast.providers.drop.body":
    "{unique} de {articles} artigos ({share}) vieram apenas deste servidor, e ele foi consultado {lookups} vezes como reserva. Isto é uma sugestão baseada nesses números, não um veredito: ele ainda pode proteger artigos que não apareceram neste período. Se ele gera custo, talvez valha a pena reavaliar mantê-lo.",
  "forecast.providers.drop.rule":
    "Uma sugestão aparece para um servidor ativado que foi consultado pelo menos {lookups} vezes como reserva, quando os servidores entregaram juntos pelo menos {articles} artigos e ele sozinho forneceu menos de {share} deles.",
  "forecast.ranking.title": "Classificar servidores por sucesso",
  "forecast.ranking.help":
    "Ordene servidores da mesma prioridade e função por quantas vezes tinham o artigo, para a idade do artigo. Um servidor nunca passa de uma faixa de prioridade ou função para outra, e a ordem configurada desempata e vale até que haja medições suficientes. A ordem é apenas uma preferência: um artigo vai para o servidor mais bem classificado que tiver uma conexão livre, e para o seguinte imediatamente quando o melhor não tiver, de modo que todas as conexões continuam em uso e a velocidade total não cai.",
  "forecast.ranking.switch":
    "Classificar servidores da mesma prioridade pelo sucesso medido",
  "forecast.ranking.evidence":
    "Um servidor precisa de {min} consultas em uma faixa de idade antes de ser comparado nela.",
  "forecast.ranking.error": "Não foi possível alterar a classificação",
} satisfies Record<keyof typeof forecast, string>;
