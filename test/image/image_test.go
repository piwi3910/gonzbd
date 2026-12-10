// Package image holds checks that run against a built container image.
package image

import (
	"os"
	"os/exec"
	"testing"
)

// Fails if the image runs as root, breaks on a read-only rootfs, or ships node/postgres/nats.
func TestImageHardening(t *testing.T) {
	image := os.Getenv("GONZBD_IMAGE")
	if image == "" {
		t.Skip("GONZBD_IMAGE not set")
	}
	out, err := exec.Command("../../scripts/image-check.sh", image).CombinedOutput() //nolint:gosec // image name comes from the test environment
	t.Logf("%s", out)
	if err != nil {
		t.Fatalf("image-check.sh: %v", err)
	}
}
