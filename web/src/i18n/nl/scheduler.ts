import type { scheduler } from "../en/scheduler.ts";

// Dutch. Typed against the English keys: a key missing here fails tsc.
export const nlScheduler = {
  "scheduler.hooks.loadError": "Het schema kon niet worden geladen",

  "scheduler.page.eyebrow": "Automatisering",
  "scheduler.page.title": "Planner",
  "scheduler.page.sub":
    "Regels passen snelheid en pauzeren aan op tijdstip van de dag. Latere regels winnen waar ze overlappen",
  "scheduler.page.pause": "Schema pauzeren",
  "scheduler.page.resume": "Schema hervatten",
  "scheduler.page.addRule": "Regel toevoegen",
  "scheduler.page.unavailable": "Deze server ondersteunt nog geen schema's",
  "scheduler.page.notSaved": "Het schema is niet opgeslagen",
  "scheduler.page.loading": "Schema laden…",
  "scheduler.page.requestFailed": "Het verzoek is mislukt",
  "scheduler.page.aServer": "een server",
  "scheduler.page.copyName": "{name} (kopie)",
  "scheduler.page.toast.saved": "Regel opgeslagen en toegepast",
  "scheduler.page.toast.duplicated": "Regel gedupliceerd",
  "scheduler.page.toast.deleted": "Regel verwijderd",
  "scheduler.page.week": "Week",
  "scheduler.page.week.hint":
    "Klik en sleep over de uren om een regel te tekenen",
  "scheduler.page.week.aria": "Geldende week",
  "scheduler.page.legend.full": "Volle snelheid",
  "scheduler.page.legend.limited": "Beperkt",
  "scheduler.page.legend.ppPaused": "Nabewerking gepauzeerd",
  "scheduler.page.legend.paused": "Gepauzeerd",
  "scheduler.page.legend.serverOff": "Server uit",
  "scheduler.page.serverOff.aria":
    "{rule}: {servers} uit, {day} {time}. Bewerk de regel",
  "scheduler.page.rules": "Regels",
  "scheduler.page.rules.sub":
    "{count, plural, one {# regel} other {# regels}} · elke minuut beoordeeld in {zone}, de tijdzone uit Instellingen > Algemeen",
  "scheduler.page.rules.none":
    "Nog geen regels. Zonder regels wordt er volgens schema niets gepauzeerd of beperkt. Voeg een regel toe, of sleep over de week om er een te tekenen.",
  "scheduler.page.rules.caption": "Schemaregels",
  "scheduler.page.col.rule": "Regel",
  "scheduler.page.col.when": "Wanneer",
  "scheduler.page.col.action": "Actie",
  "scheduler.page.col.actions": "Acties",
  "scheduler.page.enable": "{name} inschakelen",
  "scheduler.page.edit": "{name} bewerken",
  "scheduler.page.duplicate": "{name} dupliceren",
  "scheduler.page.delete": "{name} verwijderen",
  "scheduler.page.delete.title": "{name} verwijderen?",
  "scheduler.page.delete.description":
    "De regel geldt direct niet meer. Wat hij vasthield, een pauze of een limiet, wordt opgeheven.",
  "scheduler.page.delete.confirm": "Regel verwijderen",

  "scheduler.editor.new": "Nieuwe regel",
  "scheduler.editor.edit": "Regel bewerken",
  "scheduler.editor.save": "Regel opslaan",
  "scheduler.editor.days": "Dagen",
  "scheduler.editor.pickDays": "Kies dagen",
  "scheduler.editor.from": "Van",
  "scheduler.editor.until": "Tot",
  "scheduler.editor.until.placeholder": "volgende regel",
  "scheduler.editor.until.hint": "Leeg geldt tot de volgende regel",
  "scheduler.editor.until.hintServer": "Dan wordt de server weer ingeschakeld",
  "scheduler.editor.action": "Actie",
  "scheduler.editor.target": "Limiet voor",
  "scheduler.editor.limit.hintTarget":
    "Een snelheid, bijvoorbeeld {example}. Een limiet per protocol ligt nooit boven de globale limiet.",
  "scheduler.editor.altspeed.hint":
    "Zolang de regel geldt, staan de alternatieve snelheden uit Instellingen, Downloads aan.",
  "scheduler.editor.limit": "Snelheidslimiet",
  "scheduler.editor.limit.hint":
    "Of een % van de gemeten lijnsnelheid, bijvoorbeeld 40%",
  "scheduler.editor.servers": "Uit te schakelen servers",
  "scheduler.editor.servers.none": "Er zijn nog geen servers ingesteld.",
  "scheduler.editor.refresh.hint":
    "Haalt elke ingeschakelde bron met wachtwoordenlijsten op dit tijdstip één keer op. Er is geen eindtijd en er verandert geen instelling",
  "scheduler.editor.servers.hint":
    "Elke server gaat terug naar hoe hij was als het tijdvak eindigt.",
  "scheduler.editor.categories": "Alleen voor categorieën",
  "scheduler.editor.categories.hintSome":
    "Geldt alleen voor taken in deze categorieën; andere taken worden er niet door vastgehouden of beperkt",
  "scheduler.editor.categories.hintAll": "Leeg geldt voor elke taak",
  "scheduler.editor.ignoreForce":
    "Taken met prioriteit Geforceerd laten deze regel negeren",
  "scheduler.editor.error.days": "Kies minstens één dag.",
  "scheduler.editor.error.from":
    "Voer een tijd in als UU:MM, bijvoorbeeld 18:00.",
  "scheduler.editor.error.until":
    "Voer een tijd in als UU:MM, of laat het leeg.",
  "scheduler.editor.error.untilSame": "Tot moet afwijken van Van.",
  "scheduler.editor.error.limit":
    "Voer een snelheid boven 0 in {unit} in, bijvoorbeeld {example}, of een percentage van de lijnsnelheid, bijvoorbeeld 40%.",
  "scheduler.editor.error.servers": "Kies minstens één server.",
  "scheduler.editor.error.disableUntil":
    "Een uitgeschakelde server heeft een eindtijd nodig, zodat hij weer kan worden ingeschakeld.",

  "scheduler.overrides.title": "Uitzonderingen",
  "scheduler.overrides.vacation": "Vakantiemodus",
  "scheduler.overrides.vacation.until":
    "Dag en nacht volle snelheid tot het einde van {day}",
  "scheduler.overrides.vacation.hint":
    "Dag en nacht volle snelheid tot een bepaalde datum",
  "scheduler.overrides.vacation.ends": "Vakantie eindigt na",
  "scheduler.overrides.disk": "Pauzeren als de schijfruimte lager is dan",
  "scheduler.overrides.disk.hint": "Gecontroleerd voordat een taak start",
  "scheduler.overrides.disk.aria": "Drempel voor vrije ruimte",
  "scheduler.overrides.error.size":
    '"{text}" is geen grootte; gebruik een getal met MB, GB of TB, bijvoorbeeld 50 GB',
  "scheduler.overrides.worker":
    "Lagere workerprioriteit terwijl je de NAS gebruikt",
  "scheduler.overrides.worker.edit": "Regel bewerken",
  "scheduler.overrides.worker.edit.aria":
    "Regel voor workerprioriteit bewerken",
  "scheduler.overrides.worker.switch": "Lagere workerprioriteit",

  "scheduler.worker.title": "Workerprioriteit bewerken",
  "scheduler.worker.description":
    "Herstel en uitpakken draaien in deze uren met deze nice-waarde, zodat de NAS responsief blijft.",
  "scheduler.worker.nice": "Nice-waarde",
  "scheduler.worker.nice.hint":
    "1 is nauwelijks lager dan normaal, {max} is de laagste prioriteit",
  "scheduler.worker.until.hint": "Een tijdvak mag over middernacht lopen",
  "scheduler.worker.error.nice": "Gebruik een geheel getal van 1 tot {max}.",
  "scheduler.worker.error.from":
    "Voer een tijd in als UU:MM, bijvoorbeeld 08:00.",
  "scheduler.worker.error.until":
    "Voer een tijd in als UU:MM, bijvoorbeeld 23:00.",

  "scheduler.model.days.every": "Elke dag",
  "scheduler.model.days.none": "Geen dag",
  "scheduler.model.days.pick": "Kiezen",
  "scheduler.model.from": "vanaf {time}",
  "scheduler.model.when": "{days} · {time}",
  "scheduler.model.ruleName": "Regel {n}",
  "scheduler.model.workerPriority":
    "nice {nice} voor herstel en uitpakken, {from}–{until}",
  "scheduler.model.action.limit": "Limiet {limit}",
  "scheduler.model.action.limit.verb": "beperkt tot {limit}",
  "scheduler.model.action.full": "Volle snelheid, geen limiet",
  "scheduler.model.action.full.verb": "draait op volle snelheid",
  "scheduler.model.target.global": "Globale limiet",
  "scheduler.model.action.targetLimit": "{name}: {limit}",
  "scheduler.model.action.targetLimit.verb": "beperkt {name} tot {limit}",
  "scheduler.model.action.targetFull": "{name}: geen limiet",
  "scheduler.model.action.targetFull.verb": "heft de limiet van {name} op",
  "scheduler.model.action.pauseseeding": "Seeden pauzeren",
  "scheduler.model.action.pauseseeding.verb": "pauzeert het seeden",
  "scheduler.model.action.altspeed": "Alternatieve snelheden",
  "scheduler.model.action.altspeed.verb": "zet de alternatieve snelheden aan",
  "scheduler.model.action.pause": "Downloads pauzeren",
  "scheduler.model.action.pause.verb": "pauzeert downloads",
  "scheduler.model.action.resume": "Downloads hervatten",
  "scheduler.model.action.resume.verb": "hervat downloads",
  "scheduler.model.action.pausepp": "Nabewerking pauzeren",
  "scheduler.model.action.pausepp.verb": "pauzeert de nabewerking",
  "scheduler.model.action.resumepp": "Nabewerking hervatten",
  "scheduler.model.action.resumepp.verb": "hervat de nabewerking",
  "scheduler.model.action.disable": "Een server uitschakelen",
  "scheduler.model.action.disable.verb": "schakelt een server uit",
  "scheduler.model.action.refresh": "Wachtwoordenlijsten vernieuwen",
  "scheduler.model.action.refresh.verb": "vernieuwt de wachtwoordenlijsten",
  "scheduler.model.choice.limit": "Snelheid beperken",
  "scheduler.model.choice.full": "Volle snelheid",
  "scheduler.model.cell.full": "Volle snelheid",
  "scheduler.model.cell.paused": "Gepauzeerd",
  "scheduler.model.cell.ppPaused": "Nabewerking gepauzeerd",
  "scheduler.model.cell.scoped": "{rule}: {what} voor {categories}",
  "scheduler.model.cell.serversOff": "{rule}: {servers} uit",
  "scheduler.model.cell.mixed": "verandert binnen dit uur",
  "scheduler.model.scoped.limit": "limiet {limit}",
  "scheduler.model.scoped.paused": "gepauzeerd",
  "scheduler.model.scoped.ppPaused": "nabewerking gepauzeerd",
  "scheduler.model.scoped.full": "volle snelheid",
  "scheduler.model.in.under": "minder dan een minuut",
  "scheduler.model.in.dh": "{d} d {h} u",
  "scheduler.model.in.d": "{d} d",
  "scheduler.model.in.hm": "{h} u {m} min",
  "scheduler.model.in.h": "{h} u",
  "scheduler.model.in.m": "{m} min",
  "scheduler.model.next.at": "{time}, over {in}",
  "scheduler.model.next.end": "{rule} eindigt om {at}.",
  "scheduler.model.next.start": "{rule} begint om {at} en {verb}.",
  "scheduler.model.next.startFor":
    "{rule} begint om {at} en {verb} voor {categories}.",
  "scheduler.model.next.startUntil":
    "{rule} begint om {at} en {verb} tot {end}.",
  "scheduler.model.next.startForUntil":
    "{rule} begint om {at} en {verb} voor {categories} tot {end}.",
  "scheduler.model.parts.ends": "eindigt om {time}",
  "scheduler.model.parts.span": "{from} tot {to}",
  "scheduler.model.parts.rest": "{what}, {span}",
  "scheduler.model.parts.restFor": "{what} voor {categories}, {span}",
  "scheduler.model.head.paused.title": "Het schema is gepauzeerd",
  "scheduler.model.head.paused.body":
    "Er geldt geen enkele regel totdat je het hervat. Snelheid en pauzeren blijven zoals je ze met de hand hebt ingesteld.",
  "scheduler.model.head.vacation.title":
    "Vakantiemodus tot het einde van {day}",
  "scheduler.model.head.vacation.body":
    "Dag en nacht volle snelheid; regels en tijdelijke wijzigingen staan opzij. De modus schakelt dan zichzelf uit en het schema neemt het weer over.",
  "scheduler.model.head.timedPause.title": "Nu: gepauzeerd tot {time}",
  "scheduler.model.head.timedPause.body":
    "Een tijdelijke pauze; daarna neemt het schema het weer over.",
  "scheduler.model.head.ruleTitle": "Nu: gepauzeerd door {rule}",
  "scheduler.model.head.endsAt": "De pauze eindigt om {time}.",
  "scheduler.model.head.holds": "Dit geldt tot de volgende regel.",
  "scheduler.model.head.byHand.title": "Nu: met de hand gepauzeerd",
  "scheduler.model.head.byHand.body":
    "Met de hand ingesteld; dit geldt tot de volgende regel.",
  "scheduler.model.head.timedLimit.title": "Nu: tijdelijke limiet {limit}",
  "scheduler.model.head.timedLimit.body":
    "Vastgehouden tot {time}; daarna neemt het schema het weer over.",
  "scheduler.model.head.ruleLimit.title": "Nu: {rule} beperkt tot {limit}",
  "scheduler.model.head.ruleLimit.anon":
    "Nu: limiet {limit} ingesteld door een regel",
  "scheduler.model.head.manualLimit.title": "Nu: handmatige limiet {limit}",
  "scheduler.model.head.full.rule": "Nu: volle snelheid door {rule}",
  "scheduler.model.head.full.none": "Nu: volle snelheid, geen limiet",
  "scheduler.model.head.noRule": "Er komt geen regel meer aan.",
} satisfies Record<keyof typeof scheduler, string>;
