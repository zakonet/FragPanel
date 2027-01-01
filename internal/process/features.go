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

// stripArgPairs drops every "flag value" / "flag=value" pair for flag.
func stripArgPairs(args []string, flag string) []string {
	out := make([]string, 0, len(args))
	for i := 0; i < len(args); i++ {
		if args[i] == flag {
			i++ // also skip the value, if any
			continue
		}
		if len(args[i]) > len(flag) && args[i][:len(flag)+1] == flag+"=" {
			continue
		}
		out = append(out, args[i])
	}
	return out
}

func hasArgPair(args []string, flag string) bool {
	for _, arg := range args {
		if arg == flag || (len(arg) > len(flag) && arg[:len(flag)+1] == flag+"=") {
			return true
		}
	}
	return false
}

// ApplyWorkshopArg remembers a workshop map/collection as the
// instance's map: it is stored on the instance (not in launch
// args — a +host_workshop_map launch arg hangs CS2 before RCON
// opens) and loaded over RCON after each start by
// ensureWorkshopMap. Any stale workshop launch pairs are dropped
// and a stock +map is ensured so the server boots to a map RCON
// can switch away from. Works while running; the caller loads it
// immediately over RCON in that case.
func (m *Manager) ApplyWorkshopArg(id, kind, workshopID, name string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	rt := m.items[id]
	if rt == nil {
		return ErrNotFound
	}
	args := rt.instance.Args
	for _, f := range []string{"+host_workshop_map", "+host_workshop_collection"} {
		args = stripArgPairs(args, f)
	}
	if !hasArgPair(args, "+map") {
		args = append(args, "+map", "de_dust2")
	}
	oldArgs := rt.instance.Args
	oldID, oldName, oldKind := rt.instance.WorkshopMapID, rt.instance.WorkshopMapName, rt.instance.WorkshopMapKind
	rt.instance.Args = args
	rt.instance.WorkshopMapID, rt.instance.WorkshopMapName, rt.instance.WorkshopMapKind = workshopID, name, kind
	// While running the caller issues host_workshop_map itself;
	// mark applied so the status refresher does not reload it.
	if rt.instance.Active() {
		rt.workshopApplied = true
	}
	if err := m.persistLocked(); err != nil {
		rt.instance.Args = oldArgs
		rt.instance.WorkshopMapID, rt.instance.WorkshopMapName, rt.instance.WorkshopMapKind = oldID, oldName, oldKind
		return err
	}
	return nil
}

// ClearWorkshopArg undoes ApplyWorkshopArg when the applied
// workshop entry is deleted: the remembered map is cleared and a
// stock +map de_dust2 fallback is ensured. No-op when a
// different workshop entry is the applied one.
func (m *Manager) ClearWorkshopArg(id, workshopID string) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	rt := m.items[id]
	if rt == nil {
		return false, ErrNotFound
	}
	if rt.instance.WorkshopMapID != workshopID {
		return false, nil
	}
	args := rt.instance.Args
	for _, f := range []string{"+host_workshop_map", "+host_workshop_collection"} {
		args = stripArgPairs(args, f)
	}
	if !hasArgPair(args, "+map") {
		args = append(args, "+map", "de_dust2")
	}
	oldArgs := rt.instance.Args
	oldID, oldName, oldKind := rt.instance.WorkshopMapID, rt.instance.WorkshopMapName, rt.instance.WorkshopMapKind
	rt.instance.Args = args
	rt.instance.WorkshopMapID, rt.instance.WorkshopMapName, rt.instance.WorkshopMapKind = "", "", ""
	if err := m.persistLocked(); err != nil {
		rt.instance.Args = oldArgs
		rt.instance.WorkshopMapID, rt.instance.WorkshopMapName, rt.instance.WorkshopMapKind = oldID, oldName, oldKind
		return false, err
	}
	return true, nil
}
