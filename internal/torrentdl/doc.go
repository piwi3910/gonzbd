// Package torrentdl downloads torrents and magnet links for jobs of source kind torrent (GONZBD-228,
// GONZBD-ADR-19), in the same process as the rest of gonzbd, with the pure-Go engine
// github.com/anacrolix/torrent (MPL-2.0): DHT, peer exchange, the encrypted peer protocol, and a hash
// check of every piece before it counts as written.
//
// # Network exposure
//
// The client (its listening socket, DHT node, trackers and peers) does not exist until a torrent job
// runs. The first Run starts it, the last Run to end stops it, so a gonzbd that downloads no torrent
// opens no torrent port and talks to no tracker or peer. Port mapping (UPnP, NAT-PMP) is off. Web
// seeds, WebTorrent and the "xs"/"as" sources of a magnet link, which make the process fetch an HTTP
// address a torrent names, are off as well: they would bypass the outbound address policy.
//
// The seams for what GONZBD-229 and GONZBD-230 add are Options.Network (the address to listen on, the
// dialer and the proxy of tracker requests), Options.ListenPort and Options.Client (the library's
// own configuration), and Downloader.acquire/release, the only place that decides when the client
// runs (seeding keeps it running).
//
// # State and durability
//
// The data of a job is written into its folder (Request.Dir), file by file, below the paths the
// torrent names after they passed the rules of package torrentmeta. The pieces that were verified are
// the state the library keeps; here it is a completion store owned by gonzbd (completion.go): in
// memory while the job runs, written to a file in the state directory at bounded intervals, and only
// after the data files of those pieces were fsynced. A restart reads it back, trusts it only when it
// fits the torrent and the files on disk, and otherwise lets the library hash the data that is there
// (a full re-check). Nothing here writes to the SQLite database but the main process's job repository
// (the file list and the metainfo of a magnet link).
package torrentdl
