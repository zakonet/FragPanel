package server

import (
	"encoding/json"
	"net/http"
	"path/filepath"
	"testing"

	"github.com/zakonet/FragPanel/internal/instance"
)

func TestBuildCommandMappings(t *testing.T) {
	cases := []struct {
		name   string
		action string
		params map[string]any
		want   string
	}{
		{name: "status", action: "status", want: "status"},
		{name: "say", action: "say", params: map[string]any{"message": "Hello team"}, want: `say "Hello team"`},
		{name: "change map", action: "change_map", params: map[string]any{"map": "de_dust2"}, want: "changelevel de_dust2"},
		{name: "kick", action: "kick", params: map[string]any{"player": "Player One"}, want: `kick "Player One"`},
		{name: "ban permanent", action: "ban", params: map[string]any{"player": "76561198000000000"}, want: `banid 0 "76561198000000000"`},
		{name: "ban timed", action: "ban", params: map[string]any{"player": "Player One", "minutes": "30"}, want: `banid 30 "Player One"`},
		{name: "restart round", action: "restart_round", want: "mp_restartgame 1"},
		{name: "pause", action: "pause", want: "mp_pause_match"},
		{name: "unpause", action: "unpause", want: "mp_unpause_match"},
		{name: "warmup start", action: "warmup_start", want: "mp_warmup_start"},
		{name: "warmup end", action: "warmup_end", want: "mp_warmup_end"},
		{name: "exec config adds suffix", action: "exec_config", params: map[string]any{"config": "match-day"}, want: "exec match-day.cfg"},
		{name: "exec config preserves suffix", action: "exec_config", params: map[string]any{"config": "match-day.cfg"}, want: "exec match-day.cfg"},
		{name: "hostname", action: "hostname", params: map[string]any{"name": "FragPanel Arena"}, want: `hostname "FragPanel Arena"`},
		{name: "password", action: "password", params: map[string]any{"password": "join me"}, want: `sv_password "join me"`},
		{name: "clear password", action: "password", params: map[string]any{"password": ""}, want: `sv_password ""`},
		{name: "max rounds", action: "max_rounds", params: map[string]any{"rounds": json.Number("24")}, want: "mp_maxrounds 24"},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			got, err := buildCommand(test.action, test.params)
			if err != nil || got != test.want {
				t.Fatalf("buildCommand = (%q, %v), want %q", got, err, test.want)
			}
		})
	}
}

func TestBuildCommandRejectsInvalidInput(t *testing.T) {
	cases := []struct {
		name   string
		action string
		params map[string]any
	}{
		{name: "semicolon", action: "say", params: map[string]any{"message": "hello; quit"}},
		{name: "newline", action: "say", params: map[string]any{"message": "hello\nquit"}},
		{name: "carriage return", action: "hostname", params: map[string]any{"name": "hello\rquit"}},
		{name: "quote", action: "kick", params: map[string]any{"player": `name";quit`}},
		{name: "backtick", action: "say", params: map[string]any{"message": "hello`quit"}},
		{name: "backslash", action: "hostname", params: map[string]any{"name": `hello\quit`}},
		{name: "map whitespace", action: "change_map", params: map[string]any{"map": "de dust2"}},
		{name: "map uppercase", action: "change_map", params: map[string]any{"map": "DE_DUST2"}},
		{name: "map traversal", action: "change_map", params: map[string]any{"map": "de/../dust2"}},
		{name: "map leading slash", action: "change_map", params: map[string]any{"map": "/de_dust2"}},
		{name: "config path", action: "exec_config", params: map[string]any{"config": "../autoexec"}},
		{name: "config separator", action: "exec_config", params: map[string]any{"config": "nested/match"}},
		{name: "rounds too low", action: "max_rounds", params: map[string]any{"rounds": 0}},
		{name: "rounds too high", action: "max_rounds", params: map[string]any{"rounds": 101}},
		{name: "rounds nonnumeric", action: "max_rounds", params: map[string]any{"rounds": "many"}},
		{name: "rounds fractional", action: "max_rounds", params: map[string]any{"rounds": json.Number("1.5")}},
		{name: "ban too long", action: "ban", params: map[string]any{"player": "player", "minutes": 43201}},
		{name: "ban negative", action: "ban", params: map[string]any{"player": "player", "minutes": -1}},
		{name: "unknown action", action: "rcon", params: map[string]any{"command": "quit"}},
		{name: "say missing message", action: "say"},
		{name: "kick missing player", action: "kick"},
		{name: "map missing map", action: "change_map"},
		{name: "config missing config", action: "exec_config"},
		{name: "password missing field", action: "password"},
		{name: "rounds missing field", action: "max_rounds"},
		{name: "ban missing player", action: "ban"},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			if command, err := buildCommand(test.action, test.params); err == nil {
				t.Fatalf("buildCommand accepted input and returned %q", command)
			}
		})
	}
}

func TestCommandHandlerErrorMapping(t *testing.T) {
	app, _, err := New(t.TempDir(), "test-password")
	if err != nil {
		t.Fatal(err)
	}
	handler := app.Handler()
	cookie := loginCookie(t, handler, "test-password")
	created, err := app.manager.Create(instance.Instance{
		Name: "stopped", Dir: filepath.Join(t.TempDir(), "stopped"), Port: 27112,
	})
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name string
		id   string
		body string
		want int
	}{
		{name: "not running", id: created.ID, body: `{"action":"status"}`, want: http.StatusConflict},
		{name: "missing instance", id: "missing", body: `{"action":"status"}`, want: http.StatusNotFound},
		{name: "invalid action", id: created.ID, body: `{"action":"raw_rcon"}`, want: http.StatusBadRequest},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			response := apiRequest(handler, cookie, http.MethodPost, "/api/instances/"+test.id+"/command", test.body)
			if response.Code != test.want {
				t.Fatalf("command status = %d, want %d: %s", response.Code, test.want, response.Body.String())
			}
		})
	}
}
