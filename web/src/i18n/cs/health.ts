import type { health } from "../en/health.ts";

// Czech. Typed against the English keys: a key missing here fails tsc.
export const csHealth = {
  "shell.update.title": "Je dostupná aktualizace",
  "shell.update.reload": "Znovu načíst",
  "shell.update.body":
    "Nová verze Gonzo je připravena. Načtěte stránku znovu, abyste ji začali používat; stahování běží dál.",
  "settings.appSection.install.installed":
    "Gonzo je v tomto zařízení nainstalován",
  "settings.appSection.install.ios":
    "V Safari klepněte na Sdílet a zvolte Přidat na plochu",
  "settings.appSection.install.prompt":
    "Přidá Gonzo mezi aplikace tohoto zařízení s vlastním oknem",
  "settings.appSection.installButton": "Nainstalovat aplikaci",
  "settings.appSection.install.started": "Gonzo se instaluje",
  "settings.appSection.install.failed": "Aplikaci se nepodařilo nainstalovat",
  "diagnostics.health.title": "Stav systému",
  "diagnostics.health.sub":
    "Nastavení, která si odporují, odhalují data nebo brzdí stahování",
  "diagnostics.health.attention": "K řešení: {count}",
  "diagnostics.health.ok": "Žádné problémy",
  "diagnostics.health.checked": "Disk a hodiny zkontrolovány {ago}",
  "diagnostics.health.recheck": "Zkontrolovat znovu",
  "diagnostics.health.checking": "Kontroluje se…",
  "diagnostics.health.findings.aria": "Zjištění",
  "diagnostics.health.nothing": "Není co opravovat. Zkontrolováno: {checks}.",
  "diagnostics.health.fine": "V pořádku: {checks}.",
  "diagnostics.health.pending":
    "Kontroly disku a hodin ještě neproběhly. Dokončí se během několika sekund po spuštění.",
  "diagnostics.health.badge":
    "{count, plural, one {# problém se stavem} few {# problémy se stavem} many {# problému se stavem} other {# problémů se stavem}}",
  "diagnostics.health.badge.title":
    "Otevřít kontroly stavu systému v Diagnostice",
  "diagnostics.health.severity.info": "Poznámka",
  "diagnostics.health.severity.warning": "Upozornění",
  "diagnostics.health.severity.error": "Chyba",
  "diagnostics.health.check.servers": "servery",
  "diagnostics.health.check.servers_tls": "šifrování serverů",
  "diagnostics.health.check.servers_setup": "nastavení serverů",
  "diagnostics.health.check.folders_writable": "zapisovatelnost složek",
  "diagnostics.health.check.folders_distinct": "složky se nepřekrývají",
  "diagnostics.health.check.disk_speed": "rychlost zápisu na disk",
  "diagnostics.health.check.folders_filesystem":
    "jeden souborový systém pro publikování",
  "diagnostics.health.check.hardlinks_filesystem": "pevné odkazy",
  "diagnostics.health.check.connections_for_line": "připojení vzhledem k lince",
  "diagnostics.health.check.clock": "hodiny",
  "diagnostics.health.check.tls_verify": "kontrola certifikátů",
  "diagnostics.health.check.destinations_tls": "kontroly certifikátů záloh",
  "diagnostics.health.fix.servers": "Otevřít Servery",
  "diagnostics.health.fix.storage": "Otevřít nastavení úložiště",
  "diagnostics.health.fix.pp": "Otevřít nastavení následného zpracování",
  "diagnostics.health.fix.backup": "Otevřít cíle záloh",
  "diagnostics.health.fix.general": "Otevřít obecné nastavení",
  "diagnostics.health.fix.network": "Otevřít nastavení sítě",
  "diagnostics.health.fix.speed": "Spustit test rychlosti serveru",
  "diagnostics.health.folder.incomplete": "složka nedokončených",
  "diagnostics.health.folder.complete": "složka dokončených",
  "diagnostics.health.folder.temp": "dočasná složka",
  "diagnostics.health.folderAt": "{folder} ({path})",
  "diagnostics.health.folderPair": "{a} a {b}",
  "diagnostics.health.folderError": "{folder}: {error}",
  "diagnostics.health.connections":
    "{count, plural, one {# připojení} few {# připojení} many {# připojení} other {# připojení}}",
  "diagnostics.health.servers_none.title": "Není nastaven žádný server",
  "diagnostics.health.servers_none.detail":
    "Bez news serveru nelze nic stáhnout. Přidejte server svého poskytovatele Usenetu.",
  "diagnostics.health.servers_all_off.title": "Žádný server není zapnutý",
  "diagnostics.health.servers_all_off.detail":
    "Každý server je zakázán nebo nemá žádná připojení, proto se úlohy ve frontě nemohou stahovat.",
  "diagnostics.health.servers_only_fallback.title":
    "Jsou zapnuty jen záložní servery",
  "diagnostics.health.servers_only_fallback.detail":
    "Záložní servery se dotazují jen na články, které hlavní servery nedodaly. Zapněte nebo přidejte hlavní server.",
  "diagnostics.health.servers_no_tls.title": "Ne každý server používá TLS",
  "diagnostics.health.servers_no_tls.detail":
    "{names} {count, plural, one {se připojuje} few {se připojují} many {se připojují} other {se připojují}} bez TLS, takže uživatelské jméno, heslo i všechny články putují sítí nešifrovaně. Zapněte TLS a použijte port TLS poskytovatele, často 563.",
  "diagnostics.health.server_no_username.title":
    "Server nemá uživatelské jméno",
  "diagnostics.health.server_no_username.detail":
    "{names} {count, plural, one {nemá} few {nemají} many {nemají} other {nemají}} uživatelské jméno. Většina poskytovatelů ho vyžaduje; bez něj se připojení obvykle nezdaří.",
  "diagnostics.health.server_few_connections.title":
    "Server povoluje málo připojení",
  "diagnostics.health.server_few_connections.detail":
    "{names} {count, plural, one {povoluje} few {povolují} many {povolují} other {povolují}} méně než {limit} připojení. Pro malý limit je to v pořádku; u většího ho zvyšte, aby šlo linku využít naplno. Strop není cíl: kolik připojení se použije, rozhoduje Gonzo.",
  "diagnostics.health.server_low_retention.title": "Server má nízkou retenci",
  "diagnostics.health.server_low_retention.detail":
    "{names} {count, plural, one {má} few {mají} many {mají} other {mají}} nastaveno méně než {days} dní retence. Pokud není zapnuto přeskakování, hodnota jen řadí servery, ale starší příspěvky tam budou méně pravděpodobně.",
  "diagnostics.health.backup_no_verify.title":
    "Cíl zálohy neověřuje svůj certifikát",
  "diagnostics.health.backup_no_verify.detail":
    "{names} {count, plural, one {přijímá} few {přijímají} many {přijímají} other {přijímají}} jakýkoli certifikát, takže by kdokoli na cestě mohl číst nebo nahradit zálohy tam odeslané. Připněte otisk certifikátu nebo použijte certifikát, kterému systém důvěřuje, a poté ověřování znovu zapněte.",
  "diagnostics.health.tls_verify_off.title": "Ověřování certifikátů je vypnuté",
  "diagnostics.health.tls_verify_off.detail":
    "Certifikáty se neověřují pro {names} (Nastavení, Síť). Někdo na cestě by mohl tato volání číst nebo nahradit. Připněte certifikát cíle nebo nainstalujte důvěryhodný a ověřování znovu zapněte.",
  "diagnostics.health.folders_overlap.title": "Složky se překrývají",
  "diagnostics.health.folders_overlap.detail":
    "{pairs}: jde o stejnou složku, nebo jedna leží uvnitř druhé. Úklid jedné se pak může dotknout souborů druhé; dejte každé vlastní složku.",
  "diagnostics.health.folder_unwritable.title": "Do složky nelze zapisovat",
  "diagnostics.health.folder_unwritable.detail":
    "{items}. Úlohy tam nemohou stahovat ani publikovat. Zkontrolujte, že složka existuje a že do ní smí zapisovat uživatel Gonzo.",
  "diagnostics.health.folder_very_slow.title":
    "{folder} se zapisuje velmi pomalu",
  "diagnostics.health.folder_very_slow.detail":
    "Krátký synchronizovaný zápis do {path} běžel rychlostí {rate}. Rychleji se stahování zapisovat nemůže. Nasměrujte složku na lokální disk nebo SSD; obvyklou příčinou je síťový sdílený disk nebo SD karta.",
  "diagnostics.health.folder_slow.title": "{folder} se zapisuje pomalu",
  "diagnostics.health.folder_slow.detail":
    "Krátký synchronizovaný zápis do {path} běžel rychlostí {rate}. Pokud stahování zůstává pod rychlostí vaší linky, spusťte test disku na stránce Diagnostika.",
  "diagnostics.health.folder_slow.detailLine":
    "Krátký synchronizovaný zápis do {path} běžel rychlostí {rate}, zatímco naměřená rychlost linky je {line}. Pokud stahování zůstává pod rychlostí vaší linky, spusťte test disku na stránce Diagnostika.",
  "diagnostics.health.folders_split_filesystem.title":
    "Složky nedokončených a dokončených jsou na různých souborových systémech",
  "diagnostics.health.folders_split_filesystem.detail":
    "Dokončené úlohy nelze na místo přesunout přejmenováním. Gonzo je zkopíruje, zkopírovaná data zkontroluje a pak je publikuje, což trvá déle a vyžaduje asi o místo na jednu úlohu více. Umístěte obě složky na jeden souborový systém, aby se publikovalo přejmenováním.",
  "diagnostics.health.hardlinks_split_filesystem.title":
    "Pevné odkazy jsou zapnuty, ale složky jsou na různých souborových systémech",
  "diagnostics.health.hardlinks_split_filesystem.detail":
    "Vytváření pevných odkazů na ověřené soubory ve výstupní složce vyžaduje obě složky na jednom souborovém systému, takže nastavení zde nic nedělá ({error}). Umístěte složky na jeden souborový systém nebo pevné odkazy vypněte.",
  "diagnostics.health.connections_too_few.title":
    "Příliš málo připojení na rychlost linky",
  "diagnostics.health.connections_too_few.detail":
    "Naměřená rychlost linky je {line}. Při povolených {total} a {basis} je k jejímu naplnění potřeba asi {need}. Zvyšte limit, pokud vám poskytovatel dává víc, nebo se smiřte s tím, že stahování zůstane pod rychlostí linky.",
  "diagnostics.health.connections_too_few.assumed":
    "při předpokladu, že jedno připojení unese asi {rate} (jde o odhad; změří to test rychlosti serveru)",
  "diagnostics.health.connections_too_few.measured":
    "kdy test serveru naměřil asi {rate} na připojení",
  "diagnostics.health.clock_unknown.title": "Hodiny se nepodařilo porovnat",
  "diagnostics.health.clock_unknown.detail":
    "Žádný server ani webová adresa neodpověděly svým časem ({error}), takže hodiny nebyly zkontrolovány.",
  "diagnostics.health.clock_off.title": "Hodiny jdou špatně",
  "diagnostics.health.clock_far_off.title": "Hodiny jdou velmi špatně",
  "diagnostics.health.clock.detailAhead":
    "Hodiny tohoto počítače předbíhají {source} o {offset}. Závisí na nich certifikáty, plány i data položek RSS; nastavte na hostiteli synchronizaci času (NTP).",
  "diagnostics.health.clock.detailBehind":
    "Hodiny tohoto počítače zpožďují za {source} o {offset}. Závisí na nich certifikáty, plány i data položek RSS; nastavte na hostiteli synchronizaci času (NTP).",
  "diagnostics.speed.title": "Testy rychlosti",
  "diagnostics.speed.sub":
    "Na požádání změří server, disky a síť. Běží vždy jen jeden test, každý je omezen časem i objemem dat a lze jej zrušit.",
  "diagnostics.speed.running": "Běží",
  "diagnostics.speed.idle": "Nečinný",
  "diagnostics.speed.cancel": "Zrušit test",
  "diagnostics.speed.pause": "Během testu pozastavit stahování",
  "diagnostics.speed.pause.hint":
    "Po skončení testu se stahování obnoví. Pokud je vypnuto, nic se nepozastaví a hodnoty zahrnují to, co využívají běžící stahování.",
  "diagnostics.speed.running.server": "Stahují se články ze serveru…",
  "diagnostics.speed.running.disk": "Zapisuje se do složek…",
  "diagnostics.speed.running.network": "Stahuje se testovací soubor…",
  "diagnostics.speed.running.serverPaused":
    "Stahují se články ze serveru (stahování pozastaveno)…",
  "diagnostics.speed.running.diskPaused":
    "Zapisuje se do složek (stahování pozastaveno)…",
  "diagnostics.speed.running.networkPaused":
    "Stahuje se testovací soubor (stahování pozastaveno)…",
  "diagnostics.speed.server.title": "News server",
  "diagnostics.speed.server.note":
    "Připojí se jako test připojení, poté stáhne až 40 článků nedávné úlohy až přes 4 připojení, nejvýše 10 sekund.",
  "diagnostics.speed.server.pick": "Server",
  "diagnostics.speed.server.off": "{name} (vypnuto)",
  "diagnostics.speed.server.test": "Otestovat server",
  "diagnostics.speed.disk.title": "Disky",
  "diagnostics.speed.disk.note":
    "Zapíše a synchronizuje až 32 MB do dočasného souboru ve složce nedokončených a ve složce dokončených, pak jej smaže.",
  "diagnostics.speed.disk.test": "Otestovat disky",
  "diagnostics.speed.network.title": "Síť",
  "diagnostics.speed.network.note":
    "Stáhne veřejný testovací soubor přes odchozí proxy, nejvýše 64 MB. Ponecháte-li adresu prázdnou, test se přeskočí.",
  "diagnostics.speed.network.url": "Adresa testovacího souboru",
  "diagnostics.speed.network.url.none":
    "Není nastavena žádná adresa: test sítě se přeskočí.",
  "diagnostics.speed.network.test": "Otestovat síť",
  "diagnostics.speed.network.skipped":
    "Není nastavena adresa testovacího souboru, test sítě proto byl přeskočen. Zadejte adresu souboru ke stažení, nebo test vynechejte.",
  "diagnostics.speed.state.done": "Hotovo",
  "diagnostics.speed.state.failed": "Selhalo",
  "diagnostics.speed.state.cancelled": "Zrušeno",
  "diagnostics.speed.state.skipped": "Přeskočeno",
  "diagnostics.speed.state.ago": "{state} {ago}",
  "diagnostics.speed.state.paused": "{state}, stahování bylo pozastaveno",
  "diagnostics.speed.kv.download": "Stahování",
  "diagnostics.speed.kv.perConnection": "Na připojení ({count})",
  "diagnostics.speed.kv.articles": "Články",
  "diagnostics.speed.kv.articlesValue": "{articles} za {seconds}, {size}",
  "diagnostics.speed.kv.articlesMissing":
    "{articles} za {seconds}, {size}, chybí {missing}",
  "diagnostics.speed.kv.connect": "Připojení a přihlášení",
  "diagnostics.speed.kv.write": "Zápis, {folder}",
  "diagnostics.speed.kv.writeError": "nelze zapisovat: {error}",
  "diagnostics.speed.kv.writeValue": "{rate}, synchronizace {ms} ms",
  "diagnostics.speed.kv.firstByte": "První bajt",
  "diagnostics.speed.kv.firstByteValue": "{ms} ms",
  "diagnostics.speed.kv.firstByteProxy": "{ms} ms, přes {proxy}",
  "diagnostics.speed.kv.transferred": "Přeneseno",
  "diagnostics.speed.kv.transferredValue": "{size} za {seconds}",
  "diagnostics.speed.kv.transferredCapped":
    "{size} za {seconds} (zastaveno na limitu)",
  "diagnostics.speed.seconds": "{seconds} s",
  "diagnostics.speed.running.http": "Stahuje se adresa…",
  "diagnostics.speed.running.httpPaused":
    "Stahuje se adresa (stahování pozastavena)…",
  "diagnostics.speed.running.remote": "Čte se ze vzdáleného zdroje…",
  "diagnostics.speed.running.remotePaused":
    "Čte se ze vzdáleného zdroje (stahování pozastavena)…",
  "diagnostics.speed.http.title": "Webová adresa",
  "diagnostics.speed.http.note":
    "Stáhne zadanou adresu stejně jako webové stahování: přes jeho proxy, pravidla adres a uložená přihlášení. Přečte nejvýše 64 MB za 15 sekund, nic nezapisuje a do statistik se nezapočítává. Žádná adresa se nevolí za vás.",
  "diagnostics.speed.http.url": "Adresa ke stažení",
  "diagnostics.speed.http.test": "Otestovat adresu",
  "diagnostics.speed.remote.title": "Vzdálený zdroj",
  "diagnostics.speed.remote.note":
    "Přečte největší soubor ve složce zdroje, nejvýše 64 MB za 15 sekund, a použije jeden z přenosů zdroje. Nic se nezapisuje a nic se nezapočítává do statistik.",
  "diagnostics.speed.remote.none": "Není nastaven žádný vzdálený zdroj.",
  "diagnostics.speed.remote.pick": "Vzdálený zdroj",
  "diagnostics.speed.remote.test": "Otestovat zdroj",
  "diagnostics.speed.unsupported":
    "Debridové služby a BitTorrent nemají test rychlosti: věrohodné číslo vyžaduje soubor nebo swarm, který si vyberete sami.",
  "diagnostics.speed.kv.target": "Testováno",
  "diagnostics.speed.note.no_articles":
    "Nebyly k dispozici žádné články ke stažení; změřilo se jen připojení.",
  "diagnostics.speed.note.no_job":
    "V historii zatím není žádná úloha s články, proto se změřilo jen připojení. Přidejte úlohu a test zopakujte.",
  "diagnostics.speed.code.not_supported":
    "Pro {protocol} neexistuje test rychlosti.",
  "diagnostics.speed.code.target_required": "Vyberte, co testovat.",
  "diagnostics.speed.code.target_invalid":
    "Adresa musí být adresa http nebo https.",
  "diagnostics.speed.code.no_such_target":
    "Tento server nebo zdroj už neexistuje.",
  "diagnostics.speed.code.invalid": "Požadavek nelze provést.",
  "diagnostics.speed.code.busy":
    "Test rychlosti už běží. Počkejte, až skončí, nebo ho zrušte.",
  "diagnostics.speed.code.slots_busy":
    "Stahování využívají všechna připojení, která tento protokol povoluje, proto se test nespustil. Zkuste to znovu, až skončí.",
  "diagnostics.speed.code.unavailable": "Tento test není k dispozici.",
  "diagnostics.speed.code.connect_failed": "Nepodařilo se připojit: {reason}.",
  "diagnostics.speed.code.no_articles":
    "Nepodařilo se stáhnout žádný článek: {reason}.",
  "diagnostics.speed.code.fetch_failed": "Stažení se nezdařilo: {reason}.",
  "diagnostics.speed.code.http_status": "Server odpověděl stavem {status}.",
  "diagnostics.speed.code.empty": "Nic se nepřijalo.",
  "diagnostics.speed.code.no_file":
    "Vzdálený zdroj neobsahuje žádný soubor ke čtení.",
  "diagnostics.speed.code.failed": "Test se nezdařil.",
  "diagnostics.speed.reason.timeout": "vypršel časový limit připojení",
  "diagnostics.speed.reason.dns_failed": "název hostitele nebyl nalezen",
  "diagnostics.speed.reason.connection_refused": "připojení bylo odmítnuto",
  "diagnostics.speed.reason.tls_failed": "zabezpečené připojení selhalo",
  "diagnostics.speed.reason.connection_lost": "připojení se přerušilo",
  "diagnostics.speed.reason.auth_failed": "přihlášení bylo odmítnuto",
  "diagnostics.speed.reason.blocked_address":
    "soukromé adresy jsou blokovány (viz nastavení webového stahování)",
  "diagnostics.speed.reason.articles_missing": "server už články nemá",
  "diagnostics.speed.reason.failed": "došlo k chybě",
} satisfies Record<keyof typeof health, string>;
