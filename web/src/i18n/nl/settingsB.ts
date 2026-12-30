import type { settingsB } from "../en/settingsB.ts";

// Dutch. Typed against the English keys: a key missing here fails tsc.
export const nlSettingsB = {
  "settings.import.neverMigrated": "Wordt bewust nooit overgenomen",
  "settings.import.queueAndHistory": "Wachtrij en geschiedenis",
  "settings.import.summaryMore": "{list}, nog {count}",
  "settings.importPage.backupMade":
    "Eerst is een back-up met de naam {name} gemaakt. ",
  "settings.importPage.cancel": "Import annuleren",
  "settings.importPage.changeHost":
    "Verander de host in de apps die de API gebruiken naar deze, zodat ze Gonzo gebruiken.",
  "settings.importPage.check.connected": "Verbonden.",
  "settings.importPage.check.failed": "Mislukt.",
  "settings.importPage.check.ok": "Goed.",
  "settings.importPage.check.problem": "Probleem.",
  "settings.importPage.check.skipped": "Overgeslagen.",
  "settings.importPage.checks.folders": "Controles van de mappen",
  "settings.importPage.checks.servers": "Controles van de serververbindingen",
  "settings.importPage.chooseFile": "Kies eerst je sabnzbd.ini-bestand.",
  "settings.importPage.col.item": "Item",
  "settings.importPage.col.outcome": "Resultaat",
  "settings.importPage.eyebrow": "Configuratie",
  "settings.importPage.finished": "Import voltooid.",
  "settings.importPage.imported": "Wat is geïmporteerd",
  "settings.importPage.kind.apiKey": "API-sleutel",
  "settings.importPage.kind.category": "Categorie",
  "settings.importPage.kind.folder": "Map",
  "settings.importPage.kind.rssFeed": "RSS-feed",
  "settings.importPage.kind.server": "Server",
  "settings.importPage.kind.speedLimit": "Snelheidslimiet",
  "settings.importPage.last.noRollback":
    "Het kan niet meer worden teruggedraaid omdat de instellingen daarna zijn gewijzigd.",
  "settings.importPage.last.sub": "Toegepast op {when}.",
  "settings.importPage.last.title": "Laatste import",
  "settings.importPage.preview": "Voorbeeld van de import",
  "settings.importPage.progress": "Voortgang",
  "settings.importPage.reading": "Lezen…",
  "settings.importPage.rollback": "Deze import terugdraaien",
  "settings.importPage.rollbackFailed": "Terugdraaien is niet gelukt: {error}",
  "settings.importPage.step.apply": "Toepassen",
  "settings.importPage.step.mapPaths": "Paden koppelen",
  "settings.importPage.step.review": "Controleren",
  "settings.importPage.step.upload": "sabnzbd.ini uploaden",
  "settings.importPage.sub":
    "Er wordt niets opgeslagen totdat je het toepast. Er wordt een kopie van je huidige instellingen bewaard om terug te kunnen draaien.",
  "settings.importPage.title": "Importeren uit SABnzbd",
  "settings.importPage.unavailable.body":
    "SABnzbd-import is op deze server niet beschikbaar.",
  "settings.importPage.unavailable.title": "Import is niet beschikbaar",
  "settings.importPage.undo":
    "Maak dit op elk moment ongedaan via Instellingen › Back-up en import.",
  "settings.importPage.upload.aria": "sabnzbd.ini uploaden",
  "settings.importPage.upload.label":
    "SABnzbd-configuratiebestand (sabnzbd.ini)",
  "settings.importPage.upload.sub":
    "Neemt servers, categorieën, API-sleutels, RSS-feeds met hun filters, sorteerregels, mappen en de snelheidslimiet over uit een sabnzbd.ini-bestand. Je wachtrij en geschiedenis worden niet geïmporteerd en er worden geen scripts uitgevoerd.",
  "settings.importPage.upload.title": "Upload je configuratie",
  "settings.importPage.wrong": "Er ging iets mis",
  "settings.importReview.all.caption":
    "Elke SABnzbd-instelling en wat ermee gebeurt",
  "settings.importReview.all.summary":
    "Alle instellingen in het bestand ({count})",
  "settings.importReview.apply":
    "{count, plural, one {# instelling} other {# instellingen}} toepassen",
  "settings.importReview.categories.aria": "Categorieën in het bestand",
  "settings.importReview.categories.title": "Categorieën",
  "settings.importReview.category.changes": "Wijzigt {list}",
  "settings.importReview.category.changes.fallback": "de categorie",
  "settings.importReview.category.completeFolder":
    "(map met voltooide downloads)",
  "settings.importReview.category.import.aria": "Categorie {name} importeren",
  "settings.importReview.col.action": "Actie",
  "settings.importReview.col.category": "Categorie",
  "settings.importReview.col.check": "Controle",
  "settings.importReview.col.connections": "Verbindingen",
  "settings.importReview.col.detail": "Details",
  "settings.importReview.col.feed": "Feed",
  "settings.importReview.col.folder": "Map",
  "settings.importReview.col.import": "Importeren",
  "settings.importReview.col.key": "Sleutel",
  "settings.importReview.col.mapsTo": "Gekoppeld aan",
  "settings.importReview.col.result": "Resultaat",
  "settings.importReview.col.rules": "Regels",
  "settings.importReview.col.sabPath": "SABnzbd-pad",
  "settings.importReview.col.scope": "Bereik",
  "settings.importReview.col.server": "Server",
  "settings.importReview.col.setting": "Instelling",
  "settings.importReview.col.status": "Status",
  "settings.importReview.conflicts.title": "Bekijk deze voordat je toepast",
  "settings.importReview.count.category":
    "{count, plural, one {# categorie} other {# categorieën}}",
  "settings.importReview.count.duplicateServer":
    "{count, plural, one {# dubbele server} other {# dubbele servers}}",
  "settings.importReview.count.feed":
    "{count, plural, one {# RSS-feed} other {# RSS-feeds}}",
  "settings.importReview.count.key":
    "{count, plural, one {# sleutel} other {# sleutels}}",
  "settings.importReview.count.path":
    "{count, plural, one {# pad} other {# paden}}",
  "settings.importReview.count.pathToMap":
    "{count, plural, one {# pad om te koppelen} other {# paden om te koppelen}}",
  "settings.importReview.count.server":
    "{count, plural, one {# server} other {# servers}}",
  "settings.importReview.dup.addSecond": "Als tweede item toevoegen",
  "settings.importReview.dup.replace": "Huidige vervangen",
  "settings.importReview.dup.skip": "Overslaan, huidige behouden",
  "settings.importReview.endNote":
    "Eerst wordt een back-up van je huidige instellingen gemaakt, die je terugvindt onder Instellingen › Back-up en import. Maak het vandaar op elk moment ongedaan.",
  "settings.importReview.failed": "De import is mislukt",
  "settings.importReview.feed.alreadyHere": "Staat er al als {name}",
  "settings.importReview.feed.alreadyHere.fallback": "een feed",
  "settings.importReview.feed.import.aria": "Feed {name} importeren",
  "settings.importReview.feed.new": "Nieuw",
  "settings.importReview.feed.newOff": "Nieuw, uitgeschakeld",
  "settings.importReview.feed.notImported": "Niet geïmporteerd, {reason}",
  "settings.importReview.feeds.aria": "RSS-feeds in het bestand",
  "settings.importReview.feeds.sub":
    "Adressen zijn hier verborgen omdat ze je indexersleutel bevatten. Feeds behouden hun aan- of uitstand en wat ze nu vermelden wordt als gezien gemarkeerd, dus er wordt niets gedownload als ze voor het eerst lopen.",
  "settings.importReview.feeds.title": "RSS-feeds",
  "settings.importReview.importing": "Importeren…",
  "settings.importReview.item.changed": "aangepast",
  "settings.importReview.item.supported": "ondersteund",
  "settings.importReview.key.import.aria": "Sleutel {scope} importeren",
  "settings.importReview.key.replaces": "Vervangt de huidige sleutel",
  "settings.importReview.key.same": "Gelijk aan de huidige",
  "settings.importReview.keys.aria": "API-sleutels in het bestand",
  "settings.importReview.keys.sub":
    "Bewaard zodat apps die de API gebruiken blijven werken zodra je hun host wijzigt",
  "settings.importReview.keys.title": "API-sleutels",
  "settings.importReview.notImported.row": "{label} ({count})",
  "settings.importReview.notImported.sub":
    "Deze SABnzbd-instellingen hebben geen equivalent in Gonzo of vallen buiten het bereik",
  "settings.importReview.notImported.title": "Niet geïmporteerd",
  "settings.importReview.note.noTls": "geen TLS",
  "settings.importReview.note.priority": "prioriteit {n}",
  "settings.importReview.note.role": "rol {role}",
  "settings.importReview.note.tls": "TLS",
  "settings.importReview.note.user": "gebruiker {name}",
  "settings.importReview.nothingSelected": "Niets geselecteerd",
  "settings.importReview.path.free": " · {size} vrij",
  "settings.importReview.path.mapsTo.aria": "Wordt gekoppeld aan, voor {path}",
  "settings.importReview.path.notMapped": "Niet gekoppeld",
  "settings.importReview.path.placeholder": "Kies een map",
  "settings.importReview.paths.aria": "Te koppelen mappen",
  "settings.importReview.paths.sub":
    "De mappen van SABnzbd komen van een andere machine of container. Koppel elke map aan een map waarin Gonzo kan schrijven.",
  "settings.importReview.paths.title": "Paden",
  "settings.importReview.scope.main": "Volledige toegang",
  "settings.importReview.scope.nzb": "Alleen toevoegen",
  "settings.importReview.server.addAs": "Toevoegen als {name}",
  "settings.importReview.server.addFallback":
    "Toevoegen als reserve, prioriteit {n}",
  "settings.importReview.server.cannotBeImported":
    "kan niet worden geïmporteerd",
  "settings.importReview.server.cannotImport": "Kan niet importeren",
  "settings.importReview.server.changes": "Wijzigt {list}",
  "settings.importReview.server.duplicate.aria":
    "Actie bij duplicaat voor {name}",
  "settings.importReview.server.import.aria": "Server {name} importeren",
  "settings.importReview.server.matches": "Komt overeen met {name}",
  "settings.importReview.server.matches.fallback": "een server",
  "settings.importReview.server.new": "Nieuw",
  "settings.importReview.servers.aria": "Servers in het bestand",
  "settings.importReview.servers.sub":
    "Wachtwoorden blijven gemaskeerd; ze worden ongewijzigd geïmporteerd",
  "settings.importReview.servers.title": "Servers",
  "settings.importReview.speed.apply": "De snelheidslimiet toepassen",
  "settings.importReview.speed.noLimit": "geen limiet",
  "settings.importReview.speed.none": "geen",
  "settings.importReview.speed.sub": "SABnzbd-limiet {raw} wordt {limit}",
  "settings.importReview.speed.subCurrent":
    "SABnzbd-limiet {raw} wordt {limit} (nu {current})",
  "settings.importReview.speed.title": "Snelheidslimiet",
  "settings.importReview.stat.allSupported": "Alles wordt ondersteund",
  "settings.importReview.stat.needsDecision": "Vraagt een beslissing",
  "settings.importReview.stat.notSupported": "Niet ondersteund",
  "settings.importReview.stat.nothingWaits": "Er wacht niets op je",
  "settings.importReview.stat.settings": "instellingen",
  "settings.importReview.stat.willImport": "Wordt geïmporteerd",
  "settings.importReview.stillSab.body":
    "Het importeren van de API-sleutels verplaatst ze niet. Verander na het toepassen de host in elke app naar deze, of stop SABnzbd en geef Gonzo zijn poort.",
  "settings.importReview.stillSab.title":
    "Apps die de API gebruiken wijzen nog naar SABnzbd",
  "settings.integrationsPane.addFolder": "Een extra map toevoegen",
  "settings.integrationsPane.addMapping": "Nog een padkoppeling toevoegen",
  "settings.integrationsPane.anotherPath": "Nog een pad",
  "settings.integrationsPane.anotherPath.hint":
    "Het langst passende gonzo-pad wint",
  "settings.integrationsPane.clientsSeen": "Geziene clients",
  "settings.integrationsPane.clientsSeen.hint":
    "Tools die de API de afgelopen {hours} uur hebben aangeroepen",
  "settings.integrationsPane.description":
    "Andere tools bereiken Gonzo via de API op {where}, met de sleutel hieronder.",
  "settings.integrationsPane.extraFolder": "Extra map",
  "settings.integrationsPane.extraFolder.n": "Extra map {n}",
  "settings.integrationsPane.extraFolders":
    "Extra mappen waaruit de API bestanden mag toevoegen",
  "settings.integrationsPane.extraFolders.hint":
    "Naast de bewaakte, onvolledige en voltooide mappen; voor tools die NZB-bestanden via een pad toevoegen",
  "settings.integrationsPane.gonzoPath.n": "gonzo-pad {n}",
  "settings.integrationsPane.host": "host {host}, poort {port}",
  "settings.integrationsPane.keysFailed":
    "De API-sleutels konden niet worden geladen",
  "settings.integrationsPane.lastSeen": "Laatst gezien: {list}",
  "settings.integrationsPane.noClient": "Nog geen client gezien",
  "settings.integrationsPane.noneYet": "Nog geen",
  "settings.integrationsPane.pathSeen": "Pad zoals de tool het ziet",
  "settings.integrationsPane.pathSeen.hint":
    "Voor als de container van de tool de downloads ergens anders koppelt",
  "settings.integrationsPane.pathSeen.n": "Pad zoals de tool het ziet {n}",
  "settings.integrationsPane.removeFolder": "Extra map {n} verwijderen",
  "settings.integrationsPane.removeMapping": "Padkoppeling {n} verwijderen",
  "settings.integrationsPane.report": "Mislukkingen melden",
  "settings.integrationsPane.report.hint":
    "Mislukte taken worden via de API als mislukt gemeld, zodat de tool die ze toevoegde een andere release kan kiezen",
  "settings.integrationsPane.save.aria":
    "Instellingen voor API-toegang opslaan",
  "settings.integrationsPane.saved": "Instellingen voor API-toegang opgeslagen",
  "settings.integrationsPane.settingsFailed":
    "Deze instellingen konden niet worden geladen",
  "settings.integrationsPane.title": "API-toegang",
  "settings.kioskDialogs.copyFailed": "Kopiëren is niet gelukt",
  "settings.kioskDialogs.copyFailed.body":
    "Selecteer de link en kopieer hem zelf.",
  "settings.kioskDialogs.copyLink": "Link kopiëren",
  "settings.kioskDialogs.link.description":
    "Kopieer hem nu. Hij wordt maar één keer getoond; Gonzo bewaart alleen een hash en kan hem niet nog eens laten zien.",
  "settings.kioskDialogs.link.hint":
    "Open hem één keer op het scherm. Je wordt ingelogd als kijker en het token verdwijnt daarna uit het adres.",
  "settings.kioskDialogs.link.hintRotated":
    "De oude link werkt niet meer en de kiosk is uitgelogd. Open deze op het scherm.",
  "settings.kioskDialogs.link.label": "Inloglink",
  "settings.kioskDialogs.link.title": "Inloglink voor {username}",
  "settings.kioskDialogs.linkCopied": "Link gekopieerd",
  "settings.kioskDialogs.newLink.title": "Nieuwe inloglink voor {username}",
  "settings.kioskDialogs.revoke.action": "Token intrekken",
  "settings.kioskDialogs.revoke.body":
    "{username} wordt direct uitgelogd en kan pas weer inloggen nadat je het token hebt vernieuwd en een nieuwe link hebt gemaakt.",
  "settings.kioskDialogs.revoke.title": "Het token van {username} intrekken?",
  "settings.kioskDialogs.revoked": "Het token van {username} is ingetrokken",
  "settings.kioskDialogs.rotate.action": "Token vernieuwen",
  "settings.kioskDialogs.rotate.body":
    "De huidige link werkt niet meer en {username} wordt direct uitgelogd. Je krijgt een nieuwe link om op het scherm te openen.",
  "settings.kioskDialogs.rotate.title": "Het token van {username} vernieuwen?",
  "settings.mcp.access": "Toegang",
  "settings.mcp.access.hint":
    "Stuur een sleutel met het MCP-bereik (API-sleutels per app) of een persoonlijk token (Persoonlijke API-tokens) als Bearer-header mee. Niets anders wordt geaccepteerd, ook niet in het adres.",
  "settings.mcp.address": "Adres",
  "settings.mcp.address.hint":
    "Geef dit adres aan de MCP-client van de assistent",
  "settings.mcp.claudeCode": "Claude Code: toevoegen vanuit een terminal",
  "settings.mcp.claudeConfig": "Claude Code: mcpServers-regel (.mcp.json)",
  "settings.mcp.description":
    "Laat een AI-assistent de wachtrij, de geschiedenis en de reden van een wachtende of mislukte taak lezen. Het is alleen lezen: niets hier kan de wachtrij wijzigen en geheimen worden uit elk antwoord gehaald.",
  "settings.mcp.desktop":
    "Het configuratiebestand van Claude Desktop start lokale programma's en kent geen veld voor een header, dus verbind het via een programma dat naar dit adres doorstuurt. Vervang YOUR_KEY_OR_TOKEN door de sleutel of het token.",
  "settings.mcp.enable": "MCP-server inschakelen",
  "settings.mcp.enable.hint":
    "Standaard uit. Zolang het uit staat, geeft het adres 404.",
  "settings.mcp.generic": "Elke client: adres en header",
  "settings.mcp.loadFailed":
    "De instellingen van de MCP-server konden niet worden geladen",
  "settings.mcp.off": "De MCP-server staat uit",
  "settings.mcp.on": "De MCP-server staat aan",
  "settings.mcp.saveFailed":
    "De instellingen van de MCP-server konden niet worden opgeslagen",
  "settings.mcp.title": "MCP-server",
  "settings.mcp.tools": "Hulpmiddelen: {tools}",
  "settings.qbit.address": "Adres",
  "settings.qbit.address.hint":
    "Voeg Gonzo met deze waarden toe als qBittorrent-downloadclient in de app",
  "settings.qbit.credentials": "Aanmelden",
  "settings.qbit.enable": "De qBittorrent-compatibele API inschakelen",
  "settings.qbit.enable.hint":
    "Standaard aan. Zolang hij uit staat, antwoordt de API met 404.",
  "settings.qbit.host": "Host",
  "settings.qbit.keys":
    "Gebruikersnaam: willekeurig. Wachtwoord: een API-sleutel (hoofdsleutel of sleutel per app; het bereik bepaalt wat de app mag).",
  "settings.qbit.loadFailed":
    "De instellingen van de qBittorrent-API konden niet worden geladen",
  "settings.qbit.off": "De qBittorrent-compatibele API staat uit",
  "settings.qbit.on": "De qBittorrent-compatibele API staat aan",
  "settings.qbit.port": "Poort",
  "settings.qbit.saveFailed":
    "De instellingen van de qBittorrent-API konden niet worden opgeslagen",
  "settings.qbit.urlBase": "URL-basis",
  "settings.qbit.urlBase.empty": "(leeg)",
  "settings.metricsSection.description":
    "Prometheus-formaat op /metrics voor Grafana of een andere scraper",
  "settings.metricsSection.expose": "/metrics beschikbaar stellen",
  "settings.metricsSection.expose.hint":
    "Vraagt de metrics-sleutel, of geen sleutel vanuit het vertrouwde netwerk",
  "settings.metricsSection.getDashboard": "Dashboard-JSON ophalen",
  "settings.metricsSection.grafana": "Grafana-dashboard",
  "settings.metricsSection.grafana.aria": "Grafana-adres",
  "settings.metricsSection.grafana.hint": "Link die bij Diagnose wordt getoond",
  "settings.metricsSection.grafanaCleared": "Grafana-adres gewist",
  "settings.metricsSection.grafanaSaved": "Grafana-adres opgeslagen",
  "settings.metricsSection.loadFailed":
    "De metrics-instellingen konden niet worden geladen",
  "settings.metricsSection.off": "/metrics staat uit",
  "settings.metricsSection.on": "/metrics staat aan",
  "settings.metricsSection.saveFailed":
    "De metrics-instellingen konden niet worden opgeslagen",
  "settings.metricsSection.title": "Metrics",
  "settings.metricsSection.trusted": "Vertrouwd netwerk",
  "settings.metricsSection.trusted.aria":
    "Vertrouwd netwerk heeft geen sleutel nodig",
  "settings.metricsSection.trusted.hint":
    "Lokale adressen lezen /metrics zonder sleutel. Achter een proxy moet je die eerst als vertrouwde proxy opgeven",
  "settings.model.noLimit": "Geen limiet",
  "settings.model.pp.downloadOnly": "Alleen downloaden",
  "settings.model.pp.repairExtract": "Herstellen en uitpakken",
  "settings.model.pp.repairExtractDelete":
    "Herstellen, uitpakken, archieven verwijderen",
  "settings.model.pp.repairOnly": "Alleen herstellen",
  "settings.model.ppShort.downloadOnly": "Alleen downloaden",
  "settings.model.ppShort.repairExtract": "Herstellen, uitpakken",
  "settings.model.ppShort.repairExtractDelete":
    "Herstellen, uitpakken, verwijderen",
  "settings.model.ppShort.repairOnly": "Alleen herstellen",
  "settings.model.priority.force": "Geforceerd",
  "settings.model.priority.high": "Hoog",
  "settings.model.priority.low": "Laag",
  "settings.model.priority.normal": "Normaal",
  "settings.networkPane.listen": "Luisteradres",
  "settings.networkPane.listen.hint":
    "Ingesteld met GONZO_LISTEN; wijzigen vraagt een herstart",
  "settings.networkPane.news.description":
    "Een SOCKS5-proxy voor verbindingen met nieuwsservers. Een server kan in zijn instellingen een eigen proxy hebben; die gaat voor. TLS blijft end-to-end: het servercertificaat wordt gecontroleerd tegen de naam van de nieuwsserver",
  "settings.networkPane.news.footerNote":
    "Servers verbinden direct opnieuw via de proxy",
  "settings.networkPane.news.hint":
    "socks5://, met gebruiker:wachtwoord@ als er om inloggen wordt gevraagd. Het wachtwoord is hier gemaskeerd; dat verbergt het voor het oog, maar is geen versleuteling. Laat leeg voor geen",
  "settings.networkPane.news.removed": "Nieuwsserverproxy verwijderd",
  "settings.networkPane.news.save": "Nieuwsserverproxy opslaan",
  "settings.networkPane.news.saved": "Nieuwsserverproxy opgeslagen",
  "settings.networkPane.news.title": "Nieuwsserverproxy",
  "settings.networkPane.proxyAddress": "Proxyadres",
  "settings.networkPane.publicUrl": "Openbare URL",
  "settings.networkPane.publicUrl.hint":
    "Het adres waarop mensen Gonzo bereiken. Passkeys hebben dit nodig achter een reverse proxy. Geldt na een herstart",
  "settings.networkPane.publicUrl.locked":
    "Ingesteld met GONZO_PUBLIC_URL of het configuratiebestand; pas hem daar aan",
  "settings.networkPane.restartBody":
    "De vertrouwde proxy's en de openbare URL worden gelezen als Gonzo start. De opgeslagen waarden wijken af van die in gebruik zijn.",
  "settings.verifyTls.title": "Certificaatcontrole",
  "settings.verifyTls.description":
    "Elke aanroep controleert het certificaat van de server. Zet dit alleen uit voor een doel met een zelfondertekend certificaat dat je vertrouwt; de aanroep blijft versleuteld, maar elk certificaat wordt geaccepteerd.",
  "settings.verifyTls.class.indexers": "Indexers",
  "settings.verifyTls.class.webhooks": "Webhooks",
  "settings.verifyTls.class.remote": "Externe bronnen",
  "settings.verifyTls.hint.indexers":
    "Zoekopdrachten en downloads bij je indexers en Prowlarr. Alleen het eigen adres van de indexer wordt geraakt.",
  "settings.verifyTls.hint.webhooks":
    "Aanroepen van je meldingswebhooks. Alleen het eigen adres van de webhook wordt geraakt.",
  "settings.verifyTls.hint.remote":
    "Externe bronnen via FTPS, WebDAV en S3. Een vastgezet certificaat op een bron moet nog steeds kloppen.",
  "settings.verifyTls.confirm": "Ik begrijp het risico",
  "settings.verifyTls.confirm.hint":
    "Aanroepen voor {classes} accepteren elk certificaat, dus iemand onderweg kan ze lezen of wijzigen en de sleutels erin zien.",
  "settings.verifyTls.save": "Certificaatcontrole opslaan",
  "settings.verifyTls.saved": "Certificaatcontrole opgeslagen",
  "settings.verifyTls.footerNote":
    "Debrid-diensten, de updatecontrole, plug-ininstallaties en back-updoelen controleren altijd. Elke wijziging staat in het activiteitenlogboek.",
  "settings.verifyTls.warning.title": "De certificaatcontrole staat uit",
  "settings.verifyTls.warning.body":
    "Certificaten worden niet gecontroleerd voor {classes}. {count, plural, one {Deze aanroep accepteert} other {Deze aanroepen accepteren}} elk certificaat tot je de controle weer aanzet.",
  "settings.networkPane.restartTitle":
    "Start Gonzo opnieuw om deze instellingen toe te passen",
  "settings.networkPane.reverse.description":
    "Wat Gonzo aanneemt over de proxy ervoor",
  "settings.networkPane.reverse.footerNote":
    "Geldt nadat Gonzo opnieuw is gestart",
  "settings.networkPane.reverse.save": "Reverse-proxyinstellingen opslaan",
  "settings.networkPane.reverse.saved": "Reverse-proxyinstellingen opgeslagen",
  "settings.networkPane.reverse.title": "Reverse proxy",
  "settings.networkPane.trusted": "Vertrouwde proxy's",
  "settings.networkPane.trusted.hint":
    "Adressen of CIDR-bereiken, één per regel, waarvan X-Forwarded-For en X-Forwarded-Proto worden geloofd. Geldt na een herstart",
  "settings.networkPane.trusted.locked":
    "Ingesteld met GONZO_TRUSTED_PROXIES of het configuratiebestand; pas ze daar aan",
  "settings.networkPane.web.description":
    "Een proxy voor het ophalen van links, webhooks en de updatecontrole. Usenetservers lopen er niet doorheen, zie de nieuwsserverproxy hieronder",
  "settings.networkPane.web.footerNote": "Geldt direct",
  "settings.networkPane.web.hint":
    "http://, https:// of socks5://, met gebruiker:wachtwoord@ als er om inloggen wordt gevraagd. Laat leeg voor geen",
  "settings.networkPane.web.removed": "Proxy voor webverzoeken verwijderd",
  "settings.networkPane.web.save": "Proxy voor webverzoeken opslaan",
  "settings.networkPane.web.saved": "Proxy voor webverzoeken opgeslagen",
  "settings.networkPane.web.title": "Proxy voor webverzoeken",
  "settings.networkPane.what": "de netwerkinstellingen",
  "settings.notifLog.event.backupUploadFailed": "Uploaden van back-up mislukt",
  "settings.notifLog.event.diskLow": "Weinig schijfruimte",
  "settings.notifLog.event.jobAdded": "Taak toegevoegd",
  "settings.notifLog.event.jobCompleted": "Taak voltooid",
  "settings.notifLog.event.jobFailed": "Taak mislukt",
  "settings.notifLog.event.jobNotImported": "Uitvoer niet geïmporteerd",
  "settings.notifLog.event.jobHeld": "Taak vastgehouden",
  "settings.notifLog.event.queueFinished": "Wachtrij afgerond",
  "settings.notifLog.event.queuePaused": "Wachtrij gepauzeerd",
  "settings.notifLog.event.queueResumed": "Wachtrij hervat",
  "settings.notifLog.event.quotaLow": "Serverquotum",
  "settings.notifLog.event.serverDown": "Server onbereikbaar",
  "settings.notifLog.event.test": "Test",
  "settings.notifLog.event.updateAvailable": "Update beschikbaar",
  "settings.notifLog.method.email": "E-mail",
  "settings.notifLog.method.push": "Webpush",
  "settings.notifLog.result.failed": "Mislukt",
  "settings.notifLog.result.ok": "Verzonden",
  "settings.notifLog.result.retrying": "Opnieuw proberen",
  "settings.notifLog.result.skipped": "Overgeslagen",
  "settings.notificationLog.allChannels": "Alle kanalen",
  "settings.notificationLog.allEvents": "Alle gebeurtenissen",
  "settings.notificationLog.allResults": "Alle resultaten",
  "settings.notificationLog.attempt": "poging {n}",
  "settings.notificationLog.channel": "Kanaal",
  "settings.notificationLog.days":
    "{count, plural, one {# dag} other {# dagen}}",
  "settings.notificationLog.description":
    "Elke gebeurtenis die zich voordeed en elke poging om die af te leveren, nieuwste eerst",
  "settings.notificationLog.empty":
    "Er is nog niets gebeurd. Gebeurtenissen verschijnen hier zodra ze zich voordoen.",
  "settings.notificationLog.event": "Gebeurtenis",
  "settings.notificationLog.footerNote":
    "Geheimen en de tokens in webhookadressen worden nooit bewaard. Oude vermeldingen worden na de bewaartermijn verwijderd.",
  "settings.notificationLog.keepFor": "Bewaren gedurende",
  "settings.notificationLog.loadMore": "Meer laden",
  "settings.notificationLog.noChannel":
    "Geen enkel kanaal was op deze gebeurtenis geabonneerd.",
  "settings.notificationLog.noMatch":
    "Geen enkele gebeurtenis voldoet aan deze filters.",
  "settings.notificationLog.queuedAgain":
    "In de wachtrij gezet om opnieuw te versturen.",
  "settings.notificationLog.resend": "Opnieuw versturen",
  "settings.notificationLog.resend.aria": "Opnieuw versturen naar {name}",
  "settings.notificationLog.resend.theDestination": "de bestemming",
  "settings.notificationLog.result": "Resultaat",
  "settings.notificationLog.skipped": "Overgeslagen: {reason}",
  "settings.notificationLog.title": "Meldingslogboek",
  "settings.notificationsSection.accessToken": "Toegangstoken (optioneel)",
  "settings.notificationsSection.addChannel": "Kanaal toevoegen",
  "settings.notificationsSection.appriseUrl": "Apprise-API-URL",
  "settings.notificationsSection.configure": "Configureren",
  "settings.notificationsSection.configure.aria": "{name} configureren",
  "settings.notificationsSection.description":
    "Waar Gonzo je meldt dat iets mislukt, de schijf bijna vol is of servers uitvallen",
  "settings.notificationsSection.documentation": "Documentatie van {type}",
  "settings.notificationsSection.editor.addTitle": "{type}-kanaal toevoegen",
  "settings.notificationsSection.editor.description":
    "Meldingen worden door Gonzo zelf verstuurd. Geheimen worden opgeslagen maar nooit meer getoond.",
  "settings.notificationsSection.editor.editTitle": "{type}-kanaal bewerken",
  "settings.notificationsSection.editor.saveFailed":
    "Het kanaal kon niet worden opgeslagen",
  "settings.notificationsSection.empty":
    "Nog geen kanalen. Voeg er een toe om te horen van mislukkingen, weinig schijfruimte en uitvallende servers.",
  "settings.notificationsSection.enabled.aria": "{name} ingeschakeld",
  "settings.notificationsSection.failed": "Mislukt {time}",
  "settings.notificationsSection.footerNote":
    "Verzending wordt een paar keer opnieuw geprobeerd; een mislukking verschijnt in het activiteitenlogboek.",
  "settings.notificationsSection.from": "Van",
  "settings.notificationsSection.optional": "{label} (optioneel)",
  "settings.notificationsSection.password": "Wachtwoord",
  "settings.notificationsSection.port": "Poort",
  "settings.notificationsSection.security": "Beveiliging",
  "settings.notificationsSection.security.none":
    "Geen (er wordt geen wachtwoord verstuurd)",
  "settings.notificationsSection.sendFor": "Versturen bij",
  "settings.notificationsSection.sent": "Verzonden {time}",
  "settings.notificationsSection.serverUrl": "Server-URL",
  "settings.notificationsSection.signingSecret":
    "Ondertekeningsgeheim (HMAC-SHA256)",
  "settings.notificationsSection.smtpHost": "SMTP-host",
  "settings.notificationsSection.stored":
    "Opgeslagen. Typ een nieuwe waarde om hem te vervangen.",
  "settings.notificationsSection.tag": "Tag (optioneel)",
  "settings.notificationsSection.test.aria": "Een test sturen via {name}",
  "settings.notificationsSection.testSent": "Testmelding verstuurd via {name}.",
  "settings.notificationsSection.title": "Meldingen",
  "settings.notificationsSection.to": "Aan",
  "settings.notificationsSection.to.hint":
    "Scheid meerdere adressen met komma's.",
  "settings.notificationsSection.topic": "Topic",
  "settings.notificationsSection.url": "URL",
  "settings.notificationsSection.urlStored":
    "Opgeslagen. Typ een nieuwe URL om hem te vervangen.",
  "settings.notificationsSection.username": "Gebruikersnaam",
  "settings.postProcessSection.action.download": "Toch downloaden",
  "settings.postProcessSection.action.fail":
    "Vroeg laten mislukken en dat via de API melden",
  "settings.postProcessSection.action.pause": "Pauzeren en het mij vragen",
  "settings.postProcessSection.check": "Nieuwe taken controleren",
  "settings.postProcessSection.check.aria": "Gezondheidscontrole",
  "settings.postProcessSection.check.hint":
    "Neemt een steekproef van {percent} van de artikelen, minimaal {min}, op elke ingeschakelde server",
  "settings.postProcessSection.deobfuscate": "Versluierde bestanden hernoemen",
  "settings.postProcessSection.deobfuscate.hint":
    "Geeft bestanden met hash-achtige namen hun echte naam uit de archiefkoppen, het NZB-onderwerp of het bestandstype, en noemt het grootste mediabestand naar de taak. Elke hernoeming staat in het logboek van de taak",
  "settings.postProcessSection.directUnpack": "Standaard direct uitpakken",
  "settings.postProcessSection.directUnpack.hint":
    "Pak archieven uit terwijl de rest nog wordt gedownload; grote taken zijn eerder klaar, maar het gebruikt meer schijf-I/O",
  "settings.postProcessSection.failEarly": "Grens voor vroeg mislukken",
  "settings.postProcessSection.failEarly.hint":
    "Meld het mislukken meteen via de API",
  "settings.postProcessSection.hardlink":
    "Voltooide bestanden hardlinken tijdens het downloaden",
  "settings.postProcessSection.hardlink.hint":
    "Een bestand dat compleet en gecontroleerd is (geen archief of herstelbestand) wordt gelinkt in de map van de taak bij Voltooid zodra het klaar is. De uiteindelijke uitvoer behoudt de links; als de taak mislukt, worden ze weer verwijderd. Vraagt dat Onvolledig en Voltooid op één bestandssysteem staan.",
  "settings.postProcessSection.hardlink.notPossible":
    "Nu niet mogelijk: {reason}",
  "settings.postProcessSection.health.description":
    "Vraagt elke server of een steekproef van artikelen bestaat voordat er bandbreedte wordt gebruikt",
  "settings.postProcessSection.health.title":
    "Gezondheidscontrole vóór het downloaden",
  "settings.postProcessSection.healthNote":
    "De instellingen voor de gezondheidscontrole staan bij {link}.",
  "settings.postProcessSection.healthNote.link": "Opslag en categorieën",
  "settings.postProcessSection.incomplete": "Als een taak onvolledig lijkt",
  "settings.postProcessSection.incomplete.aria": "Actie bij onvolledig",
  "settings.postProcessSection.incomplete.hint":
    "Onder de herstelbare grens, zelfs met par2",
  "settings.postProcessSection.removeSamples": "Samplebestanden verwijderen",
  "settings.postProcessSection.removeSamples.hint":
    "Verwijdert bestanden met sample of proof in de naam die veel kleiner zijn dan de hoofdvideo, en de mappen die daardoor leeg raken. Bestanden die niet bij de taak horen, blijven altijd ongemoeid",
  "settings.postProcessSection.sampleRateError":
    "Voer een aandeel in van 0,1% tot 100%.",
  "settings.postProcessSection.sampleSize": "Steekproefgrootte",
  "settings.postProcessSection.sampleSize.hint":
    "Aandeel van de artikelen van een taak waarnaar wordt gevraagd",
  "settings.postProcessSection.saveHealth.aria": "Gezondheidscontrole opslaan",
  "settings.postProcessSection.saveUnpacking.aria": "Uitpakken opslaan",
  "settings.postProcessSection.saved":
    "Instellingen voor nabewerking opgeslagen",
  "settings.postProcessSection.skipExt": "Deze extensies met rust laten",
  "settings.postProcessSection.skipExt.aria": "Extensies die met rust blijven",
  "settings.postProcessSection.skipExt.hint":
    "Bestanden met deze extensies worden nooit naar de taaknaam hernoemd, bijvoorbeeld .iso .avi",
  "settings.postProcessSection.threshold.aria": "Grens",
  "settings.postProcessSection.thresholdError": "Voer 0% tot 100% in.",
  "settings.postProcessSection.unpacking.description":
    "Categorieën kunnen dit overschrijven bij Opslag en categorieën",
  "settings.postProcessSection.unpacking.title": "Uitpakken",
  "settings.postProcessSection.what": "de instellingen voor nabewerking",
  "settings.push.blocked":
    "Meldingen zijn voor deze site geblokkeerd. Sta ze toe in de siteinstellingen van de browser en probeer het opnieuw.",
  "settings.push.needsBrowser": "Push heeft een browser nodig.",
  "settings.push.needsHttps":
    "Push heeft HTTPS nodig (of localhost). Open Gonzo via HTTPS om het in te schakelen.",
  "settings.push.unsupported": "Deze browser ondersteunt geen webpush.",
  "push.action.open": "Openen",
  "push.action.remove": "Uit geschiedenis halen",
  "push.action.resume": "Hervatten",
  "push.action.retry": "Opnieuw",
  "push.result.remove":
    "{name} is uit de geschiedenis gehaald. De bestanden blijven staan.",
  "push.result.resume": "Downloads hervat.",
  "push.result.resumeJob": "{name} is hervat.",
  "push.result.retry": "{name} staat weer in de wachtrij.",
  "push.result.unreachable":
    "Gonzo is niet bereikbaar. Open de app om het opnieuw te proberen.",
  "settings.quotaAlerts.alertAt": "Melden bij",
  "settings.quotaAlerts.alertAt.hint":
    "Percentage van het quotum van een server, gescheiden door komma's (1 tot 100, maximaal zes)",
  "settings.quotaAlerts.description":
    "Meld het me als het quotum van een server opraakt",
  "settings.quotaAlerts.enabled": "Melden als een quotum opraakt",
  "settings.quotaAlerts.enabled.aria": "Quotameldingen ingeschakeld",
  "settings.quotaAlerts.enabled.hint":
    "Zet uit om alle quotameldingen te stoppen; de percentages blijven bewaard",
  "settings.quotaAlerts.footerNote":
    "Elke melding wordt één keer per quotaperiode verstuurd. Kanalen kiezen met de gebeurtenis Serverquota of ze het te horen krijgen.",
  "settings.quotaAlerts.off": "Quotameldingen staan uit.",
  "settings.quotaAlerts.on": "Quotameldingen staan aan.",
  "settings.quotaAlerts.percentages.aria": "Meldpercentages",
  "settings.quotaAlerts.percentages.error":
    "Voer hele percentages in van 1 tot 100",
  "settings.quotaAlerts.saved": "Percentages van de quotameldingen opgeslagen.",
  "settings.quotaAlerts.title": "Quotameldingen",
  "settings.resetSection.clearFailed": "De geschiedenis kon niet worden gewist",
  "settings.resetSection.clearHistory": "Geschiedenis wissen",
  "settings.resetSection.clearHistory.hint":
    "Verwijdert elke afgeronde taak uit de geschiedenis; gedownloade bestanden blijven op schijf staan",
  "settings.resetSection.clearHistory.hintCount":
    "Verwijdert {count, plural, one {# rij} other {# rijen}}; bestanden blijven op schijf staan",
  "settings.resetSection.clearModal.all":
    "Elke afgeronde taak wordt uit de geschiedenis verwijderd.",
  "settings.resetSection.clearModal.count":
    "Verwijdert {count, plural, one {# rij} other {# rijen}} uit de geschiedenis.",
  "settings.resetSection.clearModal.files":
    "Bestanden in de map met voltooide downloads blijven onaangeroerd.",
  "settings.resetSection.clearModal.title": "De hele geschiedenis wissen?",
  "settings.resetSection.description": "Dit kan niet ongedaan worden gemaakt",
  "settings.resetSection.forgetModal.body":
    "Hiermee worden de grafieken bij Statistieken leeggemaakt, de tellers van elke server op nul gezet en begint de verbindingstuner helemaal opnieuw met leren. Taken, geschiedenis, quotagebruik en handmatige verbindingslimieten blijven staan. Dit kan niet ongedaan worden gemaakt.",
  "settings.resetSection.forgetModal.title": "De serverstatistieken vergeten?",
  "settings.resetSection.forgetStats": "Serverstatistieken vergeten",
  "settings.resetSection.forgetStats.hint":
    "Zet tellers en wat de tuner geleerd had terug",
  "settings.resetSection.removed":
    "{n} {count, plural, one {rij} other {rijen}} uit de geschiedenis verwijderd",
  "settings.resetSection.removed.body":
    "Bestanden op schijf zijn met rust gelaten.",
  "settings.resetSection.resetStats": "Statistieken wissen",
  "settings.resetSection.statsFailed":
    "De statistieken konden niet worden gewist",
  "settings.resetSection.statsReset": "Serverstatistieken gewist",
  "settings.resetSection.statsReset.body":
    "Samenvattingen, serverteller en wat de tuner geleerd had zijn gewist.",
  "settings.resetSection.title": "Opnieuw instellen",
  "settings.rss.action.accept": "Accepteren",
  "settings.rss.action.accept.hint": "Voeg het item toe als het past, en stop",
  "settings.rss.action.reject": "Afwijzen",
  "settings.rss.action.reject.hint": "Sla het item over als het past, en stop",
  "settings.rss.action.require": "Vereisen",
  "settings.rss.action.require.hint":
    "Sla het item over tenzij het past; als het past, ga door met de volgende regel",
  "settings.rss.decision.accept": "Accepteren · regel {rule}",
  "settings.rss.decision.ignored": "Genegeerd",
  "settings.rss.decision.reject": "Afwijzen",
  "settings.rss.decision.rejectRule": "Afwijzen · regel {rule}",
  "settings.rss.interval.days": "{n} d",
  "settings.rss.interval.hours": "{n} u",
  "settings.rss.interval.minutes": "{n} min",
  "settings.rss.priority.category": "De prioriteit van de categorie",
  "settings.rss.priority.force": "Geforceerd",
  "settings.rss.priority.high": "Hoog",
  "settings.rss.priority.low": "Laag",
  "settings.rss.priority.normal": "Normaal",
  "settings.rss.sets.category": "categorie {value}",
  "settings.rss.sets.paused": "gepauzeerd toegevoegd",
  "settings.rss.sets.priority": "prioriteit {priority}",
  "settings.rss.tests.atLeast": "minstens {size}",
  "settings.rss.tests.atMost": "hooguit {size}",
  "settings.rss.tests.category": "categorie {value}",
  "settings.rss.tests.everyItem": "elk item",
  "settings.rss.tests.maxAge": "jonger dan {hours} u",
  "settings.rss.tests.sizeRange": "{min} tot {max}",
  "settings.rss.tests.title": "titel {value}",
  "settings.rssFeedEditor.addTitle": "Feed toevoegen",
  "settings.rssFeedEditor.added": "Feed toegevoegd",
  "settings.rssFeedEditor.added.body":
    "De feed wordt zo gelezen. Wat er nu in staat wordt als gezien gemarkeerd, dus er wordt niets toegevoegd totdat je regels toevoegt en er een nieuw item verschijnt.",
  "settings.rssFeedEditor.address": "Adres",
  "settings.rssFeedEditor.address.hint":
    "Getoond zonder de sleutel. Laat het staan om het opgeslagen adres te behouden, of plak een nieuw adres",
  "settings.rssFeedEditor.address.hintNew":
    "De sleutel erin wordt als geheim opgeslagen en gemaskeerd getoond",
  "settings.rssFeedEditor.address.hintRevealed":
    "Getoond met de sleutel. Opslaan laat het zoals het is",
  "settings.rssFeedEditor.answers":
    "De feed antwoordt met {count, plural, one {# item} other {# items}}.",
  "settings.rssFeedEditor.backlog":
    "De achterstand meenemen bij de eerste ophaalronde",
  "settings.rssFeedEditor.backlog.hint":
    "Uit: de eerste ophaalronde markeert alleen wat de feed vermeldt als gezien. Aan: de items die erin staan worden aan de regels getoetst alsof ze nieuw zijn, tot 100 per ophaalronde.",
  "settings.rssFeedEditor.torrent": "Torrents aannemen",
  "settings.rssFeedEditor.torrent.hint":
    "Standaard uit. Zet het aan voor een feed met torrents (een Torznab-feed of een feed met magnetlinks of .torrent-bestanden): een item dat een regel accepteert start dan een torrent-download, die zich bij een swarm aansluit. Een feed zonder deze instelling start nooit een torrent.",
  "settings.rssFeedEditor.category": "Categorie",
  "settings.rssFeedEditor.category.hint": "Een regel kan een andere instellen",
  "settings.rssFeedEditor.category.none":
    "Geen, laat de categoriekoppeling beslissen",
  "settings.rssFeedEditor.check": "De feed controleren",
  "settings.rssFeedEditor.checkEvery": "Controleren elke",
  "settings.rssFeedEditor.deleteConfirm": "De feed en zijn regels verwijderen",
  "settings.rssFeedEditor.deleted": "{name} verwijderd",
  "settings.rssFeedEditor.editTitle": "Feed bewerken · {name}",
  "settings.rssFeedEditor.name.placeholder": "Indexer, tv",
  "settings.rssFeedEditor.priority": "Prioriteit",
  "settings.rssFeedEditor.revealFailed": "Het adres kon niet worden getoond",
  "settings.rssFeedEditor.saveFailed": "De feed kon niet worden opgeslagen",
  "settings.rssFeedEditor.saved": "Feed opgeslagen",
  "settings.rssFeedEditor.showKey": "De sleutel tonen",
  "settings.rssHistory.caption": "Items die uit feeds zijn overgenomen",
  "settings.rssHistory.col.feed": "Feed",
  "settings.rssHistory.col.item": "Item",
  "settings.rssHistory.col.rule": "Regel",
  "settings.rssHistory.col.when": "Wanneer",
  "settings.rssHistory.couldNotAdd": "Het kon niet worden toegevoegd",
  "settings.rssHistory.empty": "Er is nog niets uit een feed toegevoegd.",
  "settings.rssHistory.notAdded": "Niet toegevoegd",
  "settings.rssHistory.sub":
    "Elk item dat een feed heeft toegevoegd wordt onthouden, zodat het nooit twee keer wordt toegevoegd, ook niet als de feed het opnieuw vermeldt.",
  "settings.rssHistory.title": "Overgenomen items",
  "settings.rssHistory.what": "de overgenomen items",
  "settings.rssPane.addFeed": "Feed toevoegen",
  "settings.rssPane.added": "{n} toegevoegd",
  "settings.rssPane.changeFailed": "{name} kon niet worden gewijzigd",
  "settings.rssPane.col.actions": "Acties",
  "settings.rssPane.col.every": "Elke",
  "settings.rssPane.col.feed": "Feed",
  "settings.rssPane.col.lastFetch": "Laatst opgehaald",
  "settings.rssPane.col.on": "Aan",
  "settings.rssPane.col.rules": "Regels",
  "settings.rssPane.couldNotBeRead": "kon niet worden gelezen",
  "settings.rssPane.edit.aria": "{name} bewerken",
  "settings.rssPane.empty":
    "Nog geen feeds. Voeg het RSS-adres van een indexer toe en geef het regels voor wat er moet worden overgenomen.",
  "settings.rssPane.enable.aria": "{name} inschakelen",
  "settings.rssPane.fetchAll": "Alles nu ophalen",
  "settings.rssPane.fetchFailed": "{name} kon niet worden opgehaald",
  "settings.rssPane.fetchNow.aria": "{name} nu ophalen",
  "settings.rssPane.fetchStartFailed": "Het ophalen kon niet worden gestart",
  "settings.rssPane.fetchingAll": "Alle feeds worden opgehaald",
  "settings.rssPane.fetchingAll.body":
    "De resultaten verschijnen zo in de lijst.",
  "settings.rssPane.noRules": "Geen",
  "settings.rssPane.notFetched": "Nog niet opgehaald",
  "settings.rssPane.read": "{name} gelezen",
  "settings.rssPane.readResult":
    "{items, plural, one {# item} other {# items}}, {taken} toegevoegd.",
  "settings.rssPane.seeded":
    "{count, plural, one {# item} other {# items}} als gezien gemarkeerd. Alles wat vanaf nu nieuw is, wordt aan de regels getoetst.",
  "settings.rssPane.status.items":
    "{count, plural, one {# item} other {# items}} · {time}",
  "settings.rssPane.statusError": "Fout",
  "settings.rssPane.sub":
    "Gonzo leest elke feed op zijn interval en voegt de items toe die de regels accepteren. Een item dat door geen enkele acceptatieregel wordt genomen, wordt genegeerd, dus een feed zonder regels voegt niets toe. Bij het eerste ophalen van een feed wordt alles wat erin staat als gezien gemarkeerd.",
  "settings.rssPane.title": "RSS-feeds",
  "settings.rssPane.unavailable": "RSS-feeds zijn niet beschikbaar",
  "settings.rssPane.unreadable": "{name} kon niet worden gelezen",
  "settings.rssPane.what": "de RSS-feeds",
  "settings.rssPreview.caption": "Items in de feed",
  "settings.rssPreview.col.age": "Leeftijd",
  "settings.rssPreview.col.decidedBy": "Bepaald door",
  "settings.rssPreview.col.fetchNow": "Een ophaalronde nu",
  "settings.rssPreview.col.item": "Item",
  "settings.rssPreview.col.size": "Grootte",
  "settings.rssPreview.empty":
    "Voer het voorbeeld uit om de items van de feed te zien naast de opgeslagen regels.",
  "settings.rssPreview.ignored": " · Genegeerd: {count}",
  "settings.rssPreview.notAdded": "Niet toegevoegd",
  "settings.rssPreview.remembered.failed": "Kon niet worden toegevoegd",
  "settings.rssPreview.remembered.seen": "Gezien voordat de regels liepen",
  "settings.rssPreview.remembered.taken": "Al toegevoegd",
  "settings.rssPreview.rule": "Regel {n}: {count}",
  "settings.rssPreview.run": "Voorbeeld uitvoeren",
  "settings.rssPreview.runAgain": "Opnieuw uitvoeren",
  "settings.rssPreview.sub":
    "Leest de feed nu en laat zien wat elke regel met elk item zou doen. Er wordt niets toegevoegd.",
  "settings.rssPreview.summary":
    "{total, plural, one {# item} other {# items}}, {would} zouden worden toegevoegd. ",
  "settings.rssPreview.title": "Voorbeeld",
  "settings.rssPreview.wouldAdd": "Zou worden toegevoegd",
  "settings.rssRules.accepted":
    "Wat een geaccepteerd item krijgt, in plaats van de eigen instellingen van de feed. Laat een veld met rust om die te behouden.",
  "settings.rssRules.action": "Actie",
  "settings.rssRules.addPaused": "De taak gepauzeerd toevoegen",
  "settings.rssRules.addRule": "Regel toevoegen",
  "settings.rssRules.addTitle": "Een regel toevoegen aan {name}",
  "settings.rssRules.added": "Regel toegevoegd",
  "settings.rssRules.caption": "Regels van {name}",
  "settings.rssRules.category": "Categorie",
  "settings.rssRules.category.feed": "De categorie van de feed",
  "settings.rssRules.categoryMatches": "Categorie komt overeen met",
  "settings.rssRules.categoryMatches.hint":
    "De eigen categorie van de feed, zoals TV > HD. Zelfde syntaxis",
  "settings.rssRules.col.action": "Actie",
  "settings.rssRules.col.actions": "Acties",
  "settings.rssRules.col.drag": "Slepen",
  "settings.rssRules.col.gets": "Het krijgt",
  "settings.rssRules.col.matches": "Als het item overeenkomt",
  "settings.rssRules.default":
    "Elk item dat door geen enkele acceptatieregel is overgenomen",
  "settings.rssRules.defaultNoRules":
    "Elk item dat door geen enkele acceptatieregel is overgenomen. Deze feed heeft geen regels, dus er wordt niets toegevoegd",
  "settings.rssRules.delete": "Regel {n} verwijderen",
  "settings.rssRules.deleteFailed": "De regel kon niet worden verwijderd",
  "settings.rssRules.deleted": "Regel {n} verwijderd",
  "settings.rssRules.editTitle": "Regel bewerken",
  "settings.rssRules.hoursError": "Voer hele uren in.",
  "settings.rssRules.ignore": "Negeren",
  "settings.rssRules.largest": "Maximale grootte",
  "settings.rssRules.moveDown": "Regel {n} omlaag verplaatsen",
  "settings.rssRules.moveUp": "Regel {n} omhoog verplaatsen",
  "settings.rssRules.name": "Naam (optioneel)",
  "settings.rssRules.name.placeholder": "1080p-afleveringen",
  "settings.rssRules.oldest": "Oudste, in uren",
  "settings.rssRules.oldest.hint":
    "Een item zonder datum in de feed voldoet hier niet aan",
  "settings.rssRules.priority": "Prioriteit",
  "settings.rssRules.priority.feed": "De prioriteit van de feed",
  "settings.rssRules.reorderFailed":
    "De regels konden niet opnieuw worden gerangschikt",
  "settings.rssRules.saveFailed": "De regel kon niet worden opgeslagen",
  "settings.rssRules.saveRule": "Regel opslaan",
  "settings.rssRules.saved": "Regel opgeslagen",
  "settings.rssRules.sizeError": "Voer een grootte in zoals 500 MB of 2 GB.",
  "settings.rssRules.smallest": "Minimale grootte",
  "settings.rssRules.smallest.hint":
    "Een item zonder grootte in de feed voldoet niet aan een groottetest",
  "settings.rssRules.sub":
    "Regels lopen van boven naar beneden. De eerste acceptatie- of afwijsregel die past, beslist. Een vereisregel slaat het item over tenzij het past, en gaat anders door met de volgende regel. Een item dat door geen enkele acceptatieregel wordt genomen, wordt genegeerd. Sleep om te herschikken.",
  "settings.rssRules.syntax":
    "Een jokertekenpatroon (* is willekeurige tekst, ? is één teken) waarmee de hele waarde moet overeenkomen, of re: gevolgd door een reguliere expressie die met een deel mag overeenkomen. Hoofdletters maken niet uit",
  "settings.rssRules.title": "Regels · {name}",
  "settings.rssRules.titleMatches": "Titel komt overeen met",
  "settings.rssRules.what": "de regels",
  "settings.settings.backUpNow": "Nu een back-up maken",
  "settings.settings.backupFailed": "De back-up is mislukt",
  "settings.settings.backupMade": "Back-up gemaakt",
  "settings.settings.backupMade.body":
    "{name} staat in de lijst onder Back-up en import.",
  "settings.settings.eyebrow": "Configuratie",
  "settings.settings.importIni": "sabnzbd.ini importeren",
  "settings.settings.notBuilt": "Dit onderdeel is nog niet gebouwd.",
  "settings.settings.sub":
    "Wijzigingen gelden zodra je ze opslaat; elk onderdeel laat zien waar het invloed op heeft",
  "settings.settings.title": "Instellingen",
  "settings.notifLog.event.debridPremium": "Debrid-premium loopt af",
  "settings.notifLog.event.seedingGoal": "Seeddoel bereikt",
  "settings.notifLog.event.killSwitch": "Torrent-killswitch",
  "settings.notifLog.event.sourceDown": "Bron uitgevallen of hersteld",
} satisfies Record<keyof typeof settingsB, string>;
