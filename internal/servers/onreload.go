package servers

// SetOnReload registers f to be called after every Reload, that is after
// server settings changed. f must not block: it only wakes whoever follows the
// servers (the automatic memory budget, GONZBD-259). Call it before Start.
func (m *Manager) SetOnReload(f func()) { m.onReload = f }

func (m *Manager) notifyReload() {
	if m.onReload != nil {
		m.onReload()
	}
}
