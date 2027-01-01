package instance

import (
	"strings"
	"time"
)

// RedactedPlaceholder replaces secret values (GSLT, RCON password in
// launch args) in API responses. Sending it back on update means
// "keep the stored value"; the process manager restores the real
// secret instead of overwriting it with the placeholder.
const RedactedPlaceholder = "***"

// secretArgFlags are launch-arg flags whose following value (or
// "=value" suffix) is a secret and must never leave the API.
var secretArgFlags = map[string]bool{
	"+rcon_password":      true,
	"+sv_setsteamaccount": true,
	"+sv_password":        true,
	"-rcon_password":      true,
}

// RedactArgs returns a copy of args with secret flag values replaced
// by RedactedPlaceholder. Any standalone arg exactly equal to one of
// secrets (when non-empty) is redacted too, so a secret pasted
// outside its usual flag still does not leak.
func RedactArgs(args []string, secrets ...string) []string {
	out := make([]string, len(args))
	copy(out, args)
	for i, arg := range out {
		if flag, _, found := strings.Cut(arg, "="); found && secretArgFlags[strings.ToLower(flag)] {
			out[i] = flag + "=" + RedactedPlaceholder
			continue
		}
		if secretArgFlags[strings.ToLower(arg)] && i+1 < len(out) {
			out[i+1] = RedactedPlaceholder
		}
	}
	for _, secret := range secrets {
		if secret == "" {
			continue
		}
		for i, arg := range out {
			if arg == secret {
				out[i] = RedactedPlaceholder
			}
		}
	}
	return out
}

// RestoreRedactedArgs replaces RedactedPlaceholder values in incoming
// args with the corresponding values from the stored args, matching
// by flag (and by position for standalone placeholders). A
// placeholder with no stored counterpart is dropped together with
// its flag, so the placeholder itself is never persisted or passed
// to the server process. Non-placeholder args pass through verbatim,
// so deliberately changing or removing a secret still works.
func RestoreRedactedArgs(incoming, stored []string) []string {
	storedByFlag := make(map[string]string)
	for i, arg := range stored {
		if flag, value, found := strings.Cut(arg, "="); found && secretArgFlags[strings.ToLower(flag)] {
			storedByFlag[strings.ToLower(flag)] = value
		} else if secretArgFlags[strings.ToLower(arg)] && i+1 < len(stored) {
			storedByFlag[strings.ToLower(arg)] = stored[i+1]
		}
	}
	out := make([]string, 0, len(incoming))
	for i := 0; i < len(incoming); i++ {
		arg := incoming[i]
		if flag, value, found := strings.Cut(arg, "="); found && secretArgFlags[strings.ToLower(flag)] {
			if value == RedactedPlaceholder {
				if real, ok := storedByFlag[strings.ToLower(flag)]; ok {
					out = append(out, flag+"="+real)
				}
				continue
			}
			out = append(out, arg)
			continue
		}
		if secretArgFlags[strings.ToLower(arg)] && i+1 < len(incoming) && incoming[i+1] == RedactedPlaceholder {
			if real, ok := storedByFlag[strings.ToLower(arg)]; ok {
				out = append(out, arg, real)
			}
			i++
			continue
		}
		if arg == RedactedPlaceholder {
			if i < len(stored) && stored[i] != RedactedPlaceholder {
				out = append(out, stored[i])
			}
			continue
		}
		out = append(out, arg)
	}
	return out
}

// Instance contains the persisted configuration and current process state.
type Instance struct {
	ID           string   `json:"id"`
	Name         string   `json:"name"`
	Dir          string   `json:"dir"`
	Executable   string   `json:"executable"`
	Args         []string `json:"args"`
	Port         int      `json:"port"`
	RCONPassword string   `json:"rconPassword"`
	GSLT         string   `json:"gslt"`
	SteamCMDPath string   `json:"steamcmdPath"`
	// SharedDir, when set, is the CS2 install this instance links
	// its game files from (symlink farm in Dir; cfg/addons/logs
	// stay per-instance). Empty means Dir holds its own install.
	SharedDir string `json:"sharedDir,omitempty"`
	// Insecure disables VAC by launching with -insecure. The zero value
	// keeps VAC on, so instances persisted before this field existed
	// stay VAC-secured.
	Insecure bool `json:"insecure,omitempty"`
	// Status is stopped | starting | running | stopping | updating.
	// "starting" means the process is up but RCON "status" has not
	// succeeded yet; the first successful refresh flips it to running.
	Status    string     `json:"status"`
	PID       int        `json:"pid"`
	StartedAt *time.Time `json:"startedAt"`
	Players   *int       `json:"players"`
	// Humans and Bots split Players when the status output reports
	// them separately; nil when unknown.
	Humans     *int    `json:"humans"`
	Bots       *int    `json:"bots"`
	MaxPlayers *int    `json:"maxPlayers"`
	Map        *string `json:"map"`
	// WorkshopMapID/Name record the workshop map or collection
	// applied to this instance. It is deliberately not a launch
	// arg: +host_workshop_map on the command line hangs CS2
	// before RCON opens (verified on a real server), so the
	// panel re-issues host_workshop_map over RCON once the
	// server is up after each start. The name lets the UI show
	// a friendly map name instead of the raw internal one.
	WorkshopMapID   string `json:"workshopMapId,omitempty"`
	WorkshopMapName string `json:"workshopMapName,omitempty"`
	// WorkshopMapKind is "map" or "collection".
	WorkshopMapKind string `json:"workshopMapKind,omitempty"`
	// Hostname and ServerVersion come from RCON "status" while
	// running; nil means unknown.
	Hostname      *string `json:"hostname"`
	ServerVersion *string `json:"serverVersion"`
	// VACActive is the runtime VAC state parsed from RCON "status"
	// while running; nil means unknown (stopped or not yet refreshed).
	VACActive *bool `json:"vacActive"`
	// StatusUpdatedAt is when the last successful RCON status
	// refresh landed; nil if none since start. RCONOK reports
	// whether the most recent refresh attempt succeeded, so the UI
	// can show last-known players/map as stale instead of blank.
	StatusUpdatedAt *time.Time `json:"statusUpdatedAt"`
	RCONOK          bool       `json:"rconOk"`
	// GameType/GameMode are the live game_type/game_mode cvars
	// (0/1 competitive, 0/0 casual, 1/2 deathmatch); nil unknown.
	GameType *int `json:"gameType"`
	GameMode *int `json:"gameMode"`
	// MatchPhase is warmup | live | halftime | ended | hibernating,
	// derived from the server log file events plus the status
	// hibernating marker; "" when unknown.
	MatchPhase string `json:"matchPhase"`
	// ScoreCT/ScoreT/Round/MaxRounds come from log events and the
	// mp_maxrounds cvar; nil when no match data has been seen.
	ScoreCT   *int `json:"scoreCt"`
	ScoreT    *int `json:"scoreT"`
	Round     *int `json:"round"`
	MaxRounds *int `json:"maxRounds"`
	// ServerFPS is the FPS column of RCON "stats" (~tick rate).
	ServerFPS   *float64 `json:"serverFps"`
	Hibernating bool     `json:"hibernating"`
}

// Active reports whether the instance process is up (starting or
// running), i.e. RCON may answer and stop/restart apply.
func (i Instance) Active() bool {
	return i.Status == "starting" || i.Status == "running"
}

// ClearRuntimeStatus drops the last-known RCON status fields. Used
// when the process stops or the panel restarts, so stale
// players/map never outlive the run they came from.
func (i *Instance) ClearRuntimeStatus() {
	i.Players, i.Humans, i.Bots, i.MaxPlayers = nil, nil, nil, nil
	i.Map, i.Hostname, i.ServerVersion, i.VACActive = nil, nil, nil, nil
	i.GameType, i.GameMode, i.ScoreCT, i.ScoreT = nil, nil, nil, nil
	i.Round, i.MaxRounds, i.ServerFPS = nil, nil, nil
	i.MatchPhase, i.Hibernating = "", false
	i.StatusUpdatedAt = nil
	i.RCONOK = false
}

// Response is the public API representation of an instance. Secrets
// are never included: rconPassword is always "", gslt is "***" when
// set, and secret values inside args are "***". hasRconPassword /
// hasGslt say whether each secret is configured.
type Response struct {
	ID              string   `json:"id"`
	Name            string   `json:"name"`
	Dir             string   `json:"dir"`
	Executable      string   `json:"executable"`
	Args            []string `json:"args"`
	Port            int      `json:"port"`
	RCONPassword    string   `json:"rconPassword"`
	HasRCONPassword bool     `json:"hasRconPassword"`
	GSLT            string   `json:"gslt"`
	HasGSLT         bool     `json:"hasGslt"`
	SteamCMDPath    string   `json:"steamcmdPath"`
	// SharedDir is the shared CS2 install this instance links to,
	// "" for an instance with its own install.
	SharedDir string `json:"sharedDir"`
	// VAC is the configured VAC switch (true = VAC on, the default).
	VAC bool `json:"vac"`
	// Insecure mirrors VAC inverted for create/update payloads.
	Insecure        bool       `json:"insecure"`
	Status          string     `json:"status"`
	PID             int        `json:"pid"`
	StartedAt       *time.Time `json:"startedAt"`
	Players         *int       `json:"players"`
	Humans          *int       `json:"humans"`
	Bots            *int       `json:"bots"`
	MaxPlayers      *int       `json:"maxPlayers"`
	Map             *string    `json:"map"`
	WorkshopMapID   string     `json:"workshopMapId"`
	WorkshopMapName string     `json:"workshopMapName"`
	Hostname        *string    `json:"hostname"`
	ServerVersion   *string    `json:"serverVersion"`
	VACActive       *bool      `json:"vacActive"`
	StatusUpdatedAt *time.Time `json:"statusUpdatedAt"`
	RCONOK          bool       `json:"rconOk"`
	GameType        *int       `json:"gameType"`
	GameMode        *int       `json:"gameMode"`
	MatchPhase      string     `json:"matchPhase"`
	ScoreCT         *int       `json:"scoreCt"`
	ScoreT          *int       `json:"scoreT"`
	Round           *int       `json:"round"`
	MaxRounds       *int       `json:"maxRounds"`
	ServerFPS       *float64   `json:"serverFps"`
	Hibernating     bool       `json:"hibernating"`
}

func (i Instance) Public() Response {
	gslt := ""
	if i.GSLT != "" {
		gslt = RedactedPlaceholder
	}
	return Response{
		ID: i.ID, Name: i.Name, Dir: i.Dir, Executable: i.Executable,
		Args: RedactArgs(i.Args, i.RCONPassword, i.GSLT), Port: i.Port,
		HasRCONPassword: i.RCONPassword != "",
		GSLT:            gslt, HasGSLT: i.GSLT != "", SteamCMDPath: i.SteamCMDPath, SharedDir: i.SharedDir,
		VAC: !i.Insecure, Insecure: i.Insecure, Status: i.Status,
		PID: i.PID, StartedAt: i.StartedAt, Players: i.Players,
		Humans: i.Humans, Bots: i.Bots,
		MaxPlayers: i.MaxPlayers, Map: i.Map,
		WorkshopMapID: i.WorkshopMapID, WorkshopMapName: i.WorkshopMapName,
		Hostname: i.Hostname,
		ServerVersion: i.ServerVersion, VACActive: i.VACActive,
		StatusUpdatedAt: i.StatusUpdatedAt, RCONOK: i.RCONOK,
		GameType: i.GameType, GameMode: i.GameMode,
		MatchPhase: i.MatchPhase, ScoreCT: i.ScoreCT, ScoreT: i.ScoreT,
		Round: i.Round, MaxRounds: i.MaxRounds, ServerFPS: i.ServerFPS,
		Hibernating: i.Hibernating,
	}
}

func Normalize(i *Instance) {
	if i.Args == nil {
		i.Args = []string{}
	}
	if i.Port == 0 {
		i.Port = 27015
	}
	if i.SteamCMDPath == "" {
		i.SteamCMDPath = "steamcmd"
	}
	if i.Status == "" {
		i.Status = "stopped"
	}
}
