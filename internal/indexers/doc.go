// Package indexers holds the Newznab indexers gonzbd searches itself
// (GONZBD-201, GONZBD-202, GONZBD-ADR-17): their stored settings, the caps
// each one reports, an import from Prowlarr, and a parallel search whose
// results go to the queue through the normal URL submission.
//
// Newznab is read as the API specification at
// https://newznab.readthedocs.io/en/latest/misc/api/ describes it: t=caps
// answers with <caps>, t=search, t=tvsearch and t=movie with an RSS 2.0
// document whose items carry newznab:attr elements, and a failure with
// <error code= description=/>. An indexer's API key is a secret: it is sealed
// in backups, masked in the API and left out of logs and errors.
package indexers
