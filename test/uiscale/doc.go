// Package uiscale proves that the web UI and the HTTP API stay responsive at
// scale (GONZBD-96). It holds the Go side of two checks:
//
//   - TestResponsiveUnderPostProcessing measures API latency while real repair
//     and extraction workers run (GONZBD-96.2);
//   - cmd/seed-serve starts a real gonzbd with a 5,000-job queue for the
//     Playwright suite web/e2e/scale.e2e.ts, TestUILiveAndScale (GONZBD-96.1).
//
// Both build and run the real binary, so they need cgo and the built frontend
// (make web).
package uiscale
