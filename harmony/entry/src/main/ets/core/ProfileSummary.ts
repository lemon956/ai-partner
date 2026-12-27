// 取设备当地的年月日再映射到 UTC 日序，避免跨时区或夏令时导致相伴天数差一天。
function localDay(date: Date): number {
  return Date.UTC(date.getFullYear(), date.getMonth(), date.getDate()) / 86400000
}

export function companionDayText(firstChatAt: string, today: Date = new Date()): string {
  if (!firstChatAt) return ''
  const first = new Date(firstChatAt)
  const days = localDay(today) - localDay(first) + 1
  return Number.isFinite(days) && days > 0 ? '相伴第 ' + days + ' 天' : ''
}
