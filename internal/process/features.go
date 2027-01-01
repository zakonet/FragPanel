package process

// Logs returns a snapshot copy of the instance's buffered log lines.
func (m *Manager) Logs(id string) ([]LogLine, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	rt := m.items[id]
	if rt == nil {
		return nil, ErrNotFound
	}
	return append([]LogLine(nil), rt.logs...), nil
}

// RemoveArgPairValue drops every "flag value" (or "flag=value") pair
// whose value matches, from the instance's stored launch arguments,
// and reports whether anything was removed. Unlike Update it also
// works while the instance is running: it only edits the stored
// arguments for the next start and never touches the live process.
// Used when a workshop entry is deleted so the next start does not
// host the removed map/collection again.
func (m *Manager) RemoveArgPairValue(id, flag, value string) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	rt := m.items[id]
	if rt == nil {
		return false, ErrNotFound
	}
	args := rt.instance.Args
	out := make([]string, 0, len(args))
	removed := false
	for i := 0; i < len(args); i++ {
		if args[i] == flag && i+1 < len(args) && args[i+1] == value {
			removed = true
			i++ // also skip the value
			continue
		}
		if args[i] == flag+"="+value {
			removed = true
			continue
		}
		out = append(out, args[i])
	}
	if !removed {
		return false, nil
	}
	old := rt.instance.Args
	rt.instance.Args = out
	if err := m.persistLocked(); err != nil {
		rt.instance.Args = old
		return false, err
	}
	return true, nil
}
