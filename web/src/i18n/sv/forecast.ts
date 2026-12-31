import type { forecast } from "../en/forecast.ts";

// Swedish. Typed against the English keys: a key missing here fails tsc.
export const svForecast = {
  "forecast.class.likely": "Troligen komplett",
  "forecast.class.doubtful": "Osäker",
  "forecast.class.unlikely": "Troligen inte komplett",
  "forecast.class.unknown": "Ingen prognos",
  "forecast.classShort.likely": "Trolig",
  "forecast.classShort.doubtful": "Osäker",
  "forecast.classShort.unlikely": "Osannolik",
  "forecast.classShort.unknown": "Okänd",
  "forecast.reason.sample_missing":
    "{missing} av {sampled} stickprovsartiklar saknas på alla servrar",
  "forecast.reason.sample_complete":
    "Alla {sampled} stickprovsartiklar finns på en server",
  "forecast.reason.sample_unavailable":
    "Ingen server kunde tillfrågas om denna NZB just nu",
  "forecast.reason.not_sampled":
    "Ingen stickprovskontroll: ingen server tillfrågades om denna NZB, prognosen bygger på åldern, PAR2-blocken och vad dina servrar har uppmätt",
  "forecast.reason.par2_short":
    "PAR2 täcker {coverage_pct} % men {missing_pct} % verkar saknas",
  "forecast.reason.par2_covers":
    "PAR2 täcker {coverage_pct} % och {missing_pct} % verkar saknas",
  "forecast.reason.par2_none": "Inga PAR2-återställningsdata",
  "forecast.reason.par2_unknown":
    "PAR2-återställningsdata finns, men storleken är ännu inte känd",
  "forecast.reason.age_rate":
    "Postades för {age} sedan; dina servrar har {rate_pct} % lyckade hämtningar vid den åldern",
  "forecast.reason.age_old":
    "Postades för {age} sedan; ingen lyckandefrekvens har mätts för den åldern ännu",
  "forecast.reason.no_evidence": "Inget att basera en prognos på ännu",
  "forecast.age.days": "{count, plural, one {# dag} other {# dagar}}",
  "forecast.age.months": "{count, plural, one {# månad} other {# månader}}",
  "forecast.age.years": "{count, plural, one {# år} other {# år}}",
  "forecast.reasons.aria": "Skäl till prognosen för {name}",
  "forecast.note":
    "En förutsägelse från ett litet urval artiklar, inte ett löfte.",
  "forecast.queue.label": "Slutförandeprognos: {class}. {reason}",
  "forecast.card.title": "Slutförandeprognos",
  "forecast.card.sub":
    "Gjordes när jobbet lades till, utifrån ett urval av dess artiklar.",
  "forecast.card.outcome": "Vad som hände: {what}",
  "forecast.outcome.completed": "jobbet slutfördes",
  "forecast.outcome.failed": "jobbet misslyckades",
  "forecast.outcome.cancelled": "jobbet avbröts",
  "forecast.stats.title": "Prognosträffsäkerhet",
  "forecast.stats.sub":
    "Hur slutförandeprognoserna stämde med utfallet, för jobb som lagts till i detta intervall",
  "forecast.stats.col.forecast": "Prognos",
  "forecast.stats.col.completed": "Klara",
  "forecast.stats.col.failed": "Misslyckade",
  "forecast.stats.col.cancelled": "Avbrutna",
  "forecast.stats.col.pending": "Ej avslutade",
  "forecast.stats.likelyCompleted":
    "{pct} av de troliga jobben slutfördes ({done} av {total}).",
  "forecast.stats.unlikelyFailed":
    "{pct} av de osannolika jobben misslyckades ({done} av {total}).",
  "forecast.stats.noneEnded":
    "Ingen prognos har ännu jämförts med ett utfall i detta intervall.",
  "forecast.stats.overTime": "Över tid",
  "forecast.stats.legend.likely": "Troliga jobb som slutfördes",
  "forecast.stats.legend.unlikely": "Osannolika jobb som misslyckades",
  "forecast.stats.chartAria":
    "Andel troliga jobb som slutfördes och osannolika jobb som misslyckades, per dag",
  "forecast.stats.table": "Prognos mot utfall",
  "forecast.band.lt_1d": "<1 dag",
  "forecast.band.lt_7d": "<1 vecka",
  "forecast.band.lt_30d": "<1 månad",
  "forecast.band.lt_1y": "<1 år",
  "forecast.band.lt_3y": "<3 år",
  "forecast.band.older": "Äldre",
  "forecast.providers.title": "Leverantörernas bidrag",
  "forecast.providers.sub":
    "Lyckade hämtningar efter artikelns ålder, och de artiklar som bara respektive server levererade",
  "forecast.providers.col.server": "Server",
  "forecast.providers.col.unique": "Unika",
  "forecast.providers.col.backup": "Frågad som reserv",
  "forecast.providers.rate": "{rate} %",
  "forecast.providers.cellUnique": "{count} unika",
  "forecast.providers.noRate": "—",
  "forecast.providers.fallback": "reserv",
  "forecast.providers.off": "av",
  "forecast.providers.removed": "borttagen",
  "forecast.providers.empty": "Inget har mätts i detta intervall ännu.",
  "forecast.providers.footnote":
    "Lyckade hämtningar är de artiklar en server hade, delat med de artiklar den hade eller saknade när den tillfrågades först; en tidsgräns eller en bruten anslutning räknas inte emot den. Unika artiklar är de som en server levererade sedan en annan server inte kunde, så en server som tillfrågas först och har allt visar inga.",
  "forecast.providers.table":
    "Leverantörers lyckandefrekvens och unika bidrag efter artikelns ålder",
  "forecast.providers.drop.title": "{name} tillför lite i detta intervall",
  "forecast.providers.drop.body":
    "{unique} av {articles} artiklar ({share}) kom bara från denna server, och den tillfrågades {lookups} gånger som reserv. Detta är ett förslag utifrån dessa siffror, inte en dom: servern kan ändå skydda artiklar som inte dök upp i detta intervall. Om den kostar pengar kan du vilja se över om du ska behålla den.",
  "forecast.providers.drop.rule":
    "Ett förslag visas för en aktiverad server som tillfrågats minst {lookups} gånger som reserv, när servrarna tillsammans levererade minst {articles} artiklar och den ensam stod för under {share} av dem.",
  "forecast.ranking.title": "Rangordna servrar efter lyckade hämtningar",
  "forecast.ranking.help":
    "Ordna servrar med samma prioritet och roll efter hur ofta de hade artikeln, för artikelns ålder. En server flyttas aldrig över en prioritetsnivå eller en roll, och den inställda ordningen avgör vid lika resultat och gäller tills tillräckligt mycket har mätts. Ordningen är bara en preferens: en artikel går till den bäst rankade servern som har en ledig anslutning, och direkt till nästa när den bästa inte har någon, så varje anslutning används och den totala hastigheten sjunker inte.",
  "forecast.ranking.switch":
    "Rangordna servrar med samma prioritet efter uppmätt lyckandefrekvens",
  "forecast.ranking.evidence":
    "En server behöver {min} förfrågningar i ett åldersintervall innan den jämförs där.",
  "forecast.ranking.error": "Det gick inte att ändra rangordningen",
} satisfies Record<keyof typeof forecast, string>;
