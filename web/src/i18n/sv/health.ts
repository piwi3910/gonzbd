import type { health } from "../en/health.ts";

// Swedish. Typed against the English keys: a key missing here fails tsc.
export const svHealth = {
  "shell.update.title": "Uppdatering tillgänglig",
  "shell.update.reload": "Läs in igen",
  "shell.update.body":
    "En ny version av Gonzo är redo. Läs in sidan igen för att använda den; nedladdningarna fortsätter.",
  "settings.appSection.install.installed":
    "Gonzo är installerat på den här enheten",
  "settings.appSection.install.ios":
    "Tryck på Dela i Safari och välj Lägg till på hemskärmen",
  "settings.appSection.install.prompt":
    "Lägger till Gonzo bland enhetens appar, med ett eget fönster",
  "settings.appSection.installButton": "Installera appen",
  "settings.appSection.install.started": "Gonzo installeras",
  "settings.appSection.install.failed": "Kunde inte installera appen",
  "diagnostics.health.title": "Systemhälsa",
  "diagnostics.health.sub":
    "Inställningar som krockar, exponerar data eller bromsar nedladdningarna",
  "diagnostics.health.attention": "{count} att titta på",
  "diagnostics.health.ok": "Inga problem",
  "diagnostics.health.checked": "Disk och klocka kontrollerades {ago}",
  "diagnostics.health.recheck": "Kontrollera igen",
  "diagnostics.health.checking": "Kontrollerar…",
  "diagnostics.health.findings.aria": "Fynd",
  "diagnostics.health.nothing": "Inget att åtgärda. Kontrollerade {checks}.",
  "diagnostics.health.fine": "I ordning: {checks}.",
  "diagnostics.health.pending":
    "Disk- och klockkontrollerna har inte körts ännu. De blir klara inom några sekunder efter start.",
  "diagnostics.health.badge":
    "{count, plural, one {# hälsoproblem} other {# hälsoproblem}}",
  "diagnostics.health.badge.title":
    "Öppna systemhälsokontrollerna under Diagnostik",
  "diagnostics.health.severity.info": "Notering",
  "diagnostics.health.severity.warning": "Varning",
  "diagnostics.health.severity.error": "Fel",
  "diagnostics.health.check.servers": "servrar",
  "diagnostics.health.check.servers_tls": "serverkryptering",
  "diagnostics.health.check.servers_setup": "serverinställningar",
  "diagnostics.health.check.folders_writable": "mappar går att skriva till",
  "diagnostics.health.check.folders_distinct": "mappar överlappar inte",
  "diagnostics.health.check.disk_speed": "diskens skrivhastighet",
  "diagnostics.health.check.folders_filesystem":
    "ett filsystem för publicering",
  "diagnostics.health.check.hardlinks_filesystem": "hårda länkar",
  "diagnostics.health.check.connections_for_line": "anslutningar för linjen",
  "diagnostics.health.check.clock": "klocka",
  "diagnostics.health.check.tls_verify": "certifikatkontroll",
  "diagnostics.health.check.destinations_tls":
    "certifikatkontroller för säkerhetskopior",
  "diagnostics.health.fix.servers": "Öppna Servrar",
  "diagnostics.health.fix.storage": "Öppna lagringsinställningarna",
  "diagnostics.health.fix.pp": "Öppna inställningarna för efterbearbetning",
  "diagnostics.health.fix.backup": "Öppna mål för säkerhetskopior",
  "diagnostics.health.fix.general": "Öppna de allmänna inställningarna",
  "diagnostics.health.fix.network": "Öppna nätverksinställningarna",
  "diagnostics.health.fix.speed": "Kör ett serverhastighetstest",
  "diagnostics.health.folder.incomplete": "incomplete-mappen",
  "diagnostics.health.folder.complete": "complete-mappen",
  "diagnostics.health.folder.temp": "temporära mappen",
  "diagnostics.health.folderAt": "{folder} ({path})",
  "diagnostics.health.folderPair": "{a} och {b}",
  "diagnostics.health.folderError": "{folder}: {error}",
  "diagnostics.health.connections":
    "{count, plural, one {# anslutning} other {# anslutningar}}",
  "diagnostics.health.servers_none.title": "Inga servrar är konfigurerade",
  "diagnostics.health.servers_none.detail":
    "Utan nyhetsserver går inget att ladda ned. Lägg till servern från din Usenet-leverantör.",
  "diagnostics.health.servers_all_off.title": "Ingen server är påslagen",
  "diagnostics.health.servers_all_off.detail":
    "Alla servrar är inaktiverade eller saknar anslutningar, så köade jobb kan inte laddas ned.",
  "diagnostics.health.servers_only_fallback.title":
    "Bara reservservrar är påslagna",
  "diagnostics.health.servers_only_fallback.detail":
    "Reservservrar tillfrågas bara om artiklar som de primära servrarna inte kunde leverera. Slå på eller lägg till en primär server.",
  "diagnostics.health.servers_no_tls.title": "Alla servrar använder inte TLS",
  "diagnostics.health.servers_no_tls.detail":
    "{names} {count, plural, one {ansluter} other {ansluter}} utan TLS, så användarnamnet, lösenordet och varje artikel går okrypterade över nätverket. Slå på TLS och använd leverantörens TLS-port, ofta 563.",
  "diagnostics.health.server_no_username.title":
    "En server saknar användarnamn",
  "diagnostics.health.server_no_username.detail":
    "{names} {count, plural, one {saknar} other {saknar}} användarnamn. De flesta leverantörer kräver ett; utan det misslyckas anslutningen oftast.",
  "diagnostics.health.server_few_connections.title":
    "En server tillåter få anslutningar",
  "diagnostics.health.server_few_connections.detail":
    "{names} {count, plural, one {tillåter} other {tillåter}} färre än {limit} anslutningar. Det stämmer för en liten kvot; med en större kvot bör du höja värdet så att linjen kan utnyttjas fullt. Taket är inget mål: Gonzo bestämmer hur många som används.",
  "diagnostics.health.server_low_retention.title":
    "En server har kort lagringstid",
  "diagnostics.health.server_low_retention.detail":
    "{names} {count, plural, one {är} other {är}} inställd på mindre än {days} dagars lagringstid. Om hoppa över inte är påslaget används värdet bara för att ordna servrarna, men äldre inlägg finns troligen inte kvar.",
  "diagnostics.health.backup_no_verify.title":
    "Ett mål för säkerhetskopior verifierar inte sitt certifikat",
  "diagnostics.health.backup_no_verify.detail":
    "{names} {count, plural, one {godtar} other {godtar}} vilket certifikat som helst, så vem som helst på vägen kan läsa eller byta ut säkerhetskopiorna som skickas dit. Fäst certifikatets fingeravtryck eller använd ett certifikat som systemet litar på och slå sedan på verifieringen igen.",
  "diagnostics.health.tls_verify_off.title": "Certifikatkontrollen är avstängd",
  "diagnostics.health.tls_verify_off.detail":
    "Certifikat kontrolleras inte för {names} (Inställningar, Nätverk). Någon på vägen kan läsa eller ersätta dessa anrop. Nåla fast målets certifikat eller installera ett betrott och slå på kontrollen igen.",
  "diagnostics.health.folders_overlap.title": "Mappar överlappar",
  "diagnostics.health.folders_overlap.detail":
    "{pairs}: samma mapp, eller så ligger den ena i den andra. Rensning av den ena kan då nå den andras filer; ge varje mapp en egen plats.",
  "diagnostics.health.folder_unwritable.title":
    "Det går inte att skriva till en mapp",
  "diagnostics.health.folder_unwritable.detail":
    "{items}. Jobb kan inte laddas ned eller publiceras dit. Kontrollera att den finns och att gonzos användare får skriva till den.",
  "diagnostics.health.folder_very_slow.title":
    "{folder} skrivs till mycket långsamt",
  "diagnostics.health.folder_very_slow.detail":
    "En kort synkad skrivning till {path} höll {rate}. Nedladdningar kan inte skrivas snabbare än så. Peka mappen mot en lokal disk eller SSD; en nätverksresurs eller ett SD-kort är den vanliga orsaken.",
  "diagnostics.health.folder_slow.title": "{folder} skrivs till långsamt",
  "diagnostics.health.folder_slow.detail":
    "En kort synkad skrivning till {path} höll {rate}. Om nedladdningarna ligger under din linjehastighet kan du köra disktestet på sidan Diagnostik.",
  "diagnostics.health.folder_slow.detailLine":
    "En kort synkad skrivning till {path} höll {rate} medan den uppmätta linjehastigheten är {line}. Om nedladdningarna ligger under din linjehastighet kan du köra disktestet på sidan Diagnostik.",
  "diagnostics.health.folders_split_filesystem.title":
    "Mapparna incomplete och complete ligger på olika filsystem",
  "diagnostics.health.folders_split_filesystem.detail":
    "Klara jobb kan inte flyttas på plats med en namnändring. Gonzo kopierar dem, kontrollerar kopian och publicerar den sedan, vilket tar extra tid och ungefär ett jobbs ytterligare lediga utrymme. Lägg båda mapparna på ett filsystem för att publicera med en namnändring.",
  "diagnostics.health.hardlinks_split_filesystem.title":
    "Hårda länkar är på, men mapparna ligger på olika filsystem",
  "diagnostics.health.hardlinks_split_filesystem.detail":
    "För att hårdlänka verifierade filer till målmappen måste båda mapparna ligga på ett filsystem, så inställningen gör ingenting här ({error}). Lägg mapparna på ett filsystem eller slå av hårda länkar.",
  "diagnostics.health.connections_too_few.title":
    "För få anslutningar för linjehastigheten",
  "diagnostics.health.connections_too_few.detail":
    "Den uppmätta linjehastigheten är {line}. Med {total} tillåtna och {basis} behövs ungefär {need} för att fylla den. Höj kvoten om leverantören ger dig fler, eller godta att nedladdningarna ligger under linjen.",
  "diagnostics.health.connections_too_few.assumed":
    "där en anslutning antas klara ungefär {rate} (ett antagande; ett serverhastighetstest mäter det)",
  "diagnostics.health.connections_too_few.measured":
    "där ett servertest mätte ungefär {rate} per anslutning",
  "diagnostics.health.clock_unknown.title": "Klockan kunde inte jämföras",
  "diagnostics.health.clock_unknown.detail":
    "Ingen server eller webbadress svarade med sin tid ({error}), så klockan kontrollerades inte.",
  "diagnostics.health.clock_off.title": "Klockan går fel",
  "diagnostics.health.clock_far_off.title": "Klockan går mycket fel",
  "diagnostics.health.clock.detailAhead":
    "Den här maskinens klocka ligger {offset} före {source}. Certifikat, scheman och datumen för RSS-poster beror på den; ställ in tidssynkronisering (NTP) på värden.",
  "diagnostics.health.clock.detailBehind":
    "Den här maskinens klocka ligger {offset} efter {source}. Certifikat, scheman och datumen för RSS-poster beror på den; ställ in tidssynkronisering (NTP) på värden.",
  "diagnostics.speed.title": "Hastighetstester",
  "diagnostics.speed.sub":
    "Mät en server, diskarna och nätverket på begäran. Ett test körs åt gången, varje test är begränsat i tid och byte och kan avbrytas.",
  "diagnostics.speed.running": "Pågår",
  "diagnostics.speed.idle": "Inaktiv",
  "diagnostics.speed.cancel": "Avbryt testet",
  "diagnostics.speed.pause": "Pausa nedladdningar under testet",
  "diagnostics.speed.pause.hint":
    "Nedladdningarna återupptas när testet är klart. Är det av pausas inget och siffrorna inkluderar det som pågående nedladdningar använder.",
  "diagnostics.speed.running.server": "Laddar ned artiklar från servern…",
  "diagnostics.speed.running.disk": "Skriver till mapparna…",
  "diagnostics.speed.running.network": "Laddar ned testfilen…",
  "diagnostics.speed.running.serverPaused":
    "Laddar ned artiklar från servern (nedladdningar pausade)…",
  "diagnostics.speed.running.diskPaused":
    "Skriver till mapparna (nedladdningar pausade)…",
  "diagnostics.speed.running.networkPaused":
    "Laddar ned testfilen (nedladdningar pausade)…",
  "diagnostics.speed.server.title": "Nyhetsserver",
  "diagnostics.speed.server.note":
    "Ansluter som anslutningstestet och laddar sedan ned upp till 40 artiklar från ett färskt jobb över upp till 4 anslutningar, i högst 10 sekunder.",
  "diagnostics.speed.server.pick": "Server",
  "diagnostics.speed.server.off": "{name} (av)",
  "diagnostics.speed.server.test": "Testa server",
  "diagnostics.speed.disk.title": "Diskar",
  "diagnostics.speed.disk.note":
    "Skriver och synkar upp till 32 MB till en temporär fil i mappen incomplete och i mappen complete och raderar den sedan.",
  "diagnostics.speed.disk.test": "Testa diskar",
  "diagnostics.speed.network.title": "Nätverk",
  "diagnostics.speed.network.note":
    "Laddar ned en offentlig testfil via den utgående proxyn, högst 64 MB. Lämna adressen tom för att hoppa över testet.",
  "diagnostics.speed.network.url": "Testfilens adress",
  "diagnostics.speed.network.url.none":
    "Ingen adress är angiven: nätverkstestet hoppas över.",
  "diagnostics.speed.network.test": "Testa nätverk",
  "diagnostics.speed.network.skipped":
    "Ingen adress till testfil är angiven, så nätverkstestet hoppades över. Ange adressen till en fil att ladda ned, eller utelämna testet.",
  "diagnostics.speed.state.done": "Klart",
  "diagnostics.speed.state.failed": "Misslyckades",
  "diagnostics.speed.state.cancelled": "Avbrutet",
  "diagnostics.speed.state.skipped": "Överhoppat",
  "diagnostics.speed.state.ago": "{state} {ago}",
  "diagnostics.speed.state.paused": "{state}, nedladdningarna var pausade",
  "diagnostics.speed.kv.download": "Nedladdning",
  "diagnostics.speed.kv.perConnection": "Per anslutning ({count})",
  "diagnostics.speed.kv.articles": "Artiklar",
  "diagnostics.speed.kv.articlesValue": "{articles} på {seconds}, {size}",
  "diagnostics.speed.kv.articlesMissing":
    "{articles} på {seconds}, {size}, {missing} saknas",
  "diagnostics.speed.kv.connect": "Anslut och logga in",
  "diagnostics.speed.kv.write": "Skrivning, {folder}",
  "diagnostics.speed.kv.writeError": "kan inte skriva: {error}",
  "diagnostics.speed.kv.writeValue": "{rate}, synk {ms} ms",
  "diagnostics.speed.kv.firstByte": "Första byte",
  "diagnostics.speed.kv.firstByteValue": "{ms} ms",
  "diagnostics.speed.kv.firstByteProxy": "{ms} ms, via {proxy}",
  "diagnostics.speed.kv.transferred": "Överfört",
  "diagnostics.speed.kv.transferredValue": "{size} på {seconds}",
  "diagnostics.speed.kv.transferredCapped":
    "{size} på {seconds} (stoppades vid gränsen)",
  "diagnostics.speed.seconds": "{seconds} s",
  "diagnostics.speed.running.http": "Hämtar adressen…",
  "diagnostics.speed.running.httpPaused":
    "Hämtar adressen (nedladdningar pausade)…",
  "diagnostics.speed.running.remote": "Läser från fjärrkällan…",
  "diagnostics.speed.running.remotePaused":
    "Läser från fjärrkällan (nedladdningar pausade)…",
  "diagnostics.speed.http.title": "Webbadress",
  "diagnostics.speed.http.note":
    "Hämtar adressen du anger på samma sätt som en webbnedladdning: via dess proxy, adressregler och sparade inloggningar. Högst 64 MB läses på 15 sekunder, inget skrivs och det räknas inte i statistiken. Ingen adress väljs åt dig.",
  "diagnostics.speed.http.url": "Adress att hämta",
  "diagnostics.speed.http.test": "Testa adress",
  "diagnostics.speed.remote.title": "Fjärrkälla",
  "diagnostics.speed.remote.note":
    "Läser den största filen i källans mapp, högst 64 MB på 15 sekunder, med en av källans överföringar. Inget skrivs och inget räknas i statistiken.",
  "diagnostics.speed.remote.none": "Ingen fjärrkälla är inställd.",
  "diagnostics.speed.remote.pick": "Fjärrkälla",
  "diagnostics.speed.remote.test": "Testa källa",
  "diagnostics.speed.unsupported":
    "Debrid-tjänster och BitTorrent har inget hastighetstest: ett ärligt värde kräver en fil eller en svärm som du själv väljer.",
  "diagnostics.speed.kv.target": "Testat",
  "diagnostics.speed.note.no_articles":
    "Det fanns inga artiklar att ladda ned; bara anslutningen mättes.",
  "diagnostics.speed.note.no_job":
    "Det finns ännu inget jobb med artiklar i historiken, så bara anslutningen mättes. Lägg till ett jobb och kör testet igen.",
  "diagnostics.speed.code.not_supported":
    "Det finns inget hastighetstest för {protocol}.",
  "diagnostics.speed.code.target_required": "Välj vad som ska testas.",
  "diagnostics.speed.code.target_invalid":
    "Adressen måste vara en http- eller https-adress.",
  "diagnostics.speed.code.no_such_target":
    "Servern eller källan finns inte längre.",
  "diagnostics.speed.code.invalid": "Begäran kan inte köras.",
  "diagnostics.speed.code.busy":
    "Ett hastighetstest pågår redan. Vänta tills det är klart eller avbryt det.",
  "diagnostics.speed.code.slots_busy":
    "Nedladdningar använder alla anslutningar som protokollet tillåter, så testet kördes inte. Försök igen när de är klara.",
  "diagnostics.speed.code.unavailable": "Det här testet är inte tillgängligt.",
  "diagnostics.speed.code.connect_failed":
    "Det gick inte att ansluta: {reason}.",
  "diagnostics.speed.code.no_articles":
    "Ingen artikel kunde laddas ned: {reason}.",
  "diagnostics.speed.code.fetch_failed": "Hämtningen misslyckades: {reason}.",
  "diagnostics.speed.code.http_status": "Servern svarade {status}.",
  "diagnostics.speed.code.empty": "Ingenting togs emot.",
  "diagnostics.speed.code.no_file":
    "Fjärrkällan innehåller ingen fil att läsa.",
  "diagnostics.speed.code.failed": "Testet misslyckades.",
  "diagnostics.speed.reason.timeout": "anslutningen gick ut",
  "diagnostics.speed.reason.dns_failed": "värdnamnet hittades inte",
  "diagnostics.speed.reason.connection_refused": "anslutningen nekades",
  "diagnostics.speed.reason.tls_failed": "den säkra anslutningen misslyckades",
  "diagnostics.speed.reason.connection_lost": "anslutningen bröts",
  "diagnostics.speed.reason.auth_failed": "inloggningen nekades",
  "diagnostics.speed.reason.blocked_address":
    "privata adresser är blockerade (se inställningarna för webbnedladdningar)",
  "diagnostics.speed.reason.articles_missing":
    "servern har inte artiklarna kvar",
  "diagnostics.speed.reason.failed": "ett fel uppstod",
} satisfies Record<keyof typeof health, string>;
