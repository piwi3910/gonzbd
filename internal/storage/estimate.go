package storage

import "fmt"

// Estimate is the free space an extraction should be admitted against.
type Estimate struct {
	Bytes     int64  // bytes to reserve
	Uncertain bool   // true when the unpacked size was not known
	Reason    string // how Bytes was derived; shown when admission is refused
}

// EstimateExtraction estimates the space extracting archives needs.
// knownUnpacked is the unpacked size from the archive headers, or -1 when
// unknown. With a known size the estimate adds 10% for filesystem overhead and
// temporary files; without one it assumes 1.1x the archive bytes and says
// that this is a guess, since compression can make the real size far larger.
func EstimateExtraction(archiveBytes, knownUnpacked int64) Estimate {
	return EstimateExtractionFactor(archiveBytes, knownUnpacked, DefaultReserveFactor)
}

// EstimateExtractionFactor is EstimateExtraction with the reserve factor of
// the storage settings (GONZBD-153): an extraction of unknown size reserves
// factor times the archive size. A factor below 1 reads as the default.
func EstimateExtractionFactor(archiveBytes, knownUnpacked int64, factor float64) Estimate {
	archiveBytes = max(archiveBytes, 0)
	if factor < MinReserveFactor {
		factor = DefaultReserveFactor
	}
	if knownUnpacked >= 0 {
		return Estimate{
			Bytes:  knownUnpacked + knownUnpacked/10,
			Reason: fmt.Sprintf("unpacked size %s plus 10%% overhead", FormatBytes(uint64(knownUnpacked))), //nolint:gosec // checked non-negative
		}
	}
	return Estimate{
		Bytes:     int64(float64(archiveBytes) * factor),
		Uncertain: true,
		Reason: fmt.Sprintf("unpacked size unknown; assuming %.4gx the archive size (%s), the real size may be larger",
			factor, FormatBytes(uint64(archiveBytes))), //nolint:gosec // clamped non-negative
	}
}
