const DISMISS_KEY = 'announcement_dismiss'
const SESSION_KEY = 'announcement_closed'

export interface HomeAnnouncement {
  type: string
  title: Record<string, string>
  content: Record<string, string>
  version: string
}

// 浏览器本地日期 YYYY-MM-DD
const todayStr = (): string => {
  const d = new Date()
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`
}

export function useAnnouncement() {
  // 首页代理/公告弹窗已取消，始终不弹出
  const shouldShow = (_announcement: HomeAnnouncement | null | undefined): boolean => {
    return false
  }

  // 不再提示（这条公告永久不弹）
  const dismissForever = (version: string) => {
    try {
      localStorage.setItem(DISMISS_KEY, JSON.stringify({ version, mode: 'forever' }))
    } catch {
      // 忽略写入失败
    }
  }

  // 今日不再提示
  const dismissToday = (version: string) => {
    try {
      localStorage.setItem(DISMISS_KEY, JSON.stringify({ version, mode: 'today', date: todayStr() }))
    } catch {
      // 忽略写入失败
    }
  }

  // 仅本次会话关闭
  const closeForSession = (version: string) => {
    try {
      sessionStorage.setItem(SESSION_KEY, version)
    } catch {
      // 忽略写入失败
    }
  }

  return { shouldShow, dismissForever, dismissToday, closeForSession }
}
