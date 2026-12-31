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
  gslt: string
  steamcmdPath: string
  status: InstanceStatus
  pid: number
  startedAt: string | null
  players: number | null
  maxPlayers: number | null
  map: string | null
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
}

export interface QuickCreateInput extends InstanceInput, SetupInput {
  install: boolean
}

export interface PanelSettings {
  panelName: string
  sessionTtlHours: number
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
}

export type Role = 'admin' | 'operator' | 'viewer'

export const ROLE_LABELS: Record<Role, string> = {
  admin: '管理员',
  operator: '操作员',
  viewer: '只读',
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
    throw new ApiError(0, '无法连接服务器，请确认 FragPanel 正在运行')
  }
  if (!res.ok) {
    let message = `请求失败（HTTP ${res.status}）`
    try {
      const body = (await res.json()) as { error?: string }
      if (body.error) message = body.error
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
  async login(password: string): Promise<void> {
    const body = await post<{ username?: string; role?: Role }>('/api/login', {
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
  async checklist(): Promise<ChecklistItem[]> {
    const body = await request<{ items: ChecklistItem[] }>('/api/checklist')
    return body.items ?? []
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
  starting: '启动中',
  running: '运行中',
  stopping: '停止中',
  updating: '更新中',
}
