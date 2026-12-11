// Package crossarch validates a built gonzbd container image on the
// architecture it was built for (GONZBD-94). TestCrossArchCore drives the
// image purely over its HTTP API against an in-process fixtures news server,
// so the same test gates both the linux/amd64 and linux/arm64 images.
//
// It is skipped unless GONZBD_CROSSARCH_IMAGE names an image reference, so
// `go test ./...` stays fast. GONZBD_CROSSARCH_ARCH (amd64 or arm64), when
// set, must match the image architecture.
package crossarch
