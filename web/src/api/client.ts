import { reactive } from 'vue'

export type InstanceStatus =
  | 'stopped'
  | 'starting'
  | 'running'
  | 'stopping'
  | 'updating'

export interface Instance {
  id: string
  name: string
  dir: string
  executable: string
  args: string[]
  port: number
  /** Write-only: always "" in responses, see hasRconPassword. */
  rconPassword: string
  hasRconPassword: boolean
  /** "***" when a GSLT is set (safe to send back unchanged), "" otherwise. */
  gslt: string
  hasGslt: boolean
  steamcmdPath: string
  /** Shared CS2 install this instance links game files from; '' = own install. */
  sharedDir: string
  /** Configured VAC switch (true = VAC on, the default). */
  vac: boolean
  /** Mirror of `vac` inverted; this is what create/update payloads take. */
  insecure: boolean
  status: InstanceStatus
  pid: number
  startedAt: string | null
  players: number | null
  /** Split of `players` when RCON status reports them; null = unknown. */
  humans: number | null
  bots: number | null
  maxPlayers: number | null
  map: string | null
  /** Applied workshop map/collection, persisted across restarts. */
  workshopMapId: string
  workshopMapName: string
  /** Runtime hostname / version from RCON status; null = unknown. */
  hostname: string | null
  serverVersion: string | null
  /** Runtime VAC state from RCON status; null = unknown. */
  vacActive: boolean | null
  /** Last successful RCON status refresh; null if none since start. */
  statusUpdatedAt: string | null
  /**
   * Whether the most recent RCON refresh succeeded. false while running
   * means players/map are last-known (stale) values.
   */
  rconOk: boolean
  /** Live game_type/game_mode cvars; null = unknown. */
  gameType: number | null
  gameMode: number | null
  /** warmup | live | halftime | ended | hibernating | '' unknown. */
  matchPhase: string
  scoreCt: number | null
  scoreT: number | null
  round: number | null
  maxRounds: number | null
  /** Server FPS from RCON stats (~tick rate); null = unknown. */
  serverFps: number | null
  hibernating: boolean
}

export interface InstanceInput {
  name: string
  dir: string
  port: number
  rconPassword: string
  gslt: string
  executable: string
  args: string[]
  steamcmdPath: string
  /** true launches with -insecure (VAC off). Omit to keep the default. */
  insecure?: boolean
}

export interface SystemInfo {
  version: string
  uptimeSeconds: number
  instances: number
  running: number
  panelName?: string
}

export type JobState = 'idle' | 'downloading' | 'extracting' | 'done' | 'error'

export interface SteamCmdStatus {
  installed: boolean
  path: string
  state: JobState
  message: string
  /** Linux/amd64 host lacks the 32-bit loader SteamCMD needs. */
  missing32BitLibs?: boolean
  hint?: string
}

/** Server auto-setup fields (POST /setup and /quick-create). */
export interface SetupInput {
  hostname: string
  map: string
  maxPlayers: number
  gslt: string
  rconPassword: string
  serverPassword: string
  gameType: number
  gameMode: number
  /** VAC switch; omit to keep the current/default (on). */
  vac?: boolean
}

export interface QuickCreateInput extends InstanceInput, SetupInput {
  install: boolean
}

export interface PanelSettings {
  panelName: string
  sessionTtlHours: number
  metricsRetentionDays?: number
  version: string
  dataDir: string
}

export interface PluginEntry {
  name: string
  enabled: boolean
  size: number
}

export interface PluginsInfo {
  metamod: { installed: boolean }
  counterStrikeSharp: { installed: boolean }
  job: { state: JobState; target: string; message: string }
  plugins: PluginEntry[]
}

export const MAP_OPTIONS = [
  'de_dust2',
  'de_mirage',
  'de_inferno',
  'de_nuke',
  'de_ancient',
  'de_anubis',
  'de_vertigo',
].map((map) => ({ label: map, value: map }))

export interface GameModeOption {
  label: string
  value: string
  gameType: number
  gameMode: number
  /** VAC switch; omit to keep the current/default (on). */
  vac?: boolean
}

export const GAME_MODES: GameModeOption[] = [
  { label: '竞技', value: 'competitive', gameType: 0, gameMode: 1 },
  { label: '休闲', value: 'casual', gameType: 0, gameMode: 0 },
  { label: '死斗', value: 'deathmatch', gameType: 1, gameMode: 2 },
]

/** Panel display name, refreshed from /api/system and the settings page. */
export const panelState = reactive({
  name: 'FragPanel',
})

export interface ConfigFile {
  path: string
  size: number
}

/** Buttonized server commands (POST /instances/{id}/command, operator+). */
export type CommandAction =
  | 'status'
  | 'say'
  | 'change_map'
  | 'kick'
  | 'ban'
  | 'restart_round'
  | 'pause'
  | 'unpause'
  | 'warmup_start'
  | 'warmup_end'
  | 'exec_config'
  | 'hostname'
  | 'password'
  | 'max_rounds'

export interface CommandParams {
  message?: string
  map?: string
  player?: string
  minutes?: number
  config?: string
  name?: string
  password?: string
  rounds?: number
}

export interface CommandResult {
  /** The actual console command the backend sent. */
  command: string
  output: string
}

export type ChecklistStatus = 'ok' | 'warn' | 'fail'

export interface ChecklistItem {
  id: string
  label: string
  status: ChecklistStatus
  detail: string
  hint?: string
  /** Shell commands that fix this item, shown copyable when present. */
  fixCommands?: string[]
}

/** GET /api/update/check; `error` set means the check itself failed. */
export interface UpdateCheck {
  current: string
  latest: string
  updateAvailable: boolean
  releaseUrl: string
  checkedAt: string
  error?: string
}

/** GET /api/checklist/report (operator+): plain-text self-check report. */
export interface AuditEntry {
  time: string
  actor: string
  role?: string
  ip: string
  action: string
  target?: string
  detail?: string
  status: number
  result: string
}

export interface ChecklistReport {
  generatedAt: string
  version: string
  os: string
  arch: string
  text: string
}

export type Role = 'admin' | 'operator' | 'viewer'

export const ROLE_LABELS: Record<Role, string> = {
  admin: '管理员',
  operator: '操作员',
  viewer: '只读',
}

export const ROLE_OPTIONS: { label: string; value: Role }[] = (
  ['admin', 'operator', 'viewer'] as Role[]
).map((role) => ({ label: ROLE_LABELS[role], value: role }))

/** Panel account as returned by /api/users (never includes the hash). */
export interface PanelUser {
  username: string
  role: Role
}

const ROLE_RANK: Record<Role, number> = { viewer: 1, operator: 2, admin: 3 }

/**
 * Shared auth state, kept in sync by the router guard and login/logout.
 * username/role come from /api/login and /api/me; role is '' until known.
 */
export const authState = reactive({
  checked: false,
  authenticated: false,
  username: '',
  role: '' as Role | '',
})

/** True when the signed-in account's role is at least `minimum`. */
export function roleAtLeast(minimum: Role): boolean {
  return authState.role !== '' && ROLE_RANK[authState.role] >= ROLE_RANK[minimum]
}

function applySession(body: { username?: string; role?: Role }) {
  authState.username = body.username ?? ''
  authState.role = body.role ?? ''
}

function clearSession() {
  authState.authenticated = false
  authState.username = ''
  authState.role = ''
}

let onUnauthorized: (() => void) | null = null

/** Registered by the router so a mid-session 401 lands back on /login. */
export function setUnauthorizedHandler(handler: () => void) {
  onUnauthorized = handler
}

export class ApiError extends Error {
  status: number
  constructor(status: number, message: string) {
    super(message)
    this.status = status
  }
}

/**
 * Common backend error strings (English) mapped to Chinese for display.
 * Unknown messages pass through unchanged; prefix entries keep the
 * backend's trailing detail (e.g. the plugin name).
 */
const ERROR_MESSAGES: Record<string, string> = {
  'instance not found': '实例不存在（可能已被删除）',
  'instance is not running': '实例未运行',
  'instance state does not allow this operation': '实例当前状态不允许此操作',
  'instance must be stopped to restore': '恢复备份前需先停止实例',
  'invalid JSON body': '请求数据格式不正确',
  'invalid command parameters': '命令参数不正确',
  'invalid referee parameters': '裁判参数不正确',
  'command is required': '请输入命令',
  'name is required': '请输入名称',
  'dir is required': '请输入安装目录',
  'port must be between 1 and 65535': '端口需在 1–65535 之间',
  'no free port available': '没有可用的空闲端口',
  'invalid username or password': '用户名或密码不正确',
  'invalid current password': '当前密码不正确',
  'session expired, please log in again': '登录已过期，请重新登录',
  'session timed out due to inactivity, please log in again':
    '长时间未操作，登录已失效，请重新登录',
  forbidden: '当前角色没有权限执行此操作',
  'not found': '请求的资源不存在',
  'method not allowed': '不支持的请求方式',
  'player not found': '玩家不存在（可能已离开服务器）',
  'steamId is invalid': 'SteamID 无效',
  'demo not found': 'Demo 文件不存在',
  'file not found': '文件不存在',
  'plugin not found': '插件不存在',
  'plugin not installed': '插件未安装',
  'plugin already exists in destination': '目标位置已存在同名插件',
  'a plugin install job is already running for this instance':
    '该实例已有插件安装任务在运行',
  'invalid plugin name': '插件名称无效',
  'plugin upload must be a .zip file': '插件包必须是 .zip 文件',
  'plugin zip is empty': '插件包是空的',
  'schedule not found': '定时任务不存在',
  'node not found': '节点不存在',
  'remote node request timed out': '远程节点请求超时',
  'cannot delete yourself': '不能删除自己的账号',
  'cannot delete the last admin': '不能删除最后一个管理员',
  'cannot demote the last admin': '不能降级最后一个管理员',
  'new password must be at least 6 characters': '新密码至少需要 6 个字符',
  'password must be between 6 and 72 bytes': '密码长度需在 6–72 字节之间',
}

const ERROR_PREFIXES: [string, string][] = [
  ['plugin already exists: ', '插件已存在：'],
  ['invalid plugin zip: ', '插件包无效：'],
  ['remote node request failed: ', '远程节点请求失败：'],
]

export function localizeErrorMessage(message: string): string {
  const exact = ERROR_MESSAGES[message]
  if (exact) return exact
  for (const [prefix, label] of ERROR_PREFIXES) {
    if (message.startsWith(prefix)) return label + message.slice(prefix.length)
  }
  return message
}

/**
 * Panel connectivity, fed by every API request helper: consecutive
 * network failures (fetch itself rejecting) flip `offline` so the shell
 * can show a banner instead of silently serving stale data. Any HTTP
 * response at all — even an error — proves the panel is reachable.
 */
export const connectionState = reactive({
  offline: false,
  failures: 0,
})

export function noteRequestOutcome(reachable: boolean) {
  if (reachable) {
    connectionState.failures = 0
    connectionState.offline = false
  } else {
    connectionState.failures += 1
    if (connectionState.failures >= 2) connectionState.offline = true
  }
}

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  let res: Response
  try {
    res = await fetch(path, {
      ...init,
      headers: {
        // FormData sets its own multipart Content-Type with boundary.
        ...(init?.body && !(init.body instanceof FormData)
          ? { 'Content-Type': 'application/json' }
          : {}),
        ...init?.headers,
      },
    })
  } catch {
    noteRequestOutcome(false)
    throw new ApiError(0, '无法连接服务器，请确认 FragPanel 正在运行')
  }
  noteRequestOutcome(true)
  if (!res.ok) {
    let message = `请求失败（HTTP ${res.status}）`
    try {
      const body = (await res.json()) as { error?: string }
      if (body.error) message = localizeErrorMessage(body.error)
    } catch {
      // Non-JSON error body; keep the generic message.
    }
    if (res.status === 401 && path !== '/api/login' && path !== '/api/me') {
      clearSession()
      onUnauthorized?.()
    }
    throw new ApiError(res.status, message)
  }
  return (await res.json()) as T
}

function post<T>(path: string, body?: unknown): Promise<T> {
  return request<T>(path, {
    method: 'POST',
    body: body === undefined ? undefined : JSON.stringify(body),
  })
}

export const api = {
  async login(username: string, password: string): Promise<void> {
    const body = await post<{ username?: string; role?: Role }>('/api/login', {
      username: username.trim() || 'admin',
      password,
    })
    applySession(body)
    authState.checked = true
    authState.authenticated = true
  },

  async logout(): Promise<void> {
    try {
      await post('/api/logout')
    } finally {
      clearSession()
    }
  },

  /** Resolves true when the session cookie is valid. */
  async me(): Promise<boolean> {
    try {
      const body = await request<{ username?: string; role?: Role }>('/api/me')
      applySession(body)
      authState.authenticated = true
    } catch {
      clearSession()
    }
    authState.checked = true
    return authState.authenticated
  },

  async system(): Promise<SystemInfo> {
    const info = await request<SystemInfo>('/api/system')
    if (info.panelName) panelState.name = info.panelName
    return info
  },

  steamcmd(): Promise<SteamCmdStatus> {
    return request<SteamCmdStatus>('/api/steamcmd')
  },

  installSteamCmd(dir = ''): Promise<SteamCmdStatus> {
    return post<SteamCmdStatus>('/api/steamcmd/install', { dir })
  },

  settings(): Promise<PanelSettings> {
    return request<PanelSettings>('/api/settings')
  },

  async updateSettings(input: {
    panelName: string
    sessionTtlHours: number
    metricsRetentionDays?: number
  }): Promise<PanelSettings> {
    const settings = await request<PanelSettings>('/api/settings', {
      method: 'PUT',
      body: JSON.stringify(input),
    })
    if (settings.panelName) panelState.name = settings.panelName
    return settings
  },

  changePassword(current: string, next: string): Promise<{ ok: boolean }> {
    return post('/api/settings/password', { current, new: next })
  },

  /** User accounts (admin only). */
  async listUsers(): Promise<PanelUser[]> {
    const body = await request<{ users: PanelUser[] }>('/api/users')
    return body.users ?? []
  },

  createUser(input: {
    username: string
    password: string
    role: Role
  }): Promise<PanelUser> {
    return post<PanelUser>('/api/users', input)
  },

  /** Change role and/or reset password; at least one field is required. */
  updateUser(
    username: string,
    input: { role?: Role; password?: string },
  ): Promise<PanelUser> {
    return request<PanelUser>(`/api/users/${encodeURIComponent(username)}`, {
      method: 'PUT',
      body: JSON.stringify(input),
    })
  },

  deleteUser(username: string): Promise<{ ok: boolean }> {
    return request(`/api/users/${encodeURIComponent(username)}`, {
      method: 'DELETE',
    })
  },

  async listInstances(): Promise<Instance[]> {
    const body = await request<{ instances: Instance[] }>('/api/instances')
    return body.instances ?? []
  },

  createInstance(input: InstanceInput): Promise<Instance> {
    return post<Instance>('/api/instances', input)
  },

  getInstance(id: string): Promise<Instance> {
    return request<Instance>(`/api/instances/${encodeURIComponent(id)}`)
  },

  updateInstance(id: string, input: InstanceInput): Promise<Instance> {
    return request<Instance>(`/api/instances/${encodeURIComponent(id)}`, {
      method: 'PUT',
      body: JSON.stringify(input),
    })
  },

  deleteInstance(id: string): Promise<{ ok: boolean }> {
    return request(`/api/instances/${encodeURIComponent(id)}`, {
      method: 'DELETE',
    })
  },

  startInstance(id: string): Promise<Instance> {
    return post<Instance>(`/api/instances/${encodeURIComponent(id)}/start`)
  },

  stopInstance(id: string): Promise<Instance> {
    return post<Instance>(`/api/instances/${encodeURIComponent(id)}/stop`)
  },

  restartInstance(id: string): Promise<Instance> {
    return post<Instance>(`/api/instances/${encodeURIComponent(id)}/restart`)
  },

  updateGame(id: string): Promise<Instance> {
    return post<Instance>(`/api/instances/${encodeURIComponent(id)}/update`)
  },

  /** Instance with players/map refreshed via RCON when running. */
  instanceStatus(id: string): Promise<Instance> {
    return request<Instance>(`/api/instances/${encodeURIComponent(id)}/status`)
  },

  async rcon(id: string, command: string): Promise<string> {
    const body = await post<{ output: string }>(
      `/api/instances/${encodeURIComponent(id)}/rcon`,
      { command },
    )
    return body.output ?? ''
  },

  /** Run a buttonized command; resolves with the command sent and its output. */
  command(
    id: string,
    action: CommandAction,
    params: CommandParams = {},
  ): Promise<CommandResult> {
    return post<CommandResult>(
      `/api/instances/${encodeURIComponent(id)}/command`,
      { action, params },
    )
  },

  /** Deployment checklist (viewer+). */
  async checklist(force = false): Promise<ChecklistItem[]> {
    const body = await request<{ items: ChecklistItem[] }>(`/api/checklist${force ? '?force=1' : ''}`)
    return body.items ?? []
  },

  /** Plain-text self-check report for support (operator+; viewer gets 403). */
  checklistReport(): Promise<ChecklistReport> {
    return request<ChecklistReport>('/api/checklist/report')
  },

  /** Operation audit log (admin only), newest first. */
  async audit(limit = 50): Promise<AuditEntry[]> {
    const body = await request<{ entries: AuditEntry[] }>(`/api/audit?limit=${limit}`)
    return body.entries ?? []
  },

  /** Latest-release check; failures come back in `error`, not as a throw. */
  checkUpdate(): Promise<UpdateCheck> {
    return request<UpdateCheck>('/api/update/check')
  },

  async listFiles(id: string): Promise<ConfigFile[]> {
    const body = await request<{ files: ConfigFile[] }>(
      `/api/instances/${encodeURIComponent(id)}/files`,
    )
    return body.files ?? []
  },

  getFile(
    id: string,
    path: string,
  ): Promise<{ path: string; content: string }> {
    return request(
      `/api/instances/${encodeURIComponent(id)}/files/content?path=${encodeURIComponent(path)}`,
    )
  },

  putFile(id: string, path: string, content: string): Promise<{ ok: boolean }> {
    return request(`/api/instances/${encodeURIComponent(id)}/files/content`, {
      method: 'PUT',
      body: JSON.stringify({ path, content }),
    })
  },

  quickCreate(input: QuickCreateInput): Promise<Instance> {
    return post<Instance>('/api/instances/quick-create', input)
  },

  setupInstance(id: string, input: SetupInput): Promise<Instance> {
    return post<Instance>(`/api/instances/${encodeURIComponent(id)}/setup`, input)
  },

  plugins(id: string): Promise<PluginsInfo> {
    return request<PluginsInfo>(`/api/instances/${encodeURIComponent(id)}/plugins`)
  },

  installMetamod(id: string): Promise<PluginsInfo> {
    return post<PluginsInfo>(
      `/api/instances/${encodeURIComponent(id)}/plugins/metamod/install`,
    )
  },

  installCounterStrikeSharp(id: string): Promise<PluginsInfo> {
    return post<PluginsInfo>(
      `/api/instances/${encodeURIComponent(id)}/plugins/counterstrikesharp/install`,
    )
  },

  setPluginEnabled(
    id: string,
    name: string,
    enabled: boolean,
  ): Promise<PluginsInfo> {
    return post<PluginsInfo>(
      `/api/instances/${encodeURIComponent(id)}/plugins/${encodeURIComponent(name)}/${enabled ? 'enable' : 'disable'}`,
    )
  },

  deletePlugin(id: string, name: string): Promise<PluginsInfo> {
    return request(
      `/api/instances/${encodeURIComponent(id)}/plugins/${encodeURIComponent(name)}`,
      { method: 'DELETE' },
    )
  },

  uploadPlugin(id: string, file: File): Promise<PluginsInfo> {
    const form = new FormData()
    form.append('file', file)
    return request<PluginsInfo>(
      `/api/instances/${encodeURIComponent(id)}/plugins/upload`,
      { method: 'POST', body: form },
    )
  },
}

export const JOB_STATE_LABELS: Record<JobState, string> = {
  idle: '空闲',
  downloading: '下载中',
  extracting: '解压中',
  done: '已完成',
  error: '出错',
}

export function isJobBusy(state: JobState): boolean {
  return state === 'downloading' || state === 'extracting'
}

export const STATUS_LABELS: Record<InstanceStatus, string> = {
  stopped: '已停止',
  starting: '启动中/等待 RCON',
  running: '运行中',
  stopping: '停止中',
  updating: '更新中',
}
