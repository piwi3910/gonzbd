// Package nzb parses NZB documents into the job model used by the downloader.
//
// Parse streams the XML with a token loop and never holds the raw document in
// memory. Open additionally unwraps gzip, bzip2 and zip containers, detecting
// the format by content magic before falling back to the file extension.
//
// # Memory ceiling
//
// Parse memory is proportional to the parsed model (one Segment plus its
// message-ID string per article), not to the input size: the decoder keeps
// only the current token and element text, and a single element's text is
// capped at 1 MiB. TestParseLargeNZBMemory streams a ~200 MB document through
// an io.Pipe (GC target 25%) and asserts that peak heap growth stays under
// 1.5 times the estimated model size (96 bytes per segment) plus 64 MiB; see
// memoryCeiling in the test. Measured: 2.06M segments, 226 MiB growth against
// a 346 MiB ceiling. Zip input
// is the one exception: archive/zip needs random access, so a zip is buffered
// in memory, capped at 256 MiB.
package nzb
