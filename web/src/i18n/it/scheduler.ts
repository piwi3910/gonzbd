import type { scheduler } from "../en/scheduler.ts";

// Italian. Typed against the English keys: a key missing here fails tsc.
export const itScheduler = {
  "scheduler.hooks.loadError": "Impossibile caricare la pianificazione",
  "scheduler.page.eyebrow": "Automazione",
  "scheduler.page.title": "Pianificatore",
  "scheduler.page.sub":
    "Le regole cambiano velocità e pause in base all’ora del giorno. Le regole successive prevalgono dove si sovrappongono",
  "scheduler.page.pause": "Sospendi la pianificazione",
  "scheduler.page.resume": "Riprendi la pianificazione",
  "scheduler.page.addRule": "Aggiungi regola",
  "scheduler.page.unavailable":
    "Questo server non supporta ancora le pianificazioni",
  "scheduler.page.notSaved": "La pianificazione non è stata salvata",
  "scheduler.page.loading": "Caricamento della pianificazione…",
  "scheduler.page.requestFailed": "La richiesta non è riuscita",
  "scheduler.page.aServer": "un server",
  "scheduler.page.copyName": "Copia di {name}",
  "scheduler.page.toast.saved": "Regola salvata e applicata",
  "scheduler.page.toast.duplicated": "Regola duplicata",
  "scheduler.page.toast.deleted": "Regola eliminata",
  "scheduler.page.week": "Settimana",
  "scheduler.page.week.hint":
    "Fare clic e trascinare per dipingere una regola sulle ore",
  "scheduler.page.week.aria": "Settimana effettiva",
  "scheduler.page.legend.full": "Piena velocità",
  "scheduler.page.legend.limited": "Limitata",
  "scheduler.page.legend.ppPaused": "Post-elaborazione in pausa",
  "scheduler.page.legend.paused": "In pausa",
  "scheduler.page.legend.serverOff": "Server spento",
  "scheduler.page.serverOff.aria":
    "{rule}: {servers} spenti, {day} {time}. Modifica la regola",
  "scheduler.page.rules": "Regole",
  "scheduler.page.rules.sub":
    "{count, plural, one {# regola} other {# regole}} · valutate ogni minuto nel fuso orario {zone}, impostato in Impostazioni > Generali",
  "scheduler.page.rules.none":
    "Ancora nessuna regola. Senza regole nulla viene messo in pausa o limitato in base a una pianificazione. Aggiungere una regola, oppure trascinare sulla settimana per dipingerne una.",
  "scheduler.page.rules.caption": "Regole di pianificazione",
  "scheduler.page.col.rule": "Regola",
  "scheduler.page.col.when": "Quando",
  "scheduler.page.col.action": "Azione",
  "scheduler.page.col.actions": "Azioni",
  "scheduler.page.enable": "Attiva {name}",
  "scheduler.page.edit": "Modifica {name}",
  "scheduler.page.duplicate": "Duplica {name}",
  "scheduler.page.delete": "Elimina {name}",
  "scheduler.page.delete.title": "Eliminare {name}?",
  "scheduler.page.delete.description":
    "La regola smette subito di applicarsi. Ciò che tratteneva, una pausa o un limite, viene rimosso.",
  "scheduler.page.delete.confirm": "Elimina regola",
  "scheduler.editor.new": "Nuova regola",
  "scheduler.editor.edit": "Modifica regola",
  "scheduler.editor.save": "Salva regola",
  "scheduler.editor.days": "Giorni",
  "scheduler.editor.pickDays": "Scegli i giorni",
  "scheduler.editor.from": "Da",
  "scheduler.editor.until": "Fino a",
  "scheduler.editor.until.placeholder": "regola successiva",
  "scheduler.editor.until.hint": "Se vuoto, vale fino alla regola successiva",
  "scheduler.editor.until.hintServer": "A quell’ora il server viene riattivato",
  "scheduler.editor.action": "Azione",
  "scheduler.editor.target": "Limite per",
  "scheduler.editor.limit.hintTarget":
    "Una velocità, ad esempio {example}. Il limite di un protocollo non supera mai il limite globale.",
  "scheduler.editor.altspeed.hint":
    "Finché la regola è attiva, le velocità alternative di Impostazioni, Download sono attive.",
  "scheduler.editor.limit": "Limite di velocità",
  "scheduler.editor.limit.hint":
    "Oppure una % della velocità della linea misurata, ad es. 40%",
  "scheduler.editor.servers": "Server da disattivare",
  "scheduler.editor.servers.none": "Nessun server è ancora configurato.",
  "scheduler.editor.refresh.hint":
    "Scarica a quest’ora, una volta, ogni fonte attiva di elenchi di password. Non ha ora di fine e non cambia alcuna impostazione",
  "scheduler.editor.servers.hint":
    "Ciascuno torna com’era alla fine della finestra.",
  "scheduler.editor.categories": "Solo per le categorie",
  "scheduler.editor.categories.hintSome":
    "Si applica solo ai job di queste categorie; gli altri job non ne vengono trattenuti né limitati",
  "scheduler.editor.categories.hintAll": "Se vuoto, si applica a ogni job",
  "scheduler.editor.ignoreForce":
    "Lascia che i job con priorità Forzata ignorino questa regola",
  "scheduler.editor.error.days": "Scegliere almeno un giorno.",
  "scheduler.editor.error.from":
    "Inserire un’ora come HH:MM, ad esempio 18:00.",
  "scheduler.editor.error.until":
    "Inserire un’ora come HH:MM, oppure lasciare vuoto.",
  "scheduler.editor.error.untilSame": "Fino a deve essere diverso da Da.",
  "scheduler.editor.error.limit":
    "Inserire una velocità superiore a 0 in {unit}, ad esempio {example}, oppure una percentuale della velocità della linea, ad esempio 40%.",
  "scheduler.editor.error.servers": "Scegliere almeno un server.",
  "scheduler.editor.error.disableUntil":
    "Un server disattivato richiede un’ora di fine, per poter essere riattivato.",
  "scheduler.overrides.title": "Eccezioni",
  "scheduler.overrides.vacation": "Modalità vacanza",
  "scheduler.overrides.vacation.until":
    "Piena velocità giorno e notte fino alla fine di {day}",
  "scheduler.overrides.vacation.hint":
    "Piena velocità giorno e notte fino a una data",
  "scheduler.overrides.vacation.ends": "La vacanza termina dopo",
  "scheduler.overrides.disk": "Pausa quando il disco è sotto",
  "scheduler.overrides.disk.hint": "Controllato prima dell’avvio di ogni job",
  "scheduler.overrides.disk.aria": "Soglia di spazio libero",
  "scheduler.overrides.error.size":
    "“{text}” non è una dimensione; usare un numero con MB, GB o TB, ad esempio 50 GB",
  "scheduler.overrides.worker":
    "Abbassa la priorità dei worker mentre si usa il NAS",
  "scheduler.overrides.worker.edit": "Modifica regola",
  "scheduler.overrides.worker.edit.aria":
    "Modifica la regola per la priorità dei worker",
  "scheduler.overrides.worker.switch": "Abbassa la priorità dei worker",
  "scheduler.worker.title": "Modifica la priorità dei worker",
  "scheduler.worker.description":
    "La riparazione e l’estrazione girano con questo valore nice in queste ore, così il NAS resta reattivo.",
  "scheduler.worker.nice": "Valore nice",
  "scheduler.worker.nice.hint":
    "1 è appena inferiore al normale, {max} è la priorità più bassa",
  "scheduler.worker.until.hint": "Una finestra può attraversare la mezzanotte",
  "scheduler.worker.error.nice": "Usare un numero intero da 1 a {max}.",
  "scheduler.worker.error.from":
    "Inserire un’ora come HH:MM, ad esempio 08:00.",
  "scheduler.worker.error.until":
    "Inserire un’ora come HH:MM, ad esempio 23:00.",
  "scheduler.model.days.every": "Ogni giorno",
  "scheduler.model.days.none": "Nessun giorno",
  "scheduler.model.days.pick": "Scegli",
  "scheduler.model.from": "dalle {time}",
  "scheduler.model.when": "{days} · {time}",
  "scheduler.model.ruleName": "Regola {n}",
  "scheduler.model.workerPriority":
    "nice {nice} per riparazione ed estrazione, {from}–{until}",
  "scheduler.model.action.limit": "Limite {limit}",
  "scheduler.model.action.limit.verb": "limita a {limit}",
  "scheduler.model.action.full": "Piena velocità, nessun limite",
  "scheduler.model.action.full.verb": "porta alla piena velocità",
  "scheduler.model.target.global": "Limite globale",
  "scheduler.model.action.targetLimit": "{name}: {limit}",
  "scheduler.model.action.targetLimit.verb": "limita {name} a {limit}",
  "scheduler.model.action.targetFull": "{name}: nessun limite",
  "scheduler.model.action.targetFull.verb": "toglie il limite di {name}",
  "scheduler.model.action.pauseseeding": "Sospendi il seeding",
  "scheduler.model.action.pauseseeding.verb": "sospende il seeding",
  "scheduler.model.action.altspeed": "Velocità alternative",
  "scheduler.model.action.altspeed.verb": "attiva le velocità alternative",
  "scheduler.model.action.pause": "Metti in pausa i download",
  "scheduler.model.action.pause.verb": "mette in pausa i download",
  "scheduler.model.action.resume": "Riprendi i download",
  "scheduler.model.action.resume.verb": "riprende i download",
  "scheduler.model.action.pausepp": "Metti in pausa la post-elaborazione",
  "scheduler.model.action.pausepp.verb": "mette in pausa la post-elaborazione",
  "scheduler.model.action.resumepp": "Riprendi la post-elaborazione",
  "scheduler.model.action.resumepp.verb": "riprende la post-elaborazione",
  "scheduler.model.action.disable": "Disattiva un server",
  "scheduler.model.action.disable.verb": "spegne un server",
  "scheduler.model.action.refresh": "Aggiorna gli elenchi di password",
  "scheduler.model.action.refresh.verb": "aggiorna gli elenchi di password",
  "scheduler.model.choice.limit": "Limita la velocità",
  "scheduler.model.choice.full": "Piena velocità",
  "scheduler.model.cell.full": "Piena velocità",
  "scheduler.model.cell.paused": "In pausa",
  "scheduler.model.cell.ppPaused": "Post-elaborazione in pausa",
  "scheduler.model.cell.scoped": "{rule}: {what} per {categories}",
  "scheduler.model.cell.serversOff": "{rule}: {servers} spenti",
  "scheduler.model.cell.mixed": "cambia entro quest’ora",
  "scheduler.model.scoped.limit": "limite {limit}",
  "scheduler.model.scoped.paused": "in pausa",
  "scheduler.model.scoped.ppPaused": "post-elaborazione in pausa",
  "scheduler.model.scoped.full": "piena velocità",
  "scheduler.model.in.under": "meno di un minuto",
  "scheduler.model.in.dh": "{d} g {h} h",
  "scheduler.model.in.d": "{d} g",
  "scheduler.model.in.hm": "{h} h {m} min",
  "scheduler.model.in.h": "{h} h",
  "scheduler.model.in.m": "{m} min",
  "scheduler.model.next.at": "{time}, tra {in}",
  "scheduler.model.next.end": "{rule} termina alle {at}.",
  "scheduler.model.next.start": "{rule} inizia alle {at}, e {verb}.",
  "scheduler.model.next.startFor":
    "{rule} inizia alle {at}, e {verb} per {categories}.",
  "scheduler.model.next.startUntil":
    "{rule} inizia alle {at}, e {verb} fino alle {end}.",
  "scheduler.model.next.startForUntil":
    "{rule} inizia alle {at}, e {verb} per {categories} fino alle {end}.",
  "scheduler.model.parts.ends": "termina alle {time}",
  "scheduler.model.parts.span": "da {from} a {to}",
  "scheduler.model.parts.rest": "{what}, {span}",
  "scheduler.model.parts.restFor": "{what} per {categories}, {span}",
  "scheduler.model.head.paused.title": "La pianificazione è sospesa",
  "scheduler.model.head.paused.body":
    "Nessuna regola si applica finché non la si riprende. Velocità e pause restano come impostate a mano.",
  "scheduler.model.head.vacation.title":
    "Modalità vacanza fino alla fine di {day}",
  "scheduler.model.head.vacation.body":
    "Piena velocità giorno e notte; regole e modifiche a tempo sono messe da parte. A quel punto si disattiva da sola e la pianificazione riprende il controllo.",
  "scheduler.model.head.timedPause.title": "Ora: in pausa fino alle {time}",
  "scheduler.model.head.timedPause.body":
    "Una pausa a tempo; dopo di essa la pianificazione riprende il controllo.",
  "scheduler.model.head.ruleTitle": "Ora: in pausa per {rule}",
  "scheduler.model.head.endsAt": "Termina alle {time}.",
  "scheduler.model.head.holds": "Vale fino alla regola successiva.",
  "scheduler.model.head.byHand.title": "Ora: in pausa a mano",
  "scheduler.model.head.byHand.body":
    "Impostata a mano; vale fino alla regola successiva.",
  "scheduler.model.head.timedLimit.title": "Ora: limite a tempo {limit}",
  "scheduler.model.head.timedLimit.body":
    "Mantenuto fino alle {time}; dopo di esso la pianificazione riprende il controllo.",
  "scheduler.model.head.ruleLimit.title": "Ora: {rule} limita a {limit}",
  "scheduler.model.head.ruleLimit.anon":
    "Ora: limite {limit} impostato da una regola",
  "scheduler.model.head.manualLimit.title": "Ora: limite manuale {limit}",
  "scheduler.model.head.full.rule": "Ora: piena velocità per {rule}",
  "scheduler.model.head.full.none": "Ora: piena velocità, nessun limite",
  "scheduler.model.head.noRule": "Nessuna regola in arrivo.",
} satisfies Record<keyof typeof scheduler, string>;
