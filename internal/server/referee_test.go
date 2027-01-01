package server

import (
	"strings"
	"testing"
)

func TestBuildRefereeCommands(t *testing.T) {
	cases := []struct {
		action string
		params map[string]any
		want   string // substring of joined commands
	}{
		{"pause", nil, "mp_pause_match"},
		{"unpause", nil, "mp_unpause_match"},
		{"pause_duration", map[string]any{"seconds": 30, "maxTimeouts": 2}, "mp_team_timeout_time 30"},
		{"pause_duration", map[string]any{"seconds": 30, "maxTimeouts": 2}, "mp_team_timeout_max 2"},
		{"tactical_timeout", map[string]any{"team": "ct"}, "Tactical timeout - CT"},
		{"tactical_timeout", map[string]any{"team": "T"}, "Tactical timeout - T"},
		{"technical_pause", nil, "mp_pause_match"},
		{"swap_teams", nil, "mp_swapteams"},
		{"overtime", map[string]any{"enabled": true, "maxRounds": 6, "startMoney": 10000}, "mp_overtime_enable 1"},
		{"overtime", map[string]any{"enabled": false}, "mp_overtime_enable 0"},
		{"knife_round", nil, "mp_startmoney 0"},
		{"knife_round_end", nil, "mp_startmoney 800"},
		{"ready_wait", nil, "mp_warmup_pausetimer 1"},
		{"ready_force_start", nil, "mp_warmup_end"},
		{"match_reset", nil, "mp_restartgame 1"},
		{"round_backup_enable", nil, "mp_backup_round_auto 1"},
		{"round_redo", map[string]any{"round": 7}, "mp_backup_restore_load_file fragpanel_backup_round07.txt"},
		{"coach", map[string]any{"enabled": true}, "sv_coaching_enabled 1"},
		{"gotv_delay", map[string]any{"seconds": 90}, "tv_delay 90"},
		{"halftime_pause", map[string]any{"seconds": 60}, "mp_halftime_pausetimer 60"},
		{"announce", map[string]any{"message": "last round"}, `say "[Referee] last round"`},
	}
	for _, tc := range cases {
		commands, err := buildRefereeCommands(tc.action, tc.params)
		if err != nil {
			t.Errorf("%s: unexpected error %v", tc.action, err)
			continue
		}
		if !strings.Contains(strings.Join(commands, "\n"), tc.want) {
			t.Errorf("%s: commands %q do not contain %q", tc.action, commands, tc.want)
		}
	}
}

func TestBuildRefereeCommandsRejects(t *testing.T) {
	cases := []struct {
		action string
		params map[string]any
	}{
		{"unknown", nil},
		{"tactical_timeout", map[string]any{"team": "spec"}},
		{"tactical_timeout", map[string]any{"team": "ct; quit"}},
		{"pause_duration", map[string]any{"seconds": 1}},
		{"pause_duration", map[string]any{"seconds": 9999}},
		{"overtime", map[string]any{"maxRounds": 1}},
		{"round_redo", map[string]any{"round": 0}},
		{"round_redo", map[string]any{}},
		{"gotv_delay", map[string]any{"seconds": -5}},
		{"announce", map[string]any{"message": `hi"; quit`}},
		{"announce", map[string]any{"message": ""}},
		{"coach", map[string]any{"enabled": "yes"}},
	}
	for _, tc := range cases {
		if commands, err := buildRefereeCommands(tc.action, tc.params); err == nil {
			t.Errorf("%s %v: expected error, got %q", tc.action, tc.params, commands)
		}
	}
}

func TestParseCvarValue(t *testing.T) {
	output := "\"mp_maxrounds\" = \"24\" ( def. \"30\" )\n - max number of rounds"
	value, ok := parseCvarValue(output, "mp_maxrounds")
	if !ok || value != "24" {
		t.Fatalf("got %q, %v", value, ok)
	}
	if _, ok := parseCvarValue(output, "tv_delay"); ok {
		t.Fatal("unexpected match for absent cvar")
	}
	// CS2 answers cvar queries unquoted (verified on a real server).
	value, ok = parseCvarValue("mp_maxrounds = 24\n", "mp_maxrounds")
	if !ok || value != "24" {
		t.Fatalf("unquoted: got %q, %v", value, ok)
	}
	value, ok = parseCvarValue("tv_delay = 105\n", "tv_delay")
	if !ok || value != "105" {
		t.Fatalf("unquoted tv_delay: got %q, %v", value, ok)
	}
}

func TestTacticalTimeoutUsesPauseMatch(t *testing.T) {
	// timeout_ct/timeout_t do not exist in CS2 (real-server verified);
	// the referee tactical timeout must pause the match instead.
	for _, team := range []string{"ct", "t"} {
		commands, err := buildRefereeCommands("tactical_timeout", map[string]any{"team": team})
		if err != nil {
			t.Fatal(err)
		}
		joined := strings.Join(commands, "\n")
		if !strings.Contains(joined, "mp_pause_match") {
			t.Fatalf("team %s: commands %q missing mp_pause_match", team, commands)
		}
		if strings.Contains(joined, "timeout_ct") || strings.Contains(joined, "timeout_t") {
			t.Fatalf("team %s: commands %q use nonexistent timeout command", team, commands)
		}
	}
}
