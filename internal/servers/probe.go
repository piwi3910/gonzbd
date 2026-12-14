package servers

import "context"

// List returns every configured server with its credentials and the proxy its
// connections use (EffectiveProxy). It is for in-process readers such as the
// health checks; the API shows passwords masked.
func (m *Manager) List(ctx context.Context) ([]Server, error) {
	list, err := m.repo.List(ctx)
	if err != nil {
		return nil, err
	}
	for i := range list {
		list[i].EffectiveProxy = m.effectiveProxy(list[i])
	}
	return list, nil
}

// Get returns one server like List does; ErrNotFound when the id is unknown.
func (m *Manager) Get(ctx context.Context, id string) (Server, error) {
	s, err := m.repo.Get(ctx, id)
	if err != nil {
		return Server{}, err
	}
	s.EffectiveProxy = m.effectiveProxy(s)
	return s, nil
}
