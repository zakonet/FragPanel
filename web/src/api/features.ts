import {
  ApiError,
  localizeErrorMessage,
  noteRequestOutcome,
  type Instance,
} from './client'

/**
 * API for the extended instance features (clone, schedules, log search,
 * workshop maps, plugin marketplace, public status share, backup/restore).
 * Kept in its own module so it can land independently of client.ts changes.
 */

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  let res: Response
  try {
    res = await fetch(path, {
      ...init,
      headers: {
        ...(init?.body ? { 'Content-Type': 'application/json' } : {}),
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

const inst = (id: string) => `/api/instances/${encodeURIComponent(id)}`

// --- Clone ---------------------------------------------------------------

export interface CloneInput {
  name?: string
  dir?: string
  port?: number
  copyConfigFiles?: boolean
  copyPlugins?: boolean
}

// --- Schedules -----------------------------------------------------------

export type ScheduleAction = 'restart' | 'start' | 'stop' | 'update' | 'rcon'

export const SCHEDULE_ACTION_LABELS: Record<ScheduleAction, string> = {
  restart: '重启实例',
  start: '启动实例',
  stop: '停止实例',
  update: '更新游戏文件',
  rcon: '执行 RCON 命令',
}

export interface Schedule {
  id: string
  instanceId: string
  name: string
  cron: string
  action: ScheduleAction
  command: string
  enabled: boolean
  lastRunAt: string | null
  nextRunAt: string | null
  lastResult: string
}

export interface ScheduleInput {
  instanceId: string
  name: string
  cron: string
  action: ScheduleAction
  command: string
  enabled: boolean
}

/** Common cron presets offered in the UI; custom expressions stay editable. */
export const CRON_PRESETS: { label: string; value: string }[] = [
  { label: '每天凌晨 4 点', value: '0 4 * * *' },
  { label: '每天凌晨 5 点', value: '0 5 * * *' },
  { label: '每天中午 12 点', value: '0 12 * * *' },
  { label: '每 6 小时', value: '0 */6 * * *' },
  { label: '每 12 小时', value: '0 */12 * * *' },
  { label: '每周一凌晨 4 点', value: '0 4 * * 1' },
]

// --- Log search ----------------------------------------------------------

export interface LogSearchLine {
  ts: number
  line: string
}

// --- Workshop ------------------------------------------------------------

export type WorkshopKind = 'map' | 'collection'

export interface WorkshopItem {
  workshopId: string
  kind: WorkshopKind
  name: string
  addedAt: string
}

export interface WorkshopAddResult {
  items: WorkshopItem[]
  applied: boolean
  message: string
}

// --- Plugin marketplace --------------------------------------------------

export interface MarketplaceItem {
  key: string
  name: string
  description: string
  installed: boolean
  installedVersion: string
  latestVersion: string
  updateAvailable: boolean
  homepage: string
  error?: string
}

export interface SearchPlugin {
  repo: string
  name: string
  description: string
  stars: number
  updatedAt: string
  homepage: string
  installed: boolean
  recommended: boolean
}

export interface RecommendedPlugin {
  repo: string
  name: string
  description: string
  deps?: string[]
  note?: string
}

export interface PluginDetail {
  repo: string
  version: string
  releaseName: string
  notes: string
  assets: { name: string; size: number }[]
  homepage: string
}

// --- Public status share -------------------------------------------------

export interface ShareInfo {
  enabled: boolean
  createdAt?: string
}

export interface ShareCreated {
  token: string
  path: string
  createdAt: string
}

export interface PublicStatus {
  name: string
  status: string
  map: string | null
  players: number | null
  maxPlayers: number | null
  port: number
  updatedAt: string
}

// --- Backup / restore ----------------------------------------------------

export interface InstanceBackup {
  version: number
  exportedAt: string
  instance: {
    name: string
    dir: string
    executable: string
    args: string[]
    port: number
    rconPassword: string
    gslt: string
    steamcmdPath: string
  }
  configFiles: { path: string; content: string }[]
  schedules: Schedule[]
  workshop: WorkshopItem[]
}

export const featuresApi = {
  cloneInstance(id: string, input: CloneInput): Promise<Instance> {
    return post<Instance>(`${inst(id)}/clone`, input)
  },

  async listSchedules(instanceId?: string): Promise<Schedule[]> {
    const body = await request<{ schedules: Schedule[] }>('/api/schedules')
    const all = body.schedules ?? []
    return instanceId ? all.filter((s) => s.instanceId === instanceId) : all
  },

  createSchedule(input: ScheduleInput): Promise<Schedule> {
    return post<Schedule>('/api/schedules', input)
  },

  updateSchedule(id: string, input: ScheduleInput): Promise<Schedule> {
    return request<Schedule>(`/api/schedules/${encodeURIComponent(id)}`, {
      method: 'PUT',
      body: JSON.stringify(input),
    })
  },

  deleteSchedule(id: string): Promise<{ ok: boolean }> {
    return request(`/api/schedules/${encodeURIComponent(id)}`, {
      method: 'DELETE',
    })
  },

  async searchLogs(
    id: string,
    query: string,
    limit = 500,
  ): Promise<{ lines: LogSearchLine[]; total: number }> {
    const params = new URLSearchParams({ q: query, limit: String(limit) })
    const body = await request<{ lines: LogSearchLine[]; total: number }>(
      `${inst(id)}/logs/search?${params.toString()}`,
    )
    return { lines: body.lines ?? [], total: body.total ?? 0 }
  },

  async listWorkshop(id: string): Promise<WorkshopItem[]> {
    const body = await request<{ items: WorkshopItem[] }>(`${inst(id)}/workshop`)
    return body.items ?? []
  },

  addWorkshop(
    id: string,
    input: { workshopId: string; kind: WorkshopKind; name: string; apply: boolean },
  ): Promise<WorkshopAddResult> {
    return post<WorkshopAddResult>(`${inst(id)}/workshop`, input)
  },

  async removeWorkshop(id: string, workshopId: string): Promise<WorkshopItem[]> {
    const body = await request<{ items: WorkshopItem[] }>(
      `${inst(id)}/workshop/${encodeURIComponent(workshopId)}`,
      { method: 'DELETE' },
    )
    return body.items ?? []
  },

  async marketplace(id: string): Promise<MarketplaceItem[]> {
    const body = await request<{ items: MarketplaceItem[] }>(
      `${inst(id)}/plugins/marketplace`,
    )
    return body.items ?? []
  },

  installMarketplace(id: string, key: string): Promise<unknown> {
    return post(`${inst(id)}/plugins/marketplace/${encodeURIComponent(key)}/install`)
  },

  async searchMarketplace(
    id: string,
    q: string,
  ): Promise<{ items: SearchPlugin[]; recommended: RecommendedPlugin[] }> {
    return request(
      `${inst(id)}/plugins/marketplace/search?q=${encodeURIComponent(q)}`,
    )
  },

  marketplaceDetail(id: string, repo: string): Promise<PluginDetail> {
    return request(
      `${inst(id)}/plugins/marketplace/detail?repo=${encodeURIComponent(repo)}`,
    )
  },

  installMarketplaceRepo(id: string, repo: string): Promise<unknown> {
    return post(`${inst(id)}/plugins/marketplace/install-repo`, { repo })
  },

  setPluginUpdateSource(
    id: string,
    name: string,
    input: { githubRepo: string; version: string },
  ): Promise<{ ok: boolean }> {
    return request(
      `${inst(id)}/plugins/${encodeURIComponent(name)}/update-source`,
      { method: 'PUT', body: JSON.stringify(input) },
    )
  },

  shareInfo(id: string): Promise<ShareInfo> {
    return request<ShareInfo>(`${inst(id)}/share`)
  },

  createShare(id: string): Promise<ShareCreated> {
    return post<ShareCreated>(`${inst(id)}/share`)
  },

  deleteShare(id: string): Promise<{ ok: boolean }> {
    return request(`${inst(id)}/share`, { method: 'DELETE' })
  },

  publicStatus(token: string): Promise<PublicStatus> {
    return request<PublicStatus>(`/api/public/status/${encodeURIComponent(token)}`)
  },

  /** Downloads the backup JSON (admin only; contains RCON password / GSLT). */
  async downloadBackup(id: string, instanceName: string): Promise<void> {
    const res = await fetch(`${inst(id)}/backup`)
    if (!res.ok) {
      let message = `请求失败（HTTP ${res.status}）`
      try {
        const body = (await res.json()) as { error?: string }
        if (body.error) message = localizeErrorMessage(body.error)
      } catch {
        // keep generic message
      }
      throw new ApiError(res.status, message)
    }
    const blob = await res.blob()
    const url = URL.createObjectURL(blob)
    const anchor = document.createElement('a')
    anchor.href = url
    anchor.download = `fragpanel-backup-${instanceName}.json`
    anchor.click()
    URL.revokeObjectURL(url)
  },

  importBackup(input: {
    backup: InstanceBackup
    name?: string
    dir?: string
    port?: number
  }): Promise<Instance> {
    return post<Instance>('/api/instances/import-backup', input)
  },

  restoreBackup(id: string, backup: InstanceBackup): Promise<Instance> {
    return post<Instance>(`${inst(id)}/restore`, { backup })
  },
}
