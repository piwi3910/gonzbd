package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/piwi3910/gonzbd/internal/api"
	"github.com/piwi3910/gonzbd/internal/auth"
	"github.com/piwi3910/gonzbd/internal/httpserver"
	"github.com/piwi3910/gonzbd/internal/mcp"
	"github.com/piwi3910/gonzbd/internal/settings"
	"github.com/piwi3910/gonzbd/internal/store"
)

// mountMCP serves the read-only MCP endpoint (GONZBD-209) at /mcp, off until an admin turns it
// on in Settings. It sits outside /api/v1, so the middleware does not see it: the handler asks
// the auth service to authorize each request (Bearer only, never a cookie or a query string).
// Its tools read through a private copy of the native API's routes, with a read-only level and
// no middleware, and only by GET.
func mountMCP(ctx context.Context, srv *httpserver.Server, native *api.API, authSvc *auth.Service, sets *settings.Store, st *store.Store, baseURL string, logger *slog.Logger) error {
	readOnly := http.NewServeMux()
	native.Routes(readOnly)
	access, err := mcp.NewAccess(ctx, sets, baseURL+"/mcp")
	if err != nil {
		return fmt.Errorf("load the MCP settings: %w", err)
	}
	h := mcp.New(mcp.Options{
		Backend:       mcp.HandlerBackend{H: readOnly},
		Secrets:       func(ctx context.Context) ([]string, error) { return mcp.Secrets(ctx, st.Read()) },
		Enabled:       access.Enabled,
		Authorize:     func(w http.ResponseWriter, r *http.Request) bool { _, ok := authSvc.AuthorizeMCP(w, r); return ok },
		OriginAllowed: authSvc.OriginAllowed,
		Logger:        logger,
	})
	access.Routes(srv, h)
	srv.Handle("/mcp", h)
	return nil
}
