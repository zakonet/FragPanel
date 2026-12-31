package server

import (
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"sort"
	"strconv"
	"strings"

	"github.com/zakonet/FragPanel/internal/instance"
	"github.com/zakonet/FragPanel/internal/syscheck"
)

type checklistItem struct {
	ID     string `json:"id"`
	Label  string `json:"label"`
	Status string `json:"status"`
	Detail string `json:"detail"`
	Hint   string `json:"hint"`
}

func diskChecklistStatus(freeBytes uint64, known bool) (string, string) {
	if !known {
		return "warn", "无法检测该平台上的数据目录剩余空间。"
	}
	freeGB := float64(freeBytes) / (1024 * 1024 * 1024)
	detail := fmt.Sprintf("剩余空间 %.1f GB。", freeGB)
	if freeGB < 20 {
		return "fail", detail + "磁盘空间不足，安装或运行 CS2 服务器可能失败。"
	}
	if freeGB < 80 {
		return "warn", detail + "建议预留至少 80 GB 用于 CS2 服务器文件和更新。"
	}
	return "ok", detail
}

func (s *Server) checklist(w http.ResponseWriter, _ *http.Request) {
	items := s.manager.List()
	result := make([]checklistItem, 0, 9)
	archDetail := runtime.GOOS + "/" + runtime.GOARCH
	archStatus := "warn"
	if (runtime.GOOS == "linux" || runtime.GOOS == "windows") && runtime.GOARCH == "amd64" {
		archStatus = "ok"
	}
	result = append(result, checklistItem{
		ID: "os_arch", Label: "操作系统与架构", Status: archStatus,
		Detail: archDetail, Hint: statusHint(archStatus, "CS2 专用服务器需要 x86_64（amd64）环境。"),
	})

	libsStatus, libsDetail, libsHint := "warn", "32 位运行库检测仅适用于 Linux/amd64。", "此平台不适用 Linux/amd64 的 SteamCMD 32 位加载器检测。"
	if runtime.GOOS == "linux" && runtime.GOARCH == "amd64" {
		if syscheck.Missing32BitLoader() {
			libsStatus, libsDetail, libsHint = "fail", "缺少 SteamCMD 所需的 32 位动态加载器。", syscheck.Hint32BitLibs
		} else {
			libsStatus, libsDetail, libsHint = "ok", "已检测到 SteamCMD 所需的 32 位动态加载器。", ""
		}
	}
	result = append(result, checklistItem{ID: "libs32", Label: "32 位运行库", Status: libsStatus, Detail: libsDetail, Hint: libsHint})

	steam := s.steamStatus()
	steamPath := steam.Path
	if !steam.Installed {
		// A system package or an instance-level custom path also counts.
		if path, err := exec.LookPath("steamcmd"); err == nil {
			steamPath = path
		} else {
			for _, item := range items {
				if item.SteamCMDPath == "" || item.SteamCMDPath == "steamcmd" {
					continue
				}
				if info, err := os.Stat(item.SteamCMDPath); err == nil && info.Mode().IsRegular() {
					steamPath = item.SteamCMDPath
					break
				}
			}
		}
	}
	steamStatus, steamDetail, steamHint := "warn", "尚未安装 SteamCMD。", "前往面板的 SteamCMD 页面一键安装。"
	if steamPath != "" {
		steamStatus, steamDetail, steamHint = "ok", "已安装："+steamPath, ""
	}
	result = append(result, checklistItem{ID: "steamcmd", Label: "SteamCMD", Status: steamStatus, Detail: steamDetail, Hint: steamHint})

	free, known := syscheck.FreeBytes(s.dataDir)
	diskStatus, diskDetail := diskChecklistStatus(free, known)
	diskDetail = "数据目录 " + s.dataDir + "：" + diskDetail
	diskHint := ""
	if !known {
		diskHint = "请在系统层面确认数据目录所在文件系统的剩余空间。"
	} else if diskStatus != "ok" {
		diskHint = "请清理磁盘或为数据目录扩容。"
	}
	result = append(result, checklistItem{ID: "disk", Label: "磁盘空间", Status: diskStatus, Detail: diskDetail, Hint: diskHint})

	instanceStatus, instanceDetail, instanceHint := "warn", "尚未创建服务器实例。", "使用快速创建向导建立第一个实例。"
	if len(items) > 0 {
		instanceStatus, instanceDetail, instanceHint = "ok", fmt.Sprintf("已配置 %d 个实例。", len(items)), ""
	}
	result = append(result, checklistItem{ID: "instances", Label: "服务器实例", Status: instanceStatus, Detail: instanceDetail, Hint: instanceHint})

	gsltSet, rconSet := false, false
	for _, item := range items {
		gsltSet = gsltSet || strings.TrimSpace(item.GSLT) != ""
		rconSet = rconSet || item.RCONPassword != ""
	}
	gsltStatus, gsltDetail, gsltHint := "warn", "没有实例配置 GSLT。", "前往 https://steamcommunity.com/dev/managegameservers 申请 App ID 730 的 GSLT 并填入实例配置，否则服务器不会出现在浏览器列表。"
	if gsltSet {
		gsltStatus, gsltDetail, gsltHint = "ok", "至少一个实例已配置 GSLT。", ""
	}
	result = append(result, checklistItem{ID: "gslt", Label: "游戏服务器登录令牌", Status: gsltStatus, Detail: gsltDetail, Hint: gsltHint})

	rconStatus, rconDetail, rconHint := "warn", "没有实例配置 RCON 密码。", "在实例配置或快速创建向导中设置 RCON 密码，否则面板无法发送命令。"
	if rconSet {
		rconStatus, rconDetail, rconHint = "ok", "至少一个实例已配置 RCON 密码。", ""
	}
	result = append(result, checklistItem{ID: "rcon", Label: "RCON 密码", Status: rconStatus, Detail: rconDetail, Hint: rconHint})

	portStatus, portDetail := checkInstancePorts(items)
	portHint := "请确保每个实例使用独立的游戏端口；运行中的实例应由 CS2 服务端监听对应端口。"
	if portStatus == "ok" {
		portHint = ""
	}
	result = append(result, checklistItem{ID: "ports", Label: "游戏端口", Status: portStatus, Detail: portDetail, Hint: portHint})

	seenPorts := make(map[int]bool, len(items))
	ports := make([]int, 0, len(items))
	for _, item := range items {
		if !seenPorts[item.Port] {
			seenPorts[item.Port] = true
			ports = append(ports, item.Port)
		}
	}
	sort.Ints(ports)
	portText := "27015"
	if len(ports) > 0 {
		values := make([]string, 0, len(ports))
		for _, port := range ports {
			values = append(values, strconv.Itoa(port))
		}
		portText = strings.Join(values, ", ")
	}
	firewallHint := "请手动确认已开放 " + panelPort() + "/tcp（面板）以及实例游戏端口 " + portText + " 的 UDP 和 TCP。面板无法自动检测云厂商安全组或本机防火墙。"
	result = append(result, checklistItem{ID: "firewall", Label: "防火墙与安全组", Status: "warn", Detail: "防火墙和云安全组状态无法从面板可靠检测。", Hint: firewallHint})

	writeJSON(w, http.StatusOK, map[string]any{"items": result})
}

// panelPort extracts the panel listen port from FRAGPANEL_ADDR so the
// firewall hint matches a custom FRAGPANEL_PORT install.
func panelPort() string {
	addr := os.Getenv("FRAGPANEL_ADDR")
	if index := strings.LastIndex(addr, ":"); index >= 0 {
		if port, err := strconv.Atoi(addr[index+1:]); err == nil && port >= 1 && port <= 65535 {
			return strconv.Itoa(port)
		}
	}
	return "8080"
}

func statusHint(status, hint string) string {
	if status == "ok" {
		return ""
	}
	return hint
}

func checkInstancePorts(items []instance.Instance) (string, string) {
	if len(items) == 0 {
		return "warn", "没有实例可供检测。"
	}
	counts := make(map[int]int, len(items))
	for _, item := range items {
		counts[item.Port]++
	}
	duplicates := make([]int, 0)
	for port, count := range counts {
		if count > 1 {
			duplicates = append(duplicates, port)
		}
	}
	sort.Ints(duplicates)
	duplicateSet := make(map[int]bool, len(duplicates))
	for _, port := range duplicates {
		duplicateSet[port] = true
	}
	parts := make([]string, 0, len(items))
	status := "ok"
	for _, item := range items {
		var bindErr error
		if item.Port >= 1 && item.Port <= 65535 {
			conn, err := net.ListenPacket("udp", ":"+strconv.Itoa(item.Port))
			bindErr = err
			if err == nil {
				_ = conn.Close()
			}
		}
		var state string
		switch {
		case duplicateSet[item.Port]:
			state, status = "端口重复", "fail"
		case item.Port < 1 || item.Port > 65535:
			state, status = "端口号无效", "fail"
		default:
			if bindErr == nil {
				if item.Status == "running" {
					state = "运行中但端口可绑定（服务端可能未监听）"
					if status != "fail" {
						status = "warn"
					}
				} else {
					state = "可绑定"
				}
			} else if item.Status == "running" {
				state = "运行中且端口已占用（预期）"
			} else {
				state, status = "被其它程序占用", "fail"
			}
		}
		parts = append(parts, fmt.Sprintf("%s（%d/udp）：%s", item.Name, item.Port, state))
	}
	return status, strings.Join(parts, "；")
}
