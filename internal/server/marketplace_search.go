package server

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/zakonet/FragPanel/internal/instance"
)

// Searchable CounterStrikeSharp plugin marketplace backed by the GitHub
// search API (topic:counterstrikesharp), plus a curated recommended list
// whose dependencies are installed automatically.

var githubSearchAPIBase = "https://api.github.com/search/repositories"

type catalogPlugin struct {
	Repo        string   `json:"repo"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Deps        []string `json:"deps,omitempty"` // repos installed first
	Note        string   `json:"note,omitempty"`
}

var recommendedPlugins = []catalogPlugin{
	{Repo: "shobhit-pathak/MatchZy", Name: "MatchZy", Description: "比赛插件：ready、暂停、换边、Demo、教练位，联赛/内战标配"},
	{Repo: "daffyyyy/CS2-SimpleAdmin", Name: "CS2-SimpleAdmin", Description: "管理员插件：踢/封/禁言/换图 + 菜单（需数据库，SQLite 实验性）",
		Deps: []string{"NickFox007/AnyBaseLibCS2", "NickFox007/PlayerSettingsCS2", "NickFox007/MenuManagerCS2"},
		Note: "依赖 AnyBaseLib、PlayerSettings、MenuManager，将自动一并安装"},
	{Repo: "Nereziel/cs2-WeaponPaints", Name: "WeaponPaints", Description: "武器皮肤/刀/手套选择（!ws），需数据库与网站配置", Note: "需要 MySQL 数据库，装完按其文档配置"},
	{Repo: "B3none/cs2-retakes", Name: "Retakes", Description: "残局回防模式（Retakes）"},
	{Repo: "K4ryuu/K4-System", Name: "K4-System", Description: "排名/统计/时长系统，需数据库", Note: "需要 MySQL 数据库"},
	{Repo: "NickFox007/PlayerSettingsCS2", Name: "PlayerSettings", Description: "玩家设置存储库（ClientCookies），许多插件的依赖",
		Deps: []string{"NickFox007/AnyBaseLibCS2"}},
	{Repo: "NockyCZ/CS2-Deathmatch", Name: "Deathmatch", Description: "死斗模式，带出生点"},
	{Repo: "abnerfs/cs2-rockthevote", Name: "RockTheVote", Description: "玩家投票换图（RTV）"},
}

type searchResultItem struct {
	Repo        string `json:"repo"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Stars       int    `json:"stars"`
	UpdatedAt   string `json:"updatedAt"`
	Homepage    string `json:"homepage"`
	Installed   bool   `json:"installed"`
	Recommended bool   `json:"recommended"`
}

var (
	searchCacheMu sync.Mutex
	searchCache   = map[string]struct {
		at    time.Time
		items []searchResultItem
	}{}
)

func githubSearch(query string) ([]searchResultItem, error) {
	searchCacheMu.Lock()
	if hit, ok := searchCache[query]; ok && time.Since(hit.at) < 10*time.Minute {
		items := hit.items
		searchCacheMu.Unlock()
		return items, nil
	}
	searchCacheMu.Unlock()

	u := githubSearchAPIBase + "?q=" + url.QueryEscape(query) + "&sort=stars&order=desc&per_page=30"
	data, err := getLimited(u, 4<<20, "application/vnd.github+json")
	if err != nil {
		return nil, err
	}
	var resp struct {
		Items []struct {
			FullName    string `json:"full_name"`
			Name        string `json:"name"`
			Description string `json:"description"`
			Stars       int    `json:"stargazers_count"`
			UpdatedAt   string `json:"updated_at"`
			HTMLURL     string `json:"html_url"`
			Fork        bool   `json:"fork"`
			Archived    bool   `json:"archived"`
		} `json:"items"`
	}
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("decode GitHub search: %w", err)
	}
	items := []searchResultItem{}
	for _, it := range resp.Items {
		if it.Archived {
			continue
		}
		items = append(items, searchResultItem{
			Repo: it.FullName, Name: it.Name, Description: it.Description,
			Stars: it.Stars, UpdatedAt: it.UpdatedAt, Homepage: it.HTMLURL,
		})
	}
	searchCacheMu.Lock()
	searchCache[query] = struct {
		at    time.Time
		items []searchResultItem
	}{time.Now(), items}
	searchCacheMu.Unlock()
	return items, nil
}

func (s *Server) markInstalled(item instance.Instance, items []searchResultItem) {
	records, _ := s.pluginVersionRecords(item.ID)
	installedRepos := map[string]bool{}
	for _, rec := range records {
		if rec.GitHubRepo != "" {
			installedRepos[strings.ToLower(rec.GitHubRepo)] = true
		}
	}
	recommended := map[string]bool{}
	for _, p := range recommendedPlugins {
		recommended[strings.ToLower(p.Repo)] = true
	}
	for i := range items {
		items[i].Installed = installedRepos[strings.ToLower(items[i].Repo)]
		items[i].Recommended = recommended[strings.ToLower(items[i].Repo)]
	}
}

func (s *Server) searchMarketplace(w http.ResponseWriter, r *http.Request) {
	item, err := s.manager.Get(r.PathValue("id"))
	if err != nil {
		mapManagerError(w, err)
		return
	}
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	query := "topic:counterstrikesharp"
	if q != "" {
		// Keep user input from breaking out into other search qualifiers.
		q = strings.Map(func(c rune) rune {
			if c == ':' || c == '"' {
				return ' '
			}
			return c
		}, q)
		query = strings.TrimSpace(q) + " topic:counterstrikesharp"
	}
	items, err := githubSearch(query)
	if err != nil {
		writeError(w, http.StatusBadGateway, "GitHub 搜索失败（可能触发限流，稍后再试）: "+err.Error())
		return
	}
	// Copy before marking so the cache stays clean.
	out := make([]searchResultItem, len(items))
	copy(out, items)
	s.markInstalled(item, out)
	writeJSON(w, http.StatusOK, map[string]any{"items": out, "recommended": recommendedPlugins})
}

type releaseAsset struct {
	Name string `json:"name"`
	Size int64  `json:"size"`
	URL  string `json:"browser_download_url"`
}

type pluginRelease struct {
	TagName string         `json:"tag_name"`
	Name    string         `json:"name"`
	Body    string         `json:"body"`
	Assets  []releaseAsset `json:"assets"`
}

func fetchPluginRelease(repo string) (*pluginRelease, error) {
	if !validGitHubRepo.MatchString(repo) {
		return nil, fmt.Errorf("invalid repo")
	}
	data, err := getLimited(strings.TrimRight(githubReleaseAPIBase, "/")+"/"+repo+"/releases/latest", 4<<20, "application/vnd.github+json")
	if err != nil {
		return nil, err
	}
	var rel pluginRelease
	if err := json.Unmarshal(data, &rel); err != nil {
		return nil, fmt.Errorf("decode release: %w", err)
	}
	return &rel, nil
}

func (s *Server) marketplaceDetail(w http.ResponseWriter, r *http.Request) {
	if _, err := s.manager.Get(r.PathValue("id")); err != nil {
		mapManagerError(w, err)
		return
	}
	repo := strings.TrimSpace(r.URL.Query().Get("repo"))
	rel, err := fetchPluginRelease(repo)
	if err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}
	body := rel.Body
	if len(body) > 4000 {
		body = body[:4000]
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"repo": repo, "version": rel.TagName, "releaseName": rel.Name,
		"notes": body, "assets": rel.Assets,
		"homepage": "https://github.com/" + repo,
	})
}

// pickPluginAsset chooses the installable zip from a release: prefer
// linux/plain builds, skip website/windows/with-cssharp bundles.
func pickPluginAsset(assets []releaseAsset) *releaseAsset {
	var candidates []releaseAsset
	for _, a := range assets {
		lower := strings.ToLower(a.Name)
		if !strings.HasSuffix(lower, ".zip") {
			continue
		}
		if strings.Contains(lower, "website") || strings.Contains(lower, "windows") ||
			strings.Contains(lower, "with-cssharp") || strings.Contains(lower, "source") {
			continue
		}
		candidates = append(candidates, a)
	}
	if len(candidates) == 0 {
		return nil
	}
	sort.Slice(candidates, func(i, j int) bool {
		li, lj := strings.ToLower(candidates[i].Name), strings.ToLower(candidates[j].Name)
		linuxI, linuxJ := strings.Contains(li, "linux"), strings.Contains(lj, "linux")
		if linuxI != linuxJ {
			return linuxI
		}
		return candidates[i].Size < candidates[j].Size
	})
	return &candidates[0]
}

// extractPluginZip normalizes the many zip layouts CSS plugins ship:
// addons/... -> csgo, counterstrikesharp/... -> csgo/addons,
// <X>/plugins/... or plugins/... -> csgo/addons/counterstrikesharp,
// <Plugin>/...dll -> plugins/<Plugin>.
func extractPluginZip(data []byte, csgoDir string) ([]string, error) {
	reader, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, fmt.Errorf("read zip: %w", err)
	}
	// Decide layout from entry names.
	layout := ""
	pluginDirs := map[string]bool{}
	for _, e := range reader.File {
		name := strings.TrimPrefix(e.Name, "./")
		parts := strings.Split(name, "/")
		switch {
		case parts[0] == "addons":
			layout = "csgo"
			if len(parts) > 4 && parts[2] == "plugins" {
				pluginDirs[parts[3]] = true
			}
		case parts[0] == "counterstrikesharp":
			if layout == "" {
				layout = "addons"
			}
			if len(parts) > 3 && parts[1] == "plugins" {
				pluginDirs[parts[2]] = true
			}
		case parts[0] == "plugins" || parts[0] == "shared" || parts[0] == "configs":
			if layout == "" {
				layout = "cssharp"
			}
			if len(parts) > 2 && parts[0] == "plugins" {
				pluginDirs[parts[1]] = true
			}
		case len(parts) > 2 && (parts[1] == "plugins" || parts[1] == "shared"):
			if layout == "" {
				layout = "wrapped"
			}
			if len(parts) > 3 && parts[1] == "plugins" {
				pluginDirs[parts[2]] = true
			}
		}
	}
	if layout == "" {
		layout = "pluginfolder"
		for _, e := range reader.File {
			parts := strings.Split(strings.TrimPrefix(e.Name, "./"), "/")
			if len(parts) > 1 {
				pluginDirs[parts[0]] = true
			}
		}
	}

	// Rewrite entries into a normalized zip rooted at csgo/.
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, e := range reader.File {
		name := strings.TrimPrefix(e.Name, "./")
		if name == "" || strings.Contains(name, `\`) || strings.HasPrefix(name, "/") {
			continue
		}
		parts := strings.Split(name, "/")
		for _, p := range parts {
			if p == ".." {
				return nil, fmt.Errorf("zip entry has unsafe path: %s", e.Name)
			}
		}
		var target string
		switch layout {
		case "csgo":
			target = name
		case "addons":
			target = "addons/" + name
		case "cssharp":
			target = "addons/counterstrikesharp/" + name
		case "wrapped":
			target = "addons/counterstrikesharp/" + strings.Join(parts[1:], "/")
		default: // pluginfolder
			target = "addons/counterstrikesharp/plugins/" + name
		}
		if e.FileInfo().IsDir() {
			continue
		}
		if e.Mode()&os.ModeSymlink != 0 {
			return nil, fmt.Errorf("zip entry %q is a symlink", e.Name)
		}
		rc, err := e.Open()
		if err != nil {
			return nil, err
		}
		w, err := zw.Create(target)
		if err != nil {
			rc.Close()
			return nil, err
		}
		if _, err := w.Write(mustReadAll(rc)); err != nil {
			rc.Close()
			return nil, err
		}
		rc.Close()
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	if err := extractZip(buf.Bytes(), csgoDir, 1<<30); err != nil {
		return nil, err
	}
	names := make([]string, 0, len(pluginDirs))
	for n := range pluginDirs {
		if pluginNameValid(n) {
			names = append(names, n)
		}
	}
	sort.Strings(names)
	return names, nil
}

func mustReadAll(rc interface{ Read([]byte) (int, error) }) []byte {
	var b bytes.Buffer
	buf := make([]byte, 64<<10)
	for {
		n, err := rc.Read(buf)
		b.Write(buf[:n])
		if err != nil {
			break
		}
	}
	return b.Bytes()
}

// matchZyMusicDefaults are appended to cfg/MatchZy/live_override.cfg on
// MatchZy install when the user has not set them: a longer round-end
// pause and win-panel display so music-kit MVP anthems play in full
// instead of being cut by the next round / half.
var matchZyMusicDefaults = []string{
	"mp_round_restart_delay 10",
	"mp_win_panel_display_time 5",
}

func ensureMatchZyMusicDefaults(csgoDir string) error {
	dir := filepath.Join(csgoDir, "cfg", "MatchZy")
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	path := filepath.Join(dir, "live_override.cfg")
	existing, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	content := string(existing)
	var add []string
	for _, line := range matchZyMusicDefaults {
		cvar := strings.Fields(line)[0]
		found := false
		for _, existingLine := range strings.Split(content, "\n") {
			fields := strings.Fields(strings.TrimSpace(existingLine))
			if len(fields) > 0 && fields[0] == cvar {
				found = true
				break
			}
		}
		if !found {
			add = append(add, line)
		}
	}
	if len(add) == 0 {
		return nil
	}
	var b strings.Builder
	b.WriteString(content)
	if content != "" && !strings.HasSuffix(content, "\n") {
		b.WriteByte('\n')
	}
	b.WriteString("// FragPanel: let music-kit MVP anthems play in full\n")
	for _, line := range add {
		b.WriteString(line)
		b.WriteByte('\n')
	}
	return os.WriteFile(path, []byte(b.String()), 0644)
}

func (s *Server) installRepoPlugin(item instance.Instance, repo string) error {
	rel, err := fetchPluginRelease(repo)
	if err != nil {
		return err
	}
	asset := pickPluginAsset(rel.Assets)
	if asset == nil {
		return fmt.Errorf("%s 最新 release 没有可安装的 zip 资产", repo)
	}
	s.setPluginJob(item.ID, "downloading", "Downloading "+asset.Name)
	data, err := getLimited(asset.URL, 200<<20, "application/octet-stream")
	if err != nil {
		return err
	}
	s.setPluginJob(item.ID, "extracting", "Extracting "+asset.Name)
	csgo, err := safeInstanceDir(item.Dir, "game/csgo", true)
	if err != nil {
		return err
	}
	names, err := extractPluginZip(data, csgo)
	if err != nil {
		return err
	}
	if strings.EqualFold(repo, "shobhit-pathak/MatchZy") {
		// MatchZy's live.cfg sets mp_round_restart_delay 7 and
		// mp_win_panel_display_time 3, which cuts music-kit MVP
		// anthems short. Seed friendlier defaults via the override
		// file MatchZy executes after live.cfg (never overwritten
		// by plugin updates).
		if err := ensureMatchZyMusicDefaults(csgo); err != nil {
			return err
		}
	}
	for _, name := range names {
		_ = s.recordPluginVersion(item.ID, "plugin:"+name, rel.TagName, repo)
	}
	_ = s.recordPluginVersion(item.ID, "repo:"+repo, rel.TagName, repo)
	return nil
}

func (s *Server) installMarketplaceRepo(w http.ResponseWriter, r *http.Request) {
	item, err := s.manager.Get(r.PathValue("id"))
	if err != nil {
		mapManagerError(w, err)
		return
	}
	var input struct {
		Repo string `json:"repo"`
	}
	if err := decodeJSON(r, &input); err != nil || !validGitHubRepo.MatchString(strings.TrimSpace(input.Repo)) {
		writeError(w, http.StatusBadRequest, "repo must look like owner/repo")
		return
	}
	repo := strings.TrimSpace(input.Repo)
	plugins := s.pluginsFor(item)
	if !plugins.MetaMod.Installed || !plugins.CounterStrikeSharp.Installed {
		writeError(w, http.StatusConflict, "请先安装 MetaMod 和 CounterStrikeSharp（市场顶部一键安装），再装插件")
		return
	}
	if !s.startPluginJob(item.ID, repo) {
		writeError(w, http.StatusConflict, "a plugin install job is already running for this instance")
		return
	}
	go func() {
		// Install curated dependencies first.
		for _, p := range recommendedPlugins {
			if strings.EqualFold(p.Repo, repo) {
				for _, dep := range p.Deps {
					if err := s.installRepoPlugin(item, dep); err != nil {
						s.setPluginJob(item.ID, "error", "依赖 "+dep+" 安装失败: "+err.Error())
						return
					}
				}
			}
		}
		if err := s.installRepoPlugin(item, repo); err != nil {
			s.setPluginJob(item.ID, "error", err.Error())
			return
		}
		s.setPluginJob(item.ID, "done", repo+" installed; restart instance to load")
	}()
	s.writePlugins(w, http.StatusAccepted, item)
}
