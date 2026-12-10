package sabapi

import (
	"io"
	"net/http"
	"testing"

	"github.com/piwi3910/gonzbd/internal/apikeys"
)

func readAll(t *testing.T, r *http.Response) []byte {
	t.Helper()
	defer func() { _ = r.Body.Close() }()
	b, err := io.ReadAll(r.Body)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func keysOf(h *harness) Keys { return apikeys.NewRepo(h.st) }
