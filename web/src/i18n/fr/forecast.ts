import type { forecast } from "../en/forecast.ts";

// French. Typed against the English keys: a key missing here fails tsc.
export const frForecast = {
  "forecast.class.likely": "Devrait se terminer",
  "forecast.class.doubtful": "Douteux",
  "forecast.class.unlikely": "Peu susceptible de se terminer",
  "forecast.class.unknown": "Aucune prévision",
  "forecast.classShort.likely": "Probable",
  "forecast.classShort.doubtful": "Douteux",
  "forecast.classShort.unlikely": "Improbable",
  "forecast.classShort.unknown": "Inconnu",
  "forecast.reason.sample_missing":
    "{missing} articles échantillonnés sur {sampled} manquent sur tous les serveurs",
  "forecast.reason.sample_complete":
    "Les {sampled} articles échantillonnés sont tous présents sur un serveur",
  "forecast.reason.sample_unavailable":
    "Aucun serveur n’a pu être interrogé sur ce NZB pour le moment",
  "forecast.reason.not_sampled":
    "Non échantillonné : aucun serveur n’a été interrogé sur ce NZB, la prévision repose sur son âge, ses blocs PAR2 et les mesures de vos serveurs",
  "forecast.reason.par2_short":
    "PAR2 couvre {coverage_pct} % mais {missing_pct} % semblent manquer",
  "forecast.reason.par2_covers":
    "PAR2 couvre {coverage_pct} % et {missing_pct} % semblent manquer",
  "forecast.reason.par2_none": "Aucune donnée de récupération PAR2",
  "forecast.reason.par2_unknown":
    "Des données de récupération PAR2 sont présentes, mais leur taille n'est pas encore connue",
  "forecast.reason.age_rate":
    "Posté il y a {age} ; vos serveurs ont un taux de réussite de {rate_pct} % à cet âge",
  "forecast.reason.age_old":
    "Posté il y a {age} ; aucun taux de réussite n’est encore mesuré pour cet âge",
  "forecast.reason.no_evidence":
    "Rien sur quoi fonder une prévision pour l’instant",
  "forecast.age.days": "{count, plural, one {# jour} other {# jours}}",
  "forecast.age.months": "{count, plural, one {# mois} other {# mois}}",
  "forecast.age.years": "{count, plural, one {# an} other {# ans}}",
  "forecast.reasons.aria": "Raisons de la prévision pour {name}",
  "forecast.note":
    "Une prédiction faite à partir d’un petit échantillon d’articles, pas une promesse.",
  "forecast.queue.label": "Prévision d’achèvement : {class}. {reason}",
  "forecast.card.title": "Prévision d’achèvement",
  "forecast.card.sub":
    "Établie à l’ajout de la tâche, à partir d’un échantillon de ses articles.",
  "forecast.card.outcome": "Ce qui s’est passé : {what}",
  "forecast.outcome.completed": "la tâche s’est terminée",
  "forecast.outcome.failed": "la tâche a échoué",
  "forecast.outcome.cancelled": "la tâche a été annulée",
  "forecast.stats.title": "Précision des prévisions",
  "forecast.stats.sub":
    "Comparaison des prévisions d’achèvement avec le résultat, pour les tâches ajoutées sur cette période",
  "forecast.stats.col.forecast": "Prévision",
  "forecast.stats.col.completed": "Terminées",
  "forecast.stats.col.failed": "Échouées",
  "forecast.stats.col.cancelled": "Annulées",
  "forecast.stats.col.pending": "Non terminées",
  "forecast.stats.likelyCompleted":
    "{pct} des tâches jugées probables se sont terminées ({done} sur {total}).",
  "forecast.stats.unlikelyFailed":
    "{pct} des tâches jugées improbables ont échoué ({done} sur {total}).",
  "forecast.stats.noneEnded":
    "Aucune prévision n’a encore été comparée à un résultat sur cette période.",
  "forecast.stats.overTime": "Au fil du temps",
  "forecast.stats.legend.likely": "Tâches probables terminées",
  "forecast.stats.legend.unlikely": "Tâches improbables échouées",
  "forecast.stats.chartAria":
    "Part des tâches probables terminées et des tâches improbables échouées, par jour",
  "forecast.stats.table": "Prévision et résultat",
  "forecast.band.lt_1d": "<1 jour",
  "forecast.band.lt_7d": "<1 semaine",
  "forecast.band.lt_30d": "<1 mois",
  "forecast.band.lt_1y": "<1 an",
  "forecast.band.lt_3y": "<3 ans",
  "forecast.band.older": "Plus ancien",
  "forecast.providers.title": "Contribution des fournisseurs",
  "forecast.providers.sub":
    "Réussite selon l’âge de l’article, et articles fournis uniquement par chaque serveur",
  "forecast.providers.col.server": "Serveur",
  "forecast.providers.col.unique": "Uniques",
  "forecast.providers.col.backup": "Interrogé en secours",
  "forecast.providers.rate": "{rate} %",
  "forecast.providers.cellUnique": "{count} uniques",
  "forecast.providers.noRate": "—",
  "forecast.providers.fallback": "secours",
  "forecast.providers.off": "désactivé",
  "forecast.providers.removed": "retiré",
  "forecast.providers.empty": "Rien n’a encore été mesuré sur cette période.",
  "forecast.providers.footnote":
    "La réussite est le nombre d’articles qu’un serveur avait, rapporté à ceux qu’il avait ou n’avait pas lorsqu’il a été interrogé en premier ; un délai dépassé ou une connexion coupée ne lui est pas reproché. Les articles uniques sont ceux qu’un serveur a fournis après qu’un autre en a été incapable : un serveur interrogé en premier qui a tout n’en montre donc aucun.",
  "forecast.providers.table":
    "Réussite des fournisseurs et contribution unique selon l’âge de l’article",
  "forecast.providers.drop.title": "{name} apporte peu sur cette période",
  "forecast.providers.drop.body":
    "{unique} articles sur {articles} ({share}) ne provenaient que de ce serveur, et il a été interrogé {lookups} fois en secours. C’est une suggestion tirée de ces chiffres, pas un verdict : il protège peut-être encore des articles qui n’ont pas surgi sur cette période. S’il vous coûte de l’argent, vous pouvez envisager de réexaminer son maintien.",
  "forecast.providers.drop.rule":
    "Une suggestion apparaît pour un serveur activé interrogé au moins {lookups} fois en secours, lorsque les serveurs ont livré ensemble au moins {articles} articles et qu’il en a fourni seul moins de {share}.",
  "forecast.ranking.title": "Classer les serveurs par réussite",
  "forecast.ranking.help":
    "Ordonne les serveurs de même priorité et de même rôle selon la fréquence à laquelle ils avaient l’article, pour l’âge de l’article. Un serveur ne change jamais de niveau de priorité ni de rôle ; l’ordre configuré départage les égalités et s’applique tant que les mesures sont insuffisantes. L’ordre n’est qu’une préférence : un article va au serveur le mieux classé qui a une connexion libre, et au suivant aussitôt si le meilleur n’en a pas, si bien que chaque connexion reste utilisée et que la vitesse totale ne baisse pas.",
  "forecast.ranking.switch":
    "Classer les serveurs de même priorité selon la réussite mesurée",
  "forecast.ranking.evidence":
    "Un serveur doit avoir été interrogé {min} fois dans une tranche d’âge avant d’y être comparé.",
  "forecast.ranking.error": "Impossible de modifier le classement",
} satisfies Record<keyof typeof forecast, string>;
