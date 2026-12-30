import type { settingsB } from "../en/settingsB.ts";

// Swedish. Typed against the English keys: a key missing here fails tsc.
export const svSettingsB = {
  "settings.import.neverMigrated": "Migreras aldrig, av princip",
  "settings.import.queueAndHistory": "Kö och historik",
  "settings.import.summaryMore": "{list}, {count} till",
  "settings.importPage.backupMade":
    "En säkerhetskopia med namnet {name} gjordes först. ",
  "settings.importPage.cancel": "Avbryt importen",
  "settings.importPage.changeHost":
    "Ändra värden i apparna som använder API:et till den här så att de använder Gonzo.",
  "settings.importPage.check.connected": "Ansluten.",
  "settings.importPage.check.failed": "Misslyckades.",
  "settings.importPage.check.ok": "Ok.",
  "settings.importPage.check.problem": "Problem.",
  "settings.importPage.check.skipped": "Hoppades över.",
  "settings.importPage.checks.folders": "Mappkontroller",
  "settings.importPage.checks.servers": "Kontroller av serveranslutningar",
  "settings.importPage.chooseFile": "Välj först din sabnzbd.ini-fil.",
  "settings.importPage.col.item": "Post",
  "settings.importPage.col.outcome": "Utfall",
  "settings.importPage.eyebrow": "Konfiguration",
  "settings.importPage.finished": "Importen är klar.",
  "settings.importPage.imported": "Vad som importerades",
  "settings.importPage.kind.apiKey": "API-nyckel",
  "settings.importPage.kind.category": "Kategori",
  "settings.importPage.kind.folder": "Mapp",
  "settings.importPage.kind.rssFeed": "RSS-flöde",
  "settings.importPage.kind.server": "Server",
  "settings.importPage.kind.speedLimit": "Hastighetsgräns",
  "settings.importPage.last.noRollback":
    "Den kan inte längre ångras eftersom inställningar ändrats efteråt.",
  "settings.importPage.last.sub": "Tillämpades {when}.",
  "settings.importPage.last.title": "Senaste import",
  "settings.importPage.preview": "Förhandsgranska import",
  "settings.importPage.progress": "Förlopp",
  "settings.importPage.reading": "Läser…",
  "settings.importPage.rollback": "Ångra den här importen",
  "settings.importPage.rollbackFailed": "Det gick inte att ångra: {error}",
  "settings.importPage.step.apply": "Tillämpa",
  "settings.importPage.step.mapPaths": "Mappa sökvägar",
  "settings.importPage.step.review": "Granska",
  "settings.importPage.step.upload": "Ladda upp sabnzbd.ini",
  "settings.importPage.sub":
    "Inget sparas förrän du tillämpar. En kopia av dina nuvarande inställningar sparas för att kunna ångra.",
  "settings.importPage.title": "Importera från SABnzbd",
  "settings.importPage.unavailable.body":
    "SABnzbd-import är inte tillgänglig på den här servern.",
  "settings.importPage.unavailable.title": "Import är inte tillgänglig",
  "settings.importPage.undo":
    "Ångra när som helst från Inställningar › Säkerhetskopia och import.",
  "settings.importPage.upload.aria": "Ladda upp sabnzbd.ini",
  "settings.importPage.upload.label": "SABnzbd-konfigurationsfil (sabnzbd.ini)",
  "settings.importPage.upload.sub":
    "För över servrar, kategorier, API-nycklar, RSS-flöden med sina filter, sorterare, mappar och hastighetsgränsen från en sabnzbd.ini-fil. Din kö och historik importeras inte och inga skript körs.",
  "settings.importPage.upload.title": "Ladda upp din konfiguration",
  "settings.importPage.wrong": "Något gick fel",
  "settings.importReview.all.caption":
    "Varje SABnzbd-inställning och vad som händer med den",
  "settings.importReview.all.summary": "Alla inställningar i filen ({count})",
  "settings.importReview.apply":
    "Tillämpa {count, plural, one {# inställning} other {# inställningar}}",
  "settings.importReview.categories.aria": "Kategorier i filen",
  "settings.importReview.categories.title": "Kategorier",
  "settings.importReview.category.changes": "Ändrar {list}",
  "settings.importReview.category.changes.fallback": "kategorin",
  "settings.importReview.category.completeFolder": "(mapp för färdiga)",
  "settings.importReview.category.import.aria": "Importera kategorin {name}",
  "settings.importReview.col.action": "Åtgärd",
  "settings.importReview.col.category": "Kategori",
  "settings.importReview.col.check": "Kontroll",
  "settings.importReview.col.connections": "Anslutningar",
  "settings.importReview.col.detail": "Detalj",
  "settings.importReview.col.feed": "Flöde",
  "settings.importReview.col.folder": "Mapp",
  "settings.importReview.col.import": "Importera",
  "settings.importReview.col.key": "Nyckel",
  "settings.importReview.col.mapsTo": "Mappas till",
  "settings.importReview.col.result": "Resultat",
  "settings.importReview.col.rules": "Regler",
  "settings.importReview.col.sabPath": "SABnzbd-sökväg",
  "settings.importReview.col.scope": "Omfång",
  "settings.importReview.col.server": "Server",
  "settings.importReview.col.setting": "Inställning",
  "settings.importReview.col.status": "Status",
  "settings.importReview.conflicts.title": "Titta på de här innan du tillämpar",
  "settings.importReview.count.category":
    "{count, plural, one {# kategori} other {# kategorier}}",
  "settings.importReview.count.duplicateServer":
    "{count, plural, one {# dubblettserver} other {# dubblettservrar}}",
  "settings.importReview.count.feed":
    "{count, plural, one {# RSS-flöde} other {# RSS-flöden}}",
  "settings.importReview.count.key":
    "{count, plural, one {# nyckel} other {# nycklar}}",
  "settings.importReview.count.path":
    "{count, plural, one {# sökväg} other {# sökvägar}}",
  "settings.importReview.count.pathToMap":
    "{count, plural, one {# sökväg att mappa} other {# sökvägar att mappa}}",
  "settings.importReview.count.server":
    "{count, plural, one {# server} other {# servrar}}",
  "settings.importReview.dup.addSecond": "Lägg till som en andra post",
  "settings.importReview.dup.replace": "Ersätt nuvarande",
  "settings.importReview.dup.skip": "Hoppa över, behåll nuvarande",
  "settings.importReview.endNote":
    "En säkerhetskopia av dina nuvarande inställningar görs först och listas under Inställningar › Säkerhetskopia och import. Ångra därifrån när som helst.",
  "settings.importReview.failed": "Importen misslyckades",
  "settings.importReview.feed.alreadyHere": "Finns redan som {name}",
  "settings.importReview.feed.alreadyHere.fallback": "ett flöde",
  "settings.importReview.feed.import.aria": "Importera flödet {name}",
  "settings.importReview.feed.new": "Ny",
  "settings.importReview.feed.newOff": "Ny, avstängd",
  "settings.importReview.feed.notImported": "Inte importerad, {reason}",
  "settings.importReview.feeds.aria": "RSS-flöden i filen",
  "settings.importReview.feeds.sub":
    "Adresserna är dolda här eftersom de innehåller din indexeringsnyckel. Flöden behåller sitt på- eller avläge, och det de listar nu markeras som sett, så inget laddas ned när de körs första gången.",
  "settings.importReview.feeds.title": "RSS-flöden",
  "settings.importReview.importing": "Importerar…",
  "settings.importReview.item.changed": "ändrad",
  "settings.importReview.item.supported": "stöds",
  "settings.importReview.key.import.aria": "Importera nyckeln {scope}",
  "settings.importReview.key.replaces": "Ersätter nuvarande nyckel",
  "settings.importReview.key.same": "Samma som nuvarande",
  "settings.importReview.keys.aria": "API-nycklar i filen",
  "settings.importReview.keys.sub":
    "Behålls så att appar som använder API:et fortsätter fungera när du ändrar deras värd",
  "settings.importReview.keys.title": "API-nycklar",
  "settings.importReview.notImported.row": "{label} ({count})",
  "settings.importReview.notImported.sub":
    "De här SABnzbd-inställningarna saknar motsvarighet i Gonzo eller ligger utanför omfånget",
  "settings.importReview.notImported.title": "Inte importerade",
  "settings.importReview.note.noTls": "ingen TLS",
  "settings.importReview.note.priority": "prioritet {n}",
  "settings.importReview.note.role": "rollen {role}",
  "settings.importReview.note.tls": "TLS",
  "settings.importReview.note.user": "användare {name}",
  "settings.importReview.nothingSelected": "Inget valt",
  "settings.importReview.path.free": " · {size} ledigt",
  "settings.importReview.path.mapsTo.aria": "Mappas till för {path}",
  "settings.importReview.path.notMapped": "Inte mappad",
  "settings.importReview.path.placeholder": "Välj en mapp",
  "settings.importReview.paths.aria": "Mappar att mappa",
  "settings.importReview.paths.sub":
    "SABnzbds mappar kommer från en annan maskin eller container. Mappa var och en till en mapp som Gonzo kan skriva till.",
  "settings.importReview.paths.title": "Sökvägar",
  "settings.importReview.scope.main": "Full åtkomst",
  "settings.importReview.scope.nzb": "Endast tillägg",
  "settings.importReview.server.addAs": "Lägg till som {name}",
  "settings.importReview.server.addFallback":
    "Lägg till som reserv, prioritet {n}",
  "settings.importReview.server.cannotBeImported": "kan inte importeras",
  "settings.importReview.server.cannotImport": "Kan inte importeras",
  "settings.importReview.server.changes": "Ändrar {list}",
  "settings.importReview.server.duplicate.aria": "Dubblettåtgärd för {name}",
  "settings.importReview.server.import.aria": "Importera servern {name}",
  "settings.importReview.server.matches": "Matchar {name}",
  "settings.importReview.server.matches.fallback": "en server",
  "settings.importReview.server.new": "Ny",
  "settings.importReview.servers.aria": "Servrar i filen",
  "settings.importReview.servers.sub":
    "Lösenord förblir maskerade; de importeras som de är",
  "settings.importReview.servers.title": "Servrar",
  "settings.importReview.speed.apply": "Tillämpa hastighetsgränsen",
  "settings.importReview.speed.noLimit": "ingen gräns",
  "settings.importReview.speed.none": "ingen",
  "settings.importReview.speed.sub": "SABnzbd-gränsen {raw} blir {limit}",
  "settings.importReview.speed.subCurrent":
    "SABnzbd-gränsen {raw} blir {limit} (nu {current})",
  "settings.importReview.speed.title": "Hastighetsgräns",
  "settings.importReview.stat.allSupported": "Allt stöds",
  "settings.importReview.stat.needsDecision": "Kräver ett beslut",
  "settings.importReview.stat.notSupported": "Stöds inte",
  "settings.importReview.stat.nothingWaits": "Inget väntar på dig",
  "settings.importReview.stat.settings": "inställningar",
  "settings.importReview.stat.willImport": "Importeras",
  "settings.importReview.stillSab.body":
    "Att importera API-nycklarna flyttar dem inte. Efter att du tillämpat, ändra värden i varje app till den här, eller stoppa SABnzbd och ge Gonzo dess port.",
  "settings.importReview.stillSab.title":
    "Appar som använder API:et pekar fortfarande på SABnzbd",
  "settings.integrationsPane.addFolder": "Lägg till en extra mapp",
  "settings.integrationsPane.addMapping": "Lägg till en sökvägsmappning till",
  "settings.integrationsPane.anotherPath": "En annan sökväg",
  "settings.integrationsPane.anotherPath.hint":
    "Den längsta matchande Gonzo-sökvägen vinner",
  "settings.integrationsPane.clientsSeen": "Sedda klienter",
  "settings.integrationsPane.clientsSeen.hint":
    "Verktyg som anropade API:et de senaste {hours} h",
  "settings.integrationsPane.description":
    "Andra verktyg når Gonzo via dess API på {where}, med nyckeln nedan.",
  "settings.integrationsPane.extraFolder": "Extra mapp",
  "settings.integrationsPane.extraFolder.n": "Extra mapp {n}",
  "settings.integrationsPane.extraFolders":
    "Extra mappar som API:et får lägga till filer från",
  "settings.integrationsPane.extraFolders.hint":
    "Utöver bevakade mappar samt mapparna för ofullständiga och färdiga; för verktyg som lägger till NZB-filer via sökväg",
  "settings.integrationsPane.gonzoPath.n": "Gonzo-sökväg {n}",
  "settings.integrationsPane.host": "värd {host}, port {port}",
  "settings.integrationsPane.keysFailed":
    "Det gick inte att läsa in API-nycklarna",
  "settings.integrationsPane.lastSeen": "Senast sedd: {list}",
  "settings.integrationsPane.noClient": "Ingen klient sedd ännu",
  "settings.integrationsPane.noneYet": "Inga ännu",
  "settings.integrationsPane.pathSeen": "Sökväg sedd av verktyget",
  "settings.integrationsPane.pathSeen.hint":
    "När verktygets container monterar nedladdningar någon annanstans",
  "settings.integrationsPane.pathSeen.n": "Sökväg sedd av verktyget {n}",
  "settings.integrationsPane.removeFolder": "Ta bort extra mapp {n}",
  "settings.integrationsPane.removeMapping": "Ta bort sökvägsmappning {n}",
  "settings.integrationsPane.report": "Rapportera misslyckanden",
  "settings.integrationsPane.report.hint":
    "Misslyckade jobb rapporteras som misslyckade via API:et, så att verktyget som lade till dem kan välja en annan utgåva",
  "settings.integrationsPane.save.aria": "Spara inställningar för API-åtkomst",
  "settings.integrationsPane.saved": "Inställningar för API-åtkomst sparade",
  "settings.integrationsPane.settingsFailed":
    "Det gick inte att läsa in de här inställningarna",
  "settings.integrationsPane.title": "API-åtkomst",
  "settings.kioskDialogs.copyFailed": "Det gick inte att kopiera",
  "settings.kioskDialogs.copyFailed.body":
    "Markera länken och kopiera den för hand.",
  "settings.kioskDialogs.copyLink": "Kopiera länk",
  "settings.kioskDialogs.link.description":
    "Kopiera den nu. Den visas bara en gång; Gonzo sparar bara en hash och kan inte visa den igen.",
  "settings.kioskDialogs.link.hint":
    "Öppna den en gång på skärmen. Den loggar in som tittare och tar sedan bort token från adressen.",
  "settings.kioskDialogs.link.hintRotated":
    "Den gamla länken slutade fungera och kiosken loggades ut. Öppna den här på skärmen.",
  "settings.kioskDialogs.link.label": "Inloggningslänk",
  "settings.kioskDialogs.link.title": "Inloggningslänk för {username}",
  "settings.kioskDialogs.linkCopied": "Länken kopierad",
  "settings.kioskDialogs.newLink.title": "Ny inloggningslänk för {username}",
  "settings.kioskDialogs.revoke.action": "Återkalla token",
  "settings.kioskDialogs.revoke.body":
    "{username} loggas ut direkt och kan inte logga in förrän du roterar token för att få en ny länk.",
  "settings.kioskDialogs.revoke.title": "Återkalla token för {username}?",
  "settings.kioskDialogs.revoked": "Token för {username} återkallades",
  "settings.kioskDialogs.rotate.action": "Rotera token",
  "settings.kioskDialogs.rotate.body":
    "Den nuvarande länken slutar fungera och {username} loggas ut direkt. Du får en ny länk att öppna på skärmen.",
  "settings.kioskDialogs.rotate.title": "Rotera token för {username}?",
  "settings.mcp.access": "Åtkomst",
  "settings.mcp.access.hint":
    "Skicka en nyckel med MCP-omfånget (API-nycklar per app) eller en personlig token (Personliga API-token) som Bearer-header. Inget annat accepteras, inte ens i adressen.",
  "settings.mcp.address": "Adress",
  "settings.mcp.address.hint":
    "Ge den här adressen till assistentens MCP-klient",
  "settings.mcp.claudeCode": "Claude Code: lägg till den från en terminal",
  "settings.mcp.claudeConfig": "Claude Code: mcpServers-post (.mcp.json)",
  "settings.mcp.description":
    "Låter en AI-assistent läsa kön, historiken och varför ett jobb väntar eller misslyckades. Den läser bara: inget här kan ändra kön, och hemligheter tas bort från varje svar.",
  "settings.mcp.desktop":
    "Claude Desktops konfigurationsfil startar lokala program och har inget fält för en header, så anslut det via ett program som vidarebefordrar till den här adressen. Ersätt YOUR_KEY_OR_TOKEN med nyckeln eller token.",
  "settings.mcp.enable": "Aktivera MCP-servern",
  "settings.mcp.enable.hint":
    "Av som standard. Medan den är av svarar adressen 404.",
  "settings.mcp.generic": "Valfri klient: adress och header",
  "settings.mcp.loadFailed":
    "Det gick inte att läsa in inställningarna för MCP-servern",
  "settings.mcp.off": "MCP-servern är av",
  "settings.mcp.on": "MCP-servern är på",
  "settings.mcp.saveFailed":
    "Det gick inte att spara inställningarna för MCP-servern",
  "settings.mcp.title": "MCP-server",
  "settings.mcp.tools": "Verktyg: {tools}",
  "settings.qbit.address": "Adress",
  "settings.qbit.address.hint":
    "Lägg till Gonzo som qBittorrent-nedladdningsklient i appen med dessa värden",
  "settings.qbit.credentials": "Inloggning",
  "settings.qbit.enable": "Aktivera det qBittorrent-kompatibla API:et",
  "settings.qbit.enable.hint":
    "På som standard. När det är av svarar API:et 404.",
  "settings.qbit.host": "Värd",
  "settings.qbit.keys":
    "Användarnamn: valfritt. Lösenord: en API-nyckel (huvudnyckel eller nyckel per app; dess behörighet begränsar vad appen får göra).",
  "settings.qbit.loadFailed":
    "Det gick inte att läsa in inställningarna för qBittorrent-API:et",
  "settings.qbit.off": "Det qBittorrent-kompatibla API:et är av",
  "settings.qbit.on": "Det qBittorrent-kompatibla API:et är på",
  "settings.qbit.port": "Port",
  "settings.qbit.saveFailed":
    "Det gick inte att spara inställningarna för qBittorrent-API:et",
  "settings.qbit.urlBase": "URL-bas",
  "settings.qbit.urlBase.empty": "(tom)",
  "settings.metricsSection.description":
    "Prometheus-format på /metrics för Grafana eller valfri insamlare",
  "settings.metricsSection.expose": "Exponera /metrics",
  "settings.metricsSection.expose.hint":
    "Kräver metrics-nyckeln, eller ingen från det betrodda nätverket",
  "settings.metricsSection.getDashboard": "Hämta instrumentpanelens JSON",
  "settings.metricsSection.grafana": "Grafana-instrumentpanel",
  "settings.metricsSection.grafana.aria": "Grafana-adress",
  "settings.metricsSection.grafana.hint": "Länk som visas i Diagnostik",
  "settings.metricsSection.grafanaCleared": "Grafana-adressen rensad",
  "settings.metricsSection.grafanaSaved": "Grafana-adressen sparad",
  "settings.metricsSection.loadFailed":
    "Det gick inte att läsa in måttinställningarna",
  "settings.metricsSection.off": "/metrics är av",
  "settings.metricsSection.on": "/metrics är på",
  "settings.metricsSection.saveFailed":
    "Det gick inte att spara måttinställningarna",
  "settings.metricsSection.title": "Mätvärden",
  "settings.metricsSection.trusted": "Betrott nätverk",
  "settings.metricsSection.trusted.aria":
    "Betrott nätverk behöver ingen nyckel",
  "settings.metricsSection.trusted.hint":
    "Lokala adresser läser /metrics utan nyckel. Bakom en proxy, lista den först som betrodd proxy",
  "settings.model.noLimit": "Ingen gräns",
  "settings.model.pp.downloadOnly": "Endast nedladdning",
  "settings.model.pp.repairExtract": "Reparera och packa upp",
  "settings.model.pp.repairExtractDelete": "Reparera, packa upp, radera arkiv",
  "settings.model.pp.repairOnly": "Endast reparation",
  "settings.model.ppShort.downloadOnly": "Endast nedladdning",
  "settings.model.ppShort.repairExtract": "Reparera, packa upp",
  "settings.model.ppShort.repairExtractDelete": "Reparera, packa upp, radera",
  "settings.model.ppShort.repairOnly": "Endast reparation",
  "settings.model.priority.force": "Tvinga",
  "settings.model.priority.high": "Hög",
  "settings.model.priority.low": "Låg",
  "settings.model.priority.normal": "Normal",
  "settings.networkPane.listen": "Lyssningsadress",
  "settings.networkPane.listen.hint":
    "Anges med GONZO_LISTEN; en ändring kräver omstart",
  "settings.networkPane.news.description":
    "En SOCKS5-proxy för anslutningar till nyhetsservrar. En server kan ha en egen proxy i sina inställningar, som går före den här. TLS förblir från ände till ände: servercertifikatet kontrolleras mot nyhetsserverns namn",
  "settings.networkPane.news.footerNote":
    "Servrar återansluter genom den direkt",
  "settings.networkPane.news.hint":
    "socks5://, med användare:lösenord@ när den kräver inloggning. Lösenordet maskeras här, vilket döljer det från sikte men inte är kryptering. Lämna tomt för ingen",
  "settings.networkPane.news.removed": "Proxyn för nyhetsservrar togs bort",
  "settings.networkPane.news.save": "Spara proxy för nyhetsservrar",
  "settings.networkPane.news.saved": "Proxyn för nyhetsservrar sparades",
  "settings.networkPane.news.title": "Proxy för nyhetsservrar",
  "settings.networkPane.proxyAddress": "Proxyadress",
  "settings.networkPane.publicUrl": "Publik URL",
  "settings.networkPane.publicUrl.hint":
    "Adressen som folk når Gonzo på. Passkeys behöver den bakom en omvänd proxy. Gäller efter en omstart",
  "settings.networkPane.publicUrl.locked":
    "Anges med GONZO_PUBLIC_URL eller konfigurationsfilen; ändra den där",
  "settings.networkPane.restartBody":
    "De betrodda proxyerna och den publika URL:en läses när Gonzo startar. De sparade värdena skiljer sig från dem som används.",
  "settings.verifyTls.title": "Certifikatkontroll",
  "settings.verifyTls.description":
    "Varje anrop kontrollerar serverns certifikat. Stäng bara av det för ett mål med självsignerat certifikat som du litar på; anropet förblir krypterat men vilket certifikat som helst accepteras.",
  "settings.verifyTls.class.indexers": "Indexerare",
  "settings.verifyTls.class.webhooks": "Webhooks",
  "settings.verifyTls.class.remote": "Fjärrkällor",
  "settings.verifyTls.hint.indexers":
    "Sökningar och nedladdningar från dina indexerare och Prowlarr. Bara indexerarens egen adress påverkas.",
  "settings.verifyTls.hint.webhooks":
    "Anrop till dina webhooks för aviseringar. Bara webhookens egen adress påverkas.",
  "settings.verifyTls.hint.remote":
    "Fjärrkällor via FTPS, WebDAV och S3. Ett certifikat som är fastnålat på en källa måste fortfarande stämma.",
  "settings.verifyTls.confirm": "Jag förstår risken",
  "settings.verifyTls.confirm.hint":
    "Anrop för {classes} accepterar vilket certifikat som helst, så någon på vägen kan läsa eller ändra dem och se nycklarna de bär.",
  "settings.verifyTls.save": "Spara certifikatkontroll",
  "settings.verifyTls.saved": "Certifikatkontrollen sparad",
  "settings.verifyTls.footerNote":
    "Debrid-tjänster, uppdateringskontrollen, plugininstallationer och säkerhetskopieringsmål kontrollerar alltid. Varje ändring loggas i aktivitetsloggen.",
  "settings.verifyTls.warning.title": "Certifikatkontrollen är avstängd",
  "settings.verifyTls.warning.body":
    "Certifikat kontrolleras inte för {classes}. {count, plural, one {Det anropet accepterar} other {Dessa anrop accepterar}} vilket certifikat som helst tills du slår på kontrollen igen.",
  "settings.networkPane.restartTitle":
    "Starta om Gonzo för att tillämpa de här inställningarna",
  "settings.networkPane.reverse.description":
    "Vad Gonzo tror om proxyn framför det",
  "settings.networkPane.reverse.footerNote":
    "Gäller efter att Gonzo startat om",
  "settings.networkPane.reverse.save": "Spara inställningar för omvänd proxy",
  "settings.networkPane.reverse.saved":
    "Inställningar för omvänd proxy sparade",
  "settings.networkPane.reverse.title": "Omvänd proxy",
  "settings.networkPane.trusted": "Betrodda proxyer",
  "settings.networkPane.trusted.hint":
    "Adresser eller CIDR-intervall, en per rad, vars X-Forwarded-For och X-Forwarded-Proto tros. Gäller efter en omstart",
  "settings.networkPane.trusted.locked":
    "Anges med GONZO_TRUSTED_PROXIES eller konfigurationsfilen; ändra dem där",
  "settings.networkPane.web.description":
    "En proxy för hämtning av länkar, webhooks och uppdateringskontrollen. Usenet-servrar nås inte genom den, se proxyn för nyhetsservrar nedan",
  "settings.networkPane.web.footerNote": "Gäller direkt",
  "settings.networkPane.web.hint":
    "http://, https:// eller socks5://, med användare:lösenord@ när den kräver inloggning. Lämna tomt för ingen",
  "settings.networkPane.web.removed": "Proxyn för webbförfrågningar togs bort",
  "settings.networkPane.web.save": "Spara proxy för webbförfrågningar",
  "settings.networkPane.web.saved": "Proxyn för webbförfrågningar sparades",
  "settings.networkPane.web.title": "Proxy för webbförfrågningar",
  "settings.networkPane.what": "nätverksinställningarna",
  "settings.notifLog.event.backupUploadFailed":
    "Uppladdning av säkerhetskopia misslyckades",
  "settings.notifLog.event.diskLow": "Lite diskutrymme",
  "settings.notifLog.event.jobAdded": "Jobb tillagt",
  "settings.notifLog.event.jobCompleted": "Jobb klart",
  "settings.notifLog.event.jobFailed": "Jobb misslyckades",
  "settings.notifLog.event.jobNotImported": "Resultatet importerades inte",
  "settings.notifLog.event.jobHeld": "Jobb står på vänt",
  "settings.notifLog.event.queueFinished": "Kön är klar",
  "settings.notifLog.event.queuePaused": "Kön pausad",
  "settings.notifLog.event.queueResumed": "Kön återupptagen",
  "settings.notifLog.event.quotaLow": "Serverkvot",
  "settings.notifLog.event.serverDown": "Server nere",
  "settings.notifLog.event.test": "Test",
  "settings.notifLog.event.updateAvailable": "Uppdatering tillgänglig",
  "settings.notifLog.method.email": "E-post",
  "settings.notifLog.method.push": "Webbpush",
  "settings.notifLog.result.failed": "Misslyckades",
  "settings.notifLog.result.ok": "Skickad",
  "settings.notifLog.result.retrying": "Försöker igen",
  "settings.notifLog.result.skipped": "Hoppades över",
  "settings.notificationLog.allChannels": "Alla kanaler",
  "settings.notificationLog.allEvents": "Alla händelser",
  "settings.notificationLog.allResults": "Alla resultat",
  "settings.notificationLog.attempt": "försök {n}",
  "settings.notificationLog.channel": "Kanal",
  "settings.notificationLog.days":
    "{count, plural, one {# dag} other {# dagar}}",
  "settings.notificationLog.description":
    "Varje händelse som utlöstes, och varje försök att leverera den, nyast först",
  "settings.notificationLog.empty":
    "Inget har utlösts ännu. Händelser visas här när de inträffar.",
  "settings.notificationLog.event": "Händelse",
  "settings.notificationLog.footerNote":
    "Hemligheter och token i webhook-adresser sparas aldrig. Gamla poster tas bort efter lagringstiden.",
  "settings.notificationLog.keepFor": "Spara i",
  "settings.notificationLog.loadMore": "Visa fler",
  "settings.notificationLog.noChannel":
    "Ingen kanal prenumererade på den här händelsen.",
  "settings.notificationLog.noMatch": "Ingen händelse matchar de här filtren.",
  "settings.notificationLog.queuedAgain": "Köad för att skickas igen.",
  "settings.notificationLog.resend": "Skicka igen",
  "settings.notificationLog.resend.aria": "Skicka igen till {name}",
  "settings.notificationLog.resend.theDestination": "målet",
  "settings.notificationLog.result": "Resultat",
  "settings.notificationLog.skipped": "Hoppades över: {reason}",
  "settings.notificationLog.title": "Aviseringslogg",
  "settings.notificationsSection.accessToken": "Åtkomsttoken (valfritt)",
  "settings.notificationsSection.addChannel": "Lägg till kanal",
  "settings.notificationsSection.appriseUrl": "Apprise API-URL",
  "settings.notificationsSection.configure": "Konfigurera",
  "settings.notificationsSection.configure.aria": "Konfigurera {name}",
  "settings.notificationsSection.description":
    "Dit Gonzo meddelar dig om fel, lite diskutrymme och servrar som går ner",
  "settings.notificationsSection.documentation": "Dokumentation för {type}",
  "settings.notificationsSection.editor.addTitle": "Lägg till kanalen {type}",
  "settings.notificationsSection.editor.description":
    "Aviseringar skickas från Gonzo självt. Hemligheter sparas men visas aldrig igen.",
  "settings.notificationsSection.editor.editTitle": "Redigera kanalen {type}",
  "settings.notificationsSection.editor.saveFailed":
    "Det gick inte att spara kanalen",
  "settings.notificationsSection.empty":
    "Inga kanaler ännu. Lägg till en för att få veta om fel, lite diskutrymme och servrar som går ner.",
  "settings.notificationsSection.enabled.aria": "{name} aktiverad",
  "settings.notificationsSection.failed": "Misslyckades {time}",
  "settings.notificationsSection.footerNote":
    "Leveranser försöks några gånger; ett misslyckande visas i aktivitetsloggen.",
  "settings.notificationsSection.from": "Från",
  "settings.notificationsSection.optional": "{label} (valfritt)",
  "settings.notificationsSection.password": "Lösenord",
  "settings.notificationsSection.port": "Port",
  "settings.notificationsSection.security": "Säkerhet",
  "settings.notificationsSection.security.none":
    "Ingen (inget lösenord skickas)",
  "settings.notificationsSection.sendFor": "Skicka för",
  "settings.notificationsSection.sent": "Skickad {time}",
  "settings.notificationsSection.serverUrl": "Server-URL",
  "settings.notificationsSection.signingSecret":
    "Signeringshemlighet (HMAC-SHA256)",
  "settings.notificationsSection.smtpHost": "SMTP-värd",
  "settings.notificationsSection.stored":
    "Sparad. Skriv ett nytt värde för att ersätta den.",
  "settings.notificationsSection.tag": "Tagg (valfritt)",
  "settings.notificationsSection.test.aria": "Skicka ett test via {name}",
  "settings.notificationsSection.testSent": "Testavisering skickad via {name}.",
  "settings.notificationsSection.title": "Aviseringar",
  "settings.notificationsSection.to": "Till",
  "settings.notificationsSection.to.hint":
    "Separera flera adresser med kommatecken.",
  "settings.notificationsSection.topic": "Ämne",
  "settings.notificationsSection.url": "URL",
  "settings.notificationsSection.urlStored":
    "Sparad. Skriv en ny URL för att ersätta den.",
  "settings.notificationsSection.username": "Användarnamn",
  "settings.postProcessSection.action.download": "Ladda ned ändå",
  "settings.postProcessSection.action.fail":
    "Misslyckas tidigt och rapportera det via API:et",
  "settings.postProcessSection.action.pause": "Pausa och fråga mig",
  "settings.postProcessSection.check": "Kontrollera nya jobb",
  "settings.postProcessSection.check.aria": "Hälsokontroll",
  "settings.postProcessSection.check.hint":
    "Provar {percent} av artiklarna, minst {min}, på varje aktiverad server",
  "settings.postProcessSection.deobfuscate": "Byt namn på förvirrade filer",
  "settings.postProcessSection.deobfuscate.hint":
    "Ger filer med hashliknande namn sitt riktiga namn från arkivhuvuden, NZB-ämnet eller filtypen, och döper den största mediafilen efter jobbet. Varje namnbyte listas i jobbets logg",
  "settings.postProcessSection.directUnpack": "Direktuppackning som standard",
  "settings.postProcessSection.directUnpack.hint":
    "Packa upp arkiv medan resten laddas ned; blir klart snabbare på stora jobb, använder mer disk-I/O",
  "settings.postProcessSection.failEarly": "Tröskel för tidigt misslyckande",
  "settings.postProcessSection.failEarly.hint":
    "Rapportera misslyckande via API:et direkt",
  "settings.postProcessSection.hardlink":
    "Hårdlänka färdiga filer under nedladdningen",
  "settings.postProcessSection.hardlink.hint":
    "En fil som är komplett och verifierad (inte ett arkiv eller en återställningsfil) länkas in i jobbets mapp i Färdiga så fort den är klar. Slutresultatet behåller länkarna; om jobbet misslyckas tas de bort igen. Kräver att Ofullständiga och Färdiga ligger på samma filsystem.",
  "settings.postProcessSection.hardlink.notPossible":
    "Inte möjligt nu: {reason}",
  "settings.postProcessSection.health.description":
    "Frågar varje server om ett urval artiklar finns innan bandbredd används",
  "settings.postProcessSection.health.title": "Hälsokontroll före nedladdning",
  "settings.postProcessSection.healthNote":
    "Inställningar för hälsokontroll finns i {link}.",
  "settings.postProcessSection.healthNote.link": "Lagring och kategorier",
  "settings.postProcessSection.incomplete": "När ett jobb ser ofullständigt ut",
  "settings.postProcessSection.incomplete.aria": "Åtgärd vid ofullständigt",
  "settings.postProcessSection.incomplete.hint":
    "Under den reparerbara tröskeln även med par2",
  "settings.postProcessSection.removeSamples": "Ta bort samplefiler",
  "settings.postProcessSection.removeSamples.hint":
    "Raderar filer som heter sample eller proof och är mycket mindre än huvudvideon, samt mapparna som blir tomma. Filer som inte ingår i jobbet rörs aldrig",
  "settings.postProcessSection.sampleRateError":
    "Ange en andel från 0,1 % till 100 %.",
  "settings.postProcessSection.sampleSize": "Urvalsstorlek",
  "settings.postProcessSection.sampleSize.hint":
    "Andel av ett jobbs artiklar att fråga om",
  "settings.postProcessSection.saveHealth.aria": "Spara hälsokontroll",
  "settings.postProcessSection.saveUnpacking.aria": "Spara uppackning",
  "settings.postProcessSection.saved":
    "Inställningar för efterbearbetning sparade",
  "settings.postProcessSection.skipExt": "Låt de här filändelserna vara",
  "settings.postProcessSection.skipExt.aria": "Filändelser att låta vara",
  "settings.postProcessSection.skipExt.hint":
    "Filer med de här ändelserna döps aldrig om till jobbnamnet, till exempel .iso .avi",
  "settings.postProcessSection.threshold.aria": "Tröskel",
  "settings.postProcessSection.thresholdError": "Ange 0 % till 100 %.",
  "settings.postProcessSection.unpacking.description":
    "Kategorier kan åsidosätta detta i panelen Lagring och kategorier",
  "settings.postProcessSection.unpacking.title": "Uppackning",
  "settings.postProcessSection.what": "inställningar för efterbearbetning",
  "settings.push.blocked":
    "Aviseringar är blockerade för den här webbplatsen. Tillåt dem i webbläsarens webbplatsinställningar och försök igen.",
  "settings.push.needsBrowser": "Push kräver en webbläsare.",
  "settings.push.needsHttps":
    "Push kräver HTTPS (eller localhost). Öppna Gonzo över HTTPS för att slå på det.",
  "settings.push.unsupported": "Den här webbläsaren stöder inte Web Push.",
  "push.action.open": "Öppna",
  "push.action.remove": "Ta bort från historiken",
  "push.action.resume": "Återuppta",
  "push.action.retry": "Försök igen",
  "push.result.remove": "{name} togs bort från historiken. Filerna behålls.",
  "push.result.resume": "Nedladdningarna återupptogs.",
  "push.result.resumeJob": "{name} återupptogs.",
  "push.result.retry": "{name} är köad igen.",
  "push.result.unreachable":
    "Det gick inte att nå Gonzo. Öppna appen för att försöka igen.",
  "settings.quotaAlerts.alertAt": "Varna vid",
  "settings.quotaAlerts.alertAt.hint":
    "Procent av en servers kvot, separerade med kommatecken (1 till 100, högst sex)",
  "settings.quotaAlerts.description":
    "Säg till när en servers kvot håller på att ta slut",
  "settings.quotaAlerts.enabled": "Varna när en kvot håller på att ta slut",
  "settings.quotaAlerts.enabled.aria": "Kvotvarningar aktiverade",
  "settings.quotaAlerts.enabled.hint":
    "Stäng av för att stoppa alla kvotvarningar; procenttalen behålls",
  "settings.quotaAlerts.footerNote":
    "Varje varning skickas en gång per kvotperiod. Kanaler väljer om de får höra om den med händelsen Serverkvot.",
  "settings.quotaAlerts.off": "Kvotvarningar är av.",
  "settings.quotaAlerts.on": "Kvotvarningar är på.",
  "settings.quotaAlerts.percentages.aria": "Varningsprocent",
  "settings.quotaAlerts.percentages.error":
    "Ange hela procenttal från 1 till 100",
  "settings.quotaAlerts.saved": "Procenttal för kvotvarningar sparade.",
  "settings.quotaAlerts.title": "Kvotvarningar",
  "settings.resetSection.clearFailed": "Det gick inte att rensa historiken",
  "settings.resetSection.clearHistory": "Rensa historik",
  "settings.resetSection.clearHistory.hint":
    "Tar bort varje färdigt jobb från Historik; nedladdade filer ligger kvar på disken",
  "settings.resetSection.clearHistory.hintCount":
    "Tar bort {count, plural, one {# rad} other {# rader}}; filerna ligger kvar på disken",
  "settings.resetSection.clearModal.all":
    "Varje färdigt jobb tas bort från Historik.",
  "settings.resetSection.clearModal.count":
    "Tar bort {count, plural, one {# rad} other {# rader}} från Historik.",
  "settings.resetSection.clearModal.files":
    "Filer i mappen för färdiga rörs inte.",
  "settings.resetSection.clearModal.title": "Rensa hela historiken?",
  "settings.resetSection.description": "Det här kan inte ångras",
  "settings.resetSection.forgetModal.body":
    "Det här tömmer diagrammen under Statistik, nollställer varje servers räknare och gör att anslutningsjusteringen lär sig från början. Jobb, historik, kvotanvändning och manuella anslutningsgränser behålls. Det kan inte ångras.",
  "settings.resetSection.forgetModal.title": "Glöm serverstatistiken?",
  "settings.resetSection.forgetStats": "Glöm serverstatistik",
  "settings.resetSection.forgetStats.hint":
    "Nollställer räknare och justeringens inlärning",
  "settings.resetSection.removed":
    "Tog bort {n} {count, plural, one {rad} other {rader}} från historiken",
  "settings.resetSection.removed.body": "Filer på disken lämnades orörda.",
  "settings.resetSection.resetStats": "Nollställ statistik",
  "settings.resetSection.statsFailed":
    "Det gick inte att nollställa statistiken",
  "settings.resetSection.statsReset": "Serverstatistiken nollställd",
  "settings.resetSection.statsReset.body":
    "Sammanställningar, serverräknare och justeringens inlärning rensades.",
  "settings.resetSection.title": "Nollställ",
  "settings.rss.action.accept": "Godkänn",
  "settings.rss.action.accept.hint":
    "Lägg till posten när den matchar och sluta",
  "settings.rss.action.reject": "Avvisa",
  "settings.rss.action.reject.hint":
    "Hoppa över posten när den matchar och sluta",
  "settings.rss.action.require": "Kräv",
  "settings.rss.action.require.hint":
    "Hoppa över posten om den inte matchar; om den gör det, gå vidare till nästa regel",
  "settings.rss.decision.accept": "Godkänd · regel {rule}",
  "settings.rss.decision.ignored": "Ignorerad",
  "settings.rss.decision.reject": "Avvisad",
  "settings.rss.decision.rejectRule": "Avvisad · regel {rule}",
  "settings.rss.interval.days": "{n} d",
  "settings.rss.interval.hours": "{n} h",
  "settings.rss.interval.minutes": "{n} min",
  "settings.rss.priority.category": "Kategorins prioritet",
  "settings.rss.priority.force": "Tvinga",
  "settings.rss.priority.high": "Hög",
  "settings.rss.priority.low": "Låg",
  "settings.rss.priority.normal": "Normal",
  "settings.rss.sets.category": "kategori {value}",
  "settings.rss.sets.paused": "läggs till pausad",
  "settings.rss.sets.priority": "prioritet {priority}",
  "settings.rss.tests.atLeast": "minst {size}",
  "settings.rss.tests.atMost": "högst {size}",
  "settings.rss.tests.category": "kategori {value}",
  "settings.rss.tests.everyItem": "varje post",
  "settings.rss.tests.maxAge": "yngre än {hours} h",
  "settings.rss.tests.sizeRange": "{min} till {max}",
  "settings.rss.tests.title": "titel {value}",
  "settings.rssFeedEditor.addTitle": "Lägg till flöde",
  "settings.rssFeedEditor.added": "Flödet tillagt",
  "settings.rssFeedEditor.added.body":
    "Det läses om en stund. Det som listas nu markeras som sett, så inget läggs till förrän du lägger till regler och en ny post dyker upp.",
  "settings.rssFeedEditor.address": "Adress",
  "settings.rssFeedEditor.address.hint":
    "Visas utan nyckel. Lämna den för att behålla den sparade adressen, eller klistra in en ny",
  "settings.rssFeedEditor.address.hintNew":
    "Nyckeln i den sparas som en hemlighet och visas maskerad",
  "settings.rssFeedEditor.address.hintRevealed":
    "Visas med sin nyckel. Sparas oförändrad",
  "settings.rssFeedEditor.answers":
    "Flödet svarar med {count, plural, one {# post} other {# poster}}.",
  "settings.rssFeedEditor.backlog": "Ta eftersläpningen vid första hämtningen",
  "settings.rssFeedEditor.backlog.hint":
    "Av: den första hämtningen markerar bara det flödet listar som sett. På: posterna det listar kontrolleras mot reglerna som om de vore nya, upp till 100 per hämtning.",
  "settings.rssFeedEditor.torrent": "Ta emot torrenter",
  "settings.rssFeedEditor.torrent.hint":
    "Av som standard. Slå på det för ett flöde med torrenter (ett Torznab-flöde, eller ett flöde med magnetlänkar eller .torrent-filer): ett objekt som en regel godtar startar då en torrentnedladdning, som ansluter till en svärm. Ett flöde utan den här inställningen startar aldrig en torrent.",
  "settings.rssFeedEditor.category": "Kategori",
  "settings.rssFeedEditor.category.hint": "En regel kan ange en annan",
  "settings.rssFeedEditor.category.none":
    "Ingen, låt kategorimatchningen avgöra",
  "settings.rssFeedEditor.check": "Kontrollera flödet",
  "settings.rssFeedEditor.checkEvery": "Kontrollera var",
  "settings.rssFeedEditor.deleteConfirm": "Radera flödet och dess regler",
  "settings.rssFeedEditor.deleted": "{name} raderades",
  "settings.rssFeedEditor.editTitle": "Redigera flöde · {name}",
  "settings.rssFeedEditor.name.placeholder": "Indexerare, TV",
  "settings.rssFeedEditor.priority": "Prioritet",
  "settings.rssFeedEditor.revealFailed": "Det gick inte att visa adressen",
  "settings.rssFeedEditor.saveFailed": "Det gick inte att spara flödet",
  "settings.rssFeedEditor.saved": "Flödet sparat",
  "settings.rssFeedEditor.showKey": "Visa nyckeln",
  "settings.rssHistory.caption": "Poster hämtade från flöden",
  "settings.rssHistory.col.feed": "Flöde",
  "settings.rssHistory.col.item": "Post",
  "settings.rssHistory.col.rule": "Regel",
  "settings.rssHistory.col.when": "När",
  "settings.rssHistory.couldNotAdd": "Den kunde inte läggas till",
  "settings.rssHistory.empty": "Inget har lagts till från ett flöde ännu.",
  "settings.rssHistory.notAdded": "Inte tillagd",
  "settings.rssHistory.sub":
    "Varje post som ett flöde lade till kommer ihåg, så den läggs aldrig till två gånger, även när flödet listar den igen.",
  "settings.rssHistory.title": "Hämtade poster",
  "settings.rssHistory.what": "de hämtade posterna",
  "settings.rssPane.addFeed": "Lägg till flöde",
  "settings.rssPane.added": "{n} tillagda",
  "settings.rssPane.changeFailed": "Det gick inte att ändra {name}",
  "settings.rssPane.col.actions": "Åtgärder",
  "settings.rssPane.col.every": "Var",
  "settings.rssPane.col.feed": "Flöde",
  "settings.rssPane.col.lastFetch": "Senaste hämtning",
  "settings.rssPane.col.on": "På",
  "settings.rssPane.col.rules": "Regler",
  "settings.rssPane.couldNotBeRead": "kunde inte läsas",
  "settings.rssPane.edit.aria": "Redigera {name}",
  "settings.rssPane.empty":
    "Inga flöden ännu. Lägg till RSS-adressen för en indexerare och ge den sedan regler för vad som ska hämtas.",
  "settings.rssPane.enable.aria": "Aktivera {name}",
  "settings.rssPane.fetchAll": "Hämta alla nu",
  "settings.rssPane.fetchFailed": "Det gick inte att hämta {name}",
  "settings.rssPane.fetchNow.aria": "Hämta {name} nu",
  "settings.rssPane.fetchStartFailed": "Det gick inte att starta hämtningen",
  "settings.rssPane.fetchingAll": "Hämtar alla flöden",
  "settings.rssPane.fetchingAll.body": "Resultaten visas i listan om en stund.",
  "settings.rssPane.noRules": "Inga",
  "settings.rssPane.notFetched": "Inte hämtad ännu",
  "settings.rssPane.read": "{name} lästes",
  "settings.rssPane.readResult":
    "{items, plural, one {# post} other {# poster}}, {taken} tillagda.",
  "settings.rssPane.seeded":
    "{count, plural, one {# post} other {# poster}} markerades som sedda. Allt nytt från och med nu kontrolleras mot reglerna.",
  "settings.rssPane.status.items":
    "{count, plural, one {# post} other {# poster}} · {time}",
  "settings.rssPane.statusError": "Fel",
  "settings.rssPane.sub":
    "Gonzo läser varje flöde enligt dess intervall och lägger till de poster som reglerna godkänner. En post som ingen godkännanderegel tar ignoreras, så ett flöde utan regler lägger inte till något. Den första hämtningen av ett flöde markerar det som listas som sett.",
  "settings.rssPane.title": "RSS-flöden",
  "settings.rssPane.unavailable": "RSS-flöden är inte tillgängliga",
  "settings.rssPane.unreadable": "{name} kunde inte läsas",
  "settings.rssPane.what": "RSS-flödena",
  "settings.rssPreview.caption": "Poster i flödet",
  "settings.rssPreview.col.age": "Ålder",
  "settings.rssPreview.col.decidedBy": "Avgjord av",
  "settings.rssPreview.col.fetchNow": "En hämtning nu",
  "settings.rssPreview.col.item": "Post",
  "settings.rssPreview.col.size": "Storlek",
  "settings.rssPreview.empty":
    "Kör förhandsgranskningen för att se flödets poster mot de sparade reglerna.",
  "settings.rssPreview.ignored": " · Ignorerade: {count}",
  "settings.rssPreview.notAdded": "Inte tillagd",
  "settings.rssPreview.remembered.failed": "Kunde inte läggas till",
  "settings.rssPreview.remembered.seen": "Sedd innan reglerna kördes",
  "settings.rssPreview.remembered.taken": "Redan tillagd",
  "settings.rssPreview.rule": "Regel {n}: {count}",
  "settings.rssPreview.run": "Kör förhandsgranskning",
  "settings.rssPreview.runAgain": "Kör igen",
  "settings.rssPreview.sub":
    "Läser flödet nu och visar vad varje regel skulle göra med varje post. Inget läggs till.",
  "settings.rssPreview.summary":
    "{total, plural, one {# post} other {# poster}}, {would} skulle läggas till. ",
  "settings.rssPreview.title": "Förhandsgranskning",
  "settings.rssPreview.wouldAdd": "Skulle läggas till",
  "settings.rssRules.accepted":
    "Vad en godkänd post får, i stället för flödets egna inställningar. Lämna ett fält orört för att behålla dem.",
  "settings.rssRules.action": "Åtgärd",
  "settings.rssRules.addPaused": "Lägg till jobbet pausat",
  "settings.rssRules.addRule": "Lägg till regel",
  "settings.rssRules.addTitle": "Lägg till en regel i {name}",
  "settings.rssRules.added": "Regeln tillagd",
  "settings.rssRules.caption": "Regler för {name}",
  "settings.rssRules.category": "Kategori",
  "settings.rssRules.category.feed": "Flödets kategori",
  "settings.rssRules.categoryMatches": "Kategorin matchar",
  "settings.rssRules.categoryMatches.hint":
    "Flödets egen kategori, till exempel TV > HD. Samma syntax",
  "settings.rssRules.col.action": "Åtgärd",
  "settings.rssRules.col.actions": "Åtgärder",
  "settings.rssRules.col.drag": "Dra",
  "settings.rssRules.col.gets": "Den får",
  "settings.rssRules.col.matches": "När posten matchar",
  "settings.rssRules.default": "Varje post som ingen godkännanderegel tog",
  "settings.rssRules.defaultNoRules":
    "Varje post som ingen godkännanderegel tog. Det här flödet har inga regler, så det lägger inte till något",
  "settings.rssRules.delete": "Radera regel {n}",
  "settings.rssRules.deleteFailed": "Det gick inte att radera regeln",
  "settings.rssRules.deleted": "Regel {n} raderad",
  "settings.rssRules.editTitle": "Redigera regel",
  "settings.rssRules.hoursError": "Ange hela timmar.",
  "settings.rssRules.ignore": "Ignorera",
  "settings.rssRules.largest": "Största storlek",
  "settings.rssRules.moveDown": "Flytta regel {n} nedåt",
  "settings.rssRules.moveUp": "Flytta regel {n} uppåt",
  "settings.rssRules.name": "Namn (valfritt)",
  "settings.rssRules.name.placeholder": "1080p-avsnitt",
  "settings.rssRules.oldest": "Äldst, i timmar",
  "settings.rssRules.oldest.hint":
    "En post utan datum i flödet släpps inte igenom",
  "settings.rssRules.priority": "Prioritet",
  "settings.rssRules.priority.feed": "Flödets prioritet",
  "settings.rssRules.reorderFailed":
    "Det gick inte att ändra ordning på reglerna",
  "settings.rssRules.saveFailed": "Det gick inte att spara regeln",
  "settings.rssRules.saveRule": "Spara regel",
  "settings.rssRules.saved": "Regeln sparad",
  "settings.rssRules.sizeError": "Ange en storlek som 500 MB eller 2 GB.",
  "settings.rssRules.smallest": "Minsta storlek",
  "settings.rssRules.smallest.hint":
    "En post utan storlek i flödet klarar inte ett storlekstest",
  "settings.rssRules.sub":
    "Reglerna körs uppifrån och ned. Den första godkänn- eller avvisaregeln som matchar avgör. En kräv-regel hoppar över posten om den inte matchar, och går annars vidare till nästa regel. En post som ingen godkännanderegel tar ignoreras. Dra för att ändra ordning.",
  "settings.rssRules.syntax":
    "Ett jokertecken (* valfri text, ? ett tecken) som matchar hela värdet, eller re: och ett reguljärt uttryck som matchar en del av det. Skiftläge ignoreras",
  "settings.rssRules.title": "Regler · {name}",
  "settings.rssRules.titleMatches": "Titeln matchar",
  "settings.rssRules.what": "reglerna",
  "settings.settings.backUpNow": "Säkerhetskopiera nu",
  "settings.settings.backupFailed": "Säkerhetskopieringen misslyckades",
  "settings.settings.backupMade": "Säkerhetskopia gjord",
  "settings.settings.backupMade.body":
    "{name} finns i listan under Säkerhetskopia och import.",
  "settings.settings.eyebrow": "Konfiguration",
  "settings.settings.importIni": "Importera sabnzbd.ini",
  "settings.settings.notBuilt": "Den här panelen är inte byggd ännu.",
  "settings.settings.sub":
    "Ändringar gäller när de sparas; varje avsnitt visar vad det påverkar",
  "settings.settings.title": "Inställningar",
  "settings.notifLog.event.debridPremium": "Debrid-premium upphör",
  "settings.notifLog.event.seedingGoal": "Seedningsmålet uppnått",
  "settings.notifLog.event.killSwitch": "Torrent-nödstopp",
  "settings.notifLog.event.sourceDown": "Källa nere eller tillbaka",
} satisfies Record<keyof typeof settingsB, string>;
