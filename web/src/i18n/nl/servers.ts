import type { servers } from "../en/servers.ts";

// Dutch. Typed against the English keys: a key missing here fails tsc.
export const nlServers = {
  "servers.page.eyebrow": "Bronnen",
  "servers.page.title": "Servers",
  "servers.page.sub":
    "{servers, plural, one {# server} other {# servers}} · {conns} verbindingen toegestaan · tuner {tuner, select, on {aan} other {uit}} · ontbrekende artikelen worden opnieuw geprobeerd op reserveservers, op volgorde van prioriteit",
  "servers.page.import": "Importeren uit SABnzbd",
  "servers.page.testAll": "Alles testen",
  "servers.page.add": "Server toevoegen",
  "servers.page.loading": "Servers laden",
  "servers.page.empty.title": "Nog geen servers",
  "servers.page.empty.description":
    "Voeg je Usenet-provider toe om te beginnen met downloaden.",
  "servers.page.error.delete": "{name} verwijderen is niet gelukt: {error}",
  "servers.page.error.deleteAccount":
    "Het account {name} verwijderen is niet gelukt: {error}",
  "servers.page.error.change": "{name} wijzigen is niet gelukt: {error}",
  "servers.page.delete.server.title": "Deze server verwijderen?",
  "servers.page.delete.server.confirm": "Server verwijderen",
  "servers.page.delete.server.body":
    "wordt verwijderd. Taken die al zijn gedownload blijven ongemoeid.",
  "servers.page.delete.account.title": "Dit account verwijderen?",
  "servers.page.delete.account.confirm": "Account verwijderen",
  "servers.page.delete.account.bodyBefore": "Het account",
  "servers.page.delete.account.bodyAfter":
    "wordt verwijderd. De bijbehorende servers blijven bestaan en gebruiken elk hun eigen verbindingslimiet.",

  "servers.serverCard.primary": "Primair",
  "servers.serverCard.fallback": "Reserve",
  "servers.serverCard.noTls": "Geen TLS",
  "servers.serverCard.priority": "Prioriteit {n}",
  "servers.serverCard.required": "Vereist",
  "servers.serverCard.optional": "Optioneel",
  "servers.serverCard.group": "Groep {name}",
  "servers.serverCard.skipped": "Overgeslagen",
  "servers.serverCard.down": "Onbereikbaar",
  "servers.replies.title": "Antwoorden van de server",
  "servers.replies.line": "Fouten: {top} ×{count} in het laatste uur",
  "servers.replies.lineMore":
    "Fouten: {top} ×{count} in het laatste uur, en {more, plural, one {# ander antwoord} other {# andere antwoorden}}",
  "servers.replies.details": "Details",
  "servers.replies.hide": "Verbergen",
  "servers.replies.col.reply": "Antwoord",
  "servers.replies.col.what": "Wat het betekent",
  "servers.replies.col.hour": "Laatste uur",
  "servers.replies.col.total": "Sinds start",
  "servers.replies.col.last": "Laatst gezien",
  "servers.replies.col.job": "Laatste taak",
  "servers.replies.none": "Geen foutantwoorden.",
  "servers.replies.erroring": "Fouten",
  "servers.replies.jobLine": "{name} antwoordde: {top} ×{count}",
  "servers.replies.kind.not_found": "niet gevonden",
  "servers.replies.kind.removed": "verwijderd",
  "servers.replies.kind.error": "fout",
  "servers.replies.kind.connection": "verbinding",
  "servers.replies.explain.400":
    "De server wordt afgesloten of vraagt het later nog eens te proberen (tijdelijk niet beschikbaar).",
  "servers.replies.explain.411":
    "De server heeft het artikel niet (geen nieuwsgroep of artikel met die naam).",
  "servers.replies.explain.423":
    "De server heeft het artikel niet (geen artikel met dat nummer).",
  "servers.replies.explain.430":
    "De server heeft het artikel niet: het is verlopen of nooit ontvangen.",
  "servers.replies.explain.451":
    "Om juridische redenen verwijderd: de provider heeft het artikel offline gehaald (een takedown). Een andere provider heeft het misschien nog.",
  "servers.replies.explain.480":
    "De server vraagt eerst om inloggen voordat hij antwoordt.",
  "servers.replies.explain.481":
    "De server weigerde de gebruikersnaam of het wachtwoord.",
  "servers.replies.explain.482":
    "Het inloggen is geweigerd: het account is geblokkeerd of de aanmelding verliep in de verkeerde volgorde.",
  "servers.replies.explain.502":
    "De server weigerde de verbinding of het inloggen: te veel verbindingen voor het account, of het account mag het niet.",
  "servers.replies.explain.503":
    "De server kan nu niet bedienen (een programmafout of een functie die hij niet ondersteunt).",
  "servers.replies.explain.other":
    "De server antwoordde met een code die gonzbd niet kent; zijn eigen tekst staat erbij.",
  "servers.replies.explain.timeout":
    "De server antwoordde niet op tijd (time-out).",
  "servers.replies.explain.reset":
    "De verbinding is door de server of het netwerk verbroken.",
  "servers.replies.explain.refused":
    "De server weigerde de verbinding: controleer de host en de poort.",
  "servers.replies.explain.tls":
    "De beveiligde (TLS) verbinding mislukte: controleer het certificaat en de TLS-instelling.",
  "servers.replies.explain.dns": "De hostnaam kon niet worden opgezocht.",
  "servers.replies.explain.eof":
    "De server sloot de verbinding midden in een antwoord.",
  "servers.serverCard.healthy": "In orde",
  "servers.serverCard.enable": "{name} inschakelen",
  "servers.serverCard.speed": "Snelheid",
  "servers.serverCard.latency": "Vertraging p95",
  "servers.serverCard.ms": "{n} ms",
  "servers.serverCard.missing": "Ontbrekend",
  "servers.serverCard.recovered": "Teruggevonden",
  "servers.serverCard.articles": "{n} art.",
  "servers.serverCard.today": "Vandaag",
  "servers.serverCard.connections": "Verbindingen",
  "servers.serverCard.connections.tuner": "Verbindingen · tuner: {word}",
  "servers.serverCard.connections.fallback":
    "Verbindingen · alleen gebruikt voor ontbrekende artikelen",
  "servers.serverCard.quotaUsed": "Het quotum is op.",
  "servers.serverCard.forecast": "{when} · nog {days} dagen bij {rate} per dag",
  "servers.serverCard.forecast.renews": "Wordt vernieuwd voordat het op is",
  "servers.serverCard.forecast.runsOut": "Is op {date}",
  "servers.serverCard.test.aria": "{name} testen",
  "servers.serverCard.edit.aria": "{name} bewerken",
  "servers.serverCard.tuningLog": "Tuninglogboek",
  "servers.serverCard.tuningLog.aria": "Tuninglogboek van {name}",
  "servers.serverCard.more": "Meer voor {name}",
  "servers.serverCard.requiredNote":
    "Deze server is vereist: downloads worden gepauzeerd tot hij antwoordt.",

  "servers.model.cost.block": "Blokkosten · {amount}",
  "servers.model.cost.blockFor": "Blokkosten · {amount} voor {size}",
  "servers.model.cost.blockUsed": "{perGb} / GiB · {used} verbruikt",
  "servers.model.cost.monthly": "Maandkosten · {amount}",
  "servers.model.cost.fullQuota": "{perGb} / GiB bij het volledige quotum",
  "servers.model.tuner.starting": "start",
  "servers.model.tuner.probing": "meet",
  "servers.model.tuner.holding": "houdt vast",
  "servers.model.tuner.settled": "ingesteld",
  "servers.model.tuner.idle": "wacht op werk",
  "servers.model.tuner.pinned": "vastgezet",
  "servers.model.tuner.at": "{word} op {n}",
  "servers.model.decision.start": "start",
  "servers.model.decision.cap": "limiet",
  "servers.model.decision.pin": "vast",
  "servers.model.decision.auto": "auto",
  "servers.model.decision.grow": "meer",
  "servers.model.decision.shrink": "minder",
  "servers.model.decision.hold": "gelijk",
  "servers.model.down.retryNow": "Wordt nu opnieuw geprobeerd.",
  "servers.model.down.retryIn": "Volgende poging over {time}.",
  "servers.model.down.failed": "Verbinden is mislukt",
  "servers.model.down.askedNow": "Wordt nu opnieuw gevraagd.",
  "servers.model.down.askedAt": "Wordt opnieuw gevraagd om {at}, over {time}.",
  "servers.model.down.skipped":
    "Optionele server, overgeslagen sinds {since} na {failures, plural, one {# mislukte poging} other {# mislukte pogingen}}. {when}",
  "servers.model.down.body":
    "Onbereikbaar sinds {since} na {failures, plural, one {# mislukte poging} other {# mislukte pogingen}}. {retry} Controleer de gebruikersnaam en het wachtwoord, of de vervaldatum van het account.",
  "servers.model.quota.block": "Blokquotum · geen reset",
  "servers.model.quota": "Quotum",
  "servers.model.quota.period":
    "{period, select, daily {Dagelijks quotum} weekly {Wekelijks quotum} other {Maandelijks quotum}}",
  "servers.model.quota.periodReset":
    "{period, select, daily {Dagelijks quotum} weekly {Wekelijks quotum} other {Maandelijks quotum}} · reset op {reset}",

  "servers.testAlert.dns": "Server niet gevonden",
  "servers.testAlert.tcp": "Verbinden is niet gelukt",
  "servers.testAlert.proxy": "Proxy mislukt",
  "servers.testAlert.tls": "Beveiligde verbinding mislukt",
  "servers.testAlert.auth": "Inloggen is mislukt",
  "servers.testAlert.failed": "De test is mislukt",
  "servers.testAlert.error": "De test kon niet worden uitgevoerd",
  "servers.testAlert.testing": "De verbinding wordt getest…",
  "servers.testAlert.connected": "Verbonden",
  "servers.testAlert.connectedIn": "Verbonden in {ms} ms",
  "servers.testAlert.noRetention":
    "De server geeft zijn bewaartermijn niet op.",
  "servers.testAlert.retention":
    "Bewaartermijn: {days, plural, one {# dag} other {# dagen}}.",
  "servers.testAlert.used":
    "{family} gebruikt{address}{asSet, select, yes {, zoals ingesteld} other {}}",
  "servers.testAlert.familySet": "Adresfamilie ingesteld op {family}",
  "servers.testAlert.proxyUsed": "Via de SOCKS5-proxy {proxy}",
  "servers.testAlert.noProxy": "Geen proxy",
  "servers.testAlert.certExpired": "certificaat verlopen op {date}",
  "servers.testAlert.certValid": "certificaat geldig tot {date}",

  "servers.tunerCard.title": "Tuner-beslissingen · {name}",
  "servers.tunerCard.sub":
    "Elke {seconds} s gemeten met hysterese; een vastzetting houdt het aantal vast",
  "servers.tunerCard.pinned.aria": "Vastgezette verbindingen voor {name}",
  "servers.tunerCard.set": "Instellen",
  "servers.tunerCard.set.aria": "{name} op dit aantal verbindingen vastzetten",
  "servers.tunerCard.mode.aria": "Tuningmodus",
  "servers.tunerCard.mode.auto": "Auto",
  "servers.tunerCard.mode.pin": "Vast",
  "servers.tunerCard.error.range": "Voer een geheel getal in van 1 tot {max}",
  "servers.tunerCard.error.rangeNoCeiling":
    "Voer een geheel getal in van 1 tot het maximum",
  "servers.tunerCard.notRunning":
    "Adaptief tunen is niet actief voor deze server.",
  "servers.tunerCard.disabled":
    "Het tunen is gepauzeerd zolang deze server is uitgeschakeld.",
  "servers.tunerCard.none": "Nog geen tuningbeslissingen.",
  "servers.tunerCard.table.aria": "Tuningbeslissingen van {name}",
  "servers.tunerCard.col.time": "Tijd",
  "servers.tunerCard.col.connections": "Verbindingen",
  "servers.tunerCard.col.decision": "Beslissing",
  "servers.tunerCard.col.reason": "Reden",
  "servers.tunerCard.col.goodput": "Nuttige doorvoer",
  "servers.tunerCard.fewer": "Minder tonen",
  "servers.tunerCard.older": "{count} oudere tonen",

  "servers.accountsCard.title": "Gedeelde accounts",
  "servers.accountsCard.sub":
    "Servers die één provideraccount delen, verdelen de verbindingen van dat account",
  "servers.accountsCard.new": "Nieuw account",
  "servers.accountsCard.none":
    "Geen gedeelde accounts. Geef twee servers van één provideraccount dezelfde verbindingsruimte door ze aan een account toe te voegen.",
  "servers.accountsCard.meter": "{name} · {members}",
  "servers.accountsCard.noServers": "nog geen servers",
  "servers.accountsCard.connections": "{used} / {max} verbindingen",
  "servers.accountsCard.edit": "Account {name} bewerken",
  "servers.accountsCard.error.name": "De naam van het account is verplicht",
  "servers.accountsCard.error.max":
    "Een account heeft een gedeelde verbindingslimiet van minimaal 1 nodig",
  "servers.accountsCard.name": "Naam van het account",
  "servers.accountsCard.shared": "Gedeelde verbindingen",
  "servers.accountsCard.shared.hint": "Van alle servers samen",
  "servers.accountsCard.members": "Servers op dit account",
  "servers.accountsCard.addFirst": "Voeg eerst een server toe.",
  "servers.accountsCard.save": "Account opslaan",

  "servers.form.error.host": "De hostnaam is verplicht",
  "servers.form.error.port": "De poort moet tussen 1 en 65535 liggen",
  "servers.form.error.maxConns": "Minimaal één verbinding is nodig",
  "servers.form.error.pipelineDepth": "De pipelinediepte moet minimaal 1 zijn",
  "servers.form.error.priority": "De prioriteit moet een geheel getal zijn",
  "servers.form.error.retention": "De bewaartermijn kan niet negatief zijn",
  "servers.form.error.providerGroup":
    "De groepsnaam mag maximaal 64 tekens lang zijn",
  "servers.form.error.proxy":
    "Gebruik een socks5://-adres, bijvoorbeeld socks5://proxy.lan:1080",
  "servers.form.error.accountName": "De naam van het account is verplicht",
  "servers.form.error.accountMax":
    "Een account heeft een gedeelde verbindingslimiet van minimaal 1 nodig",
  "servers.form.error.costNegative": "De kosten kunnen niet negatief zijn",
  "servers.form.error.currency":
    "De valuta moet een code van drie letters zijn, zoals EUR",
  "servers.form.error.quotaNegative": "Het quotum kan niet negatief zijn",
  "servers.form.error.quotaPeriod":
    "Kies dagelijks, wekelijks of maandelijks voor een quotum",
  "servers.form.error.weekday":
    "De weekdag moet zondag tot en met zaterdag zijn",
  "servers.form.error.monthDay":
    "De dag van de maand moet tussen 1 en 28 liggen",

  "servers.serverForm.error.save": "De server kon niet worden opgeslagen",
  "servers.serverForm.edit": "{name} bewerken",
  "servers.serverForm.description":
    "Wordt alleen opgeslagen na een geslaagde test, tenzij je toch opslaat",
  "servers.serverForm.saveChanges": "Wijzigingen opslaan",
  "servers.serverForm.saveServer": "Server opslaan",
  "servers.serverForm.saveAnyway": "Toch opslaan",
  "servers.serverForm.name": "Weergavenaam",
  "servers.serverForm.host": "Host",
  "servers.serverForm.port": "Poort",
  "servers.serverForm.tls": "TLS met controle van het certificaat",
  "servers.serverForm.username": "Gebruikersnaam",
  "servers.serverForm.password": "Wachtwoord",
  "servers.serverForm.password.stored":
    "Er is een wachtwoord opgeslagen. Het kan niet opnieuw worden getoond. Typ een nieuw wachtwoord om het te vervangen; laat dit veld ongewijzigd om het te behouden.",
  "servers.serverForm.password.hint":
    "Opgeslagen op deze server en afgeschermd in de interface; afschermen is geen versleuteling.",
  "servers.serverForm.password.show": "Tonen",
  "servers.serverForm.password.hide": "Verbergen",
  "servers.serverForm.maxConns": "Maximaal aantal verbindingen",
  "servers.serverForm.maxConns.hint":
    "Een bovengrens; de tuner zoekt het beste aantal",
  "servers.serverForm.pipelineDepth": "Pipelinediepte",
  "servers.serverForm.ipVersion": "Adresfamilie",
  "servers.serverForm.ipVersion.hint":
    "Automatisch kiest wat het systeem het liefst gebruikt. Kies er zelf een als de andere een kapotte route heeft",
  "servers.serverForm.ipVersion.auto": "Automatisch",
  "servers.serverForm.ipVersion.v4": "Alleen IPv4",
  "servers.serverForm.ipVersion.v6": "Alleen IPv6",
  "servers.serverForm.proxy": "SOCKS5-proxy",
  "servers.serverForm.proxy.placeholder": "De nieuwsserverproxy gebruiken",
  "servers.serverForm.proxy.hint":
    "socks5://[gebruiker:wachtwoord@]host:poort. Leeg gebruikt de nieuwsserverproxy uit de instellingen, als die is ingesteld. TLS blijft end-to-end",
  "servers.serverForm.role": "Rol",
  "servers.serverForm.account": "Provideraccount",
  "servers.serverForm.account.hint":
    "Deel de verbindingsruimte met andere servers van hetzelfde account",
  "servers.serverForm.account.own": "Een eigen account",
  "servers.serverForm.account.new": "Nieuw gedeeld account…",
  "servers.serverForm.group": "Providergroep",
  "servers.serverForm.group.hint":
    "Servers met dezelfde groep zijn één provider: een artikel dat een van hen als ontbrekend meldt, wordt niet bij de anderen opgevraagd. Servers op één gedeeld account zijn al gegroepeerd.",
  "servers.serverForm.whenDown": "Als de server onbereikbaar is",
  "servers.serverForm.whenDown.hint":
    "Vereist pauzeert downloads tot de server weer antwoordt. Optioneel slaat hem een tijdje over na herhaalde verbindingsfouten.",
  "servers.serverForm.whenDown.normal": "Eromheen werken",
  "servers.serverForm.whenDown.required": "Vereist: downloads pauzeren",
  "servers.serverForm.whenDown.optional": "Optioneel: een tijdje overslaan",
  "servers.serverForm.quota": "Quotum",
  "servers.serverForm.quota.placeholder": "Geen quotum",
  "servers.serverForm.retention": "Bewaartermijn (dagen)",
  "servers.serverForm.retention.hint":
    "Oudere artikelen worden bij deze server pas na de andere opgevraagd; 0 betekent onbekend of onbeperkt",
  "servers.serverForm.skipRetention":
    "Artikelen ouder dan de bewaartermijn overslaan",
  "servers.serverForm.skipRetention.hint":
    "Uit: de bewaartermijn bepaalt alleen de volgorde. Aan: deze server krijgt nooit een vraag naar een artikel dat ouder is dan zijn bewaartermijn, zodat verzoeken die toch niet kunnen slagen niet worden gedaan. Hiervoor is een bewaartermijn boven 0 nodig.",
  "servers.serverForm.quotaUnit": "Eenheid van het quotum",
  "servers.serverForm.quotaPeriod": "Periode van het quotum",
  "servers.serverForm.period.none": "Geen quotum",
  "servers.serverForm.period.block": "Blok (geen reset)",
  "servers.serverForm.period.daily": "Dagelijks",
  "servers.serverForm.period.weekly": "Wekelijks",
  "servers.serverForm.period.monthly": "Maandelijks",
  "servers.serverForm.resetsOn": "Reset op",
  "servers.serverForm.resetsDay": "Reset op dag van de maand",
  "servers.serverForm.resetsDay.hint": "1 tot 28",
  "servers.serverForm.priority": "Prioriteit",
  "servers.serverForm.priority.hint": "Lagere nummers worden eerst geprobeerd",
  "servers.serverForm.cost": "Kosten",
  "servers.serverForm.cost.placeholder": "Geen kosten",
  "servers.serverForm.currency": "Valuta",
  "servers.serverForm.costPer": "De kosten zijn",
  "servers.serverForm.costPer.block": "Eenmalig betaald voor het quotum",
  "servers.serverForm.costPer.month": "Elke maand betaald",
} satisfies Record<keyof typeof servers, string>;
