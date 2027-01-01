package server

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// presetInfo is the public description of one match-mode preset.
type presetInfo struct {
	Key         string `json:"key"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

// presetDefinition holds the cfg lines written for a preset. game_type and
// game_mode are emitted first; lines are plain "cvar value" pairs.
type presetDefinition struct {
	info     presetInfo
	gameType int
	gameMode int
	lines    []string
}

var presetDefinitions = []presetDefinition{
	{
		info:     presetInfo{Key: "competitive", Name: "竞技模式", Description: "5v5 竞技规则：24 回合、友军伤害开启、经济与冻结时间按官方竞技标准。"},
		gameType: 0,
		gameMode: 1,
		lines: []string{
			"mp_maxrounds 24",
			"mp_roundtime 1.92",
			"mp_roundtime_defuse 1.92",
			"mp_freezetime 15",
			"mp_round_restart_delay 10",
			"mp_win_panel_display_time 5",
			"mp_buytime 20",
			"mp_buy_anywhere 0",
			"mp_startmoney 800",
			"mp_c4timer 40",
			"mp_friendlyfire 1",
			"mp_autoteambalance 0",
			"mp_limitteams 0",
			"mp_respawn_on_death_ct 0",
			"mp_respawn_on_death_t 0",
			"sv_cheats 0",
			"sv_infinite_ammo 0",
		},
	},
	{
		info:     presetInfo{Key: "casual", Name: "休闲模式", Description: "休闲规则：友军伤害关闭、自动平衡队伍、起始金钱更高，适合热身和娱乐局。"},
		gameType: 0,
		gameMode: 0,
		lines: []string{
			"mp_maxrounds 15",
			"mp_roundtime 2.25",
			"mp_roundtime_defuse 2.25",
			"mp_freezetime 6",
			"mp_buytime 90",
			"mp_buy_anywhere 0",
			"mp_startmoney 1000",
			"mp_c4timer 40",
			"mp_friendlyfire 0",
			"mp_autoteambalance 1",
			"mp_limitteams 2",
			"mp_respawn_on_death_ct 0",
			"mp_respawn_on_death_t 0",
			"sv_cheats 0",
			"sv_infinite_ammo 0",
		},
	},
	{
		info:     presetInfo{Key: "deathmatch", Name: "死亡竞赛", Description: "死亡竞赛：死亡后立即复活、单局计时 10 分钟，适合练枪热身。"},
		gameType: 1,
		gameMode: 2,
		lines: []string{
			"mp_timelimit 10",
			"mp_roundtime 10",
			"mp_freezetime 0",
			"mp_buytime 9999",
			"mp_buy_anywhere 1",
			"mp_startmoney 16000",
			"mp_friendlyfire 0",
			"mp_autoteambalance 1",
			"mp_limitteams 2",
			"mp_respawn_on_death_ct 1",
			"mp_respawn_on_death_t 1",
			"mp_respawn_immunitytime 1",
			"sv_cheats 0",
			"sv_infinite_ammo 0",
		},
	},
	{
		info:     presetInfo{Key: "aim", Name: "Aim 练枪", Description: "Aim 地图练枪：无冻结时间、满金钱随地购买、无限子弹，回合快速轮转。"},
		gameType: 0,
		gameMode: 1,
		lines: []string{
			"mp_maxrounds 30",
			"mp_roundtime 1.5",
			"mp_roundtime_defuse 1.5",
			"mp_freezetime 0",
			"mp_warmuptime 0",
			"mp_buytime 9999",
			"mp_buy_anywhere 1",
			"mp_startmoney 16000",
			"mp_friendlyfire 0",
			"mp_autoteambalance 0",
			"mp_limitteams 0",
			"mp_respawn_on_death_ct 0",
			"mp_respawn_on_death_t 0",
			"sv_cheats 0",
			"sv_infinite_ammo 1",
		},
	},
}

// presetByKey looks up a preset definition by its key.
func presetByKey(key string) (presetDefinition, bool) {
	for _, preset := range presetDefinitions {
		if preset.info.Key == key {
			return preset, true
		}
	}
	return presetDefinition{}, false
}

// presetConfigName is the cfg file name a preset is written to, relative to
// game/csgo/cfg.
func presetConfigName(key string) string {
	return "fragpanel-" + key + ".cfg"
}

// renderPresetConfig renders the cfg file contents for a preset key. It is
// a pure function; ok is false for unknown keys.
func renderPresetConfig(key string) (string, bool) {
	preset, ok := presetByKey(key)
	if !ok {
		return "", false
	}
	var builder strings.Builder
	fmt.Fprintf(&builder, "// FragPanel preset: %s (%s)\n", preset.info.Key, preset.info.Name)
	fmt.Fprintf(&builder, "// %s\n", preset.info.Description)
	fmt.Fprintf(&builder, "game_type %d\n", preset.gameType)
	fmt.Fprintf(&builder, "game_mode %d\n", preset.gameMode)
	for _, line := range preset.lines {
		builder.WriteString(line)
		builder.WriteByte('\n')
	}
	fmt.Fprintf(&builder, "echo \"FragPanel preset applied: %s\"\n", preset.info.Key)
	return builder.String(), true
}

func (s *Server) listPresets(w http.ResponseWriter, r *http.Request) {
	presets := make([]presetInfo, 0, len(presetDefinitions))
	for _, preset := range presetDefinitions {
		presets = append(presets, preset.info)
	}
	writeJSON(w, http.StatusOK, presets)
}

func (s *Server) applyPreset(w http.ResponseWriter, r *http.Request) {
	item, err := s.manager.Get(r.PathValue("id"))
	if err != nil {
		mapManagerError(w, err)
		return
	}
	var input struct {
		Preset string `json:"preset"`
	}
	if err := decodeJSON(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	key := strings.TrimSpace(input.Preset)
	content, ok := renderPresetConfig(key)
	if !ok {
		writeError(w, http.StatusBadRequest, "unknown preset")
		return
	}
	cfgDir, err := safeInstanceDir(item.Dir, "game/csgo/cfg", true)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	name := presetConfigName(key)
	target := filepath.Join(cfgDir, name)
	tmp := target + ".tmp"
	if err := os.WriteFile(tmp, []byte(content), 0644); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if err := os.Rename(tmp, target); err != nil {
		_ = os.Remove(tmp)
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	applied := false
	message := ""
	if item.Active() {
		if _, _, err := s.manager.RCON(item.ID, "exec "+name); err != nil {
			message = "cfg written but RCON exec failed: " + err.Error()
		} else {
			applied = true
		}
	} else {
		message = "instance is not running; cfg written only"
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":      true,
		"preset":  key,
		"path":    "game/csgo/cfg/" + name,
		"applied": applied,
		"message": message,
		"note":    "game_type/game_mode changes take full effect after the next map change or restart",
	})
}
