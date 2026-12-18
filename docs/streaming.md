# Streaming while downloading

gonzbd can play a job's media file while the job is still downloading. The job detail has a **Play** card, and the native API serves the file over HTTP range requests so a browser, VLC, mpv or Kodi can read and seek in it.

## What can be played

- **Media files of a running download.** A file that is not inside an archive, with a media extension (`mp4`, `m4v`, `mkv`, `webm`, `mov`, `avi`, `ts`, `mp3`, `flac`, `m4a`, `ogg`, `wav` and a few more). Files whose names are obfuscated and have no media extension are not listed.
- **Files direct unpack has finished.** A file inside a RAR, 7z or ZIP set is playable once direct unpack has finished that set, not while it is still being extracted: a partial extract has no known size and its tail is not yet written.
- **Files whose articles are all written**, also when the job is paused or in post-processing, and the **output of a completed job**.

A job that is queued and has not started downloading, or is paused with a partly downloaded file, cannot stream that file: it answers `409` until the file is complete. Streaming never starts, resumes or forces a job.

## How a range is served

A request for a range tells the download which articles cover it, and a window of 16 MiB after it. Those articles are fetched before the rest of the file. The response then waits for the bytes to be **written and verified** and sends them as they land. A byte that is not written is never sent.

- The wait is bounded: 30 seconds without progress. Before the first byte it ends in `504` with `Retry-After`; after it the response ends early. It also ends the moment the client goes away, and the boost goes with it.
- When every server lacks an article of the range, the answer is `502` instead of waiting.
- `Range` (one range; several are answered with the whole file), `If-Range` with the `ETag`, `HEAD`, `206`, `Accept-Ranges`, `Content-Range` and `416` for a range that cannot be satisfied.
- The file is only read. Serving does not publish, move, lock or delete anything, and a job that completes while you watch keeps serving: the open response continues, and the next request is answered from the output folder. If post-processing renamed the file, it is found again by its name or, when that is unique, its size.

### The priority rule

A player must not be able to starve other jobs, so the boost is bounded:

1. It only reorders the articles of **one job that is already downloading**. It never starts, resumes, forces or reorders jobs.
2. It adds **no connection**. The job's workers, the global and category speed limits and each server's connection ceiling apply as before.
3. At most **64 articles** of a job are fetched ahead this way, and at most **4 readers** of one job are boosted; more readers wait for the normal order. At most 16 streams run at once (`503` beyond that).
4. A boost lasts as long as its response.

## Playing in the browser

The Play card lists the playable files with their state. **Play** opens an HTML5 `<video>` or `<audio>` element on the file. Browsers play MP4, WebM, MP3, AAC, Ogg and WAV; MKV and MOV depend on the codecs inside (the card says so), and formats such as AVI, WMV and TS are not played by browsers, so those only offer the external player.

## External players

For VLC, mpv, Kodi or a script, use **Copy link** or the **.m3u playlist** of a file. Both carry a **signed link**: it expires after six hours and opens only that file of that job, with `GET` and `HEAD`, without a session cookie, header or long-lived key. The link is made by `GET /api/v1/jobs/{id}/stream-link?name=...&ttl_seconds=...` (60 to 86400 seconds). Its proof is an HMAC-SHA256 over the job, the file and the expiry with a secret stored in the settings; tampering, another file or job, or an expired link is refused with `403`. The `sig` parameter is masked in logs and gonzbd never logs a link. Treat a link like a password until it expires.

## Access

The stream endpoints (`/api/v1/jobs/{id}/stream`, `/stream/file`, `/stream-link`, `/stream-playlist`) are open to a signed-in session, to any token or key that can read, and to the new **stream** scope: a personal API token or a per-app key made with the scope _Play media only_ reads these endpoints and nothing else, not even the queue. The SABnzbd API refuses a stream key.

## Limits

- Browser support depends on the container and codecs, not on gonzbd.
- Seeking far ahead waits for the provider to deliver those articles; a late or missing article pauses the player.
- A file that was resumed after a restart is located from the part size recorded with the checkpoint; a file with irregular part sizes is playable again once it is complete.
- Streaming reads the incomplete folder, so a busy disk delays both the download and the player.
