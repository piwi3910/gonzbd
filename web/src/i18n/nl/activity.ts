import type { activity } from "../en/activity.ts";

// Dutch. Typed against the English keys: a key missing here fails tsc.
export const nlActivity = {
  "activity.hooks.loadFailed":
    "Het activiteitenlogboek kon niet worden geladen",
  "activity.hooks.markFailed":
    "De meldingen konden niet als gelezen worden gemarkeerd",
  "activity.hooks.logFailed": "Het logboek kon niet worden geladen",
  "activity.hooks.levelFailed": "Het logniveau kon niet worden gewijzigd",
  "activity.retry.added":
    "{name} is mislukt; een andere release is toegevoegd als {to}",
  "activity.retry.none":
    "{name} is mislukt; er is geen andere release toegevoegd",
  "activity.retry.openNew": "Open de nieuwe taak",
  "activity.retry.reason.no_indexers":
    "Er is geen indexer ingesteld om te zoeken",
  "activity.retry.reason.indexers_failed": "Elke indexer gaf geen antwoord",
  "activity.retry.reason.no_results": "De indexers vonden niets",
  "activity.retry.reason.no_match":
    "Geen van de resultaten was dezelfde release",
  "activity.retry.reason.search_failed": "Het zoeken is mislukt",
  "activity.retry.reason.result_expired":
    "Het resultaat was verlopen voordat het kon worden toegevoegd",
  "activity.retry.reason.torrents_off": "BitTorrent staat hier niet aan",
  "activity.retry.reason.fetch_failed": "De torrent kon niet worden opgehaald",
  "activity.retry.reason.duplicate": "Die release is al een taak",
  "activity.retry.reason.route_refused":
    "De routering van de categorie weigerde de torrent",
  "activity.retry.reason.add_refused":
    "Gonzo weigerde de release toe te voegen",
  "activity.retry.reason.add_failed": "Het toevoegen van de release is mislukt",
  "activity.retry.reason.interrupted": "Gonzo stopte tijdens het zoeken",
  "activity.retry.reason.shutting_down": "Gonzo werd afgesloten",
  "activity.retry.reason.protocol_tried":
    "Deze release is al geprobeerd in dat protocol",
  "activity.source.all": "Alle bronnen",
  "activity.source.job": "Taak",
  "activity.source.server": "Server",
  "activity.source.storage": "Opslag",
  "activity.source.scheduler": "Planner",
  "activity.source.settings": "Instellingen",
  "activity.source.audit": "Auditlog",
  "activity.source.notification": "Melding",
  "activity.source.queue": "Wachtrij",
  "activity.source.rss": "RSS",
  "activity.source.backup": "Back-up",
  "activity.source.plugin": "Plug-in",
  "activity.day.today": "Vandaag · {date}",
  "activity.day.yesterday": "Gisteren · {date}",
  "activity.event.jobAdded": "Taak toegevoegd",
  "activity.event.jobFailed": "Taak mislukt",
  "activity.event.jobNotImported": "Uitvoer niet geïmporteerd",
  "activity.event.jobHeld": "Taak vastgehouden",
  "activity.event.jobCompleted": "Taak voltooid",
  "activity.event.diskLow": "Schijfruimte onder de drempel",
  "activity.event.serverDown": "Server onbereikbaar",
  "activity.event.quotaLow": "Serverquotum",
  "activity.event.queueFinished": "Wachtrij afgerond",
  "activity.event.queuePaused": "Wachtrij gepauzeerd",
  "activity.event.queueResumed": "Wachtrij hervat",
  "activity.event.updateAvailable": "Update beschikbaar",
  "activity.event.backupUploadFailed": "Uploaden van back-up mislukt",
  "activity.group.chat": "Chat",
  "activity.group.push": "Push",
  "activity.group.email": "E-mail",
  "activity.group.homeMedia": "Thuis en media",
  "activity.group.other": "Overig",
  "activity.channel.email": "E-mail (SMTP)",
  "activity.channel.ntfy": "Topic {topic} op {host}",
  "activity.channel.webhookSigned":
    "Verstuurt JSON met POST naar een willekeurige URL, ondertekend met HMAC-SHA256",
  "activity.channel.webhook":
    "Verstuurt JSON met POST naar een willekeurige URL",
  "activity.channel.email.summary": "SMTP via {host}, naar {to}",
  "activity.channel.apprise":
    "Verstuurt met POST naar een Apprise-API-eindpunt",
  "activity.row.markRead.aria": "Markeren als gelezen: {title}",
  "activity.tabs.all": "Alles",
  "activity.tabs.unread": "Ongelezen",
  "activity.tabs.warnings": "Waarschuwingen",
  "activity.tabs.errors": "Fouten",
  "activity.tabs.audit": "Auditlog",
  "activity.page.eyebrow": "Systeem",
  "activity.page.title": "Activiteitenlogboek",
  "activity.page.sub":
    "Alles wat Gonzo deed en alles wat ermee is gedaan, de nieuwste eerst. Geheimen zijn weggelaten",
  "activity.page.follow": "Live volgen",
  "activity.page.markAllRead": "Alles als gelezen markeren",
  "activity.page.export": "Exporteren",
  "activity.list.aria": "Activiteit",
  "activity.list.loading": "Het activiteitenlogboek laden",
  "activity.list.loadEarlier": "Eerdere gebeurtenissen laden",
  "activity.filters.search": "Gebeurtenissen zoeken",
  "activity.filters.source": "Bron",
  "activity.empty.title": "Er is nog niets gebeurd",
  "activity.empty.noMatch": "Geen vermeldingen gevonden",
  "activity.empty.body":
    "Voltooide taken, servers die uitvallen, gewijzigde instellingen en inlogacties verschijnen hier.",
  "activity.empty.noMatchBody":
    "Wijzig het tabblad, de bron of de zoekopdracht om meer te zien.",
  "activity.logs.title": "Ruwe logs",
  "activity.logs.sub": "Gestructureerde JSON, zonder geheimen",
  "activity.logs.level": "Niveau",
  "activity.logs.empty": "Er zijn nog geen logregels op dit niveau.",
  "activity.logs.debugHint":
    "Debugregels worden alleen bewaard zolang debuglogging aanstaat.",
  "activity.logs.download": "Logs downloaden",
  "activity.logs.debugUntil": "Debug tot {time} · Stoppen",
  "activity.logs.debug15": "15 minuten debuggen",
  "activity.bell.label": "Meldingen",
  "activity.bell.labelUnread": "Meldingen, {count} ongelezen",
  "activity.bell.panel.aria": "Laatste activiteit",
  "activity.bell.empty": "Nog niets.",
  "activity.bell.list.aria": "Laatste vermeldingen",
  "activity.bell.open": "Het activiteitenlogboek openen",
  "activity.bell.view": "Activiteit bekijken",
  "activity.event.debridPremium": "Debrid-premium loopt af",
  "activity.event.seedingGoal": "Seeddoel bereikt",
  "activity.event.killSwitch": "Torrent-killswitch",
  "activity.coded.seedingGoal.title": "{name} heeft zijn seeddoel bereikt",
  "activity.coded.seedingGoal.ratio": "Ratio {ratio} bereikt.",
  "activity.coded.seedingGoal.time": "{minutes} min. geseed.",
  "activity.coded.killSwitch.down":
    "Torrent-netwerk is uitgevallen: torrents zijn gepauzeerd",
  "activity.coded.killSwitch.up":
    "Torrent-netwerk is terug: torrents gaan door",
  "activity.coded.killSwitch.reason.noInterface":
    "Er is geen netwerkinterface gekozen.",
  "activity.coded.killSwitch.reason.interfacesUnreadable":
    "De netwerkinterfaces kunnen niet worden opgesomd.",
  "activity.coded.killSwitch.reason.interfaceDown":
    "Interface {interface} is uit.",
  "activity.coded.killSwitch.reason.interfaceNoAddress":
    "Interface {interface} heeft geen adres.",
  "activity.coded.killSwitch.reason.interfaceMissing":
    "Interface {interface} bestaat niet.",
  "activity.coded.killSwitch.reason.noProxy":
    "Er is geen SOCKS5-proxy ingesteld.",
  "activity.coded.killSwitch.reason.proxyInvalid":
    "Het adres van de SOCKS5-proxy is ongeldig.",
  "activity.coded.killSwitch.reason.proxyUnreachable":
    "De SOCKS5-proxy antwoordt niet.",
  "activity.coded.killSwitch.reason.unknown":
    "Het netwerkpad is niet bruikbaar.",
  "activity.coded.debridPremium.ending":
    "{name}: het premium eindigt over {days, plural, one {# dag} other {# dagen}}",
  "activity.coded.debridPremium.today": "{name}: het premium eindigt vandaag",
  "activity.coded.debridPremium.ended": "{name}: het premium is afgelopen",
  "activity.coded.debridPremium.detail":
    "{service}-account {name}, premium tot {date}. Verleng het zodat downloads via dit account blijven lopen.",
  "activity.coded.source.down":
    "{kind, select, debrid {Debrid-account} remote {Externe bron} http {Site} other {Bron}} {name} is uitgevallen",
  "activity.coded.source.up":
    "{kind, select, debrid {Debrid-account} remote {Externe bron} http {Site} other {Bron}} {name} werkt weer",
  "activity.coded.source.reason.tokenRefused":
    "De dienst weigerde de API-token.",
  "activity.coded.source.reason.premiumExpired": "Het premium is afgelopen.",
  "activity.coded.source.reason.serviceDown": "De dienst werkt niet goed.",
  "activity.coded.source.reason.unreachable": "De bron is niet bereikbaar.",
  "activity.coded.source.reason.unknown": "Het werkt niet.",
  "activity.event.sourceDown": "Bron uitgevallen of hersteld",
} satisfies Record<keyof typeof activity, string>;
