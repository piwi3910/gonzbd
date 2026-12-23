// Package httpdl downloads a file over HTTP or HTTPS for a job of source kind http (GONZBD-224,
// GONZBD-ADR-19), in the same process as the rest of gonzbd.
//
// Every request goes through the outbound proxy and its address policy (outbound.Guard). When the
// server answers byte ranges, the file is fetched in chunks by several connections at once, and the
// finished chunks are checkpointed so a restart continues where the download stopped; a server that
// does not is read as one stream. A checksum the user gave, or the server did (Digest headers, a
// sidecar .sha256 file), is verified before the job goes on, and a mismatch fails the job.
//
// Durability follows the NZB engine: the bytes are written at their place in the file, the file is
// fsynced at bounded intervals, and only then is the bitmap of finished chunks committed, so a chunk
// the database names is on disk. The commit is lazy (the next ordinary commit syncs the log behind
// it); a power failure costs the chunks since the last durable commit, which are fetched again. Only
// the main process writes to the database.
package httpdl
