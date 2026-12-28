import type { setup } from "../en/setup.ts";

// Czech. Typed against the English keys: a key missing here fails tsc.
export const csSetup = {
  "setup.pill.account": "Účet",
  "setup.pill.storage": "Úložiště",
  "setup.pill.apps": "Aplikace",
  "setup.pill.done": "Hotovo",
  "setup.loadFailed": "Průvodce nastavením se nepodařilo načíst",
  "setup.continue": "Pokračovat",
  "setup.skipForNow": "Zatím přeskočit",
  "setup.server.import.title": "Přecházíte ze SABnzbd?",
  "setup.server.import.body":
    "Nahrajte sabnzbd.ini a naimportujte všechny servery včetně přihlašovacích údajů. Před uložením uvidíte náhled.",
  "setup.server.import.upload": "Nahrát sabnzbd.ini",
  "setup.server.host": "Hostitel",
  "setup.server.port": "Port",
  "setup.server.username": "Uživatelské jméno",
  "setup.server.password": "Heslo",
  "setup.server.maxConns": "Max. připojení",
  "setup.server.maxConns.hint":
    "Limit vašeho tarifu; optimální počet najde ladění",
  "setup.server.tls": "TLS",
  "setup.server.tls.hint": "Ověřovat certifikát",
  "setup.server.added": "Server je přidán a otestován",
  "setup.server.addedHint":
    "Další servery, záložní servery a blokové účty můžete přidat na obrazovce Servery.",
  "setup.server.testing": "Testování…",
  "setup.server.testContinue": "Otestovat a pokračovat",
  "setup.storage.categoryNameRequired": "Zadejte název kategorie.",
  "setup.storage.incomplete": "Složka nedokončených",
  "setup.storage.complete": "Složka dokončených",
  "setup.storage.lead":
    "Gonzo zkontroluje, zda do obou složek může zapisovat a kolik mají místa. Kontrola nic nevytváří ani nezapisuje.",
  "setup.storage.checkFailed": "Složky se nepodařilo zkontrolovat",
  "setup.storage.categories": "Kategorie",
  "setup.storage.categoriesLead":
    "Kategorie ukládá dokončená stahování do vlastní složky. Aplikace, která přidává vaše stahování, posílá vlastní kategorii, proto přidejte ty, které používáte, například tv a filmy.",
  "setup.storage.noCategory": "Zatím žádná kategorie.",
  "setup.storage.category": "Kategorie",
  "setup.storage.category.placeholder": "tv",
  "setup.storage.folder": "Složka",
  "setup.apps.lead":
    "Ostatní nástroje se k Gonzo připojují přes jeho API. V nástroji přidejte klienta pro stahování s hodnotami níže. Tato stránka první volání pozná sama.",
  "setup.apps.hostPort": "Hostitel a port",
  "setup.apps.apiKey": "Klíč API",
  "setup.apps.showKey": "Zobrazit klíč API",
  "setup.apps.connected": "Klient je připojen",
  "setup.apps.connectedBody": "{client} zavolal API s plným klíčem API.",
  "setup.apps.waiting":
    "Čeká se na první volání API. Tato stránka si ho všimne sama.",
  "setup.done.ready":
    "Můžete začít stahovat. Vše zde lze později změnit v Nastavení.",
  "setup.done.readyNamed":
    "{username}, můžete začít stahovat. Vše zde lze později změnit v Nastavení.",
  "setup.done.stepDone": "Hotovo",
  "setup.done.stepSkipped": "Přeskočeno",
  "setup.done.stepNotDone": "Nehotovo",
  "setup.done.open": "Otevřít přehled",
  "setup.account.exists": "Účet správce existuje",
  "setup.account.signedInAs": "Jste přihlášeni jako {username}.",
  "setup.account.body": "Klíče se spravují v Nastavení, Uživatelé.",
  "setup.title.account": "Váš účet správce",
  "setup.title.server": "Přidejte první server Usenetu",
  "setup.title.storage": "Zkontrolujte složky a přidejte kategorie",
  "setup.title.apps": "Připojte aplikaci",
  "setup.title.done": "Vše je připraveno",
  "setup.main.free": "{size} volných",
  "setup.main.firstRun": "První spuštění",
  "setup.main.heading": "Nastavte Gonzo zhruba za dvě minuty",
  "setup.main.intro":
    "Vyberte protokoly, které budete používat, a Gonzo vás provede každým z nich. Přineste konfiguraci SABnzbd a servery, klíče, kategorie i cesty se vyplní samy. Fronty a historie se neimportují.",
  "setup.main.stateFolder": "Složka stavu",
  "setup.main.step": "Krok {step} z {total}",
  "setup.main.skipSetup": "Přeskočit nastavení",
  "setup.main.loading": "Načítání průvodce nastavením…",
  "setup.pill.protocols": "Protokoly",
  "setup.apps.sab.title": "API SABnzbd",
  "setup.apps.sab.lead":
    "Pro stahování z Usenetu. Jako typ klienta pro stahování zvolte SABnzbd a použijte svůj plný klíč API (najdete ho v části Přístup k API v Nastavení).",
  "setup.apps.copy": "Kopírovat: {what}",
  "setup.apps.copied": "Zkopírováno",
  "setup.apps.copyFailed": "Kopírování se nezdařilo",
  "setup.apps.qbit.title": "API qBittorrent",
  "setup.apps.qbit.lead":
    "Pro torrenty. V druhém nástroji zvolte jako typ klienta pro stahování qBittorrent a zadejte tyto hodnoty.",
  "setup.apps.qbit.off": "API kompatibilní s qBittorrent je vypnuté.",
  "setup.apps.qbit.open": "Zapněte ho v Integracích",
  "setup.apps.qbit.password":
    "Heslo: klíč API (hlavní nebo pro aplikaci), nebo heslo nastavené v Integracích. U klíče se uživatelské jméno ignoruje.",
  "setup.title.protocols": "Vyberte, co budete stahovat",
  "setup.title.torrent": "Nastavit BitTorrent",
  "setup.title.debrid": "Přidat účet debrid",
  "setup.title.remote": "Přidat vzdálený zdroj",
  "setup.title.web": "Nastavit webové stránky",
  "setup.protocols.lead":
    "Vyberte každý protokol, který budete používat. Každý dostane vlastní krok a ostatní vám nepřekážejí. Další můžete nastavit později na jeho stránce.",
  "setup.protocols.legend": "Protokoly",
  "setup.protocols.none":
    "Vyberte aspoň jeden protokol, nebo tento krok přeskočte.",
  "setup.protocols.hint.nzb":
    "Soubory NZB stahované od vašeho poskytovatele Usenetu.",
  "setup.protocols.hint.torrent":
    "Soubory torrent a odkazy magnet, volitelně přes VPN nebo proxy.",
  "setup.protocols.hint.debrid":
    "Služba debrid za vás stáhne torrenty a odkazy z hostingů.",
  "setup.protocols.hint.remote":
    "Soubory na serverech FTP, SFTP, WebDAV nebo S3.",
  "setup.protocols.hint.http": "Odkazy na soubory na webu.",
  "setup.protocol.ready": "Tento krok je hotový",
  "setup.protocol.lead.torrent":
    "Vyberte, kudy provoz torrentů odchází. Přímo ukáže vaši vlastní adresu ostatním uzlům; rozhraní VPN nebo proxy SOCKS5 ji skryje. Indexery a sdílení jsou na stránce BitTorrent. Pokračovat ponechá to, co je zde vidět.",
  "setup.protocol.lead.debrid":
    "Přidejte token API služby debrid. Ukládá se jako tajemství a před pokračováním ho můžete otestovat.",
  "setup.protocol.lead.remote":
    "Přidejte umístění FTP, SFTP, WebDAV nebo S3. Gonzo vypíše jeho soubory a stáhne je.",
  "setup.protocol.lead.web":
    "Webové soubory se stahují bez nastavení. Stránku přidejte jen tehdy, když vyžaduje přihlašovací cookie nebo hlavičku, nebo pokračujte.",
} satisfies Record<keyof typeof setup, string>;
