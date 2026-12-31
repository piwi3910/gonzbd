import type { servers } from "../en/servers.ts";

// Dutch. Typed against the English keys: a key missing here fails tsc.
export const nlServers = {
  "servers.page.sub":
    "{servers, plural, one {# server} other {# servers}} · {conns} verbindingen toegestaan · tuner {tuner, select, on {aan} other {uit}} · ontbrekende artikelen worden opnieuw geprobeerd op reserveservers, op volgorde van prioriteit",
  "servers.page.import": "Importeren uit SABnzbd",
  "servers.page.testAll": "Alles testen",
  "servers.page.add": "Server toevoegen",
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
  "servers.replies.erroring": "Fouten",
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
    "De server antwoordde met een code die Gonzo niet kent; zijn eigen tekst staat erbij.",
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
  "servers.testAlert.pipelining.ok":
    "Pipelining: ondersteund (gebruikte diepte: {depth}).",
  "servers.testAlert.pipelining.no":
    "Pipelining: niet ondersteund (gebruikte diepte: {depth}).",
  "servers.endpoints.pipeline.ok": "Pipelining-diepte {depth}",
  "servers.endpoints.pipeline.lowered":
    "Pipelining niet ondersteund: diepte {depth} van {configured}. {reason}",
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
  "servers.endpoints.primaryLabel": "Label van dit adres",
  "servers.endpoints.label": "Label",
  "servers.endpoints.label.hint":
    "Bijvoorbeeld US of EU. Staat in de statistieken naast het adres",
  "servers.endpoints.row": "Alternatief adres {n}",
  "servers.endpoints.add": "Alternatief adres toevoegen",
  "servers.endpoints.hint":
    "Een andere hostnaam of poort van hetzelfde account, bijvoorbeeld de andere regio. Wordt gebruikt als dit adres uitvalt of slecht presteert, binnen dezelfde verbindingslimiet",
  "servers.endpoints.makePrimary": "Maak primair",
  "servers.endpoints.makePrimary.aria": "Maak primair: alternatief adres {n}",
  "servers.endpoints.moveUp": "Verplaats alternatief adres {n} omhoog",
  "servers.endpoints.moveDown": "Verplaats alternatief adres {n} omlaag",
  "servers.endpoints.remove": "Verwijder alternatief adres {n}",
  "servers.endpoints.mode": "Hoe de adressen worden gebruikt",
  "servers.endpoints.mode.failover": "Failover",
  "servers.endpoints.mode.failover.hint":
    "Elke verbinding gebruikt het eerste gezonde adres. Valt het uit of presteert het duidelijk slechter, dan gaan de verbindingen naar het volgende, en terug zodra het eerste een tijd lang op proefverbindingen heeft geantwoord",
  "servers.endpoints.mode.balance": "Belasting verdelen",
  "servers.endpoints.mode.balance.hint":
    "De verbindingen worden over de gezonde adressen verdeeld naar wat elk levert en hoe vaak het fouten geeft. Een ongezond adres krijgt er geen tot een proefverbinding slaagt",
  "servers.endpoints.tuning": "Laat tuning de adressen herordenen",
  "servers.endpoints.tuning.hint":
    "Is een alternatief steeds stabieler dan het eerste of heeft een duidelijk hogere overdrachtssnelheid, dan zet tuning het vooraan en noteert waarom. Je kunt dat ongedaan maken, waarna de volgorde blijft zoals ze is",
  "servers.endpoints.spools": "De adressen hebben verschillende artikelen",
  "servers.endpoints.spools.hint":
    "Uit voor de regio's van één provider: een artikel dat het ene adres mist, wordt niet bij de andere gevraagd. Zet aan als het aparte opslag is",
  "servers.endpoints.ceiling":
    "De verbindingslimiet en de gedeelde limiet van het account gelden voor alle adressen samen, ook als verbindingen van adres wisselen",
  "servers.endpoints.state.down": "Onbereikbaar",
  "servers.endpoints.state.using": "In gebruik",
  "servers.endpoints.state.balancing": "In de rotatie",
  "servers.endpoints.state.standby": "Stand-by",
  "servers.endpoints.weight": "Aandeel {pct}",
  "servers.endpoints.downSince":
    "Onbereikbaar sinds {since}: {error}. Volgende proef {next}, {ok} op rij geslaagd",
  "servers.endpoints.fig.connections": "Verbindingen",
  "servers.endpoints.fig.data": "Data",
  "servers.endpoints.fig.articles": "Artikelen",
  "servers.endpoints.fig.answers":
    "{ok} gevonden, {missing} ontbreken, {failed} mislukt",
  "servers.endpoints.fig.articles.title":
    "{pct} van de antwoorden was 'ontbreekt'",
  "servers.endpoints.fig.latency": "Latentie p95",
  "servers.endpoints.stats.aria": "Adressen van {name}",
  "servers.endpoints.stats.failover": "Adressen, failover",
  "servers.endpoints.stats.balance": "Adressen, belasting verdelen",
  "servers.serverCard.endpoints.failover": "{n} adressen, failover",
  "servers.serverCard.endpoints.balance": "{n} adressen, verdeeld",
  "servers.form.error.endpointLabel": "Het label is hoogstens 32 tekens",
  "servers.form.error.endpointTwice": "Dit adres staat er twee keer in",
  "servers.replies.col.endpoint": "Adres",
  "servers.testAlert.endpoints.allOk": "Alle {n} adressen maken verbinding",
  "servers.testAlert.endpoints.failed":
    "{bad} van {n} adressen maken geen verbinding",
  "servers.testAlert.endpoints.row.ok":
    "verbonden in {ms} ms, {tls}. {message}",
  "servers.testAlert.endpoints.noTls": "geen TLS",
  "servers.endpointTuner.title": "Adresvolgorde van {name}",
  "servers.endpointTuner.sub":
    "Tuning zet een adres pas vooraan nadat het minstens 15 minuten (drie metingen) steeds beter was dan het eerste: minder fouten, stabieler of een duidelijk hogere overdrachtssnelheid. Elke verplaatsing toont haar cijfers",
  "servers.endpointTuner.none":
    "Tuning heeft de volgorde van de adressen niet veranderd",
  "servers.endpointTuner.locked":
    "De volgorde is vergrendeld: tuning laat haar zoals ze is",
  "servers.endpointTuner.table.aria":
    "Wijzigingen in de adresvolgorde van {name}",
  "servers.endpointTuner.col.order": "Nieuwe volgorde",
  "servers.endpointTuner.figure":
    "{name}: {requests} verzoeken, {errors} fouten, {speed} per verbinding, {downs} keer onbereikbaar",
  "servers.endpointTuner.undone": "Teruggedraaid",
  "servers.endpointTuner.undo": "Ongedaan maken",
  "servers.endpointTuner.undo.aria":
    "Maak de laatste herordening van de adressen van {name} ongedaan",
  "servers.hours.title": "Providertijden van {name}",
  "servers.hours.sub":
    "Gonzo vergelijkt elke weekdag en elk uur met de andere uren van de server over de afgelopen 4 weken. Weekdagen en uren staan in de tijdzone van de planning, {zone}",
  "servers.hours.server": "Server",
  "servers.hours.mode.label": "Providertijden van {name}",
  "servers.hours.mode.off": "Uit",
  "servers.hours.mode.suggest": "Alleen voorstellen",
  "servers.hours.mode.apply": "Toepassen",
  "servers.hours.mode.hint.off":
    "Uit: de uren van deze server worden niet bekeken en er verandert niets",
  "servers.hours.mode.hint.suggest":
    "Alleen voorstellen: slechte uren staan hier en er verandert niets",
  "servers.hours.mode.hint.apply":
    "Toepassen: in een slecht uur zakt deze server in prioriteit voor nieuwe artikelen en gaan de andere servers voor; elke wijziging staat in het logboek en kan ongedaan worden gemaakt",
  "servers.hours.hold": "Deze server in slechte uren blokkeren",
  "servers.hours.hold.hint":
    "In plaats van alleen de prioriteit te verlagen. Een geblokkeerde server krijgt nog steeds de artikelen die geen enkele andere server heeft, en wordt nooit geblokkeerd als geen andere server zijn plaats kan innemen",
  "servers.hours.notEnough.title": "Nog niet genoeg gegevens",
  "servers.hours.notEnough.body":
    "Tot nu toe {days} dagen geschiedenis. Gonzo heeft ongeveer 3 weken nodig, en minstens 6 weekdagen en uren met elk 3 of meer waarnemingen, voordat het iets markeert",
  "servers.hours.now.none": "{day} {hour} is geen slecht uur voor deze server",
  "servers.hours.now.lowered":
    "{day} {hour} is een slecht uur: deze server staat lager in prioriteit tot het voorbij is",
  "servers.hours.now.held":
    "{day} {hour} is een slecht uur: deze server wordt geblokkeerd tot het voorbij is",
  "servers.hours.now.wouldLower":
    "{day} {hour} is een slecht uur. Met Toepassen zou deze server lager in prioriteit komen",
  "servers.hours.now.wouldHold":
    "{day} {hour} is een slecht uur. Met Toepassen zou deze server worden geblokkeerd",
  "servers.hours.now.blocked":
    "{day} {hour} is een slecht uur, maar er verandert niets: geen andere server kan in dit uur overnemen",
  "servers.hours.grid.region": "Overzicht per weekdag en uur van {name}",
  "servers.hours.grid.aria":
    "Providertijden van {name}, weekdag per uur in {zone}. Met de pijltjestoetsen ga je door het overzicht, Enter kiest een uur",
  "servers.hours.corner": "Weekdag en uur",
  "servers.hours.legend.aria": "Wat de cellen betekenen",
  "servers.hours.kind.none": "Geen gegevens",
  "servers.hours.kind.ok": "Normaal",
  "servers.hours.kind.slow": "Traag",
  "servers.hours.kind.failing": "Foutgevoelig",
  "servers.hours.kind.both": "Traag en foutgevoelig",
  "servers.hours.glyph.slow": "T",
  "servers.hours.glyph.failing": "F",
  "servers.hours.glyph.both": "TF",
  "servers.hours.cell.detail":
    "{speed} tegenover een gebruikelijke {typical}, {failed} van de artikelen mislukte, {n} keer waargenomen",
  "servers.hours.cell.aria": "{day} {hour}: {state}. {detail}",
  "servers.hours.detail.none":
    "Kies een uur in het overzicht om de cijfers te zien",
  "servers.hours.detail.title": "{day}, {from} tot {to}",
  "servers.hours.detail.noData":
    "De server leverde in dit uur de afgelopen 4 weken te weinig om iets te zeggen",
  "servers.hours.detail.speed": "Snelheid tijdens overdracht",
  "servers.hours.detail.fail": "Mislukte artikelen",
  "servers.hours.detail.obs": "Waargenomen",
  "servers.hours.detail.vs": "{value} (gebruikelijk {typical})",
  "servers.hours.detail.obsValue": "{n} keer in 4 weken",
  "servers.hours.detail.fine":
    "Niet gemarkeerd: dit uur lijkt op de andere uren van de server",
  "servers.hours.rule.button": "Maak er een planningsregel van",
  "servers.hours.rule.aria":
    "Maak er een planningsregel van: {day}, {from} tot {to} van {name}",
  "servers.hours.rule.hint":
    "Voegt een regel toe die de server uitzet op {day}, {from} tot {to}",
  "servers.hours.rule.added":
    "De planningsregel \u201c{name}\u201d is toegevoegd. Wijzig of verwijder hem onder Instellingen, Planning",
  "servers.hours.marked.title": "Als slechter gemarkeerde uren",
  "servers.hours.marked.none":
    "Geen weekdag en uur is voor deze server duidelijk slechter",
  "servers.hours.marked.aria": "Als slechter gemarkeerde uren van {name}",
  "servers.hours.col.when": "Weekdag en uur",
  "servers.hours.col.kind": "Soort",
  "servers.hours.col.change": "Wijziging",
  "servers.hours.log.title": "Wijzigingen door tuning",
  "servers.hours.log.none":
    "Tuning heeft niets veranderd aan de uren van deze server",
  "servers.hours.log.aria": "Wijzigingen in de providertijden van {name}",
  "servers.hours.change.lower": "Lager in prioriteit",
  "servers.hours.change.hold": "Geblokkeerd",
  "servers.hours.change.restore": "Beëindigd",
  "servers.hours.undone": "Teruggedraaid",
  "servers.hours.undo": "Ongedaan maken",
  "servers.hours.undo.aria":
    "Maak de wijziging in de providertijden van {name} ongedaan; de server gaat naar alleen voorstellen",
  "sources.add": "Bron toevoegen",
  "sources.add.nzb": "Usenet-server",
  "sources.add.debrid": "Debrid-account",
  "sources.add.remote": "Externe bron",
  "sources.add.http": "Inlog voor een website",
  "sources.col.source": "Bron",
  "sources.col.kind": "Protocol",
  "sources.col.state": "Status",
  "sources.col.speed": "Snelheid",
  "sources.col.conns": "Verbindingen of peers",
  "sources.col.quota": "Quotum",
  "sources.col.error": "Laatste fout",
  "sources.col.enabled": "Aan",
  "sources.detail": "Geselecteerde bron",
  "sources.empty.title": "Nog geen bronnen",
  "sources.empty.description":
    "Voeg een Usenet-server, een Debrid-account of een externe bron toe, zodat Gonzo iets heeft om van te downloaden.",
  "sources.empty.filtered": "Geen enkele bron past bij deze filters",
  "sources.filter.all": "Alle",
  "sources.filter.kind": "Protocol",
  "sources.filter.state": "Status",
  "sources.quota.bytes": "{used} van {limit}",
  "sources.quota.slots": "{used} van {limit} plekken",
  "sources.rename": "Hernoemen",
  "sources.rename.invalid": "De naam is leeg of te lang.",
  "sources.rename.label": "Naam",
  "sources.settings.title": "Protocolinstellingen",
  "sources.settings.sub":
    "Gedeelde limieten, rangorde en regels van een heel protocol",
  "sources.stat.of": "van {total} werken",
  "sources.stat.peers": "{n} peers",
  "sources.stat.problems": "{slow} traag · {down} uitgevallen",
  "sources.stat.remote": "Extern en web",
  "sources.stat.servers": "{n} servers · {conns} verbindingen",
  "sources.stat.sources": "Bronnen",
  "sources.stat.working": "{n} werken",
  "sources.sub": "{up} van {total} bronnen werken",
  "sources.switch": "{name} aan- of uitzetten",
  "sources.table": "Bronnen",
  "sources.torrentNetwork": "Torrentnetwerk",
  "sources.reason.switched_off": "Uitgezet",
  "sources.reason.unavailable":
    "Deze build heeft geen client voor dit protocol",
  "sources.reason.server_down":
    "Uitgevallen na {failures} fouten, nieuwe poging om {time}",
  "sources.reason.erroring": "{n} fouten in het laatste uur",
  "sources.reason.high_latency": "Trage antwoorden (p95 {ms} ms)",
  "sources.reason.other": "Zie de bron voor details",
  "sources.reason.path_down":
    "Het netwerkpad ligt eruit, torrents worden vastgehouden",
  "sources.reason.premium_expired": "Premium is verlopen",
  "sources.reason.protocol_disabled":
    "{protocol} staat uit in de protocolinstellingen",
  "sources.reason.rate_limited": "Beperkt tot {time}",
  "sources.reason.service_down":
    "De dienst ligt eruit, nieuwe poging om {time}",
  "sources.reason.slots_full": "{used} van {limit} plekken in gebruik",
  "sources.reason.token_refused": "De dienst weigerde het token",
  "sources.reason.unreachable": "Niet bereikbaar",
  "sources.error.auth_failed": "Aanmelden geweigerd",
  "sources.error.connection_lost": "Verbinding verloren",
  "sources.error.connection_refused": "Verbinding geweigerd",
  "sources.error.dns_failed": "Naamopzoeking mislukt",
  "sources.error.failed": "Mislukt",
  "sources.error.path_down": "Netwerkpad uitgevallen",
  "sources.error.rate_limited": "Snelheid beperkt",
  "sources.error.timeout": "Time-out",
  "sources.error.tls_failed": "TLS mislukt",
} satisfies Record<keyof typeof servers, string>;
