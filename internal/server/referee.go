package server

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strings"

	"github.com/zakonet/FragPanel/internal/process"
)

// Referee (match admin) actions. Each action maps to one or more validated
// CS2 console commands sent over RCON in order. Native CS2 has no ready-up
// or knife-round system without a match plugin, so those actions use the
// closest native equivalents (warmup timer pause + announcements, and a
// no-buy/no-starting-weapon round) and say so in the UI.

var refereeBackupPattern = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

func refereeBool(params map[string]any, key string, defaultValue bool) (bool, error) {
	value, ok := params[key]
	if !ok {
		return defaultValue, nil
	}
	typed, ok := value.(bool)
	if !ok {
		return false, fmt.Errorf("%s must be a boolean", key)
	}
	return typed, nil
}

func refereeTeam(params map[string]any) (string, error) {
	team, err := commandString(params, "team", 8, false)
	if err != nil {
		return "", err
	}
	switch strings.ToLower(team) {
	case "ct", "t":
		return strings.ToLower(team), nil
	default:
		return "", errors.New("team must be ct or t")
	}
}

// buildRefereeCommands maps a referee action to its console commands.
func buildRefereeCommands(action string, params map[string]any) ([]string, error) {
	if params == nil {
		params = map[string]any{}
	}
	switch action {
	case "pause":
		return []string{"mp_pause_match", `say "[FragPanel] Match paused by referee"`}, nil
	case "unpause":
		return []string{"mp_unpause_match", `say "[FragPanel] Match resumed"`}, nil
	case "pause_duration":
		// How long a tactical timeout lasts, and how many each team gets.
		seconds, err := commandInteger(params, "seconds", -1, 5, 600)
		if err != nil {
			return nil, err
		}
		maxTimeouts, err := commandInteger(params, "maxTimeouts", 1, 0, 10)
		if err != nil {
			return nil, err
		}
		return []string{
			fmt.Sprintf("mp_team_timeout_time %d", seconds),
			fmt.Sprintf("mp_team_timeout_max %d", maxTimeouts),
		}, nil
	case "tactical_timeout":
		team, err := refereeTeam(params)
		if err != nil {
			return nil, err
		}
		// CS2 has no timeout_ct/timeout_t console commands (verified
		// on a real server: "unknown command"). A native tactical
		// timeout is called by the team itself and governed by the
		// mp_team_timeout_time/mp_team_timeout_max cvars (see
		// pause_duration); there is no RCON command that spends one
		// team's timeout. The referee equivalent is a match pause
		// announced for that team, resumed with unpause. Note this
		// does not consume the team's timeout count and does not
		// auto-resume after mp_team_timeout_time.
		return []string{
			"mp_pause_match",
			fmt.Sprintf(`say "[FragPanel] Tactical timeout - %s (referee pause; resume with unpause)"`, strings.ToUpper(team)),
		}, nil
	case "technical_pause":
		// No native technical timeout; a full match pause is the equivalent.
		return []string{"mp_pause_match", `say "[FragPanel] Technical pause - match paused by referee"`}, nil
	case "swap_teams":
		return []string{"mp_swapteams", `say "[FragPanel] Teams swapped by referee"`}, nil
	case "scramble_teams":
		return []string{"mp_scrambleteams"}, nil
	case "overtime":
		enabled, err := refereeBool(params, "enabled", true)
		if err != nil {
			return nil, err
		}
		maxRounds, err := commandInteger(params, "maxRounds", 6, 2, 30)
		if err != nil {
			return nil, err
		}
		startMoney, err := commandInteger(params, "startMoney", 10000, 0, 16000)
		if err != nil {
			return nil, err
		}
		enable := 0
		if enabled {
			enable = 1
		}
		return []string{
			fmt.Sprintf("mp_overtime_enable %d", enable),
			fmt.Sprintf("mp_overtime_maxrounds %d", maxRounds),
			fmt.Sprintf("mp_overtime_startmoney %d", startMoney),
		}, nil
	case "knife_round":
		// Native approximation: no buy time, no starting weapons or money,
		// short freeze time, then restart into the round. A match plugin is
		// still needed to strip weapons players already hold.
		return []string{
			"mp_freezetime 3",
			"mp_buytime 0",
			"mp_buy_anywhere 0",
			"mp_startmoney 0",
			"mp_ct_default_primary \"\"",
			"mp_ct_default_secondary \"\"",
			"mp_t_default_primary \"\"",
			"mp_t_default_secondary \"\"",
			"mp_warmup_end",
			"mp_restartgame 1",
			`say "[FragPanel] Knife round - winner picks side"`,
		}, nil
	case "knife_round_end":
		// Restore competitive defaults after the knife round.
		return []string{
			"mp_freezetime 15",
			"mp_buytime 20",
			"mp_startmoney 800",
			"mp_ct_default_secondary weapon_hkp2000",
			"mp_t_default_secondary weapon_glock",
			"mp_warmup_start",
		}, nil
	case "ready_wait":
		// Hold warmup until the referee force-starts; announce ready-up.
		return []string{
			"mp_warmup_pausetimer 1",
			"mp_warmup_start",
			`say "[FragPanel] Ready up - match starts when both teams are ready"`,
		}, nil
	case "ready_force_start":
		return []string{
			"mp_warmup_pausetimer 0",
			"mp_warmup_end",
			"mp_restartgame 1",
			`say "[FragPanel] Match live - good luck, have fun"`,
		}, nil
	case "match_reset":
		return []string{
			"mp_warmup_pausetimer 0",
			"mp_restartgame 1",
			`say "[FragPanel] Match reset by referee"`,
		}, nil
	case "round_backup_enable":
		// Enable per-round backups so a round can be restored later.
		return []string{
			"mp_backup_round_auto 1",
			"mp_backup_round_file fragpanel_backup",
		}, nil
	case "round_redo":
		round, err := commandInteger(params, "round", -1, 1, 100)
		if err != nil {
			return nil, err
		}
		file := fmt.Sprintf("fragpanel_backup_round%02d.txt", round)
		if !refereeBackupPattern.MatchString(strings.TrimSuffix(file, ".txt")) {
			return nil, errors.New("round is invalid")
		}
		return []string{"mp_backup_restore_load_file " + file}, nil
	case "coach":
		enabled, err := refereeBool(params, "enabled", true)
		if err != nil {
			return nil, err
		}
		enable := 0
		if enabled {
			enable = 1
		}
		return []string{
			fmt.Sprintf("sv_coaching_enabled %d", enable),
			`say "[FragPanel] Coaches: use coach ct / coach t in console to take the coach slot"`,
		}, nil
	case "gotv_delay":
		seconds, err := commandInteger(params, "seconds", -1, 0, 300)
		if err != nil {
			return nil, err
		}
		return []string{
			"tv_enable 1",
			fmt.Sprintf("tv_delay %d", seconds),
		}, nil
	case "halftime_pause":
		seconds, err := commandInteger(params, "seconds", -1, 0, 600)
		if err != nil {
			return nil, err
		}
		return []string{fmt.Sprintf("mp_halftime_pausetimer %d", seconds)}, nil
	case "announce":
		message, err := commandString(params, "message", 200, false)
		if err != nil {
			return nil, err
		}
		return []string{`say "[Referee] ` + message + `"`}, nil
	default:
		return nil, errors.New("unknown referee action")
	}
}

func (s *Server) referee(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Action string                     `json:"action"`
		Params map[string]json.RawMessage `json:"params"`
	}
	if err := decodeJSON(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	params, err := decodeCommandParams(input.Params)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid referee parameters")
		return
	}
	commands, err := buildRefereeCommands(input.Action, params)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	outputs := make([]string, 0, len(commands))
	for _, command := range commands {
		_, output, err := s.manager.RCON(r.PathValue("id"), command)
		if errors.Is(err, process.ErrConflict) {
			writeError(w, http.StatusConflict, "instance is not running")
			return
		}
		if err != nil {
			if errors.Is(err, process.ErrNotFound) {
				writeError(w, http.StatusNotFound, "instance not found")
			} else {
				writeError(w, http.StatusBadGateway, "RCON is unreachable")
			}
			return
		}
		outputs = append(outputs, output)
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"action":   input.Action,
		"commands": commands,
		"outputs":  outputs,
	})
}

// refereeStatusCvars are queried (in order) for the match status display.
var refereeStatusCvars = []string{
	"mp_maxrounds",
	"mp_overtime_enable",
	"mp_overtime_maxrounds",
	"mp_team_timeout_time",
	"mp_team_timeout_max",
	"mp_halftime_pausetimer",
	"mp_warmup_pausetimer",
	"tv_delay",
	"sv_coaching_enabled",
}

var cvarValuePattern = regexp.MustCompile(`"([^"]+)"\s*=\s*"([^"]*)"`)

// parseCvarValue extracts a cvar's value from a query response. Classic
// Source answers `"mp_maxrounds" = "24" ( def. "30" )`; CS2 answers
// unquoted (verified on a real server): `mp_maxrounds = 24`.
func parseCvarValue(output, name string) (string, bool) {
	for _, match := range cvarValuePattern.FindAllStringSubmatch(output, -1) {
		if match[1] == name {
			return match[2], true
		}
	}
	unquoted := regexp.MustCompile(`(?m)^` + regexp.QuoteMeta(name) + `\s*=\s*(\S+)`)
	if match := unquoted.FindStringSubmatch(output); match != nil {
		return match[1], true
	}
	return "", false
}

func (s *Server) refereeStatus(w http.ResponseWriter, r *http.Request) {
	item, err := s.manager.Get(r.PathValue("id"))
	if err != nil {
		mapManagerError(w, err)
		return
	}
	if !item.Active() {
		writeJSON(w, http.StatusOK, map[string]any{
			"running": false,
			"cvars":   map[string]string{},
			"status":  "",
		})
		return
	}
	cvars := make(map[string]string, len(refereeStatusCvars))
	for _, name := range refereeStatusCvars {
		_, output, err := s.manager.RCON(item.ID, name)
		if err != nil {
			continue
		}
		if value, ok := parseCvarValue(output, name); ok {
			cvars[name] = value
		}
	}
	_, statusOutput, _ := s.manager.RCON(item.ID, "status")
	writeJSON(w, http.StatusOK, map[string]any{
		"running": true,
		"cvars":   cvars,
		"status":  statusOutput,
	})
}
