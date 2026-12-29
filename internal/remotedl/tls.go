package remotedl

import (
	"context"

	"github.com/piwi3910/gonzo/internal/backup/remote"
	"github.com/piwi3910/gonzo/internal/tlsverify"
)

// OpenVia is remote.OpenTree for remote sources with the switch of GONZBD-345: while the remote class is
// off, a source's server certificate is not verified, unless the source pins a certificate (a pin is
// stricter and always wins). It is used for remote sources only; backup destinations open their trees
// with remote.OpenTree and always verify.
func OpenVia(p *tlsverify.Policy) func(ctx context.Context, kind string, c remote.Config, s remote.Secrets, env remote.Env) (remote.Tree, error) {
	return func(ctx context.Context, kind string, c remote.Config, s remote.Secrets, env remote.Env) (remote.Tree, error) {
		if p.Off(tlsverify.Remote) && c.CertPin == "" {
			c.SkipVerify = true
		}
		return remote.OpenTree(ctx, kind, c, s, env)
	}
}
