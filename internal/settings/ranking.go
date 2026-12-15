package settings

import (
	"context"
	"strconv"
)

// KeyServerRanking is the setting that orders servers of the same priority
// tier and role by measured success for the age of the article (GONZBD-204).
const KeyServerRanking = "server_ranking"

// ServerRanking reports whether automatic server ranking is on; off by default.
func (st *Store) ServerRanking(ctx context.Context) (bool, error) {
	return st.getBool(ctx, KeyServerRanking)
}

// SetServerRanking switches automatic server ranking.
func (st *Store) SetServerRanking(ctx context.Context, on bool) error {
	return st.Set(ctx, KeyServerRanking, strconv.FormatBool(on))
}
