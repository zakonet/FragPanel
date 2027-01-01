package server

import (
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/zakonet/FragPanel/internal/configfiles"
	"github.com/zakonet/FragPanel/internal/instance"
	"github.com/zakonet/FragPanel/internal/process"
	"github.com/zakonet/FragPanel/internal/store"
)

type backupInstance struct {
	Name         string   `json:"name"`
	Dir          string   `json:"dir"`
	Executable   string   `json:"executable"`
	Args         []string `json:"args"`
	Port         int      `json:"port"`
	RCONPassword string   `json:"rconPassword"`
	GSLT         string   `json:"gslt"`
	SteamCMDPath string   `json:"steamcmdPath"`
	Insecure     bool     `json:"insecure,omitempty"`
}

type backupConfigFile struct {
	Path    string `json:"path"`
	Content string `json:"content"`
}

type backupFile struct {
	Version     int                  `json:"version"`
	ExportedAt  time.Time            `json:"exportedAt"`
	Instance    backupInstance       `json:"instance"`
	ConfigFiles []backupConfigFile   `json:"configFiles"`
	Schedules   []store.Schedule     `json:"schedules"`
	Workshop    []store.WorkshopItem `json:"workshop"`
}

func (s *Server) getBackup(w http.ResponseWriter, r *http.Request) {
	item, err := s.manager.Get(r.PathValue("id"))
	if err != nil {
		mapManagerError(w, err)
		return
	}
	configFiles := []backupConfigFile{}
	if files, err := configfiles.List(item.Dir); err == nil {
		for _, file := range files {
			content, err := configfiles.Read(item.Dir, file.Path)
			if err != nil {
				continue
			}
			configFiles = append(configFiles, backupConfigFile{Path: file.Path, Content: content})
		}
	}
	s.featuresMu.Lock()
	schedules, schedErr := s.store.LoadSchedules()
	workshop, workshopErr := s.store.LoadWorkshop()
	s.featuresMu.Unlock()
	if schedErr != nil {
		writeError(w, http.StatusInternalServerError, schedErr.Error())
		return
	}
	if workshopErr != nil {
		writeError(w, http.StatusInternalServerError, workshopErr.Error())
		return
	}
	ownSchedules := []store.Schedule{}
	for _, schedule := range schedules {
		if schedule.InstanceID == item.ID {
			ownSchedules = append(ownSchedules, scheduleResponse(schedule, time.Now()))
		}
	}
	args := item.Args
	if args == nil {
		args = []string{}
	}
	backup := backupFile{
		Version:    1,
		ExportedAt: time.Now(),
		Instance: backupInstance{
			Name: item.Name, Dir: item.Dir, Executable: item.Executable,
			Args: args, Port: item.Port, RCONPassword: item.RCONPassword,
			GSLT: item.GSLT, SteamCMDPath: item.SteamCMDPath, Insecure: item.Insecure,
		},
		ConfigFiles: configFiles,
		Schedules:   ownSchedules,
		Workshop:    workshopItemsOrEmpty(workshop[item.ID]),
	}
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", "fragpanel-backup-"+item.ID+".json"))
	writeJSON(w, http.StatusOK, backup)
}

func validateBackupConfigFiles(files []backupConfigFile) error {
	if len(files) > 1000 {
		return errors.New("too many config files (max 1000)")
	}
	for _, file := range files {
		clean := strings.TrimPrefix(filepath.ToSlash(file.Path), "./")
		if !strings.HasPrefix(clean, "game/csgo/cfg/") {
			return fmt.Errorf("config file path must be under game/csgo/cfg/: %q", file.Path)
		}
		if !configfiles.Allowed(clean) {
			return fmt.Errorf("unsupported config file extension: %q", file.Path)
		}
		if len(file.Content) > configfiles.MaxFileSize {
			return fmt.Errorf("config file exceeds %d bytes: %q", configfiles.MaxFileSize, file.Path)
		}
		// Reject traversal segments up front; Resolve re-checks against the
		// real destination directory at write time.
		for _, part := range strings.Split(clean, "/") {
			if part == ".." || part == "" {
				return fmt.Errorf("invalid config file path: %q", file.Path)
			}
		}
	}
	return nil
}

func validateBackupSchedules(schedules []store.Schedule) error {
	for _, schedule := range schedules {
		if err := validateScheduleFields(schedule.Name, schedule.Cron, schedule.Action, schedule.Command); err != nil {
			return fmt.Errorf("invalid schedule %q: %w", schedule.Name, err)
		}
	}
	return nil
}

// writeBackupConfigFiles writes validated config files under dir, resolving
// each path against the real directory to block symlink escapes.
func writeBackupConfigFiles(dir string, files []backupConfigFile) error {
	if err := os.MkdirAll(dir, 0750); err != nil {
		return err
	}
	for _, file := range files {
		rel := strings.TrimPrefix(filepath.ToSlash(file.Path), "./")
		parent := filepath.ToSlash(filepath.Dir(filepath.FromSlash(rel)))
		if _, err := safeInstanceDir(dir, parent, true); err != nil {
			return err
		}
		full, err := configfiles.Resolve(dir, rel)
		if err != nil {
			return err
		}
		if info, err := os.Lstat(full); err == nil && info.Mode()&os.ModeSymlink != 0 {
			return errors.New("symbolic links are not allowed: " + rel)
		} else if err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		if err := os.WriteFile(full, []byte(file.Content), 0600); err != nil {
			return err
		}
	}
	return nil
}

func (s *Server) importBackup(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Backup backupFile `json:"backup"`
		Name   string     `json:"name"`
		Dir    string     `json:"dir"`
		Port   int        `json:"port"`
	}
	if err := decodeJSONLarge(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	backup := input.Backup
	if backup.Version != 1 {
		writeError(w, http.StatusBadRequest, "unsupported backup version")
		return
	}
	if err := validateBackupConfigFiles(backup.ConfigFiles); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := validateBackupSchedules(backup.Schedules); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	for _, entry := range backup.Workshop {
		if !validWorkshopID(entry.WorkshopID) || (entry.Kind != "map" && entry.Kind != "collection") {
			writeError(w, http.StatusBadRequest, "invalid workshop item in backup")
			return
		}
	}
	name := strings.TrimSpace(input.Name)
	if name == "" {
		name = strings.TrimSpace(backup.Instance.Name)
	}
	if name == "" {
		writeError(w, http.StatusBadRequest, "name is required")
		return
	}
	dir := strings.TrimSpace(input.Dir)
	if dir == "" {
		if strings.TrimSpace(backup.Instance.Dir) == "" {
			writeError(w, http.StatusBadRequest, "dir is required")
			return
		}
		var err error
		dir, err = uniqueSiblingDir(backup.Instance.Dir, "-restored")
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
	} else {
		_, nonEmpty, notDir, err := dirState(dir)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		if nonEmpty || notDir {
			writeError(w, http.StatusConflict, "target directory already exists and is not empty")
			return
		}
	}
	port := input.Port
	if port == 0 {
		start := backup.Instance.Port
		if start < 1 || start > 65535 {
			start = 27015
		}
		var ok bool
		port, ok = s.freePort(start, "")
		if !ok {
			writeError(w, http.StatusBadRequest, "no free port available")
			return
		}
	} else if port < 1 || port > 65535 {
		writeError(w, http.StatusBadRequest, "port must be between 1 and 65535")
		return
	}

	args := setArgPair(backup.Instance.Args, "-port", strconv.Itoa(port), false)
	created, err := s.manager.Create(instance.Instance{
		Name: name, Dir: dir, Executable: backup.Instance.Executable,
		Args: args, Port: port, RCONPassword: backup.Instance.RCONPassword,
		GSLT: backup.Instance.GSLT, SteamCMDPath: backup.Instance.SteamCMDPath, Insecure: backup.Instance.Insecure,
	})
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	rollback := func(err error) {
		_ = s.manager.Delete(created.ID)
		_ = os.RemoveAll(dir)
		writeError(w, http.StatusInternalServerError, err.Error())
	}
	if err := writeBackupConfigFiles(dir, backup.ConfigFiles); err != nil {
		rollback(err)
		return
	}
	// Restore schedules and workshop under the new instance ID.
	s.featuresMu.Lock()
	schedules, err := s.store.LoadSchedules()
	if err == nil {
		for _, schedule := range backup.Schedules {
			id, idErr := newScheduleID()
			if idErr != nil {
				err = idErr
				break
			}
			schedule.ID = id
			schedule.InstanceID = created.ID
			schedule.LastRunAt = nil
			schedule.NextRunAt = nil
			schedule.LastResult = ""
			schedules = append(schedules, schedule)
		}
		if err == nil {
			err = s.store.SaveSchedules(schedules)
		}
	}
	if err == nil && len(backup.Workshop) > 0 {
		var workshop map[string][]store.WorkshopItem
		workshop, err = s.store.LoadWorkshop()
		if err == nil {
			workshop[created.ID] = append([]store.WorkshopItem(nil), backup.Workshop...)
			err = s.store.SaveWorkshop(workshop)
		}
	}
	s.featuresMu.Unlock()
	if err != nil {
		rollback(err)
		return
	}
	writeJSON(w, http.StatusCreated, created.Public())
}

func (s *Server) restoreBackup(w http.ResponseWriter, r *http.Request) {
	item, err := s.manager.Get(r.PathValue("id"))
	if err != nil {
		mapManagerError(w, err)
		return
	}
	if item.Status != "stopped" {
		writeError(w, http.StatusConflict, "instance must be stopped to restore")
		return
	}
	var input struct {
		Backup backupFile `json:"backup"`
	}
	if err := decodeJSONLarge(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	backup := input.Backup
	if backup.Version != 1 {
		writeError(w, http.StatusBadRequest, "unsupported backup version")
		return
	}
	if err := validateBackupConfigFiles(backup.ConfigFiles); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	name := strings.TrimSpace(backup.Instance.Name)
	if name == "" {
		name = item.Name
	}
	port := backup.Instance.Port
	if port == 0 {
		port = item.Port
	}
	if port < 1 || port > 65535 {
		writeError(w, http.StatusBadRequest, "port must be between 1 and 65535")
		return
	}
	// The backup's port is not chosen in this request, so restoring
	// onto a port another instance already uses would silently leave
	// two instances that cannot both start. Reject instead of
	// picking a different port behind the operator's back.
	if s.portInUse(port, item.ID) {
		writeError(w, http.StatusConflict, fmt.Sprintf("port %d is already used by another instance", port))
		return
	}
	// Keep the existing ID and Dir; apply everything else exactly (including
	// clearing the RCON password when the backup has none) via UpdateSetup.
	restored := item
	restored.Name = name
	restored.Executable = backup.Instance.Executable
	restored.Args = setArgPair(backup.Instance.Args, "-port", strconv.Itoa(port), false)
	restored.Port = port
	restored.RCONPassword = backup.Instance.RCONPassword
	restored.GSLT = backup.Instance.GSLT
	restored.SteamCMDPath = backup.Instance.SteamCMDPath
	restored.Insecure = backup.Instance.Insecure
	updated, err := s.manager.UpdateSetup(item.ID, restored)
	if err != nil {
		if errors.Is(err, process.ErrNotFound) || errors.Is(err, process.ErrConflict) {
			mapManagerError(w, err)
		} else {
			writeError(w, http.StatusBadRequest, err.Error())
		}
		return
	}
	if err := writeBackupConfigFiles(item.Dir, backup.ConfigFiles); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, updated.Public())
}
