# Translation glossaries

The terms each language keeps the same everywhere, written with its
translation. Someone improving a translation starts here: change a term in the glossary and in
the catalogue in the same pull request. How translation works is in
[Translations](translations.md); the Dutch glossary is on that page.

In every language "Metalink" is the name of a file format and stays "Metalink" (the kind label
of a `.meta4` or `.metalink` file in Add download).

In every language "download" in the add dialog is the word of its title "Add download" (German
"Download", French "téléchargement", Spanish "descarga", Italian "download", Dutch "download", Brazilian
Portuguese "download", Polish "pobranie", Swedish "nedladdning", Czech "stahování", Chinese "下载",
Japanese "ダウンロード", Russian "загрузка"), and never "NZB", which is only said where the row is an NZB
(GONZBD-284). The texts of the empty states, the scheduler and the settings that are not about Usenet say
"data", "repair" and "recovery file" in the language's own words (the same as "recovery data" in the
failure reasons), never "article" or "par2" (GONZBD-286). "Info hash" is the identifier of a torrent and is written "info hash" (German "Info-Hash",
Dutch "info-hash", Swedish "info-hash") in every language.

The qBittorrent API has no sign-in of its own (GONZBD-290): in every language the one text that says how
to sign in (`settings.qbit.keys`, also shown on the setup apps step) names the user name as "anything" and
the password as an API key, main or per-app, whose scope limits what the app may do, and the apps are
"apps", never "clients" of Gonzo.

In every language "debrid" is the name of a kind of service and stays "debrid"; the service names
(Real-Debrid, AllDebrid, Premiumize, TorBox) come from the services themselves and are never translated.

In every language "TorBox Usenet" (GONZBD-296) is written as it is: TorBox is the service's name and Usenet is a
proper noun. The category's route has three values, off, fallback and always, written "Aus / Fallback / Immer"
(German), "Désactivé / Repli / Toujours" (French), "Desactivado / Respaldo / Siempre" (Spanish), "Disattivato / Ripiego /
Sempre" (Italian), "Uit / Terugval / Altijd" (Dutch), "Desligado / Fallback / Sempre" (Brazilian Portuguese),
"Wyłączone / Zapasowo / Zawsze" (Polish), "Av / Reserv / Alltid" (Swedish), "Vypnuto / Záloha / Vždy" (Czech),
"关闭 / 后备 / 始终" (Chinese), "オフ / フォールバック / 常に" (Japanese) and "Выкл. / Резервный / Всегда" (Russian); the
servers the fallback comes after are the user's "own servers", never "TorBox's".
The cache check before debrid (GONZBD-293) uses the word each language has for a cache (German, Italian,
Dutch, Swedish, French and Portuguese "cache", Spanish "caché", Czech "mezipaměť", Polish "pamięć podręczna",
Russian "кэш", Japanese "キャッシュ", Chinese "缓存"), so "not cached" is the plain negation of "cached". The
route is the way a torrent went ("Weg", "Voie", "Ruta", "Percorso", "Route"), and "BitTorrent client" is the
client of the BitTorrent family, not the "downloader" other texts name.

In every language "torrent" and "magnet" are the loanwords the BitTorrent clients of that language use
(so a magnet link stays a "magnet" link), and a "piece" of a torrent is the part whose hash is checked
(German "Teil", French "morceau", Spanish "pieza", Dutch "deel"), never a "file".
"Seeding" (GONZBD-229) is a finished torrent that keeps uploading to its peers, written with the
word the BitTorrent clients of the language use (German "Seeding", French "partage", Spanish
"siembra", Italian "seeding", Dutch "seeden", Brazilian Portuguese "semeadura", Polish
"seedowanie", Swedish "seedning", Czech "seedování", Chinese "做种", Japanese "シード", Russian
"раздача"); the "ratio" is the amount uploaded divided by the size (German "Ratio", French "ratio",
Spanish "ratio", Italian "rapporto", Brazilian Portuguese "razão", Polish "współczynnik",
Chinese "分享率", Japanese "共有率", Russian "рейтинг").
On the Search page (GONZBD-232) the "seeders" of a torrent result are written with the
word of the BitTorrent clients (German "Seeder", French "Seeders", Spanish "Semillas", Italian
"Seeder", Polish "Seedery", Czech "Seedeři", Chinese "做种数", Japanese "シーダー", Russian
"Сиды") and its "peers" like the peers of a seeding torrent (French "Pairs", Spanish "Pares",
Italian "Peer", Polish "Peery", Czech "Peeři", Chinese "连接数", Japanese "ピア", Russian
"Пиры"). "Newznab", "Torznab", "Usenet" and "Torrent" are names and stay as they are.
The "swarm" that a magnet link asks for its file list (GONZBD-250) is the group of peers that share a
torrent, written with the word of the BitTorrent clients (German "Schwarm", French "essaim", Spanish
"enjambre", Dutch and Italian and Brazilian Portuguese "swarm", Polish "rój", Swedish "svärm", Czech
"roj", Chinese "种子群", Japanese "スウォーム", Russian "рой").
A remote source (GONZBD-226) is the saved server that remote files (FTP, FTPS, SFTP, WebDAV, S3) are
downloaded from, and is written with the language's word for "remote" as in "remote file" (German
"Remote-Quelle", French "source distante", Dutch "externe bron", Spanish "fuente remota", Italian
"sorgente remota", Brazilian Portuguese "fonte remota", Polish "źródło zdalne", Swedish "fjärrkälla",
Czech "vzdálený zdroj", Chinese "远程源", Japanese "リモートソース", Russian "удалённый источник"). The
words are not "destination", which is where a backup goes.

The test of the torrent port "from the internet" (GONZBD-287) is written with the language's word for "the
internet" (not "web"), and the service it asks is an "outside"/"external" service (German "externer Dienst",
French "service externe", Spanish "servicio externo", Italian "servizio esterno", Dutch "externe dienst",
Brazilian Portuguese "serviço externo", Polish "zewnętrzna usługa", Swedish "extern tjänst", Czech "externí
služba", Chinese "外部服务", Japanese "外部サービス", Russian "внешний сервис"). The result is "open",
"closed" or "could not be tested", the last never shown as open or closed.

The note under the Listening port when `GONZO_TORRENT_PORT` sets it (GONZBD-289) names the variable
unchanged, says the container environment sets the port, and keeps the two example mappings
(`51413:51413` and `51413:51413/udp`) as they are; "publish" is the word for a container port mapping
(German "veröffentlichen", French "publier", Spanish "publicar", Italian "pubblicare", Dutch "publiceren"),
not "forward", which is what a router does.

## German (`de`)

German glossary (formal "Sie"; buttons use the infinitive)

queue Warteschlange | history Verlauf | job Auftrag | download (noun) Download, to download herunterladen  
connection Verbindung | category Kategorie | priority Priorität | server Server | provider Provider  
repair reparieren/Reparatur | verify prüfen | extract entpacken | post-processing Nachbearbeitung  
retention (server, Usenet) Retention; history retention Aufbewahrung | schedule Zeitplan | scheduler Zeitplaner  
settings Einstellungen | notification Benachrichtigung | backup (data) Sicherung | restore wiederherstellen  
destination Ziel | folder Ordner | API key API-Schlüssel | token Token | sign in anmelden | sign out abmelden  
quota (server) Kontingent; block quota Blockkontingent; user allowance Download-Kontingent; held (quota) gesperrt, (job) zurückgehalten  
passkey Passkey | recovery code Wiederherstellungscode | viewer Betrachter | admin Admin  
tuner Tuner | tuning Tuning | pin/pinned festlegen/festgelegt (connections), anheften (host key, certificate)  
throughput Durchsatz | bottleneck Engpass | verdict Befund | evidence Belege | decoded dekodiert | network Netzwerk  
article Artikel | missing fehlend | fallback Fallback | primary primär | duplicate Duplikat | sorter Sortierer  
stage Stufe | worker Worker | pipeline Pipeline | pipelining Pipelining | goodput Goodput  
health (article/NZB) Zustand; health check Zustandsprüfung | forecast Prognose | indexer Indexer | release Release  
secret Geheimnis | seal versiegeln | rotate rotieren | revoke widerrufen | unimported nicht importiert  
intake (pause) Annahme | incomplete folder Ordner für unvollständige Downloads | complete folder Ordner für fertige Downloads  
Units: Std. / Min. / Sek. / T. ; percent "12 %" with a space; decimal comma in prose.

## French (`fr`)

French glossary (Gonzo)

Register: "vous" in prose; buttons use the infinitive ("Enregistrer", "Annuler"). Sentence case. Typography rule (consistent everywhere): a plain ASCII space before `:` `;` `!` `?` and « » with plain spaces inside; ellipsis …; apostrophes are plain ' ; percent as "{pct} %" with a plain space.  
download (noun) téléchargement; to download télécharger; job tâche; queue file d'attente; history historique; connection connexion; category catégorie; repair réparer (repair noun: réparation); verify vérifier / vérification; extract extraire / extraction; retention rétention; schedule planning; scheduler planificateur; post-processing post-traitement; settings paramètres; notification notification; backup sauvegarde; destination destination; folder dossier; API key clé d'API; sign in se connecter; server serveur; provider fournisseur; article article; pause mettre en pause / pause; resume reprendre; retry réessayer; delete supprimer; remove retirer; priority priorité; forecast prévision; indexer indexeur; plugin module externe -> keep "plugin"; speed vitesse; bandwidth bande passante; limit limite; password mot de passe; username nom d'utilisateur; diagnostics diagnostics; statistics statistiques; dashboard tableau de bord; sorting tri; failed échoué(e); completed terminé(e); missing manquant; health santé / état; warning avertissement; error erreur; disk space espace disque; memory mémoire; budget budget; pipelining pipelining; Decoded Décodé; Network Réseau; marking marquage; depth profondeur.

## Spanish (`es`)

Spanish (es, neutral international) glossary for Gonzo

Register: formal "usted" when addressing the reader (imperative "Introduzca", "Elija"), but prefer impersonal phrasing. Buttons/labels: infinitive ("Guardar", "Cancelar"). Sentence case like English, no full stop unless English has one. Inverted ? and ! in questions/exclamations. Quotes: «...». Decimal numbers/percent come from Intl; keep "{x} %" with a normal space as in English if English has it.

Not translated: Gonzo, Sonarr, Radarr, SABnzbd, NZBGet, Prowlarr, Usenet, NZB, PAR2, RAR, 7z, ZIP, DSCP, SQLite, Docker, API, NNTP, TLS, plugin(s) ("plugin", plural "plugins").

download (noun) descarga | to download descargar | job tarea | queue cola | history historial | connection conexión | category categoría  
repair reparar / reparación | verify verificar / verificación | extract extraer / extracción | retention retención  
schedule (noun) programación | scheduler programador | post-processing posprocesamiento | settings configuración  
notification notificación | backup copia de seguridad | destination destino | folder carpeta | API key clave de API  
sign in iniciar sesión | sign out cerrar sesión | password contraseña | username nombre de usuario | user usuario | owner propietario  
server servidor | provider proveedor | article artículo | priority prioridad | pause pausar | resume reanudar | force forzar | retry reintentar  
failed fallido/ha fallado | completed completado | speed velocidad | forecast pronóstico | sample muestra | diagnostics diagnóstico(s)  
statistics estadísticas | dashboard panel | indexer indexador | search buscar | add añadir | delete eliminar | remove quitar | cancel cancelar  
save guardar | edit editar | enable activar | disable desactivar | enabled activado | disabled desactivado | on/off Sí... no: Activado/Desactivado  
trusted keys claves de confianza | sorting ordenación | rename renombrar | missing articles artículos que faltan | disk space espacio en disco

## Additions chosen during translation

sorter clasificador (sorting = ordenación) | backup copia de seguridad | tuner ajuste automático | fallback respaldo | hard link enlace físico  
passkey passkey/llave de acceso | quota cuota | kiosk quiosco | trigger disparador | held retenida | pipeline canalización | worker proceso  
benchmark prueba de rendimiento | trusted keys claves de confianza | vacation mode modo vacaciones | tenant inquilino | ETA tiempo restante/estimado

## Italian (`it`)

Italian glossary (it)

Register: formal-impersonal ("Inserire...", "Scegliere..."); buttons use the UI imperative ("Salva", "Aggiungi"). Apostrophe is typographic (’). Quotes are “ ”.

- job: job (invariable) | queue: coda | history: cronologia | download (noun): download; to download: scaricare
- connection: connessione | category: categoria | repair: riparazione/ripara | verify: verifica | extract: estrazione/estrai
- retention: retention | schedule: pianificazione | scheduler: pianificatore | post-processing: post-elaborazione
- settings: impostazioni | notification: notifica | backup: backup | destination: destinazione | folder: cartella
- API key: chiave API | sign in: accedi/accesso | sign out: esci/disconnetti | passkey: passkey | token: token
- tuner/tuning: ottimizzatore/ottimizzazione | fallback server: server di riserva | primary: primario
- sorter: sorter | sorting: ordinamento | indexer: indexer | feed: feed | plugin: plugin
- paused: in pausa | resume: riprendi | retry: riprova | remove: rimuovi | delete: elimina | cancel: annulla
- incomplete folder: cartella dei file incompleti | complete folder: cartella dei file completati | watched folder: cartella monitorata
- direct unpack: estrazione diretta | health check: controllo di integrità | article: articolo | missing: mancante
- quota: quota | allowance: quota | block quota: quota a blocchi | forecast: previsione | viewer: visualizzatore
- secrets: segreti | sealed (encrypted): cifrato | masked: oscurato | host key: chiave host | pin(ned): fissare/fissato
- on/off toggles: On/Off | enabled/disabled: attivato/disattivato (verb attiva/disattiva)

## Brazilian Portuguese (`pt-BR`)

pt-BR glossary

job tarefa; queue fila; history histórico; connection conexão; category categoria; download (noun) download; to download baixar; repair reparo/reparar; verify verificar; extract extrair; retention retenção; schedule agendamento; scheduler agendador; post-processing pós-processamento; settings configurações; notification notificação; backup backup; destination destino; folder pasta; API key chave de API; sign in entrar; server servidor; article artigo; pause pausar; resume retomar; delete excluir; remove remover; retry tentar novamente; passkey chave de acesso (passkey); account conta; password senha; username nome de usuário; speed velocidade; disk disco; storage armazenamento; plugin plugin; indexer indexador; health integridade/saúde; diagnostics diagnósticos; statistics estatísticas; dashboard painel; activity log registro de atividades; held retida; "not imported" não importado.  
Register: "você", sentence case, imperative for buttons, no trailing full stop unless English has one.  
archive (job store) arquivo morto; archive file arquivo compactado; sorter organizador; fallback (server) reserva; worker worker; benchmark benchmark; conns conexões  
tuner ajuste automático; tuning ajuste; pin fixar/fixação; fallback server servidor de reserva; endpoint/address endereço; hysteresis histerese; goodput goodput; provider group grupo do provedor  
passphrase frase secreta; seal(ed) proteger/protegido; token token; rotate renovar(girar) -> girar; revoke revogar; destination destino; mount montagem; share compartilhamento; instance instância

## Polish (`pl`)

Polish glossary (Gonzo interface)

Register: formal impersonal / UI imperative ("Zapisz", "Wybierz"); "Ty/Twój" only where the English says "your". Sentence case, no full stop unless English has one. Quotes: „…”. Units: h, min, s, d (SI-style symbols).

| English                       | Polish                                                                     |
| ----------------------------- | -------------------------------------------------------------------------- |
| download (noun) / to download | pobieranie / pobierać                                                      |
| job                           | zadanie                                                                    |
| queue                         | kolejka                                                                    |
| history                       | historia                                                                   |
| archive (history)             | archiwum                                                                   |
| connection                    | połączenie                                                                 |
| category                      | kategoria                                                                  |
| repair / verify / extract     | naprawa / weryfikacja / rozpakowywanie                                     |
| post-processing               | przetwarzanie końcowe                                                      |
| retention                     | retencja                                                                   |
| schedule / scheduler          | harmonogram                                                                |
| settings                      | ustawienia                                                                 |
| notification                  | powiadomienie                                                              |
| backup                        | kopia zapasowa                                                             |
| destination (backup)          | miejsce docelowe                                                           |
| folder                        | folder; incomplete / complete folder = folder niekompletnych / ukończonych |
| storage                       | pamięć                                                                     |
| API key / token               | klucz API / token                                                          |
| sign in / sign out            | zaloguj się / wyloguj                                                      |
| passkey                       | klucz dostępu                                                              |
| server / fallback / primary   | serwer / zapasowy / główny                                                 |
| indexer                       | indeksator                                                                 |
| plugin                        | wtyczka                                                                    |
| tuner / tuning                | tuner / strojenie                                                          |
| quota / allowance             | limit (serwera) / limit pobierania (użytkownika)                           |
| article                       | artykuł                                                                    |
| missing                       | brakujące                                                                  |
| paused / pause / resume       | wstrzymane / wstrzymaj / wznów                                             |
| force (priority)              | Wymuś                                                                      |
| priority High/Normal/Low      | Wysoki / Normalny / Niski                                                  |
| dashboard                     | panel                                                                      |
| statistics                    | statystyki                                                                 |
| diagnostics                   | diagnostyka                                                                |
| forecast                      | prognoza                                                                   |
| sorting / sorter              | sortowanie / sorter                                                        |
| watched folder                | obserwowany folder                                                         |
| orphaned files                | osierocone pliki                                                           |
| health (articles)             | kondycja                                                                   |
| duplicate                     | duplikat                                                                   |
| viewer / admin                | przeglądający / administrator                                              |
| not imported                  | nie zaimportowano                                                          |
| Retry                         | Ponów                                                                      |
| Reverse proxy                 | zwrotne proxy                                                              |

Plurals use one / few / many / other (e.g. zadanie, zadania, zadań, zadania).

## Swedish (`sv`)

Swedish glossary (sv)

Register: formal-neutral "du"-less where possible (Swedish UI normally avoids pronouns; use "du/din" only where needed, never "Ni"). Sentence case like English. Buttons: imperative or short noun ("Spara", "Avbryt"). No full stop unless the English has one. Quotes: ”…” . Decimal/number format comes from Intl, not the catalogue.

download (noun) = nedladdning; to download = ladda ned; downloading = laddar ned  
job = jobb (pl. jobb); queue = kö; history = historik; connection = anslutning  
category = kategori; repair = reparera; verify = verifiera; extract = packa upp  
retention = lagringstid (Usenet retention: "retention"); schedule = schema; scheduler = schemaläggare  
post-processing = efterbearbetning; settings = inställningar; notification = avisering  
backup = säkerhetskopia; destination = mål; folder = mapp; API key = API-nyckel  
sign in = logga in; sign out = logga ut; user = användare; password = lösenord  
server = server; provider = leverantör; article = artikel; segment = segment  
pause = pausa; resume = återuppta; retry = försök igen; remove = ta bort; delete = radera  
cancel = avbryt; save = spara; close = stäng; add = lägg till; edit = redigera  
priority = prioritet; force = tvinga; speed = hastighet; limit = gräns; disk = disk; free space = ledigt utrymme  
statistics = statistik; diagnostics = diagnostik; activity log = aktivitetslogg  
dashboard = översikt; plugin = tillägg; indexer = indexerare; forecast = prognos  
not imported = inte importerad; failed = misslyckades; completed = klar  
enabled/disabled = aktiverad/inaktiverad; on/off = på/av  
pipelining = pipelining (kept); marking (DSCP) = märkning; memory budget = minnesbudget  
Decoded = Avkodat; Network = Nätverk

> > scheduler rule = regel; override = åsidosättning; vacation mode = semesterläge; worker priority = arbetarprioritet; stage = steg; article map = artikelkarta; fallback server = reservserver; plugin = tillägg (kept); allowance = tillåten mängd  
> > passphrase = lösenfras; seal = försegla; revoke = återkalla; rotate = rotera; token = token (pl. token); destination (backup) = mål; pin = låsa fast; cap (speed) = hastighetsgräns; propagation delay = spridningsfördröjning; secrets = hemligheter; Complete folder = mappen för klara; Quiet hours = tysta timmar  
> > cleanup/orphans etc: n/a. rule = regel; feed = flöde; item (RSS) = post; channel (notification) = kanal; rollback = ångra; map (paths) = mappa; Complete folder = mapp för färdiga; Incomplete = ofullständiga; reverse proxy = omvänd proxy; token = token; Setup = installation; duplicate = dubblett; NZB plural = NZB:er; URL plural = URL:er  
> > passkey = passkey (kept); two-factor = tvåfaktor; recovery codes = återställningskoder; viewer = läsare; sign-in (noun) = inloggning  
> > orphaned files = föräldralösa filer; hold (job) = hålla/hållning; allowance = kvot; unpack = packa upp (uppackning); duplicate = dubblett  
> > webhook = webhook; integration = integration; 3rd-party = tredjepart; trigger = utlösare; header = rubrik; payload = nyttolast; reserve (fallback server) = reserv  
> > plugin = tillägg (plugin manager = tillägg); indexer = indexerare; hook = hook (kept); capability = kapabilitet  
> > Trusted keys = Betrodda nycklar; signed = signerat; first party = förstaparts  
> > findings (health) = fynd; system health = systemhälsa; benchmark = benchmark; evidence = belägg  
> > connection(s) abbreviated in tables = anslutn.; in flight = under överföring; fallback server = reservserver  
> > incomplete/complete folders kept as literal names "incomplete"/"complete" with "mappen"

## Czech (`cs`)

Czech glossary (cs)

Register: formal "vy" (impersonal where possible); buttons use infinitive/imperative-free infinitive ("Uložit", "Zrušit").  
Sentence case, no trailing full stop unless English has one. Czech quotes „…“.

download (noun) stahování / "stažený soubor"; to download stahovat  
job úloha; queue fronta; history historie; connection připojení  
category kategorie; repair opravit (oprava); verify ověřit (ověření); extract rozbalit (rozbalení)  
retention retence; schedule plán; scheduler plánovač; post-processing následné zpracování  
settings nastavení; notification oznámení; backup záloha; destination cíl  
folder složka; API key klíč API; sign in přihlásit se; server server; provider poskytovatel  
priority priorita; paused pozastaveno; pause pozastavit; resume pokračovat / obnovit  
failed selhalo; article článek; missing chybí; speed rychlost; quota kvóta; plugin zásuvný modul  
indexer indexer; health check kontrola stavu; diagnostics diagnostika; statistics statistiky

Added during translation: sorter třídič; viewer divák; kiosk kiosek; hard link pevný odkaz; block quota blokové kvóty; feed (RSS) zdroj; notification channel kanál.

## Simplified Chinese (`zh-CN`)

zh-CN glossary (Gonzo)

queue 队列 | history 历史记录 | job 任务 | download 下载 | connection 连接 | category 分类 | repair 修复 | verify 校验 | extract/unpack 解压 | retention 保留期 | schedule 计划 | scheduler 计划任务 | post-processing 后处理 | settings 设置 | notification 通知 | backup 备份 | destination 目标位置 | folder 文件夹 | API key API 密钥 | token 令牌 | sign in 登录 | sign out 退出登录 | passkey 通行密钥 | server 服务器 | fallback 后备 | primary 主要 | provider 提供商 | article 文章 | missing 缺失 | archive (job) 归档; (RAR/ZIP) 压缩包 | indexer 索引器 | plugin 插件 | catalogue 目录 | sorter 排序器 | tuner 调优器 | pipeline 管线 | pipelining pipelining->管线 | quota 配额 | allowance 额度 | hold back 暂缓 | revoke 吊销 | rotate 轮换 | Force 强制 | Dashboard 仪表盘 | Diagnostics 诊断 | Statistics 统计 | Activity log 活动日志 | Not imported 未导入 | mark as completed 标记为已完成.  
Register: neutral polite ("您"), full-width punctuation in prose, sentence-style labels without full stop unless English has one. Plural: only `other` (plus `=0` where English uses it).

## Japanese (`ja`)

Japanese glossary (ja)

Style: messages polite です/ます; labels concise nouns (no trailing 。 on labels; messages that are sentences end with 。 only if the English ends with a full stop). Full-width punctuation in prose (、。：？！ only where natural; use ： for label colons only if English has ":"), space between CJK and Latin/number is fine. No spaces between CJK characters.  
Export prefix: ja (jaQueue, jaSettingsA, ...). Header comment: "// Japanese. Typed against the English keys: a key missing here fails tsc."

download (noun) ダウンロード; to download ダウンロードする; job ジョブ; queue キュー; history 履歴; connection 接続;  
category カテゴリ; repair 修復; verify 検証; extract 展開; retention 保持期間; schedule スケジュール; scheduler スケジューラ;  
post-processing 後処理; settings 設定; notification 通知; backup バックアップ; destination 保存先; folder フォルダ;  
API key APIキー; sign in ログイン; sign out ログアウト; not imported 未インポート; import インポート; export エクスポート;  
server サーバー; provider プロバイダー; pause 一時停止; resume 再開; cancel キャンセル; delete 削除; save 保存; retry 再試行;  
priority 優先度; force 強制; speed 速度; bandwidth 帯域幅; limit 制限; dashboard ダッシュボード; statistics 統計;  
diagnostics 診断; activity アクティビティ; log ログ; plugin プラグイン; indexer インデクサー; search 検索; forecast 予測;  
sorting ソート; rule ルール; user ユーザー; password パスワード; username ユーザー名; token トークン; enabled 有効; disabled 無効;  
failed 失敗; completed 完了; queued 待機中; downloading ダウンロード中; paused 一時停止中; warning 警告; error エラー;  
article 記事; missing 欠落; disk space 空き容量; memory budget メモリバジェット; pipelining パイプライン処理 -> keep "pipelining" as katakana パイプライニング;  
marking (DSCP) マーキング; Decoded デコード済み; Network ネットワーク; health check 正常性チェック; speed test 速度テスト; update アップデート;  
passkey パスキー; recovery codes リカバリーコード; two-factor 2 要素認証; viewer 閲覧者; role ロール; allowance 割り当て (download allowance ダウンロード割り当て); quota クォータ; tuner チューナー; fallback フォールバック; primary プライマリ; failover フェイルオーバー; load balance 負荷分散; address family アドレスファミリー; endpoint (alt address) 代替アドレス; webhook Webhook; integration 連携; trigger トリガー; secret シークレット; watched folder 監視フォルダ; orphaned files 孤立ファイル; incomplete/complete folder 未完了/完了フォルダ; duplicate 重複; held 保留; Force start 強制開始; pipelining パイプライニング; retention 保持期間; "Not imported" 未インポート; sign out ログアウト.  
No new glossary terms beyond GLOSSARY.md; added: 修復 for repair, 未完了 for incomplete/unfinished, 正常性 for health, ステージ for stage, 記事マップ for article map.  
Group D additions: scheduler スケジューラ; sorter ソーター; sorting ソート; quota クォータ; block quota ブロッククォータ; fallback フォールバック; throttled スロットリング; overrides 上書き設定; vacation mode 休暇モード; bottleneck ボトルネック; traffic marking トラフィックマーキング; evidence 根拠; pin 固定 (tuner); tuner チューナー; stage ステージ; finalize 仕上げ; orphaned files 孤立ファイル; incomplete folder 未完了フォルダ; "ago" N分前; times use "N 時間 M 分".

## Russian (`ru`)

Russian glossary (ru)

Register: formal "вы" in prose; button/label imperative (Добавить, Сохранить). Sentence case like English, no full stop unless English has one. Quotes: «…». Ellipsis …. Non-breaking space not required. Use "ё" only where standard (всё). Percent: "{pct} %" with normal space as in nl.  
Plurals: one / few / many / other (all four always). one = 1, 21; few = 2-4; many = 0, 5-20; other = fractions. Write # inside each.  
Kept untranslated: Gonzo, Sonarr, Radarr, SABnzbd, NZBGet, Prowlarr, Usenet, NZB, PAR2, RAR, 7z, ZIP, DSCP, SQLite, Docker, NNTP, TLS, API, URL, units (KiB, MiB/s, Mbit/s).

download (noun) загрузка | to download загружать/скачивать -> "загружать"; downloaded "загружено"  
upload — загрузка на сервер -> "отправка"  
job — задание | queue — очередь | history — история  
connection — соединение | server — сервер | provider — провайдер  
category — категория | priority — приоритет  
repair — восстановление (verb: восстановить) | verify — проверка (проверить) | extract — распаковка (распаковать)  
retention — срок хранения | schedule — расписание | scheduler — планировщик  
post-processing — постобработка | settings — настройки | notification — уведомление  
backup — резервная копия | destination — место назначения | folder — папка | path — путь  
API key — ключ API | sign in — войти | sign out — выйти | password — пароль | username — имя пользователя  
not imported — не импортировано | import — импорт | export — экспорт  
pause — приостановить (button: Пауза) | resume — продолжить | retry — повторить | cancel — отмена  
delete — удалить | remove — убрать | save — сохранить | enabled/disabled — включено/выключено  
on/off — вкл./выкл. | speed — скорость | limit — лимит | article — статья (NNTP article: «статья»)  
missing articles — отсутствующие статьи | health (job health) — состояние | diagnostics — диагностика  
dashboard — панель | statistics — статистика | duplicate — дубликат | archive — архив  
plugin — плагин | indexer — индексатор | forecast — прогноз | sorting — сортировка  
failed — ошибка / не удалось | completed — завершено | idle — простаивает | queued — в очереди  
password-protected — защищено паролем | encrypted — зашифровано | tuning (adaptive) — адаптивная настройка  
pipelining — конвейеризация? NO: keep "pipelining" as in nl ("Pipelining")  
marking (DSCP) — маркировка | budget (memory) — бюджет | ceiling — потолок | memory limit — лимит памяти  
Decoded — Декодировано | Network — Сеть  
language — язык | theme — тема | account/user — пользователь | owner — владелец

The command palette (and its search) finds "Add download" by the words of the language and by the
English words as well (add, download, upload, file, link, url, magnet, torrent, nzb, metalink, new),
so a person who types the English name of a kind of download finds it in every language (GONZBD-283).
