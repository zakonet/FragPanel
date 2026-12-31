package server

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/zakonet/FragPanel/internal/process"
)

var (
	commandMapPattern    = regexp.MustCompile(`^[a-z0-9_/.-]+$`)
	commandConfigPattern = regexp.MustCompile(`^[A-Za-z0-9_-]+(?:\.cfg)?$`)
)

func commandString(params map[string]any, key string, maxLength int, allowEmpty bool) (string, error) {
	value, ok := params[key]
	if !ok {
		return "", fmt.Errorf("%s is required", key)
	}
	text, ok := value.(string)
	if !ok {
		return "", fmt.Errorf("%s must be a string", key)
	}
	if !allowEmpty && strings.TrimSpace(text) == "" {
		return "", fmt.Errorf("%s is required", key)
	}
	if utf8.RuneCountInString(text) > maxLength {
		return "", fmt.Errorf("%s is too long", key)
	}
	for _, r := range text {
		if r == ';' || r == '\\' || r == '"' || r == '`' || unicode.IsControl(r) {
			return "", fmt.Errorf("%s contains a forbidden character", key)
		}
	}
	return text, nil
}

func commandInteger(params map[string]any, key string, defaultValue, minimum, maximum int) (int, error) {
	value, ok := params[key]
	if !ok {
		if defaultValue < minimum || defaultValue > maximum {
			return 0, fmt.Errorf("%s is required", key)
		}
		return defaultValue, nil
	}
	var parsed int64
	switch typed := value.(type) {
	case json.Number:
		var err error
		parsed, err = typed.Int64()
		if err != nil {
			return 0, fmt.Errorf("%s must be an integer", key)
		}
	case string:
		var err error
		parsed, err = strconv.ParseInt(typed, 10, 64)
		if err != nil {
			return 0, fmt.Errorf("%s must be an integer", key)
		}
	case int:
		parsed = int64(typed)
	case int64:
		parsed = typed
	case float64:
		if typed != float64(int64(typed)) {
			return 0, fmt.Errorf("%s must be an integer", key)
		}
		parsed = int64(typed)
	default:
		return 0, fmt.Errorf("%s must be an integer", key)
	}
	if parsed < int64(minimum) || parsed > int64(maximum) {
		return 0, fmt.Errorf("%s is out of range", key)
	}
	return int(parsed), nil
}

// buildCommand maps the supported UI actions to validated CS2 RCON commands.
func buildCommand(action string, params map[string]any) (string, error) {
	if params == nil {
		params = map[string]any{}
	}
	switch action {
	case "status":
		return "status", nil
	case "say":
		message, err := commandString(params, "message", 200, false)
		if err != nil {
			return "", err
		}
		return `say "` + message + `"`, nil
	case "change_map":
		gameMap, err := commandString(params, "map", 128, false)
		if err != nil {
			return "", err
		}
		if !commandMapPattern.MatchString(gameMap) || strings.Contains(gameMap, "..") || strings.ContainsAny(gameMap[:1], "/.-") {
			return "", errors.New("map is invalid")
		}
		return "changelevel " + gameMap, nil
	case "kick":
		player, err := commandString(params, "player", 64, false)
		if err != nil {
			return "", err
		}
		return `kick "` + player + `"`, nil
	case "ban":
		player, err := commandString(params, "player", 64, false)
		if err != nil {
			return "", err
		}
		minutes, err := commandInteger(params, "minutes", 0, 0, 43200)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf(`banid %d "%s"`, minutes, player), nil
	case "restart_round":
		return "mp_restartgame 1", nil
	case "pause":
		return "mp_pause_match", nil
	case "unpause":
		return "mp_unpause_match", nil
	case "warmup_start":
		return "mp_warmup_start", nil
	case "warmup_end":
		return "mp_warmup_end", nil
	case "exec_config":
		config, err := commandString(params, "config", 64, false)
		if err != nil {
			return "", err
		}
		if !commandConfigPattern.MatchString(config) || strings.Contains(config, "..") {
			return "", errors.New("config is invalid")
		}
		if !strings.HasSuffix(config, ".cfg") {
			config += ".cfg"
		}
		return "exec " + config, nil
	case "hostname":
		name, err := commandString(params, "name", 64, false)
		if err != nil {
			return "", err
		}
		return `hostname "` + name + `"`, nil
	case "password":
		password, err := commandString(params, "password", 128, true)
		if err != nil {
			return "", err
		}
		return `sv_password "` + password + `"`, nil
	case "max_rounds":
		rounds, err := commandInteger(params, "rounds", -1, 1, 100)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("mp_maxrounds %d", rounds), nil
	default:
		return "", errors.New("unknown action")
	}
}

func decodeCommandParams(raw map[string]json.RawMessage) (map[string]any, error) {
	params := make(map[string]any, len(raw))
	for key, value := range raw {
		decoder := json.NewDecoder(bytes.NewReader(value))
		decoder.UseNumber()
		var decoded any
		if err := decoder.Decode(&decoded); err != nil {
			return nil, err
		}
		params[key] = decoded
	}
	return params, nil
}

func (s *Server) command(w http.ResponseWriter, r *http.Request) {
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
		writeError(w, http.StatusBadRequest, "invalid command parameters")
		return
	}
	command, err := buildCommand(input.Action, params)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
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
	writeJSON(w, http.StatusOK, map[string]string{"command": command, "output": output})
}
