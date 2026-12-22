import type { servers } from "../en/servers.ts";

// Swedish. Typed against the English keys: a key missing here fails tsc.
export const svServers = {
  "servers.page.eyebrow": "Källor",
  "servers.page.title": "Servrar",
  "servers.page.sub":
    "{servers, plural, one {# server} other {# servrar}} · {conns} anslutningar tillåtna · justerare {tuner, select, on {på} other {av}} · artiklar som saknas provas igen på reservservrar efter prioritet",
  "servers.page.import": "Importera från SABnzbd",
  "servers.page.testAll": "Testa alla",
  "servers.page.add": "Lägg till server",
  "servers.page.loading": "Läser in servrar",
  "servers.page.empty.title": "Inga servrar ännu",
  "servers.page.empty.description":
    "Lägg till din Usenet-leverantör för att börja ladda ned.",
  "servers.page.error.delete": "Det gick inte att radera {name}: {error}",
  "servers.page.error.deleteAccount":
    "Det gick inte att radera kontot {name}: {error}",
  "servers.page.error.change": "Det gick inte att ändra {name}: {error}",
  "servers.page.delete.server.title": "Radera den här servern?",
  "servers.page.delete.server.confirm": "Radera server",
  "servers.page.delete.server.body":
    "tas bort. Jobb som redan har laddats ned påverkas inte.",
  "servers.page.delete.account.title": "Radera det här kontot?",
  "servers.page.delete.account.confirm": "Radera konto",
  "servers.page.delete.account.bodyBefore": "Kontot",
  "servers.page.delete.account.bodyAfter":
    "tas bort. Dess servrar finns kvar och var och en använder sin egen anslutningsgräns.",
  "servers.serverCard.primary": "Primär",
  "servers.serverCard.fallback": "Reserv",
  "servers.serverCard.noTls": "Ingen TLS",
  "servers.serverCard.priority": "Prioritet {n}",
  "servers.serverCard.required": "Obligatorisk",
  "servers.serverCard.optional": "Valfri",
  "servers.serverCard.group": "Grupp {name}",
  "servers.serverCard.skipped": "Hoppad över",
  "servers.serverCard.down": "Nere",
  "servers.replies.title": "Serversvar",
  "servers.replies.line": "Fel: {top} ×{count} den senaste timmen",
  "servers.replies.lineMore":
    "Fel: {top} ×{count} den senaste timmen, och {more, plural, one {# annat svar} other {# andra svar}}",
  "servers.replies.details": "Detaljer",
  "servers.replies.hide": "Dölj",
  "servers.replies.col.reply": "Svar",
  "servers.replies.col.what": "Vad det betyder",
  "servers.replies.col.hour": "Senaste timmen",
  "servers.replies.col.total": "Sedan start",
  "servers.replies.col.last": "Senast sett",
  "servers.replies.erroring": "Fel",
  "servers.replies.kind.not_found": "hittades inte",
  "servers.replies.kind.removed": "borttagen",
  "servers.replies.kind.error": "fel",
  "servers.replies.kind.connection": "anslutning",
  "servers.replies.explain.400":
    "Servern stängs ned eller ber om ett nytt försök senare (tjänsten är tillfälligt otillgänglig).",
  "servers.replies.explain.411":
    "Servern har inte artikeln (ingen sådan nyhetsgrupp eller artikel).",
  "servers.replies.explain.423":
    "Servern har inte artikeln (ingen artikel med det numret).",
  "servers.replies.explain.430":
    "Servern har inte artikeln: den har gått ut eller togs aldrig emot.",
  "servers.replies.explain.451":
    "Borttagen av juridiska skäl: leverantören har tagit bort artikeln (en takedown). En annan leverantör kan fortfarande ha den.",
  "servers.replies.explain.480": "Servern ber om inloggning innan den svarar.",
  "servers.replies.explain.481":
    "Servern avvisade användarnamnet eller lösenordet.",
  "servers.replies.explain.482":
    "Inloggningen avvisades: kontot är blockerat eller autentiseringen skedde i fel ordning.",
  "servers.replies.explain.502":
    "Servern avvisade anslutningen eller inloggningen: för många anslutningar för kontot, eller så är kontot inte tillåtet.",
  "servers.replies.explain.503":
    "Servern kan inte betjäna just nu (programfel eller en funktion som den inte stöder).",
  "servers.replies.explain.other":
    "Servern svarade med en kod som gonzbd inte känner till; dess egen text visas.",
  "servers.replies.explain.timeout":
    "Servern svarade inte i tid (tidsgräns överskriden).",
  "servers.replies.explain.reset":
    "Anslutningen återställdes eller bröts av servern eller nätverket.",
  "servers.replies.explain.refused":
    "Servern avvisade anslutningen: kontrollera värd och port.",
  "servers.replies.explain.tls":
    "Den säkra (TLS) anslutningen misslyckades: kontrollera certifikatet och TLS-inställningen.",
  "servers.replies.explain.dns": "Värdnamnet gick inte att slå upp.",
  "servers.replies.explain.eof":
    "Servern stängde anslutningen mitt i ett svar.",
  "servers.serverCard.healthy": "Frisk",
  "servers.serverCard.enable": "Aktivera {name}",
  "servers.serverCard.speed": "Hastighet",
  "servers.serverCard.latency": "Latens p95",
  "servers.serverCard.ms": "{n} ms",
  "servers.serverCard.missing": "Saknas",
  "servers.serverCard.recovered": "Återskapade",
  "servers.serverCard.articles": "{n} art.",
  "servers.serverCard.today": "Idag",
  "servers.serverCard.connections": "Anslutningar",
  "servers.serverCard.connections.tuner": "Anslutningar · justerare: {word}",
  "servers.serverCard.connections.fallback":
    "Anslutningar · används bara för artiklar som saknas",
  "servers.serverCard.quotaUsed": "Kvoten är förbrukad.",
  "servers.serverCard.forecast":
    "{when} · {days} dagar kvar vid {rate} per dag",
  "servers.serverCard.forecast.renews": "Förnyas innan den tar slut",
  "servers.serverCard.forecast.runsOut": "Tar slut {date}",
  "servers.serverCard.test.aria": "Testa {name}",
  "servers.serverCard.edit.aria": "Redigera {name}",
  "servers.serverCard.tuningLog": "Justeringslogg",
  "servers.serverCard.tuningLog.aria": "Justeringslogg för {name}",
  "servers.serverCard.more": "Mer för {name}",
  "servers.serverCard.requiredNote":
    "Den är obligatorisk: nedladdningarna är pausade tills den svarar.",
  "servers.model.cost.block": "Blockkostnad · {amount}",
  "servers.model.cost.blockFor": "Blockkostnad · {amount} för {size}",
  "servers.model.cost.blockUsed": "{perGb} / GiB · {used} använt",
  "servers.model.cost.monthly": "Månadskostnad · {amount}",
  "servers.model.cost.fullQuota": "{perGb} / GiB vid full kvot",
  "servers.model.tuner.starting": "startar",
  "servers.model.tuner.probing": "provar",
  "servers.model.tuner.holding": "håller",
  "servers.model.tuner.settled": "stabil",
  "servers.model.tuner.idle": "väntar på arbete",
  "servers.model.tuner.pinned": "fäst",
  "servers.model.tuner.at": "{word} vid {n}",
  "servers.model.decision.start": "start",
  "servers.model.decision.cap": "tak",
  "servers.model.decision.pin": "fäst",
  "servers.model.decision.auto": "auto",
  "servers.model.decision.grow": "öka",
  "servers.model.decision.shrink": "minska",
  "servers.model.decision.hold": "håll",
  "servers.model.down.retryNow": "Försöker igen nu.",
  "servers.model.down.retryIn": "Nästa försök om {time}.",
  "servers.model.down.failed": "Anslutningen misslyckades",
  "servers.model.down.askedNow": "Frågade igen nu.",
  "servers.model.down.askedAt": "Frågade igen {at}, om {time}.",
  "servers.model.down.skipped":
    "Valfri server, hoppad över sedan {since} efter {failures, plural, one {# misslyckande} other {# misslyckanden}}. {when}",
  "servers.model.down.body":
    "Nere sedan {since} efter {failures, plural, one {# misslyckande} other {# misslyckanden}}. {retry} Kontrollera användarnamn och lösenord, eller kontots utgångsdatum.",
  "servers.model.quota.block": "Blockkvot · ingen återställning",
  "servers.model.quota": "Kvot",
  "servers.model.quota.period":
    "{period, select, daily {Daglig kvot} weekly {Veckokvot} other {Månadskvot}}",
  "servers.model.quota.periodReset":
    "{period, select, daily {Daglig kvot} weekly {Veckokvot} other {Månadskvot}} · återställs {reset}",
  "servers.testAlert.dns": "Servern hittades inte",
  "servers.testAlert.tcp": "Det gick inte att ansluta",
  "servers.testAlert.proxy": "Proxyn misslyckades",
  "servers.testAlert.tls": "Den säkra anslutningen misslyckades",
  "servers.testAlert.auth": "Autentiseringen misslyckades",
  "servers.testAlert.failed": "Testet misslyckades",
  "servers.testAlert.error": "Testet kunde inte köras",
  "servers.testAlert.testing": "Testar anslutningen…",
  "servers.testAlert.connected": "Ansluten",
  "servers.testAlert.connectedIn": "Ansluten på {ms} ms",
  "servers.testAlert.pipelining.ok":
    "Pipelining: stöds (använt djup: {depth}).",
  "servers.testAlert.pipelining.no":
    "Pipelining: stöds inte (använt djup: {depth}).",
  "servers.endpoints.pipeline.ok": "Pipeliningdjup {depth}",
  "servers.endpoints.pipeline.lowered":
    "Pipelining stöds inte: djup {depth} av {configured}. {reason}",
  "servers.testAlert.noRetention": "Servern anger inte sin lagringstid.",
  "servers.testAlert.retention":
    "Lagringstid: {days, plural, one {# dag} other {# dagar}}.",
  "servers.testAlert.used":
    "Använde {family}{address}{asSet, select, yes {, som inställt} other {}}",
  "servers.testAlert.familySet": "Adressfamiljen är satt till {family}",
  "servers.testAlert.proxyUsed": "Via SOCKS5-proxyn {proxy}",
  "servers.testAlert.noProxy": "Ingen proxy",
  "servers.testAlert.certExpired": "certifikatet gick ut {date}",
  "servers.testAlert.certValid": "certifikatet gäller till {date}",
  "servers.tunerCard.title": "Justerarens beslut · {name}",
  "servers.tunerCard.sub":
    "Mäts var {seconds} s med hysteres; åsidosättningar fäster antalet",
  "servers.tunerCard.pinned.aria": "Fästa anslutningar för {name}",
  "servers.tunerCard.set": "Ange",
  "servers.tunerCard.set.aria": "Fäst {name} vid så här många anslutningar",
  "servers.tunerCard.mode.aria": "Justeringsläge",
  "servers.tunerCard.mode.auto": "Auto",
  "servers.tunerCard.mode.pin": "Fäst",
  "servers.tunerCard.error.range": "Ange ett heltal från 1 till {max}",
  "servers.tunerCard.error.rangeNoCeiling": "Ange ett heltal från 1 till taket",
  "servers.tunerCard.notRunning":
    "Adaptiv justering körs inte för den här servern.",
  "servers.tunerCard.disabled":
    "Justeringen pausas medan den här servern är inaktiverad.",
  "servers.tunerCard.none": "Inga justeringsbeslut ännu.",
  "servers.tunerCard.table.aria": "Justeringsbeslut för {name}",
  "servers.tunerCard.col.time": "Tid",
  "servers.tunerCard.col.connections": "Anslutningar",
  "servers.tunerCard.col.decision": "Beslut",
  "servers.tunerCard.col.reason": "Orsak",
  "servers.tunerCard.col.goodput": "Nyttig genomströmning",
  "servers.tunerCard.fewer": "Visa färre",
  "servers.tunerCard.older": "Visa {count} äldre",
  "servers.accountsCard.title": "Delade konton",
  "servers.accountsCard.sub":
    "Poster som delar ett leverantörskonto delar på dess anslutningsutrymme",
  "servers.accountsCard.new": "Nytt konto",
  "servers.accountsCard.none":
    "Inga delade konton. Ge två poster för ett leverantörskonto samma utrymme genom att lägga till dem i ett konto.",
  "servers.accountsCard.meter": "{name} · {members}",
  "servers.accountsCard.noServers": "inga servrar ännu",
  "servers.accountsCard.connections": "{used} / {max} anslutningar",
  "servers.accountsCard.edit": "Redigera kontot {name}",
  "servers.accountsCard.error.name": "Kontonamn krävs",
  "servers.accountsCard.error.max":
    "Ett konto behöver en delad anslutningsgräns på minst 1",
  "servers.accountsCard.name": "Kontonamn",
  "servers.accountsCard.shared": "Delade anslutningar",
  "servers.accountsCard.shared.hint": "Alla dess poster tillsammans",
  "servers.accountsCard.members": "Servrar på det här kontot",
  "servers.accountsCard.addFirst": "Lägg först till en server.",
  "servers.accountsCard.save": "Spara konto",
  "servers.form.error.host": "Värdnamn krävs",
  "servers.form.error.port": "Porten måste vara mellan 1 och 65535",
  "servers.form.error.maxConns": "Minst en anslutning krävs",
  "servers.form.error.pipelineDepth": "Pipeliningdjupet måste vara minst 1",
  "servers.form.error.priority": "Prioriteten måste vara ett heltal",
  "servers.form.error.retention": "Lagringstiden kan inte vara negativ",
  "servers.form.error.providerGroup": "Gruppnamnet får vara högst 64 tecken",
  "servers.form.error.proxy":
    "Använd en socks5://-adress, till exempel socks5://proxy.lan:1080",
  "servers.form.error.accountName": "Kontonamn krävs",
  "servers.form.error.accountMax":
    "Ett konto behöver en delad anslutningsgräns på minst 1",
  "servers.form.error.costNegative": "Kostnaden kan inte vara negativ",
  "servers.form.error.currency":
    "Valutan måste vara en kod på tre bokstäver, till exempel USD",
  "servers.form.error.quotaNegative": "Kvoten kan inte vara negativ",
  "servers.form.error.quotaPeriod":
    "Välj daglig, veckovis eller månadsvis för en kvot",
  "servers.form.error.weekday": "Veckodagen måste vara söndag till lördag",
  "servers.form.error.monthDay": "Dagen i månaden måste vara mellan 1 och 28",
  "servers.serverForm.error.save": "Det gick inte att spara servern",
  "servers.serverForm.edit": "Redigera {name}",
  "servers.serverForm.description":
    "Sparas först efter ett godkänt test, om du inte sparar ändå",
  "servers.serverForm.saveChanges": "Spara ändringar",
  "servers.serverForm.saveServer": "Spara server",
  "servers.serverForm.saveAnyway": "Spara ändå",
  "servers.serverForm.name": "Visningsnamn",
  "servers.serverForm.host": "Värd",
  "servers.serverForm.port": "Port",
  "servers.serverForm.tls": "TLS med certifikatvalidering",
  "servers.serverForm.username": "Användarnamn",
  "servers.serverForm.password": "Lösenord",
  "servers.serverForm.password.stored":
    "Ett lösenord är sparat. Det kan inte visas igen. Skriv ett nytt för att ersätta det; lämna fältet orört för att behålla det.",
  "servers.serverForm.password.hint":
    "Lagras på den här servern och maskeras i gränssnittet; maskering är inte kryptering.",
  "servers.serverForm.password.show": "Visa",
  "servers.serverForm.password.hide": "Dölj",
  "servers.serverForm.maxConns": "Högst antal anslutningar",
  "servers.serverForm.maxConns.hint":
    "Ett tak; justeraren hittar det bästa antalet",
  "servers.serverForm.pipelineDepth": "Pipeliningdjup",
  "servers.serverForm.ipVersion": "Adressfamilj",
  "servers.serverForm.ipVersion.hint":
    "Automatiskt tar den som systemet föredrar. Välj en när den andra har en trasig route",
  "servers.serverForm.ipVersion.auto": "Automatiskt",
  "servers.serverForm.ipVersion.v4": "Endast IPv4",
  "servers.serverForm.ipVersion.v6": "Endast IPv6",
  "servers.serverForm.proxy": "SOCKS5-proxy",
  "servers.serverForm.proxy.placeholder": "Använd nyhetsserverns proxy",
  "servers.serverForm.proxy.hint":
    "socks5://[user:password@]host:port. Tomt använder nyhetsserverns proxy från Inställningar, om den är satt. TLS gäller hela vägen",
  "servers.serverForm.role": "Roll",
  "servers.serverForm.account": "Leverantörskonto",
  "servers.serverForm.account.hint":
    "Dela utrymme med andra poster för samma konto",
  "servers.serverForm.account.own": "Eget konto",
  "servers.serverForm.account.new": "Nytt delat konto…",
  "servers.serverForm.group": "Leverantörsgrupp",
  "servers.serverForm.group.hint":
    "Poster med samma grupp är en leverantör: en artikel som en av dem rapporterar som saknad efterfrågas inte hos de andra. Poster på ett delat konto är redan grupperade.",
  "servers.serverForm.whenDown": "När den inte kan nås",
  "servers.serverForm.whenDown.hint":
    "Obligatorisk pausar nedladdningarna tills den svarar igen. Valfri hoppar över den under en väntetid efter upprepade anslutningsfel.",
  "servers.serverForm.whenDown.normal": "Gå runt den",
  "servers.serverForm.whenDown.required": "Obligatorisk: pausa nedladdningar",
  "servers.serverForm.whenDown.optional": "Valfri: hoppa över den en stund",
  "servers.serverForm.quota": "Kvot",
  "servers.serverForm.quota.placeholder": "Ingen kvot",
  "servers.serverForm.retention": "Lagringstid (dagar)",
  "servers.serverForm.retention.hint":
    "Äldre artiklar efterfrågas hos den här servern efter de andra; 0 betyder okänd eller obegränsad",
  "servers.serverForm.skipRetention":
    "Hoppa över artiklar äldre än lagringstiden",
  "servers.serverForm.skipRetention.hint":
    "Av avgör lagringstiden bara ordningen. På efterfrågas aldrig en artikel som är äldre än serverns lagringstid, så förfrågningar som inte kan lyckas görs inte. Det kräver en lagringstid över 0.",
  "servers.serverForm.quotaUnit": "Kvotenhet",
  "servers.serverForm.quotaPeriod": "Kvotperiod",
  "servers.serverForm.period.none": "Ingen kvot",
  "servers.serverForm.period.block": "Block (ingen återställning)",
  "servers.serverForm.period.daily": "Daglig",
  "servers.serverForm.period.weekly": "Veckovis",
  "servers.serverForm.period.monthly": "Månadsvis",
  "servers.serverForm.resetsOn": "Återställs på",
  "servers.serverForm.resetsDay": "Återställs dag i månaden",
  "servers.serverForm.resetsDay.hint": "1 till 28",
  "servers.serverForm.priority": "Prioritet",
  "servers.serverForm.priority.hint": "Lägre tal provas först",
  "servers.serverForm.cost": "Kostnad",
  "servers.serverForm.cost.placeholder": "Ingen kostnad",
  "servers.serverForm.currency": "Valuta",
  "servers.serverForm.costPer": "Kostnaden är",
  "servers.serverForm.costPer.block": "Betalas en gång för kvoten",
  "servers.serverForm.costPer.month": "Betalas varje månad",
  "servers.endpoints.primaryLabel": "Etikett för den här adressen",
  "servers.endpoints.label": "Etikett",
  "servers.endpoints.label.hint":
    "Till exempel US eller EU. Visas bredvid adressen i statistiken",
  "servers.endpoints.row": "Alternativ adress {n}",
  "servers.endpoints.add": "Lägg till en alternativ adress",
  "servers.endpoints.hint":
    "Ett annat värdnamn eller en annan port för samma konto, till exempel den andra regionen. Används när den här misslyckas eller fungerar dåligt, inom samma anslutningsgräns",
  "servers.endpoints.makePrimary": "Gör till primär",
  "servers.endpoints.makePrimary.aria":
    "Gör till primär: alternativ adress {n}",
  "servers.endpoints.moveUp": "Flytta alternativ adress {n} upp",
  "servers.endpoints.moveDown": "Flytta alternativ adress {n} ned",
  "servers.endpoints.remove": "Ta bort alternativ adress {n}",
  "servers.endpoints.mode": "Hur adresserna används",
  "servers.endpoints.mode.failover": "Redundans",
  "servers.endpoints.mode.failover.hint":
    "Varje anslutning använder den första friska adressen. När den misslyckas eller fungerar tydligt sämre flyttas anslutningarna till nästa, och tillbaka när den första har svarat på sonder en stund",
  "servers.endpoints.mode.balance": "Lastbalansering",
  "servers.endpoints.mode.balance.hint":
    "Anslutningarna fördelas över de friska adresserna efter vad var och en levererar och hur ofta den felar. En ohälsosam adress får inga förrän en sond lyckas",
  "servers.endpoints.tuning": "Låt justeringen ändra adressernas ordning",
  "servers.endpoints.tuning.hint":
    "När ett alternativ har varit stadigt stabilare än det första eller har en tydligt högre överföringshastighet flyttar justeringen det först och noterar varför. Du kan ångra det, vilket också låter ordningen vara som den är",
  "servers.endpoints.spools": "Adresserna innehåller olika artiklar",
  "servers.endpoints.spools.hint":
    "Av för en leverantörs regioner: en artikel som en adress säger saknas efterfrågas inte hos de andra. Slå på när de är separata lager",
  "servers.endpoints.ceiling":
    "Anslutningsgränsen och kontots delade gräns räknar alla adresser tillsammans, även medan anslutningar flyttas mellan dem",
  "servers.endpoints.state.down": "Nere",
  "servers.endpoints.state.using": "I bruk",
  "servers.endpoints.state.balancing": "I rotation",
  "servers.endpoints.state.standby": "I beredskap",
  "servers.endpoints.weight": "Andel {pct}",
  "servers.endpoints.downSince":
    "Nere sedan {since}: {error}. Nästa sond {next}, {ok} i rad lyckades",
  "servers.endpoints.fig.connections": "Anslutningar",
  "servers.endpoints.fig.data": "Data",
  "servers.endpoints.fig.articles": "Artiklar",
  "servers.endpoints.fig.answers":
    "{ok} hittade, {missing} saknas, {failed} misslyckade",
  "servers.endpoints.fig.articles.title": "{pct} av svaren saknades",
  "servers.endpoints.fig.latency": "Latens p95",
  "servers.endpoints.stats.aria": "Adresser för {name}",
  "servers.endpoints.stats.failover": "Adresser, redundans",
  "servers.endpoints.stats.balance": "Adresser, lastbalansering",
  "servers.serverCard.endpoints.failover": "{n} adresser, redundans",
  "servers.serverCard.endpoints.balance": "{n} adresser, balanserade",
  "servers.form.error.endpointLabel": "Etiketten får vara högst 32 tecken",
  "servers.form.error.endpointTwice": "Den här adressen finns två gånger",
  "servers.replies.col.endpoint": "Adress",
  "servers.testAlert.endpoints.allOk": "Alla {n} adresser ansluter",
  "servers.testAlert.endpoints.failed": "{bad} av {n} adresser ansluter inte",
  "servers.testAlert.endpoints.row.ok": "ansluten på {ms} ms, {tls}. {message}",
  "servers.testAlert.endpoints.noTls": "ingen TLS",
  "servers.endpointTuner.title": "Adressordning för {name}",
  "servers.endpointTuner.sub":
    "Justeringen flyttar en adress först efter att den stadigt har varit bättre än den första under minst 15 minuter (tre mätningar): färre fel, stabilare eller en tydligt högre överföringshastighet. Varje flytt visar sina siffror",
  "servers.endpointTuner.none":
    "Justeringen har inte ändrat adressernas ordning",
  "servers.endpointTuner.locked":
    "Ordningen är låst: justeringen låter den vara som den är",
  "servers.endpointTuner.table.aria": "Ändringar av adressordningen för {name}",
  "servers.endpointTuner.col.order": "Ny ordning",
  "servers.endpointTuner.figure":
    "{name}: {requests} förfrågningar, {errors} fel, {speed} per anslutning, nere {downs} gånger",
  "servers.endpointTuner.undone": "Ångrad",
  "servers.endpointTuner.undo": "Ångra",
  "servers.endpointTuner.undo.aria":
    "Ångra den senaste omordningen av adresserna för {name}",
  "servers.hours.title": "Leverantörens timmar för {name}",
  "servers.hours.sub":
    "gonzbd jämför varje veckodag och timme med serverns övriga timmar under de senaste 4 veckorna. Veckodagar och timmar anges i schemats tidszon, {zone}",
  "servers.hours.server": "Server",
  "servers.hours.mode.label": "Leverantörens timmar för {name}",
  "servers.hours.mode.off": "Av",
  "servers.hours.mode.suggest": "Endast förslag",
  "servers.hours.mode.apply": "Tillämpa",
  "servers.hours.mode.hint.off":
    "Av: serverns timmar tittas inte på och inget ändras",
  "servers.hours.mode.hint.suggest":
    "Endast förslag: dåliga timmar visas här och inget ändras",
  "servers.hours.mode.hint.apply":
    "Tillämpa: under en dålig timme sänks serverns prioritet för nya artiklar och de andra servrarna används först; varje ändring loggas och kan ångras",
  "servers.hours.hold": "Håll tillbaka den här servern under dåliga timmar",
  "servers.hours.hold.hint":
    "I stället för att bara sänka dess prioritet. En tillbakahållen server efterfrågas fortfarande för artiklar som ingen annan server har, och hålls aldrig tillbaka när ingen annan server kan ta dess plats",
  "servers.hours.notEnough.title": "Inte tillräckligt med data ännu",
  "servers.hours.notEnough.body":
    "{days} dagars historik hittills. gonzbd behöver ungefär 3 veckor, och minst 6 veckodagar och timmar med 3 eller fler observationer vardera, innan något markeras",
  "servers.hours.now.none":
    "{day} {hour} är ingen dålig timme för den här servern",
  "servers.hours.now.lowered":
    "{day} {hour} är en dålig timme: den här serverns prioritet sänks tills den är över",
  "servers.hours.now.held":
    "{day} {hour} är en dålig timme: den här servern hålls tillbaka tills den är över",
  "servers.hours.now.wouldLower":
    "{day} {hour} är en dålig timme. Med Tillämpa skulle den här serverns prioritet sänkas",
  "servers.hours.now.wouldHold":
    "{day} {hour} är en dålig timme. Med Tillämpa skulle den här servern hållas tillbaka",
  "servers.hours.now.blocked":
    "{day} {hour} är en dålig timme, men inget ändras: ingen annan server kunde ta över under den här timmen",
  "servers.hours.grid.region": "Karta över veckodag och timme för {name}",
  "servers.hours.grid.aria":
    "Leverantörens timmar för {name}, veckodag per timme i {zone}. Piltangenterna flyttar, Enter väljer en timme",
  "servers.hours.corner": "Veckodag och timme",
  "servers.hours.legend.aria": "Vad cellerna betyder",
  "servers.hours.kind.none": "Inga data",
  "servers.hours.kind.ok": "Normal",
  "servers.hours.kind.slow": "Långsam",
  "servers.hours.kind.failing": "Felande",
  "servers.hours.kind.both": "Långsam och felande",
  "servers.hours.glyph.slow": "L",
  "servers.hours.glyph.failing": "F",
  "servers.hours.glyph.both": "LF",
  "servers.hours.cell.detail":
    "{speed} mot normala {typical}, {failed} av artiklarna misslyckades, observerad {n} gånger",
  "servers.hours.cell.aria": "{day} {hour}: {state}. {detail}",
  "servers.hours.detail.none": "Välj en timme i kartan för att se dess siffror",
  "servers.hours.detail.title": "{day}, {from} till {to}",
  "servers.hours.detail.noData":
    "Servern levererade för lite under den här timmen, de senaste 4 veckorna, för att säga något",
  "servers.hours.detail.speed": "Hastighet under överföring",
  "servers.hours.detail.fail": "Misslyckade artiklar",
  "servers.hours.detail.obs": "Observerad",
  "servers.hours.detail.vs": "{value} (normalt {typical})",
  "servers.hours.detail.obsValue": "{n} gånger på 4 veckor",
  "servers.hours.detail.fine":
    "Inte markerad: den här timmen ligger nära serverns övriga timmar",
  "servers.hours.rule.button": "Gör om till en schemaregel",
  "servers.hours.rule.aria":
    "Gör om till en schemaregel: {day}, {from} till {to} för {name}",
  "servers.hours.rule.hint":
    "Lägger till en regel som stänger av servern {day}, {from} till {to}",
  "servers.hours.rule.added":
    "Lade till schemaregeln ”{name}”. Redigera eller ta bort den under Inställningar, Schema",
  "servers.hours.marked.title": "Timmar markerade som sämre",
  "servers.hours.marked.none":
    "Ingen veckodag och timme är markerad som tydligt sämre för den här servern",
  "servers.hours.marked.aria": "Timmar markerade som sämre för {name}",
  "servers.hours.col.when": "Veckodag och timme",
  "servers.hours.col.kind": "Typ",
  "servers.hours.col.change": "Ändring",
  "servers.hours.log.title": "Ändringar som justeringen har gjort",
  "servers.hours.log.none":
    "Justeringen har inte ändrat något för den här serverns timmar",
  "servers.hours.log.aria": "Ändringar av leverantörens timmar för {name}",
  "servers.hours.change.lower": "Prioriteten sänkt",
  "servers.hours.change.hold": "Tillbakahållen",
  "servers.hours.change.restore": "Avslutad",
  "servers.hours.undone": "Ångrad",
  "servers.hours.undo": "Ångra",
  "servers.hours.undo.aria":
    "Ångra ändringen av leverantörens timmar för {name}; servern går till endast förslag",
} satisfies Record<keyof typeof servers, string>;
