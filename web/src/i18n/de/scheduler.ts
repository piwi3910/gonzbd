import type { scheduler } from "../en/scheduler.ts";

// German. Typed against the English keys: a key missing here fails tsc.
export const deScheduler = {
  "scheduler.hooks.loadError": "Der Zeitplan konnte nicht geladen werden",
  "scheduler.page.eyebrow": "Automatisierung",
  "scheduler.page.title": "Zeitplaner",
  "scheduler.page.sub":
    "Regeln ändern Geschwindigkeit und Pausen je nach Tageszeit. Bei Überschneidungen gewinnen spätere Regeln",
  "scheduler.page.pause": "Zeitplan pausieren",
  "scheduler.page.resume": "Zeitplan fortsetzen",
  "scheduler.page.addRule": "Regel hinzufügen",
  "scheduler.page.unavailable":
    "Dieser Server unterstützt noch keine Zeitpläne",
  "scheduler.page.notSaved": "Der Zeitplan wurde nicht gespeichert",
  "scheduler.page.loading": "Der Zeitplan wird geladen…",
  "scheduler.page.requestFailed": "Die Anfrage ist fehlgeschlagen",
  "scheduler.page.aServer": "ein Server",
  "scheduler.page.copyName": "{name} (Kopie)",
  "scheduler.page.toast.saved": "Regel gespeichert und angewendet",
  "scheduler.page.toast.duplicated": "Regel dupliziert",
  "scheduler.page.toast.deleted": "Regel gelöscht",
  "scheduler.page.week": "Woche",
  "scheduler.page.week.hint":
    "Klicken und ziehen, um eine Regel auf Stunden zu malen",
  "scheduler.page.week.aria": "Wirksame Woche",
  "scheduler.page.legend.full": "Volle Geschwindigkeit",
  "scheduler.page.legend.limited": "Begrenzt",
  "scheduler.page.legend.ppPaused": "Nachbearbeitung pausiert",
  "scheduler.page.legend.paused": "Pausiert",
  "scheduler.page.legend.serverOff": "Server aus",
  "scheduler.page.serverOff.aria":
    "{rule}: {servers} aus, {day} {time}. Regel bearbeiten",
  "scheduler.page.rules": "Regeln",
  "scheduler.page.rules.sub":
    "{count, plural, one {# Regel} other {# Regeln}} · jede Minute ausgewertet in {zone}, der unter Einstellungen > Allgemein festgelegten Zeitzone",
  "scheduler.page.rules.none":
    "Noch keine Regeln. Ohne Regeln wird nach Zeitplan nichts pausiert oder begrenzt. Fügen Sie eine Regel hinzu oder ziehen Sie über die Woche, um eine zu malen.",
  "scheduler.page.rules.caption": "Zeitplanregeln",
  "scheduler.page.col.rule": "Regel",
  "scheduler.page.col.when": "Wann",
  "scheduler.page.col.action": "Aktion",
  "scheduler.page.col.actions": "Aktionen",
  "scheduler.page.enable": "{name} aktivieren",
  "scheduler.page.edit": "{name} bearbeiten",
  "scheduler.page.duplicate": "{name} duplizieren",
  "scheduler.page.delete": "{name} löschen",
  "scheduler.page.delete.title": "{name} löschen?",
  "scheduler.page.delete.description":
    "Die Regel gilt sofort nicht mehr. Was sie hielt, eine Pause oder ein Limit, wird aufgehoben.",
  "scheduler.page.delete.confirm": "Regel löschen",
  "scheduler.editor.new": "Neue Regel",
  "scheduler.editor.edit": "Regel bearbeiten",
  "scheduler.editor.save": "Regel speichern",
  "scheduler.editor.days": "Tage",
  "scheduler.editor.pickDays": "Tage auswählen",
  "scheduler.editor.from": "Von",
  "scheduler.editor.until": "Bis",
  "scheduler.editor.until.placeholder": "nächste Regel",
  "scheduler.editor.until.hint": "Leer hält bis zur nächsten Regel",
  "scheduler.editor.until.hintServer":
    "Der Server wird dann wieder eingeschaltet",
  "scheduler.editor.action": "Aktion",
  "scheduler.editor.target": "Limit für",
  "scheduler.editor.limit.hintTarget":
    "Eine Geschwindigkeit, z. B. {example}. Ein Limit pro Protokoll liegt nie über dem globalen Limit.",
  "scheduler.editor.altspeed.hint":
    "Solange die Regel gilt, sind die alternativen Geschwindigkeiten aus Einstellungen, Downloads aktiv.",
  "scheduler.editor.limit": "Geschwindigkeitslimit",
  "scheduler.editor.limit.hint":
    "Oder ein % der gemessenen Leitungsgeschwindigkeit, z. B. 40%",
  "scheduler.editor.servers": "Zu deaktivierende Server",
  "scheduler.editor.servers.none": "Es sind noch keine Server eingerichtet.",
  "scheduler.editor.refresh.hint":
    "Ruft zu diesem Zeitpunkt einmal jede aktivierte Quelle für Passwortlisten ab. Es gibt keine Endzeit, und keine Einstellung wird geändert",
  "scheduler.editor.servers.hint":
    "Jeder kehrt am Ende des Zeitfensters in seinen vorherigen Zustand zurück.",
  "scheduler.editor.categories": "Nur für Kategorien",
  "scheduler.editor.categories.hintSome":
    "Gilt nur für Aufträge dieser Kategorien; andere Aufträge werden dadurch nicht zurückgehalten oder begrenzt",
  "scheduler.editor.categories.hintAll": "Leer gilt für jeden Auftrag",
  "scheduler.editor.ignoreForce":
    "Aufträge mit Priorität „Erzwingen“ diese Regel ignorieren lassen",
  "scheduler.editor.error.days": "Wählen Sie mindestens einen Tag aus.",
  "scheduler.editor.error.from":
    "Geben Sie eine Uhrzeit als HH:MM ein, zum Beispiel 18:00.",
  "scheduler.editor.error.until":
    "Geben Sie eine Uhrzeit als HH:MM ein oder lassen Sie das Feld leer.",
  "scheduler.editor.error.untilSame":
    "„Bis“ muss sich von „Von“ unterscheiden.",
  "scheduler.editor.error.limit":
    "Geben Sie eine Geschwindigkeit über 0 in {unit} ein, zum Beispiel {example}, oder einen Prozentsatz der Leitungsgeschwindigkeit, zum Beispiel 40%.",
  "scheduler.editor.error.servers": "Wählen Sie mindestens einen Server aus.",
  "scheduler.editor.error.disableUntil":
    "Ein deaktivierter Server braucht eine Endzeit, damit er wieder eingeschaltet werden kann.",
  "scheduler.overrides.title": "Überschreibungen",
  "scheduler.overrides.vacation": "Urlaubsmodus",
  "scheduler.overrides.vacation.until":
    "Volle Geschwindigkeit Tag und Nacht bis zum Ende von {day}",
  "scheduler.overrides.vacation.hint":
    "Volle Geschwindigkeit Tag und Nacht bis zu einem Datum",
  "scheduler.overrides.vacation.ends": "Urlaub endet nach",
  "scheduler.overrides.disk": "Pausieren, wenn der Datenträger unter",
  "scheduler.overrides.disk.hint": "Wird vor dem Start jedes Auftrags geprüft",
  "scheduler.overrides.disk.aria": "Grenzwert für freien Speicherplatz",
  "scheduler.overrides.error.size":
    "„{text}“ ist keine Größe; verwenden Sie eine Zahl mit MB, GB oder TB, zum Beispiel 50 GB",
  "scheduler.overrides.worker":
    "Worker-Priorität senken, während Sie das NAS nutzen",
  "scheduler.overrides.worker.edit": "Regel bearbeiten",
  "scheduler.overrides.worker.edit.aria":
    "Regel für die Worker-Priorität bearbeiten",
  "scheduler.overrides.worker.switch": "Worker-Priorität senken",
  "scheduler.worker.title": "Worker-Priorität bearbeiten",
  "scheduler.worker.description":
    "Reparatur und Entpacken laufen in diesen Stunden mit diesem Nice-Wert, damit das NAS reaktionsfähig bleibt.",
  "scheduler.worker.nice": "Nice-Wert",
  "scheduler.worker.nice.hint":
    "1 ist kaum niedriger als normal, {max} ist die niedrigste Priorität",
  "scheduler.worker.until.hint": "Ein Zeitfenster darf über Mitternacht gehen",
  "scheduler.worker.error.nice":
    "Verwenden Sie eine ganze Zahl von 1 bis {max}.",
  "scheduler.worker.error.from":
    "Geben Sie eine Uhrzeit als HH:MM ein, zum Beispiel 08:00.",
  "scheduler.worker.error.until":
    "Geben Sie eine Uhrzeit als HH:MM ein, zum Beispiel 23:00.",
  "scheduler.model.days.every": "Jeden Tag",
  "scheduler.model.days.none": "Kein Tag",
  "scheduler.model.days.pick": "Auswählen",
  "scheduler.model.from": "ab {time}",
  "scheduler.model.when": "{days} · {time}",
  "scheduler.model.ruleName": "Regel {n}",
  "scheduler.model.workerPriority":
    "nice {nice} für Reparatur und Entpacken, {from}–{until}",
  "scheduler.model.action.limit": "Limit {limit}",
  "scheduler.model.action.limit.verb": "begrenzt auf {limit}",
  "scheduler.model.action.full": "Volle Geschwindigkeit, kein Limit",
  "scheduler.model.action.full.verb": "läuft mit voller Geschwindigkeit",
  "scheduler.model.target.global": "Globales Limit",
  "scheduler.model.action.targetLimit": "{name}: {limit}",
  "scheduler.model.action.targetLimit.verb": "begrenzt {name} auf {limit}",
  "scheduler.model.action.targetFull": "{name}: kein Limit",
  "scheduler.model.action.targetFull.verb": "hebt das Limit für {name} auf",
  "scheduler.model.action.pauseseeding": "Seeding pausieren",
  "scheduler.model.action.pauseseeding.verb": "pausiert das Seeding",
  "scheduler.model.action.altspeed": "Alternative Geschwindigkeiten",
  "scheduler.model.action.altspeed.verb":
    "schaltet die alternativen Geschwindigkeiten ein",
  "scheduler.model.action.pause": "Downloads pausieren",
  "scheduler.model.action.pause.verb": "pausiert Downloads",
  "scheduler.model.action.resume": "Downloads fortsetzen",
  "scheduler.model.action.resume.verb": "setzt Downloads fort",
  "scheduler.model.action.pausepp": "Nachbearbeitung pausieren",
  "scheduler.model.action.pausepp.verb": "pausiert die Nachbearbeitung",
  "scheduler.model.action.resumepp": "Nachbearbeitung fortsetzen",
  "scheduler.model.action.resumepp.verb": "setzt die Nachbearbeitung fort",
  "scheduler.model.action.disable": "Einen Server deaktivieren",
  "scheduler.model.action.disable.verb": "schaltet einen Server aus",
  "scheduler.model.action.refresh": "Passwortlisten aktualisieren",
  "scheduler.model.action.refresh.verb": "aktualisiert die Passwortlisten",
  "scheduler.model.choice.limit": "Geschwindigkeit begrenzen",
  "scheduler.model.choice.full": "Volle Geschwindigkeit",
  "scheduler.model.cell.full": "Volle Geschwindigkeit",
  "scheduler.model.cell.paused": "Pausiert",
  "scheduler.model.cell.ppPaused": "Nachbearbeitung pausiert",
  "scheduler.model.cell.scoped": "{rule}: {what} für {categories}",
  "scheduler.model.cell.serversOff": "{rule}: {servers} aus",
  "scheduler.model.cell.mixed": "ändert sich innerhalb dieser Stunde",
  "scheduler.model.scoped.limit": "Limit {limit}",
  "scheduler.model.scoped.paused": "pausiert",
  "scheduler.model.scoped.ppPaused": "Nachbearbeitung pausiert",
  "scheduler.model.scoped.full": "volle Geschwindigkeit",
  "scheduler.model.in.under": "unter einer Minute",
  "scheduler.model.in.dh": "{d} T. {h} Std.",
  "scheduler.model.in.d": "{d} T.",
  "scheduler.model.in.hm": "{h} Std. {m} Min.",
  "scheduler.model.in.h": "{h} Std.",
  "scheduler.model.in.m": "{m} Min.",
  "scheduler.model.next.at": "{time}, in {in}",
  "scheduler.model.next.end": "{rule} endet um {at}.",
  "scheduler.model.next.start": "{rule} beginnt um {at} und {verb}.",
  "scheduler.model.next.startFor":
    "{rule} beginnt um {at} und {verb} für {categories}.",
  "scheduler.model.next.startUntil":
    "{rule} beginnt um {at} und {verb} bis {end}.",
  "scheduler.model.next.startForUntil":
    "{rule} beginnt um {at} und {verb} für {categories} bis {end}.",
  "scheduler.model.parts.ends": "endet um {time}",
  "scheduler.model.parts.span": "{from} bis {to}",
  "scheduler.model.parts.rest": "{what}, {span}",
  "scheduler.model.parts.restFor": "{what} für {categories}, {span}",
  "scheduler.model.head.paused.title": "Der Zeitplan ist pausiert",
  "scheduler.model.head.paused.body":
    "Keine Regel gilt, bis Sie ihn fortsetzen. Geschwindigkeit und Pausen bleiben so, wie sie von Hand gesetzt sind.",
  "scheduler.model.head.vacation.title": "Urlaubsmodus bis zum Ende von {day}",
  "scheduler.model.head.vacation.body":
    "Volle Geschwindigkeit Tag und Nacht; Regeln und zeitgesteuerte Änderungen sind beiseitegelegt. Der Modus schaltet sich dann selbst aus, und der Zeitplan übernimmt wieder.",
  "scheduler.model.head.timedPause.title": "Jetzt: pausiert bis {time}",
  "scheduler.model.head.timedPause.body":
    "Eine zeitgesteuerte Pause; danach übernimmt der Zeitplan wieder.",
  "scheduler.model.head.ruleTitle": "Jetzt: pausiert durch {rule}",
  "scheduler.model.head.endsAt": "Sie endet um {time}.",
  "scheduler.model.head.holds": "Sie gilt bis zur nächsten Regel.",
  "scheduler.model.head.byHand.title": "Jetzt: von Hand pausiert",
  "scheduler.model.head.byHand.body":
    "Von Hand gesetzt; gilt bis zur nächsten Regel.",
  "scheduler.model.head.timedLimit.title":
    "Jetzt: zeitgesteuertes Limit {limit}",
  "scheduler.model.head.timedLimit.body":
    "Gehalten bis {time}; danach übernimmt der Zeitplan wieder.",
  "scheduler.model.head.ruleLimit.title": "Jetzt: {rule} begrenzt auf {limit}",
  "scheduler.model.head.ruleLimit.anon":
    "Jetzt: Limit {limit} von einer Regel gesetzt",
  "scheduler.model.head.manualLimit.title": "Jetzt: manuelles Limit {limit}",
  "scheduler.model.head.full.rule": "Jetzt: volle Geschwindigkeit durch {rule}",
  "scheduler.model.head.full.none": "Jetzt: volle Geschwindigkeit, kein Limit",
  "scheduler.model.head.noRule": "Es steht keine Regel an.",
} satisfies Record<keyof typeof scheduler, string>;
