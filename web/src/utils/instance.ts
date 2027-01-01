import type { Instance } from '../api/client'

/** Process is up (starting = up but RCON has not answered yet). */
export function isActive(inst: Instance): boolean {
  return inst.status === 'starting' || inst.status === 'running'
}

/**
 * Running but the last RCON refresh failed: players/map on screen are
 * last-known values, not live ones.
 */
export function isStale(inst: Instance): boolean {
  return inst.status === 'running' && !inst.rconOk
}

export function staleText(inst: Instance): string {
  return inst.players === null && inst.map === null
    ? 'RCON 无响应，暂无实时数据'
    : 'RCON 无响应，玩家/地图为上次数据'
}

/** Configured VAC switch disagrees with the runtime state RCON reports. */
export function vacMismatch(inst: Instance): boolean {
  return (
    inst.status === 'running' &&
    inst.vacActive !== null &&
    inst.vacActive !== inst.vac
  )
}

/** "5 / 10（真人 3 · BOT 2）", degrading to whatever is known. */
export function playersText(inst: Instance): string {
  if (inst.players === null) return '—'
  const base =
    inst.maxPlayers === null || inst.maxPlayers <= 0 || inst.maxPlayers <= 0
      ? `${inst.players}`
      : `${inst.players} / ${inst.maxPlayers}`
  if (inst.humans !== null && inst.bots !== null) {
    return `${base}（真人 ${inst.humans} · BOT ${inst.bots}）`
  }
  return base
}

/** Uptime from startedAt, minute granularity: "3 小时 12 分钟". */
export function formatUptime(
  startedAt: string | null,
  now: number = Date.now(),
): string {
  if (!startedAt) return '—'
  const start = new Date(startedAt).getTime()
  if (Number.isNaN(start)) return '—'
  const minutes = Math.floor(Math.max(0, now - start) / 60000)
  if (minutes < 1) return '不到 1 分钟'
  const days = Math.floor(minutes / 1440)
  const hours = Math.floor((minutes % 1440) / 60)
  const mins = minutes % 60
  if (days > 0) return `${days} 天 ${hours} 小时`
  if (hours > 0) return `${hours} 小时 ${mins} 分钟`
  return `${mins} 分钟`
}

/** "刚刚" / "12 秒前" / "3 分钟前" / full date for older stamps. */
export function formatRelativeTime(
  iso: string | null,
  now: number = Date.now(),
): string {
  if (!iso) return '—'
  const at = new Date(iso).getTime()
  if (Number.isNaN(at)) return '—'
  const seconds = Math.floor(Math.max(0, now - at) / 1000)
  if (seconds < 5) return '刚刚'
  if (seconds < 60) return `${seconds} 秒前`
  const minutes = Math.floor(seconds / 60)
  if (minutes < 60) return `${minutes} 分钟前`
  const hours = Math.floor(minutes / 60)
  if (hours < 24) return `${hours} 小时前`
  return new Date(at).toLocaleString('zh-CN')
}

/**
 * Address players paste into the game console. The panel is reached at
 * the same host the game server runs on in the common deployment, so
 * the current page hostname is the best guess available.
 */
export function connectAddress(port: number): string {
  return `${window.location.hostname}:${port}`
}

export function connectCommand(port: number): string {
  return `connect ${connectAddress(port)}`
}

/** Human label for game_type/game_mode, e.g. "竞技". */
export function modeText(inst: Instance): string {
  if (inst.gameType === null || inst.gameMode === null) return '—'
  const key = `${inst.gameType}/${inst.gameMode}`
  const known: Record<string, string> = {
    '0/0': '休闲',
    '0/1': '竞技',
    '0/2': '搭档',
    '1/0': '军备竞赛',
    '1/1': '爆破',
    '1/2': '死斗',
    '2/0': '训练',
  }
  return known[key] ?? `模式 ${key}`
}

/** Current map for display: friendly workshop name when a
 * workshop map is applied, else the raw internal map name. */
export function mapText(inst: Instance): string {
  if (inst.workshopMapName && inst.map) return inst.workshopMapName
  return inst.map ?? '—'
}

/** Match phase label; hibernating means no humans, match paused. */
export function phaseText(inst: Instance): string {
  if (inst.status === 'stopped') return '未运行'
  if (inst.status === 'starting') return '启动中'
  switch (inst.matchPhase) {
    case 'warmup':
      return '热身中'
    case 'live':
      return '比赛进行中'
    case 'halftime':
      return '半场休息'
    case 'ended':
      return '比赛结束'
    case 'hibernating':
      return '休眠中（无人）'
    default:
      return inst.hibernating ? '休眠中（无人）' : '等待开赛'
  }
}

/** "CT 3 : 2 T" or "—" before any score is known. */
export function scoreText(inst: Instance): string {
  if (inst.scoreCt === null || inst.scoreT === null) return '—'
  return `CT ${inst.scoreCt} : ${inst.scoreT} T`
}

/** "第 6 / 24 回合", degrading to whatever is known. */
export function roundText(inst: Instance): string {
  if (inst.round === null) return '—'
  return inst.maxRounds === null
    ? `第 ${inst.round} 回合`
    : `第 ${inst.round} / ${inst.maxRounds} 回合`
}

/** Server FPS (~tick), e.g. "64 tick". */
export function tickText(inst: Instance): string {
  if (inst.serverFps === null) return '—'
  return `${Math.round(inst.serverFps)} tick`
}
