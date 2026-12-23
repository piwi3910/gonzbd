// Package remotedl downloads files and folders from saved remote sources (FTP, FTPS, SFTP, WebDAV and
// S3) for jobs of source kind remote (GONZBD-226, GONZBD-ADR-19), in the same process as the rest of
// gonzbd.
//
// A remote source is a saved server (Sources): its address and options, and its credentials, which are
// secrets like those of the remote backup destinations whose clients it reuses (package remote). A job
// names a source and a path inside it and holds nothing else, so no credential ever sits in a job, a
// log or an address.
//
// A download lists what the path holds (one file, or a folder walked within limits, never through a
// symbolic link), then fetches the files with several transfers at once, each on its own connection
// and all of them within the source's parallel limit. The bytes are written at their place in the file,
// the file is fsynced at bounded intervals, and only then is the number of bytes in place committed
// (the order of the other downloaders), so a restart continues a file where it stopped, with FTP REST,
// an SFTP offset read or a ranged GET, while the remote file is still the one that was started. The
// size of every file is checked against the server's listing before the job goes on to be published.
//
// A source may also watch one folder (Watcher): each item there that stopped growing becomes a job. A
// job may ask for the remote copy to be deleted (Cleaner), which happens only after the output is
// published, only for the files of that job, and only while they are still the files that were fetched.
// Only the main process writes to the database.
package remotedl
