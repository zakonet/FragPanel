package server

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/zakonet/FragPanel/internal/store"
)

func validWorkshopID(id string) bool {
	if len(id) < 1 || len(id) > 20 {
		return false
	}
	for _, c := range id {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}

func workshopItemsOrEmpty(items []store.WorkshopItem) []store.WorkshopItem {
	if items == nil {
		return []store.WorkshopItem{}
	}
	return items
}

func (s *Server) getWorkshop(w http.ResponseWriter, r *http.Request) {
	item, err := s.manager.Get(r.PathValue("id"))
	if err != nil {
		mapManagerError(w, err)
		return
	}
	s.featuresMu.Lock()
	all, err := s.store.LoadWorkshop()
	s.featuresMu.Unlock()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": workshopItemsOrEmpty(all[item.ID])})
}

func (s *Server) addWorkshop(w http.ResponseWriter, r *http.Request) {
	item, err := s.manager.Get(r.PathValue("id"))
	if err != nil {
		mapManagerError(w, err)
		return
	}
	var input struct {
		WorkshopID string `json:"workshopId"`
		Kind       string `json:"kind"`
		Name       string `json:"name"`
		Apply      *bool  `json:"apply"`
	}
	if err := decodeJSON(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	input.WorkshopID = strings.TrimSpace(input.WorkshopID)
	if !validWorkshopID(input.WorkshopID) {
		writeError(w, http.StatusBadRequest, "workshopId must be 1 to 20 digits")
		return
	}
	kind := strings.TrimSpace(input.Kind)
	if kind == "" {
		kind = "map"
	}
	if kind != "map" && kind != "collection" {
		writeError(w, http.StatusBadRequest, "kind must be map or collection")
		return
	}
	apply := input.Apply == nil || *input.Apply

	s.featuresMu.Lock()
	all, err := s.store.LoadWorkshop()
	var items []store.WorkshopItem
	if err == nil {
		items = all[item.ID]
		found := false
		for i := range items {
			if items[i].WorkshopID == input.WorkshopID {
				items[i].Kind = kind
				items[i].Name = input.Name
				found = true
				break
			}
		}
		if !found {
			items = append(items, store.WorkshopItem{
				WorkshopID: input.WorkshopID, Kind: kind,
				Name: input.Name, AddedAt: time.Now(),
			})
		}
		all[item.ID] = items
		err = s.store.SaveWorkshop(all)
	}
	s.featuresMu.Unlock()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	applied := false
	message := ""
	if apply {
		flag := "+host_workshop_map"
		if kind == "collection" {
			flag = "+host_workshop_collection"
		}
		// Persist first (works running or stopped): the workshop
		// map becomes the startup map, so restarts reload it
		// instead of falling back to the stock +map.
		if err := s.manager.ApplyWorkshopArg(item.ID, flag, input.WorkshopID, input.Name); err != nil {
			message = err.Error()
		} else {
			applied = true
			message = "saved " + flag + " " + input.WorkshopID + " to startup args"
			if item.Status == "running" || item.Status == "starting" {
				command := fmt.Sprintf("%s %s", strings.TrimPrefix(flag, "+"), input.WorkshopID)
				if _, _, err := s.manager.RCON(item.ID, command); err != nil {
					message = "saved to startup args; RCON load failed: " + err.Error()
				} else {
					message = "sent " + command + " via RCON and saved to startup args"
				}
			}
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"items": workshopItemsOrEmpty(items), "applied": applied, "message": message,
	})
}

func (s *Server) deleteWorkshop(w http.ResponseWriter, r *http.Request) {
	item, err := s.manager.Get(r.PathValue("id"))
	if err != nil {
		mapManagerError(w, err)
		return
	}
	workshopID := r.PathValue("workshopId")
	// Clean the launch args first: if the deleted entry was applied
	// to a stopped instance, +host_workshop_map/+host_workshop_collection
	// still points at it and the next start would host it again.
	// Only pairs carrying this exact ID are removed, so deleting a
	// non-applied entry leaves the applied map untouched. This works
	// while running too (stored args only, next start).
	argsCleaned := false
	for _, flag := range []string{"+host_workshop_map", "+host_workshop_collection"} {
		removed, err := s.manager.RemoveArgPairValue(item.ID, flag, workshopID)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		argsCleaned = argsCleaned || removed
	}
	// If the deleted entry was the applied startup map, clear the
	// friendly-name record and restore a stock map fallback.
	if cleared, err := s.manager.ClearWorkshopArg(item.ID, workshopID); err == nil {
		argsCleaned = argsCleaned || cleared
	}
	s.featuresMu.Lock()
	all, err := s.store.LoadWorkshop()
	var items []store.WorkshopItem
	if err == nil {
		kept := make([]store.WorkshopItem, 0, len(all[item.ID]))
		for _, entry := range all[item.ID] {
			if entry.WorkshopID != workshopID {
				kept = append(kept, entry)
			}
		}
		items = kept
		all[item.ID] = kept
		err = s.store.SaveWorkshop(all)
	}
	s.featuresMu.Unlock()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": workshopItemsOrEmpty(items), "argsCleaned": argsCleaned})
}
