import type { forecast } from "../en/forecast.ts";

// Dutch. Typed against the English keys: a key missing here fails tsc.
export const nlForecast = {
  "forecast.class.likely": "Waarschijnlijk compleet",
  "forecast.class.doubtful": "Twijfelachtig",
  "forecast.class.unlikely": "Waarschijnlijk niet compleet",
  "forecast.class.unknown": "Geen voorspelling",
  "forecast.classShort.likely": "Waarschijnlijk",
  "forecast.classShort.doubtful": "Twijfelachtig",
  "forecast.classShort.unlikely": "Onwaarschijnlijk",
  "forecast.classShort.unknown": "Onbekend",
  "forecast.reason.sample_missing":
    "{missing} van de {sampled} gecontroleerde artikelen ontbreken op alle servers",
  "forecast.reason.sample_complete":
    "Alle {sampled} gecontroleerde artikelen staan op een server",
  "forecast.reason.sample_unavailable":
    "Er kon nu geen server over deze NZB worden bevraagd",
  "forecast.reason.not_sampled":
    "Niet gecontroleerd: er is geen server over deze NZB bevraagd, de voorspelling rust op de leeftijd, de PAR2-blokken en wat je servers hebben gemeten",
  "forecast.reason.par2_short":
    "PAR2 dekt {coverage_pct} % maar {missing_pct} % lijkt te ontbreken",
  "forecast.reason.par2_covers":
    "PAR2 dekt {coverage_pct} % en {missing_pct} % lijkt te ontbreken",
  "forecast.reason.par2_none": "Geen PAR2-herstelgegevens",
  "forecast.reason.par2_unknown":
    "Er zijn PAR2-herstelgegevens, maar hun grootte is nog niet bekend",
  "forecast.reason.age_rate":
    "{age} geleden geplaatst; je servers hebben {rate_pct} % succes op die leeftijd",
  "forecast.reason.age_old":
    "{age} geleden geplaatst; voor die leeftijd is nog geen succespercentage gemeten",
  "forecast.reason.no_evidence": "Nog niets om een voorspelling op te baseren",
  "forecast.age.days": "{count, plural, one {# dag} other {# dagen}}",
  "forecast.age.months": "{count, plural, one {# maand} other {# maanden}}",
  "forecast.age.years": "{count, plural, one {# jaar} other {# jaar}}",
  "forecast.reasons.aria": "Redenen voor de voorspelling van {name}",
  "forecast.note":
    "Een voorspelling op basis van een kleine steekproef van artikelen, geen belofte.",
  "forecast.queue.label": "Voorspelling voor voltooiing: {class}. {reason}",
  "forecast.card.title": "Voorspelling van voltooiing",
  "forecast.card.sub":
    "Gemaakt toen de taak werd toegevoegd, op basis van een steekproef van de artikelen.",
  "forecast.card.outcome": "Wat er gebeurde: {what}",
  "forecast.outcome.completed": "de taak is voltooid",
  "forecast.outcome.failed": "de taak is mislukt",
  "forecast.outcome.cancelled": "de taak is geannuleerd",
  "forecast.stats.title": "Nauwkeurigheid van voorspellingen",
  "forecast.stats.sub":
    "Hoe de voorspellingen zich verhielden tot wat er gebeurde, voor taken die in dit bereik zijn toegevoegd",
  "forecast.stats.col.forecast": "Voorspelling",
  "forecast.stats.col.completed": "Voltooid",
  "forecast.stats.col.failed": "Mislukt",
  "forecast.stats.col.cancelled": "Geannuleerd",
  "forecast.stats.col.pending": "Nog bezig",
  "forecast.stats.likelyCompleted":
    "{pct} van de taken met een gunstige voorspelling is voltooid ({done} van {total}).",
  "forecast.stats.unlikelyFailed":
    "{pct} van de taken met een ongunstige voorspelling is mislukt ({done} van {total}).",
  "forecast.stats.noneEnded":
    "In dit bereik is nog geen voorspelling met een uitkomst vergeleken.",
  "forecast.stats.overTime": "In de tijd",
  "forecast.stats.legend.likely": "Waarschijnlijke taken die voltooid zijn",
  "forecast.stats.legend.unlikely": "Onwaarschijnlijke taken die mislukt zijn",
  "forecast.stats.chartAria":
    "Aandeel waarschijnlijke taken dat voltooid is en onwaarschijnlijke taken dat mislukt is, per dag",
  "forecast.stats.table": "Voorspelling tegenover uitkomst",
  "forecast.band.lt_1d": "<1 dag",
  "forecast.band.lt_7d": "<1 week",
  "forecast.band.lt_30d": "<1 maand",
  "forecast.band.lt_1y": "<1 jaar",
  "forecast.band.lt_3y": "<3 jaar",
  "forecast.band.older": "Ouder",
  "forecast.providers.title": "Bijdrage per provider",
  "forecast.providers.sub":
    "Succes per leeftijd van het artikel, en de artikelen die alleen die server leverde",
  "forecast.providers.col.server": "Server",
  "forecast.providers.col.unique": "Uniek",
  "forecast.providers.col.backup": "Als reserve gevraagd",
  "forecast.providers.rate": "{rate} %",
  "forecast.providers.cellUnique": "{count} uniek",
  "forecast.providers.noRate": "—",
  "forecast.providers.fallback": "reserve",
  "forecast.providers.off": "uit",
  "forecast.providers.removed": "verwijderd",
  "forecast.providers.empty": "In dit bereik is nog niets gemeten.",
  "forecast.providers.footnote":
    "Succes is het aantal artikelen dat een server had, gedeeld door de artikelen die hij had of miste toen hij als eerste werd gevraagd; een time-out of verbroken verbinding telt niet mee. Unieke artikelen zijn de artikelen die een server leverde nadat een andere server ze niet kon leveren; een server die als eerste wordt gevraagd en alles heeft, toont er dus geen.",
  "forecast.providers.table":
    "Succes en unieke bijdrage per provider, per leeftijd van het artikel",
  "forecast.providers.drop.title": "{name} voegt weinig toe in dit bereik",
  "forecast.providers.drop.body":
    "{unique} van de {articles} artikelen ({share}) kwamen alleen van deze server, en hij is {lookups} keer als reserve gevraagd. Dit is een suggestie op basis van die cijfers, geen oordeel: hij kan nog steeds artikelen redden die in dit bereik niet voorbijkwamen. Kost hij je geld, dan kun je overwegen of je hem wilt houden.",
  "forecast.providers.drop.rule":
    "Een suggestie verschijnt voor een ingeschakelde server die minstens {lookups} keer als reserve is gevraagd, als de servers samen minstens {articles} artikelen leverden en hij alleen onder de {share} daarvan leverde.",
  "forecast.ranking.title": "Servers rangschikken op succes",
  "forecast.ranking.help":
    "Zet servers met dezelfde prioriteit en rol in volgorde van hoe vaak ze het artikel hadden, voor de leeftijd van het artikel. Een server verlaat nooit zijn prioriteitsniveau of rol, de ingestelde volgorde beslist bij gelijkspel en geldt totdat genoeg is gemeten. De volgorde is alleen een voorkeur: een artikel gaat naar de best gerangschikte server met een vrije verbinding, en meteen naar de volgende als de beste er geen heeft. Zo blijft elke verbinding in gebruik en daalt de totale snelheid niet.",
  "forecast.ranking.switch":
    "Servers met dezelfde prioriteit rangschikken op gemeten succes",
  "forecast.ranking.evidence":
    "Een server heeft {min} opvragingen in een leeftijdsklasse nodig voordat hij daar wordt vergeleken.",
  "forecast.ranking.error": "De rangschikking kon niet worden gewijzigd",
} satisfies Record<keyof typeof forecast, string>;
