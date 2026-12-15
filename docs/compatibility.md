# Input compatibility profile

What gonzbd accepts from Usenet servers, NZB uploads and yEnc articles, and what it
refuses. Everything here is derived from the code in `internal/nntp`, `internal/nzb`,
`internal/yenc` and `internal/engine`. It is not a wish list.

Rule (AGENTS.md): unsupported NZB, encoding or archive input fails clearly and never
silently corrupts output. Every row marked "unsupported" or "rejected" below names the
subtest that proves it. Tests are called `TestUnsupportedInputsFailClearly/<subtest>`
in the package shown (`nzb`, `yenc`, `nntp`, `engine`). Run them all with:

    go test ./internal/nzb ./internal/yenc ./internal/nntp ./internal/engine -run TestUnsupportedInputsFailClearly

## 1. NNTP (`internal/nntp`)

### 1.1 Commands the client sends

The client is download-only and deliberately small. These are the only commands on the wire:

| Command                                      | When                                                                   |
| -------------------------------------------- | ---------------------------------------------------------------------- |
| `AUTHINFO USER <u>` then `AUTHINFO PASS <p>` | At connect, only if a username is configured (RFC 4643 original form). |
| `BODY <message-id>`                          | Every article fetch (plain `Conn.Body` and the pipelined pool).        |
| `STAT <message-id>`                          | `Conn.Stat` exists; the download path does not call it.                |
| `QUIT`                                       | On a healthy close.                                                    |

Not sent, ever: `CAPABILITIES`, `MODE READER`, `STARTTLS`, `AUTHINFO SASL`, `GROUP`, `ARTICLE`,
`HEAD`, `XOVER`/`OVER`, `LIST`, `XFEATURE COMPRESS GZIP`, `COMPRESS DEFLATE`.
Proof: `nntp` `starttls_is_never_negotiated` asserts the exact command sequence
`AUTHINFO USER, AUTHINFO PASS, BODY, QUIT`.

Message ids must not be empty and must not contain `<`, `>`, space, tab, CR or LF; the
client wraps them in `<>` itself. Invalid ids are refused before anything is written
(`nntp` `message_id_injection`).

### 1.2 Replies and how they are classified

| Reply                                           | Meaning in gonzbd                                                                                                                                                                                                                                                            | Classification                                                                                                            |
| ----------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------- |
| `200`, `201` greeting                           | Session usable (`201` read-only is fine for downloading).                                                                                                                                                                                                                    | ok                                                                                                                        |
| other greeting (`502`, `400`, ...)              | `*nntp.Error{Code}` from `Dial`. `502`/`400`/`503` are transient.                                                                                                                                                                                                            | `greeting_not_200`                                                                                                        |
| `381` after `AUTHINFO USER`                     | Send password.                                                                                                                                                                                                                                                               | ok                                                                                                                        |
| `281`                                           | Authenticated. Any other reply to authentication is an `*Error` with `Auth=true`.                                                                                                                                                                                            | `auth_*`                                                                                                                  |
| `480`, `481`, `482`, `502` while authenticating | `IsAuthError` is true; not transient.                                                                                                                                                                                                                                        | `body_480_authentication_required`, `auth_rejected_481`                                                                   |
| `222` to `BODY`                                 | Article body follows. Anything else (`200`, `220`, `221`, `223`, `224`) is an error, never data.                                                                                                                                                                             | `body_reply_*`                                                                                                            |
| `430`, `423`, `451`, `411`                      | `ErrArticleNotFound` (wrapped). The engine records "missing" for that server and tries the next one. Not transient. `451 0 <id>` is how some providers (Giganews) answer an article removed by a takedown; SABnzbd treats the same four codes as missing (`newswrapper.py`). | covered by `engine` `TestMissingEverywhereFailsJob`, `TestTakedown451SettlesAsMissing`, `nntp` `TestTakedown451IsMissing` |
| `400`, `503`, `502` (not auth)                  | Transient: engine retries with backoff (default 3 attempts per server), then marks the article failed on that server.                                                                                                                                                        | `body_400_service_discontinued`                                                                                           |
| any other code (`500`, `999`, ...)              | `*Error`, not transient, not an auth error.                                                                                                                                                                                                                                  | `body_unknown_code_is_not_transient`, `pool_unknown_reply_is_not_data`                                                    |
| not a 3-digit code followed by space/EOL        | `ErrProtocol` (`bad status line`).                                                                                                                                                                                                                                           | `greeting_is_http`, `status_four_digits`, `status_not_numeric`                                                            |

A mid-session `480` is reported, not answered: the client does not re-authenticate after the handshake.

### 1.3 Multi-line bodies

- Terminated by a line containing only `.`. A leading `.` on other lines is removed (dot-unstuffing).
- Output lines always end in CRLF; bare-LF lines from the server are normalised.
- A body that ends without the terminator (connection closed) is `io.ErrUnexpectedEOF`, transient, and returns no bytes (`body_without_terminator_eof`).
- Limits: one line at most 64 KiB (`ErrProtocol: line longer than ...`), one body at most 64 MiB (`ErrProtocol: body larger than ...`). Tests: `status_line_too_long`, `body_line_too_long`, `body_oversized` (skipped with `-short`, it sends 64 MiB).

### 1.4 TLS

- Implicit TLS only (`Config.TLS`, typically port 563). Minimum TLS 1.2; certificates are verified unless the server entry sets `InsecureSkipVerify`.
- No `STARTTLS` upgrade. A TLS-configured entry never falls back to plaintext, so credentials are not sent in clear (`tls_configured_but_server_is_plaintext`). A plaintext entry pointed at a TLS port fails the handshake read (`plaintext_configured_but_server_is_implicit_tls`).
- A server that only offers `STARTTLS` on a plaintext port can be used only unencrypted. gonzbd will not upgrade it.

### 1.5 Pipelining and fallback

- `PipelineDepth` > 1 queues several `BODY` requests per connection and matches replies FIFO. Depth is a ceiling.
- Protocol garbage (`ErrProtocol`) switches pipelining off for that server for the life of the pool (logged once at Warn). The same happens after two consecutive connection breaks that had more than one request outstanding. Tests: `pool_garbage_status_disables_pipelining`; `nntp` `TestPipelineFallbackOnBrokenServer`.
- A request abandoned by cancellation never corrupts its neighbours (`TestPoolCancelDoesNotCorruptNeighbours`).
- Data arriving with no request outstanding kills the connection (`errUnsolicited`, an `ErrProtocol`).

### 1.6 Compression

Not supported. `XFEATURE COMPRESS GZIP` and `COMPRESS DEFLATE` are never requested, so a server never starts compressing. Header/overview compression is irrelevant to `BODY` anyway.

### 1.7 Timeouts

`DialTimeout` bounds connect, TLS handshake, greeting and authentication. `IOTimeout` bounds each command round trip; zero means no limit beyond the context. Idle pool connections close after 2 minutes by default. Context cancellation interrupts blocked I/O; a connection interrupted mid-reply is discarded, never reused.

## 2. NZB (`internal/nzb`)

### 2.1 Accepted containers

Detected from content first; the file name extension is used only when the content is not recognisable, and it can never make non-matching bytes valid.

| Container          | Detection                                       | Notes                                                                                                                        |
| ------------------ | ----------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------- |
| plain XML (`.nzb`) | first non-space byte is `<` (UTF-8 BOM allowed) |                                                                                                                              |
| gzip (`.nzb.gz`)   | `1f 8b`                                         | payload must itself sniff as XML                                                                                             |
| bzip2 (`.nzb.bz2`) | `BZh`                                           | payload must itself sniff as XML                                                                                             |
| zip                | `PK\x03\x04` or `PK\x05\x06`                    | every `*.nzb` member (any case, any folder) is parsed, other members are ignored; at most 256 MiB of zip is read into memory |

`nzb.Open` returns every NZB found; the HTTP API accepts a zip only when it holds exactly one NZB (`archive holds N NZB files; upload them individually`) and caps an upload at 64 MiB by default.

### 2.2 XML requirements

- Strict `encoding/xml`: malformed or unbalanced XML is an error. The root element must be `<nzb>` (name compared case-insensitively; the namespace is ignored, so the 2003 newzbin namespace and no namespace both work).
- UTF-8 only. A declared other charset (`ISO-8859-1`) is not transcoded: non-UTF-8 bytes are rejected by the parser (`latin1_declared_charset`). UTF-16 is not recognised as XML (`utf16_document`).
- DOCTYPE is tolerated and ignored (the NZB 1.1 DTD reference is never fetched). Internal or external entity definitions are not honoured: `&name;` for anything but the five predefined entities is a parse error, so "billion laughs" and XXE cannot expand (`dtd_entity_expansion`, `dtd_external_entity`).
- The character data of any single element is capped at 1 MiB (`oversized_element_text`). A gzip or bzip2 payload may expand to at most 256 MiB, else `nzb.ErrTooLarge` (`gzip_decompression_bomb`). There is no cap on the total number of files or segments; the parser streams, so memory follows the largest element, not the document, and the upload size cap is the API's.

### 2.3 What is read

- `<head><meta type="k">v</meta>`: stored lower-cased in `NZB.Meta` (multiple values kept). Every meta key (e.g. `password`, `category`, `name`) is kept. Two are used:
  - `password`: the third password source for encrypted archives. The order is the password given with the submission, then `Name{{password}}` in the job name, then this meta (`internal/stages/passwords.go`). The first one present wins.
  - `category`: the indexer's category (for example "TV > HD"), used to propose a category in the Add NZB preview (`GuessCategory` in `internal/intake/preview.go`). It never sets a job's category by itself.
- `<file poster date subject>`, `<group>`, `<segment bytes number>message-id</segment>`. Message ids are stored without angle brackets.
- Filename is derived from the subject: first double-quoted string, else the text before `(n/m)` / `yEnc`, else the subject. It is sanitised to a base name (control characters removed, `\` treated as `/`, directories dropped, `..` removed); an empty result becomes `unnamed`. The engine disambiguates duplicates as `2.<name>`. The authoritative name for a downloaded file is therefore the NZB subject, not the yEnc `name=`.

### 2.4 Leniently accepted (documented, not errors)

- Segments are sorted by `number` and duplicates of the same number are dropped (first wins).
- Non-numeric `bytes`/`number`/`date` become 0 rather than an error. `bytes` only feeds progress and memory accounting.
- A `<file>` with no usable segment is dropped; the NZB is rejected only when no file is left. A segment with an empty message id is skipped the same way.
- Unknown elements and attributes are ignored.

### 2.5 Missing segments in the NZB

Segment numbers are checked for gaps per file. If an NZB skips a number (for example segment 3 of 5), the job fails with "the NZB lacks N segment(s) (gaps in segment numbering); the output would have holes" and nothing is published (`engine.TestUnsupportedInputsFailClearly/nzb_skips_a_middle_segment`). A trailing segment cannot be detected from numbering; instead, when no part of a file was resumed from a checkpoint, the decoded bytes must add up to the `=ybegin size` the articles declare, or the job fails with "file(s) are not fully covered by the NZB's articles" (`engine.TestUnsupportedInputsFailClearly/nzb_omits_the_last_segment`). A file resumed from a checkpoint is checked by numbering only until PAR2 verification (phase 2) covers it.

### 2.6 Rejected NZB input

All return `nzb.ErrUnsupported` unless the "error" column says otherwise, and no NZB.

| Input                                 | Error text contains                                                       | Subtest (`nzb`)                                                         |
| ------------------------------------- | ------------------------------------------------------------------------- | ----------------------------------------------------------------------- |
| empty upload                          | `empty input`                                                             | `empty_input`                                                           |
| no `<file>`                           | `no files with segments`                                                  | `no_files`                                                              |
| `<file>` without segments             | `no files with segments`                                                  | `file_without_segments`                                                 |
| segment with empty message id         | `no files with segments`                                                  | `segment_without_message_id`                                            |
| unclosed XML                          | `nzb: parse` (not `ErrUnsupported`)                                       | `malformed_xml_unclosed`                                                |
| mismatched tags                       | `nzb: parse`                                                              | `malformed_xml_mismatched`                                              |
| root is not `<nzb>`                   | `root element is <html>, not <nzb>`                                       | `not_an_nzb_root`                                                       |
| plain text                            | `unrecognised content`                                                    | `plain_text`                                                            |
| `.gz` name, not gzip                  | `corrupt gzip`                                                            | `extension_does_not_make_gzip`                                          |
| custom entity expansion               | `nzb: parse ... entity`                                                   | `dtd_entity_expansion`                                                  |
| external entity (XXE)                 | `nzb: parse ... entity`                                                   | `dtd_external_entity`                                                   |
| element text over 1 MiB               | `exceeds 1048576 bytes`                                                   | `oversized_element_text`                                                |
| UTF-16 document                       | `unrecognised content`                                                    | `utf16_document`                                                        |
| declared Latin-1 with non-UTF-8 bytes | `nzb: parse`                                                              | `latin1_declared_charset`                                               |
| RAR archive                           | `RAR archives are not NZB files`                                          | `rar_container`                                                         |
| 7z archive                            | `unrecognised content`                                                    | `7z_container`                                                          |
| tar archive                           | `unrecognised content`                                                    | `tar_container`                                                         |
| truncated gzip                        | `nzb: ...` (unexpected EOF)                                               | `truncated_gzip`                                                        |
| gzip whose payload is not XML         | `payload is not XML`                                                      | `gzip_of_non_xml`                                                       |
| corrupt bzip2                         | `nzb: ...`                                                                | `corrupt_bzip2`                                                         |
| corrupt zip                           | `corrupt zip`                                                             | `corrupt_zip`                                                           |
| zip without any `.nzb` member         | `zip contains no .nzb files`                                              | `zip_without_nzb`, `empty_zip`                                          |
| zip with one invalid member           | `zip member "b.nzb": ...`; the good members are not returned              | `zip_with_one_bad_member`                                               |
| zip over 256 MiB                      | `zip larger than ...`                                                     | not tested (needs 256 MiB of input)                                     |
| job whose stored NZB is invalid       | job fails with `cannot start download: parse NZB: ...`, nothing published | `engine` `nzb_without_files`, `nzb_malformed_xml`, `nzb_is_rar_archive` |

## 3. yEnc (`internal/yenc`)

### 3.1 Supported subset

`DecodeArticle(body, dst)` takes a dot-unstuffed BODY and decodes in one cgo call (rapidyenc) that also computes CRC32.

- Single-part: `=ybegin line= size= name=` ... `=yend size= [crc32=]`.
- Multi-part: `=ybegin part= total= line= size= name=`, `=ypart begin= end=` (1-based, inclusive), `=yend size= part= [pcrc32=] [crc32=]`.
- Junk lines before `=ybegin` (e.g. posting headers, text) are skipped. `=ybegin` must start a line.
- The `name=` value is the rest of the line (spaces allowed) and is informational; `line=` is read but not enforced, so any line length is accepted. Escape sequences `=X` and stray CR/LF inside data lines follow rapidyenc.
- Checks: decoded size equals `=yend size=`, and for multi-part also the `=ypart` range length; CRC32 equals `pcrc32` (multi-part) or `crc32` (single-part) when stated.
- On any error the returned slice is the `dst` that was passed in, so no bytes of a rejected article are ever appended.

### 3.2 Behaviour on a bad article

`DecodeArticle` returns one of `ErrNoYEnc`, `ErrFormat`, `ErrSize`, `ErrCRC`. The engine treats all of them the same way: the article is counted failed for that server (not "missing"), the decoded buffer is discarded and nothing is written, and the article is tried on the next eligible server. If no server has a good copy the job fails with `N of M articles could not be fetched (errors after retries)` (or "missing on all servers; ... could not be fetched" when mixed) and nothing is published. The engine also rejects a decoded part whose range lies outside `=ybegin size` (`place`).

### 3.3 Leniently accepted (documented, not errors)

- `=ybegin` without `name=` decodes (the name is not used for output).
- `=yend` with no CRC at all is accepted; only the size check applies. Integrity then rests on PAR2.
- For multi-part articles only `pcrc32` is checked. A stated whole-file `crc32` on a part is ignored.
- Unknown parameters are ignored.

### 3.4 Unsupported or invalid, with proof (`yenc` subtests; engine subtests where noted)

| Input                                            | Result                                             | Subtest                                                                                                     |
| ------------------------------------------------ | -------------------------------------------------- | ----------------------------------------------------------------------------------------------------------- |
| empty body, plain text                           | `ErrNoYEnc`                                        | `empty_body`, `plain_text_body`                                                                             |
| UUencoded body                                   | `ErrNoYEnc` (UUencode is not supported)            | `uuencoded_body`; `engine` `uuencoded_article`                                                              |
| MIME/base64 attachment                           | `ErrNoYEnc` (not supported)                        | `mime_base64_body`                                                                                          |
| `=ybegin` not at line start                      | `ErrNoYEnc`                                        | `ybegin_not_at_line_start`                                                                                  |
| `=ybegin` without `size=` (yEnc 1.0 draft style) | `ErrFormat: missing size`                          | `ybegin_without_size`                                                                                       |
| `size=` not a number / negative                  | `ErrFormat: bad size`                              | `ybegin_bad_size`, `ybegin_negative_size`                                                                   |
| `part=` without `=ypart`                         | `ErrFormat`                                        | `multipart_without_ypart`                                                                                   |
| `=ypart` without `begin=` / `end=`               | `ErrFormat: missing begin/end`                     | `ypart_without_begin`, `ypart_without_end`                                                                  |
| `begin=0` (zero-based) or `end < begin-1`        | `ErrFormat: bad =ypart range`                      | `ypart_zero_begin`, `ypart_end_before_begin`                                                                |
| `=ypart` range length differs from decoded data  | `ErrSize`                                          | `ypart_range_size_mismatch`                                                                                 |
| `=yend` missing (truncated article)              | `ErrFormat: no =yend line`                         | `missing_yend`, `truncated_mid_data`; `engine` `truncated_article`                                          |
| data shorter than `=yend size`                   | `ErrSize`                                          | `truncated_data_with_yend`                                                                                  |
| `=yend` without `size=`                          | `ErrFormat: missing size`                          | `yend_without_size`                                                                                         |
| `=yend size` differs from decoded size           | `ErrSize`                                          | `yend_size_mismatch`                                                                                        |
| CRC32 mismatch (single-part)                     | `ErrCRC`, tried on the next server                 | `crc_mismatch_single`; `engine` `crc_mismatch_on_only_server`, `corrupt_article_is_refetched_from_fallback` |
| pcrc32 mismatch (multi-part)                     | `ErrCRC`                                           | `crc_mismatch_multi`                                                                                        |
| CRC not hexadecimal / wider than 32 bits         | `ErrFormat: bad crc32`                             | `crc_not_hex`, `crc_too_wide`                                                                               |
| part range outside `=ybegin size`                | engine rejects: `part range ... outside file size` | `engine` `part_outside_declared_file_size`                                                                  |

The yEnc 1.2 multi-part form above is what is supported. Articles without a size (the old 1.0 draft form) are rejected, and gonzbd implements no other extension.

## 4. NNTP unsupported/invalid server behaviour, with proof

| Server behaviour                          | Result                                                           | Subtest (`nntp`)                                                            |
| ----------------------------------------- | ---------------------------------------------------------------- | --------------------------------------------------------------------------- |
| non-NNTP greeting (`HTTP/1.1 400 ...`)    | `ErrProtocol`                                                    | `greeting_is_http`                                                          |
| greeting `502`                            | `*Error{502}`, transient                                         | `greeting_not_200`                                                          |
| 4-digit or non-numeric status             | `ErrProtocol`                                                    | `status_four_digits`, `status_not_numeric`                                  |
| status line over 64 KiB                   | `ErrProtocol: line longer than`                                  | `status_line_too_long`                                                      |
| body line over 64 KiB                     | `ErrProtocol`                                                    | `body_line_too_long`                                                        |
| body over 64 MiB                          | `ErrProtocol: body larger than`                                  | `body_oversized`                                                            |
| body cut by connection close              | `io.ErrUnexpectedEOF`, no bytes                                  | `body_without_terminator_eof`                                               |
| `200/220/221/223/224` in reply to `BODY`  | `*Error{code}`, no bytes                                         | `body_reply_200` ... `body_reply_224`                                       |
| `480` mid-session                         | auth error, not transient                                        | `body_480_authentication_required`                                          |
| `400`                                     | transient                                                        | `body_400_service_discontinued`                                             |
| `500` or unknown code                     | permanent `*Error`                                               | `body_unknown_code_is_not_transient`                                        |
| `481` after credentials                   | auth error                                                       | `auth_rejected_481`                                                         |
| `500` to `AUTHINFO USER`                  | `*Error{500, Auth:true}`                                         | `auth_mechanism_unsupported_500`                                            |
| malformed reply to authentication         | `ErrProtocol`                                                    | `auth_reply_malformed`                                                      |
| plaintext server, TLS configured          | handshake fails, no credentials sent                             | `tls_configured_but_server_is_plaintext`                                    |
| implicit-TLS server, plaintext configured | dial fails                                                       | `plaintext_configured_but_server_is_implicit_tls`                           |
| STARTTLS, compression, CAPABILITIES       | never negotiated                                                 | `starttls_is_never_negotiated`                                              |
| pipelined reply is not NNTP               | `*Error` or `ErrProtocol`, no bytes; garbage disables pipelining | `pool_unknown_reply_is_not_data`, `pool_garbage_status_disables_pipelining` |
| id with CR/LF/`>`/space/empty             | refused locally, nothing sent                                    | `message_id_injection`                                                      |

## 5. Not covered by this profile

- PAR2 and archive input (RAR, 7z, zip payloads inside a release) belong to the worker pipeline (phase 2), not to this document.
- SABnzbd API request compatibility is specified in spec section 11; the modes actually implemented are inventoried in section 6.

## 6. SABnzbd API (`internal/sabapi`)

A compatibility layer for Sonarr v4 and Radarr v5, not SABnzbd parity (GONZBD-ADR-6). The inventory below was taken from the clients' source: `src/NzbDrone.Core/Download/Clients/Sabnzbd/` in Sonarr (`develop`, v4) and Radarr (v5), files `SabnzbdProxy.cs`, `Sabnzbd.cs`, `SabnzbdQueueItem.cs`, `SabnzbdHistoryItem.cs`, `SabnzbdDownloadStatus.cs`, `JsonConverters/*`. Both clients are identical in what they call; only the category setting differs (`TvCategory`, `MovieCategory`). Tests: `TestSabAPIAuthAndConfig`, `TestSabAPIAdd`, `TestSabAPIQueueHistory`, `TestSabAPIRemoval`, `TestSabAPIWithoutSession`.

### 6.1 Transport and authentication

- Served at `/sabnzbd/api` and `/api` (GET and POST), below `base_url`. The clients call `<urlbase>/api?mode=...&apikey=...&output=json`.
- Outside the session and CSRF middleware (it only guards `/api/v1/`): no cookie and no CSRF header are needed. Every mode except `version` and `auth` needs a key; the key comes from the `apikey` (or `nzbkey`) parameter, in the query or in a form body. `ma_username`/`ma_password` are not supported.
- Always HTTP 200. `output=xml` answers XML for every mode, with the data of the JSON answer, in the layout of SABnzbd 5.1's own XML (checked against a SABnzbd 5.1.3 container, see `internal/sabapi/testdata/sab5-xml`): a declaration, then the root element and a blank line; the root is the answer's only key when that holds an object or list (`<queue>`, `<history>`, `<warnings>`, `<categories>`), the value itself for `version`, `auth` and `change_cat`, and `<result>` otherwise; list items are `<slot>` for objects (`<slots><slot>`) and `<item>` for plain values (`<nzo_ids><item>`), except `category`, `server`, `feed`, `indexer`, `script`, `warning`, `file` and `job`; booleans read `True` and `False`; text escapes `&`, `<` and `>` only. One difference: a key that is not an XML name (a date in `server_stats`) becomes `<item name="2017-01-28">`, where SABnzbd writes an element no parser accepts. Authentication failures are XML here, where SABnzbd answers them in plain text. Any other `output` answers JSON. Errors are `{"status":false,"error":"..."}`: `API Key Required` (no key), `API Key Incorrect` (unknown key, or the NZB key on a mode other than adding), `not implemented` (unknown mode), `Unknown nzo_id`. The clients match the first two texts.
- The main key may use every mode. The NZB key may only use `addfile`, `addlocalfile`, `addurl` and `addid`; on every other mode, including `version` and `auth`, it gets `API Key Incorrect`. `version` and `auth` also answer without any key, as SABnzbd does.
- nzo ids are job ids with SABnzbd's prefix: `SABnzbd_nzo_<16 hex>`. A bare `nzo_...` is accepted on input.
- Reported version: `4.3.3` (`sabapi.DefaultVersion`). The clients parse `major.minor.patch` and need at least 0.7.0; they use `fullstatus` from 2.0 and `history_retention_option` from 4.3.

### 6.2 Modes

| Mode                          | Parameters read                                                                                         | Response fields the clients read                                                                                                                                                                                                                                                                                                                     | gonzbd mapping                                                                                                                                                                                                                                                                                                              |
| ----------------------------- | ------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `version`                     | none                                                                                                    | `version`                                                                                                                                                                                                                                                                                                                                            | constant                                                                                                                                                                                                                                                                                                                    |
| `auth`                        | none                                                                                                    | `auth` = `apikey`                                                                                                                                                                                                                                                                                                                                    | constant                                                                                                                                                                                                                                                                                                                    |
| `get_config`                  | none                                                                                                    | `config.misc.complete_dir`, `tv_categories`, `movie_categories`, `date_categories`, `enable_*_sorting` (false), `pre_check` (false), `history_retention`, `history_retention_option` (`all`), `history_retention_number`; `config.categories[]` `name`, `dir`, `pp` (string), `script`, `priority` (int); `config.servers`, `config.sorters` (empty) | `complete_dir` = complete folder; categories from `internal/categories` (default category `*` first, priority -100)                                                                                                                                                                                                         |
| `get_cats`                    | none                                                                                                    | `categories` (names)                                                                                                                                                                                                                                                                                                                                 | category names, `*` included                                                                                                                                                                                                                                                                                                |
| `fullstatus`                  | `skip_dashboard`                                                                                        | `status.completedir`                                                                                                                                                                                                                                                                                                                                 | complete folder, plus `paused`                                                                                                                                                                                                                                                                                              |
| `addfile`                     | file in multipart field `name` (also `nzbfile`, `file`), `cat`, `priority`, `pp`, `nzbname`, `password` | `status`, `nzo_ids[]`                                                                                                                                                                                                                                                                                                                                | `Submitter.Submit`; one stored, queued job per upload                                                                                                                                                                                                                                                                       |
| `addurl`, `addid`             | `name` = URL, `cat`, `priority`, `pp`, `nzbname`, `password`                                            | `status`, `nzo_ids[]`                                                                                                                                                                                                                                                                                                                                | as `addfile`; the NZB is fetched before the job is stored                                                                                                                                                                                                                                                                   |
| `addlocalfile`                | `name` = absolute path of an `.nzb` or `.nzb.gz` file, `cat`, `priority`, `pp`, `nzbname`, `password`   | `status`, `nzo_ids[]`                                                                                                                                                                                                                                                                                                                                | as `addfile`; the path is resolved (symbolic links included) and must lie in the watched, incomplete or complete folder or in one of the extra folders of Settings, API access (`local_folders`); `..`, relative paths, other file types and links that leave those folders are refused                                     |
| `change_cat`                  | `value` (ids, comma separated), `value2` (category), `value3` (priority)                                | `status` (true when a queued job changed)                                                                                                                                                                                                                                                                                                            | the job takes the category's destination, post-processing level and default priority (`value3` overrides the priority); an unknown category is the default one; gonzbd has no per-category scripts, so `script` is not applied                                                                                              |
| `server_stats`                | none                                                                                                    | `total`, `month`, `week`, `day` (bytes), `servers{}`: per server `total`, `month`, `week`, `day`, `daily{}`, `articles_tried{}`, `articles_success{}`                                                                                                                                                                                                | from the daily statistics; the week starts on Monday, the month on its first day; servers are keyed by name                                                                                                                                                                                                                 |
| `warnings`                    | `name=clear` to clear                                                                                   | `warnings[]`: `text`, `type` (`WARNING` or `ERROR`), `time` (unix), `origin` (the activity source)                                                                                                                                                                                                                                                   | the warnings and errors of the activity log, oldest first, the last 20; `clear` only hides them from this API, the activity log keeps them                                                                                                                                                                                  |
| `queue`                       | `start`, `limit` (0 = all), `category`, `search`                                                        | `queue.paused`, `queue.slots[]`: `status`, `index`, `timeleft` (`H:MM:SS`, `D:HH:MM:SS` from a day), `mb`, `mbleft` (decimal strings, MiB), `filename`, `priority` (name), `cat`, `percentage`, `nzo_id`                                                                                                                                             | jobs in queue states; bytes left, speed and ETA from the engine's progress                                                                                                                                                                                                                                                  |
| `queue&name=delete`           | `value` (ids, comma separated, or `all`), `del_files`                                                   | `status`, `nzo_ids[]`                                                                                                                                                                                                                                                                                                                                | cancel; `del_files=1` also removes the job's incomplete directory; ids not in the queue are ignored                                                                                                                                                                                                                         |
| `queue&name=pause` / `resume` | `value` (ids)                                                                                           | `status`                                                                                                                                                                                                                                                                                                                                             | `job.Repo.Pause` / `Resume`                                                                                                                                                                                                                                                                                                 |
| `queue&name=priority`         | `value` (id), `value2`                                                                                  | `status`                                                                                                                                                                                                                                                                                                                                             | `value2`: -100 default (0), -2 pauses the job, -1..2 sets the priority                                                                                                                                                                                                                                                      |
| `queue&name=purge`            | `del_files`                                                                                             | `status`                                                                                                                                                                                                                                                                                                                                             | same as `delete` with `value=all`                                                                                                                                                                                                                                                                                           |
| `history`                     | `start`, `limit`, `category`, `search`, `failed_only`                                                   | `history.slots[]`: `status`, `nzo_id`, `name`, `nzb_name`, `category`, `bytes` (int), `download_time` (int, seconds), `storage`, `fail_message`                                                                                                                                                                                                      | jobs from verifying to failed; `storage` is the published output path of a completed job; `fail_message` is SABnzbd's wording for the failure reason followed by its stable code in brackets, for example `Unpacking failed, archive requires a password [unpack.password_missing]` ([failure reasons](troubleshooting.md)) |
| `history&name=delete`         | `value` (ids, `all` or `failed`), `del_files`, `archive`, `category`                                    | `status`                                                                                                                                                                                                                                                                                                                                             | rows deleted; `del_files=1` first removes the job's published output and incomplete directory. `archive` is accepted and ignored (there is no archive: rows are deleted either way). A job still post-processing is cancelled first                                                                                         |
| `pause`, `resume`             | none (a `value` of minutes is ignored)                                                                  | `status`                                                                                                                                                                                                                                                                                                                                             | `settings.SetDownloadsPaused` plus `Controller.PauseDownloads`                                                                                                                                                                                                                                                              |
| `switch`                      | `value` (id), `value2` (position)                                                                       | `result`                                                                                                                                                                                                                                                                                                                                             | `job.Repo.Move`                                                                                                                                                                                                                                                                                                             |
| `retry`                       | `value` (id)                                                                                            | `status`, `nzo_id`                                                                                                                                                                                                                                                                                                                                   | failed job goes back to queued                                                                                                                                                                                                                                                                                              |

Everything else SABnzbd offers (`change_cat`, `config`, `warnings`, `server_stats`, `addlocalfile`, scripts, sorting, `ma_username` login) is not implemented and answers `not implemented`. Sonarr and Radarr do not call them.

### 6.3 Status mapping

The clients parse `status` by the names of `SabnzbdDownloadStatus`. They map `Queued`, `Grabbing`, `Propagating` to queued, `Paused` to paused, everything else in the queue to downloading; in history `Completed` is importable, `Failed` is failed, and anything else (Verifying, Repairing, Extracting, Moving) is still downloading. Like SABnzbd, gonzbd lists jobs that are post-processing in the history, not in the queue.

| gonzbd state          | Listed in | SABnzbd status                                                                                                           |
| --------------------- | --------- | ------------------------------------------------------------------------------------------------------------------------ |
| `submitted`, `queued` | queue     | `Queued`                                                                                                                 |
| `fetching_nzb`        | queue     | `Grabbing`                                                                                                               |
| `downloading`         | queue     | `Downloading`                                                                                                            |
| `paused`              | queue     | `Paused` (remaining time 0)                                                                                              |
| `waiting_for_space`   | queue     | `Paused`: blocked work does not progress; the explanation stays in the native API                                        |
| `verifying`           | history   | `Verifying`                                                                                                              |
| `repairing`           | history   | `Repairing`                                                                                                              |
| `extracting`          | history   | `Extracting`                                                                                                             |
| `finalizing`          | history   | `Moving` (no `storage` yet)                                                                                              |
| `completed`           | history   | `Completed` (`storage` = output path)                                                                                    |
| `failed`              | history   | `Failed` (`fail_message` = SABnzbd's wording and the reason code in brackets, see [Troubleshooting](troubleshooting.md)) |
| `cancelled`           | nowhere   | `Deleted` (SABnzbd shows removed jobs nowhere; the clients skip `Deleted`)                                               |

Categories: a job without a category is reported as `*`, which is what the clients compare against when their category setting is empty. Unknown categories on submission fall back to the default category. Priorities are reported by name (`Low`, `Normal`, `High`, `Force`; -1, 0, 1, 2).

### 6.4 Deliberate differences from SABnzbd

- `output=xml` is answered; plain-text answers (`output=text`) are not produced and give JSON.
- No history archive: deleting a history entry deletes the job rows (`archive=1` included).
- `del_files=1` on history deletes only the job's own published output (it must be inside the complete folder or a category folder, never a symlink target, never the folder itself) and its incomplete directory; an output path outside those folders is refused with an error and nothing is deleted. Without `del_files` no files are touched.
- `addurl` downloads the URL through the main process (`http` and `https` only); duplicate detection is off, as in SABnzbd's default.
- Report failures (Settings, Sonarr and Radarr; `GET/PUT /api/v1/settings/integrations`, on by default): with it off, failed jobs are left out of `history`, `failed_only=1` included, so the clients do not search for another release. `history&name=delete&value=failed` still removes them. Test: `TestReportFailuresSetting`.
- Path mappings (the same endpoint): each maps gonzbd's absolute path prefix to the client's. The longest matching prefix wins, on a path boundary. They rewrite `history` `storage` and `path`, `get_config` `complete_dir`, `download_dir` and category `dir`, and `fullstatus` `completedir` and `downloaddir`. A client prefix may be a Windows path (`D:\Usenet`), and the rest then takes backslashes. Test: `TestPathMappingRewrites`.
