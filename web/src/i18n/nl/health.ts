import type { health } from "../en/health.ts";

// Dutch. Typed against the English keys: a key missing here fails tsc.
export const nlHealth = {
  "shell.update.title": "Update beschikbaar",
  "shell.update.reload": "Opnieuw laden",
  "shell.update.body":
    "Er is een nieuwe versie van Gonzo. Laad de pagina opnieuw om die te gebruiken; downloads gaan gewoon door.",

  "settings.appSection.install.installed":
    "Gonzo is op dit apparaat geïnstalleerd",
  "settings.appSection.install.ios":
    "Tik in Safari op Deel en kies Zet op beginscherm",
  "settings.appSection.install.prompt":
    "Zet Gonzo tussen de apps van dit apparaat, met een eigen venster",
  "settings.appSection.installButton": "App installeren",
  "settings.appSection.install.started": "Gonzo wordt geïnstalleerd",
  "settings.appSection.install.failed": "De app kon niet worden geïnstalleerd",

  "diagnostics.health.title": "Systeemstatus",
  "diagnostics.health.sub":
    "Instellingen die botsen, gegevens blootleggen of downloads afremmen",
  "diagnostics.health.attention": "{count} om te bekijken",
  "diagnostics.health.ok": "Geen problemen",
  "diagnostics.health.checked": "Schijf en klok gecontroleerd {ago}",
  "diagnostics.health.recheck": "Opnieuw controleren",
  "diagnostics.health.checking": "Controleren…",
  "diagnostics.health.findings.aria": "Bevindingen",
  "diagnostics.health.nothing": "Niets te verhelpen. Bekeken: {checks}.",
  "diagnostics.health.fine": "In orde: {checks}.",
  "diagnostics.health.pending":
    "De controles van schijf en klok zijn nog niet uitgevoerd. Ze zijn binnen een paar seconden na het starten klaar.",
  "diagnostics.health.badge":
    "{count, plural, one {# probleem met de systeemstatus} other {# problemen met de systeemstatus}}",
  "diagnostics.health.badge.title": "De systeemcontroles openen onder Diagnose",
  "diagnostics.health.severity.info": "Opmerking",
  "diagnostics.health.severity.warning": "Waarschuwing",
  "diagnostics.health.severity.error": "Fout",

  "diagnostics.health.check.servers": "servers",
  "diagnostics.health.check.servers_tls": "versleuteling van servers",
  "diagnostics.health.check.servers_setup": "serverinstellingen",
  "diagnostics.health.check.folders_writable": "schrijfrechten op mappen",
  "diagnostics.health.check.folders_distinct": "mappen overlappen niet",
  "diagnostics.health.check.disk_speed": "schrijfsnelheid van de schijf",
  "diagnostics.health.check.folders_filesystem":
    "één bestandssysteem om te publiceren",
  "diagnostics.health.check.hardlinks_filesystem": "harde koppelingen",
  "diagnostics.health.check.connections_for_line":
    "verbindingen voor de lijnsnelheid",
  "diagnostics.health.check.clock": "klok",
  "diagnostics.health.check.tls_verify": "certificaatcontrole",
  "diagnostics.health.check.destinations_tls":
    "certificaatcontrole van back-ups",

  "diagnostics.health.fix.servers": "Servers openen",
  "diagnostics.health.fix.storage": "Opslaginstellingen openen",
  "diagnostics.health.fix.pp": "Instellingen voor nabewerking openen",
  "diagnostics.health.fix.backup": "Back-upbestemmingen openen",
  "diagnostics.health.fix.general": "Algemene instellingen openen",
  "diagnostics.health.fix.network": "Netwerkinstellingen openen",
  "diagnostics.health.fix.speed": "Een serversnelheidstest uitvoeren",

  "diagnostics.health.folder.incomplete": "map voor onvolledige downloads",
  "diagnostics.health.folder.complete": "map voor voltooide downloads",
  "diagnostics.health.folder.temp": "tijdelijke map",
  "diagnostics.health.folderAt": "de {folder} ({path})",
  "diagnostics.health.folderPair": "{a} en {b}",
  "diagnostics.health.folderError": "{folder}: {error}",
  "diagnostics.health.connections":
    "{count, plural, one {# verbinding} other {# verbindingen}}",

  "diagnostics.health.servers_none.title": "Er zijn geen servers ingesteld",
  "diagnostics.health.servers_none.detail":
    "Zonder nieuwsserver kan er niets worden gedownload. Voeg de server van je Usenet-provider toe.",
  "diagnostics.health.servers_all_off.title": "Er staat geen server aan",
  "diagnostics.health.servers_all_off.detail":
    "Elke server is uitgeschakeld of heeft geen verbindingen, dus taken in de wachtrij kunnen niet downloaden.",
  "diagnostics.health.servers_only_fallback.title":
    "Alleen reserveservers staan aan",
  "diagnostics.health.servers_only_fallback.detail":
    "Reserveservers krijgen alleen een vraag over artikelen die de primaire servers niet konden leveren. Schakel een primaire server in of voeg er een toe.",
  "diagnostics.health.servers_no_tls.title": "Niet elke server gebruikt TLS",
  "diagnostics.health.servers_no_tls.detail":
    "{names} {count, plural, one {verbindt} other {verbinden}} zonder TLS, dus de gebruikersnaam, het wachtwoord en elk artikel gaan onversleuteld over het netwerk. Schakel TLS in en gebruik de TLS-poort van de provider, vaak 563.",
  "diagnostics.health.server_no_username.title":
    "Een server heeft geen gebruikersnaam",
  "diagnostics.health.server_no_username.detail":
    "{names} {count, plural, one {heeft} other {hebben}} geen gebruikersnaam. De meeste providers eisen er een; zonder lukt verbinden meestal niet.",
  "diagnostics.health.server_few_connections.title":
    "Een server staat weinig verbindingen toe",
  "diagnostics.health.server_few_connections.detail":
    "{names} {count, plural, one {staat} other {staan}} minder dan {limit} verbindingen toe. Dat klopt bij een klein abonnement; heb je een groter abonnement, verhoog het aantal dan zodat de lijn volledig benut wordt. Het maximum is geen streefwaarde: Gonzo bepaalt zelf hoeveel verbindingen worden gebruikt.",
  "diagnostics.health.server_low_retention.title":
    "Een server heeft een korte retentie",
  "diagnostics.health.server_low_retention.detail":
    "De retentie van {names} {count, plural, one {is} other {zijn}} ingesteld op minder dan {days} dagen. Zolang overslaan niet is ingeschakeld, bepaalt dit getal alleen de volgorde van de servers, maar oudere berichten staan er minder vaak.",
  "diagnostics.health.backup_no_verify.title":
    "Een back-upbestemming controleert het certificaat niet",
  "diagnostics.health.backup_no_verify.detail":
    "{names} {count, plural, one {accepteert} other {accepteren}} elk certificaat, dus iedereen op het pad kan de back-ups die daarheen gaan lezen of vervangen. Leg de vingerafdruk van het certificaat vast of gebruik een certificaat dat het systeem vertrouwt, en schakel de controle daarna weer in.",
  "diagnostics.health.tls_verify_off.title": "De certificaatcontrole staat uit",
  "diagnostics.health.tls_verify_off.detail":
    "Certificaten worden niet gecontroleerd voor {names} (Instellingen, Netwerk). Iemand onderweg kan deze aanroepen lezen of vervangen. Zet het certificaat van het doel vast of installeer een vertrouwd certificaat en zet de controle weer aan.",
  "diagnostics.health.folders_overlap.title": "Mappen overlappen",
  "diagnostics.health.folders_overlap.detail":
    "{pairs}: dezelfde map, of de ene ligt in de andere. Opruimen in de ene kan dan bij de bestanden van de andere komen; geef elke map een eigen plek.",
  "diagnostics.health.folder_unwritable.title":
    "Er kan niet in een map worden geschreven",
  "diagnostics.health.folder_unwritable.detail":
    "{items}. Taken kunnen daar niet downloaden of publiceren. Controleer of de map bestaat en of de gebruiker van Gonzo er mag schrijven.",
  "diagnostics.health.folder_very_slow.title": "De {folder} schrijft erg traag",
  "diagnostics.health.folder_very_slow.detail":
    "Een korte, gesynchroniseerde schrijfproef naar {path} ging met {rate}. Sneller dan dat kunnen downloads niet worden weggeschreven. Zet de map op een lokale schijf of ssd; een netwerkshare of een sd-kaart is meestal de oorzaak.",
  "diagnostics.health.folder_slow.title": "De {folder} schrijft traag",
  "diagnostics.health.folder_slow.detail":
    "Een korte, gesynchroniseerde schrijfproef naar {path} ging met {rate}. Blijven downloads onder je lijnsnelheid, voer dan de schijftest uit op de pagina Diagnose.",
  "diagnostics.health.folder_slow.detailLine":
    "Een korte, gesynchroniseerde schrijfproef naar {path} ging met {rate}, terwijl de gemeten lijnsnelheid {line} is. Blijven downloads onder je lijnsnelheid, voer dan de schijftest uit op de pagina Diagnose.",
  "diagnostics.health.folders_split_filesystem.title":
    "De mappen voor onvolledige en voltooide downloads staan op verschillende bestandssystemen",
  "diagnostics.health.folders_split_filesystem.detail":
    "Voltooide taken kunnen niet met een hernoeming op hun plek komen. Gonzo kopieert ze, controleert de kopie en publiceert die daarna, wat extra tijd kost en ongeveer de vrije ruimte van één extra taak. Zet beide mappen op één bestandssysteem om met een hernoeming te publiceren.",
  "diagnostics.health.hardlinks_split_filesystem.title":
    "Harde koppelingen staan aan, maar de mappen staan op verschillende bestandssystemen",
  "diagnostics.health.hardlinks_split_filesystem.detail":
    "Geverifieerde bestanden met harde koppelingen naar de uitvoermap leggen kan alleen als beide mappen op één bestandssysteem staan, dus de instelling doet hier niets ({error}). Zet de mappen op één bestandssysteem of schakel harde koppelingen uit.",
  "diagnostics.health.connections_too_few.title":
    "Te weinig verbindingen voor de lijnsnelheid",
  "diagnostics.health.connections_too_few.detail":
    "De gemeten lijnsnelheid is {line}. Bij {total} toegestaan en {basis} zijn er ongeveer {need} nodig om de lijn te vullen. Verhoog het aantal als je provider er meer geeft, of accepteer dat downloads onder de lijnsnelheid blijven.",
  "diagnostics.health.connections_too_few.assumed":
    "uitgaande van ongeveer {rate} per verbinding (een aanname; een serversnelheidstest meet dit)",
  "diagnostics.health.connections_too_few.measured":
    "een servertest die ongeveer {rate} per verbinding mat",
  "diagnostics.health.clock_unknown.title":
    "De klok kon niet worden vergeleken",
  "diagnostics.health.clock_unknown.detail":
    "Geen enkele server of webadres gaf zijn tijd door ({error}), dus de klok is niet gecontroleerd.",
  "diagnostics.health.clock_off.title": "De klok loopt niet goed",
  "diagnostics.health.clock_far_off.title": "De klok loopt ver af",
  "diagnostics.health.clock.detailAhead":
    "De klok van deze machine loopt {offset} voor op {source}. Certificaten, schema's en de datums van RSS-items hangen ervan af; stel tijdsynchronisatie (NTP) in op de host.",
  "diagnostics.health.clock.detailBehind":
    "De klok van deze machine loopt {offset} achter op {source}. Certificaten, schema's en de datums van RSS-items hangen ervan af; stel tijdsynchronisatie (NTP) in op de host.",

  "diagnostics.speed.title": "Snelheidstests",
  "diagnostics.speed.sub":
    "Meet op verzoek een server, de schijven en het netwerk. Er loopt één test tegelijk, elke test is beperkt in tijd en bytes en elke test kan worden geannuleerd.",
  "diagnostics.speed.running": "Bezig",
  "diagnostics.speed.idle": "Wacht",
  "diagnostics.speed.cancel": "Test annuleren",
  "diagnostics.speed.pause": "Downloads pauzeren tijdens de test",
  "diagnostics.speed.pause.hint":
    "Downloads hervatten als de test klaar is. Staat dit uit, dan wordt niets gepauzeerd en bevatten de cijfers ook wat lopende downloads gebruiken.",
  "diagnostics.speed.running.server": "Artikelen downloaden van de server…",
  "diagnostics.speed.running.disk": "Schrijven naar de mappen…",
  "diagnostics.speed.running.network": "Het testbestand downloaden…",
  "diagnostics.speed.running.serverPaused":
    "Artikelen downloaden van de server (downloads gepauzeerd)…",
  "diagnostics.speed.running.diskPaused":
    "Schrijven naar de mappen (downloads gepauzeerd)…",
  "diagnostics.speed.running.networkPaused":
    "Het testbestand downloaden (downloads gepauzeerd)…",
  "diagnostics.speed.server.title": "Nieuwsserver",
  "diagnostics.speed.server.note":
    "Verbindt zoals de verbindingstest en downloadt daarna maximaal 40 artikelen van een recente taak over maximaal 4 verbindingen, hooguit 10 seconden lang.",
  "diagnostics.speed.server.pick": "Server",
  "diagnostics.speed.server.off": "{name} (uit)",
  "diagnostics.speed.server.test": "Server testen",
  "diagnostics.speed.disk.title": "Schijven",
  "diagnostics.speed.disk.note":
    "Schrijft en synchroniseert maximaal 32 MB naar een tijdelijk bestand in de map voor onvolledige en in die voor voltooide downloads, en verwijdert het daarna.",
  "diagnostics.speed.disk.test": "Schijven testen",
  "diagnostics.speed.network.title": "Netwerk",
  "diagnostics.speed.network.note":
    "Downloadt een openbaar testbestand via de uitgaande proxy, maximaal 64 MB. Laat het adres leeg om deze test over te slaan.",
  "diagnostics.speed.network.url": "Adres van het testbestand",
  "diagnostics.speed.network.url.none":
    "Er is geen adres ingesteld: de netwerktest wordt overgeslagen.",
  "diagnostics.speed.network.test": "Netwerk testen",
  "diagnostics.speed.network.skipped":
    "Er is geen adres voor het testbestand ingesteld, dus de netwerktest is overgeslagen. Vul het adres van een bestand in om te downloaden, of laat de test achterwege.",
  "diagnostics.speed.state.done": "Klaar",
  "diagnostics.speed.state.failed": "Mislukt",
  "diagnostics.speed.state.cancelled": "Geannuleerd",
  "diagnostics.speed.state.skipped": "Overgeslagen",
  "diagnostics.speed.state.ago": "{state} {ago}",
  "diagnostics.speed.state.paused": "{state}, downloads waren gepauzeerd",
  "diagnostics.speed.kv.download": "Downloaden",
  "diagnostics.speed.kv.perConnection": "Per verbinding ({count})",
  "diagnostics.speed.kv.articles": "Artikelen",
  "diagnostics.speed.kv.articlesValue": "{articles} in {seconds}, {size}",
  "diagnostics.speed.kv.articlesMissing":
    "{articles} in {seconds}, {size}, {missing} ontbreken",
  "diagnostics.speed.kv.connect": "Verbinden en inloggen",
  "diagnostics.speed.kv.write": "Schrijven, {folder}",
  "diagnostics.speed.kv.writeError": "schrijven lukt niet: {error}",
  "diagnostics.speed.kv.writeValue": "{rate}, synchronisatie {ms} ms",
  "diagnostics.speed.kv.firstByte": "Eerste byte",
  "diagnostics.speed.kv.firstByteValue": "{ms} ms",
  "diagnostics.speed.kv.firstByteProxy": "{ms} ms, via {proxy}",
  "diagnostics.speed.kv.transferred": "Overgedragen",
  "diagnostics.speed.kv.transferredValue": "{size} in {seconds}",
  "diagnostics.speed.kv.transferredCapped":
    "{size} in {seconds} (gestopt bij de limiet)",
  "diagnostics.speed.seconds": "{seconds} s",
  "diagnostics.speed.running.http": "Het adres ophalen…",
  "diagnostics.speed.running.httpPaused":
    "Het adres ophalen (downloads gepauzeerd)…",
  "diagnostics.speed.running.remote": "Lezen van de externe bron…",
  "diagnostics.speed.running.remotePaused":
    "Lezen van de externe bron (downloads gepauzeerd)…",
  "diagnostics.speed.http.title": "Webadres",
  "diagnostics.speed.http.note":
    "Haalt het ingevoerde adres op zoals een webdownload dat doet: via de proxy, de adresregels en de opgeslagen logins daarvan. Er wordt maximaal 64 MB in 15 seconden gelezen, er wordt niets geschreven en het telt niet mee in de statistieken. Er wordt geen adres voor u gekozen.",
  "diagnostics.speed.http.url": "Op te halen adres",
  "diagnostics.speed.http.test": "Adres testen",
  "diagnostics.speed.remote.title": "Externe bron",
  "diagnostics.speed.remote.note":
    "Leest het grootste bestand in de map van de bron, maximaal 64 MB in 15 seconden, via één van de overdrachten van de bron. Er wordt niets geschreven en niets meegeteld in de statistieken.",
  "diagnostics.speed.remote.none": "Er is geen externe bron ingesteld.",
  "diagnostics.speed.remote.pick": "Externe bron",
  "diagnostics.speed.remote.test": "Bron testen",
  "diagnostics.speed.unsupported":
    "Voor debrid-diensten en BitTorrent bestaat geen snelheidstest: een eerlijk cijfer vraagt om een bestand of swarm die u zelf kiest.",
  "diagnostics.speed.kv.target": "Getest",
  "diagnostics.speed.note.no_articles":
    "Er waren geen artikelen om te downloaden; alleen de verbinding is gemeten.",
  "diagnostics.speed.note.no_job":
    "Er staat nog geen taak met artikelen in de geschiedenis, dus alleen de verbinding is gemeten. Voeg een taak toe en voer de test opnieuw uit.",
  "diagnostics.speed.code.not_supported":
    "Voor {protocol} bestaat geen snelheidstest.",
  "diagnostics.speed.code.target_required": "Kies wat u wilt testen.",
  "diagnostics.speed.code.target_invalid":
    "Het adres moet een http- of https-adres zijn.",
  "diagnostics.speed.code.no_such_target":
    "Die server of bron bestaat niet meer.",
  "diagnostics.speed.code.invalid": "Het verzoek kan niet worden uitgevoerd.",
  "diagnostics.speed.code.busy":
    "Er loopt al een snelheidstest. Wacht tot die klaar is of annuleer hem.",
  "diagnostics.speed.code.slots_busy":
    "Downloads gebruiken alle verbindingen die dit protocol toestaat, dus de test is niet uitgevoerd. Probeer het opnieuw als ze klaar zijn.",
  "diagnostics.speed.code.unavailable": "Deze test is niet beschikbaar.",
  "diagnostics.speed.code.connect_failed": "Verbinden mislukt: {reason}.",
  "diagnostics.speed.code.no_articles":
    "Er kon geen artikel worden gedownload: {reason}.",
  "diagnostics.speed.code.fetch_failed": "Ophalen mislukt: {reason}.",
  "diagnostics.speed.code.http_status": "De server antwoordde met {status}.",
  "diagnostics.speed.code.empty": "Er is niets ontvangen.",
  "diagnostics.speed.code.no_file":
    "De externe bron bevat geen bestand om te lezen.",
  "diagnostics.speed.code.failed": "De test is mislukt.",
  "diagnostics.speed.reason.timeout": "de verbinding is verlopen",
  "diagnostics.speed.reason.dns_failed": "de hostnaam is niet gevonden",
  "diagnostics.speed.reason.connection_refused": "de verbinding is geweigerd",
  "diagnostics.speed.reason.tls_failed": "de beveiligde verbinding is mislukt",
  "diagnostics.speed.reason.connection_lost": "de verbinding is verbroken",
  "diagnostics.speed.reason.auth_failed": "de login is geweigerd",
  "diagnostics.speed.reason.blocked_address":
    "privéadressen zijn geblokkeerd (zie de instellingen voor webdownloads)",
  "diagnostics.speed.reason.articles_missing":
    "de server heeft de artikelen niet meer",
  "diagnostics.speed.reason.failed": "er is een fout opgetreden",
} satisfies Record<keyof typeof health, string>;
