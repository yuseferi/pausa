// Pure helpers for the persisted daily stats returned by GetStatsHistory.
// Day objects are shaped { date: 'YYYY-MM-DD', taken, skipped, postponed,
// natural, breakSeconds } and ordered oldest → newest, ending today.

const WEEKDAYS = {
  en: ['Sun', 'Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat'],
  de: ['So', 'Mo', 'Di', 'Mi', 'Do', 'Fr', 'Sa'],
}
const MONTHS = {
  en: ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec'],
  de: ['Jan', 'Feb', 'Mär', 'Apr', 'Mai', 'Jun', 'Jul', 'Aug', 'Sep', 'Okt', 'Nov', 'Dez'],
}

// Breaks that count as actual rest: completed breaks plus natural breaks
// credited from away time. Skips and postpones do not count.
export function breaksOnDay(day) {
  return (day?.taken || 0) + (day?.natural || 0)
}

export function hasDayActivity(day) {
  return (
    breaksOnDay(day) > 0 ||
    (day?.skipped || 0) > 0 ||
    (day?.postponed || 0) > 0
  )
}

export function hasAnyActivity(days) {
  return Array.isArray(days) && days.some(hasDayActivity)
}

export function summarizeDays(days) {
  const summary = {
    taken: 0,
    natural: 0,
    skipped: 0,
    postponed: 0,
    breaks: 0,
    breakSeconds: 0,
    activeDays: 0,
  }
  for (const day of days || []) {
    summary.taken += day?.taken || 0
    summary.natural += day?.natural || 0
    summary.skipped += day?.skipped || 0
    summary.postponed += day?.postponed || 0
    summary.breakSeconds += day?.breakSeconds || 0
    if (breaksOnDay(day) > 0) summary.activeDays++
  }
  summary.breaks = summary.taken + summary.natural
  return summary
}

// computeStreak counts consecutive days with at least one completed or
// natural break, ending today. If today has no break yet the streak isn't
// considered broken until the day ends, so count back from yesterday.
export function computeStreak(days) {
  const list = Array.isArray(days) ? days : []
  let i = list.length - 1
  if (i < 0) return 0
  if (breaksOnDay(list[i]) <= 0) i--
  let streak = 0
  while (i >= 0 && breaksOnDay(list[i]) > 0) {
    streak++
    i--
  }
  return streak
}

export function formatBreakDuration(totalSeconds) {
  const seconds = Math.max(0, Math.round(Number(totalSeconds) || 0))
  if (seconds === 0) return '0m'
  const h = Math.floor(seconds / 3600)
  const m = Math.floor((seconds % 3600) / 60)
  const s = seconds % 60
  if (h > 0) return m > 0 ? `${h}h ${m}m` : `${h}h`
  if (m > 0) return s > 0 ? `${m}m ${s}s` : `${m}m`
  return `${s}s`
}

// Parsing YYYY-MM-DD as a local date avoids UTC-shift bugs on labels.
export function parseDay(dateStr) {
  const [y, m, d] = String(dateStr || '').split('-').map(Number)
  if (!y || !m || !d) return null
  return new Date(y, m - 1, d)
}

export function weekdayLabel(dateStr, locale = 'en') {
  const d = parseDay(dateStr)
  const arr = WEEKDAYS[locale] || WEEKDAYS.en
  return d ? arr[d.getDay()] : ''
}

export function shortMonthDay(dateStr, locale = 'en') {
  const d = parseDay(dateStr)
  const arr = MONTHS[locale] || MONTHS.en
  return d ? `${arr[d.getMonth()]} ${d.getDate()}` : ''
}

export function formatDayRange(days, locale = 'en') {
  if (!Array.isArray(days) || days.length === 0) return ''
  const first = days[0]?.date
  const last = days[days.length - 1]?.date
  if (first === last) return shortMonthDay(first, locale)
  return `${shortMonthDay(first, locale)} – ${shortMonthDay(last, locale)}`
}
