import type { Locale } from './locale'

export function dateKey(day: Date) {
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${day.getFullYear()}-${pad(day.getMonth() + 1)}-${pad(day.getDate())}`
}

const englishCalendarDate = new Intl.DateTimeFormat('en-US', {
  year: 'numeric',
  month: 'short',
  day: '2-digit',
})

export function calendarDate(day: Date, locale: Locale) {
  if (locale === 'zh-CN') {
    const [year, month, date] = dateKey(day).split('-')
    return `${year}年${month}月${date}日`
  }
  return englishCalendarDate.format(day)
}

export type WeekStart = 0 | 1
export const defaultWeekStart: WeekStart = 0

export function monthGrid(day: Date, weekStart: WeekStart = defaultWeekStart) {
  const year = day.getFullYear(),
    month = day.getMonth()
  const offset = (new Date(year, month, 1).getDay() - weekStart + 7) % 7
  return Array.from({ length: 42 }, (_, i) => new Date(year, month, i + 1 - offset))
}

export function moveMonth(day: Date, by: number) {
  const month = day.getMonth() + by,
    year = day.getFullYear()
  return new Date(year, month, Math.min(day.getDate(), new Date(year, month + 1, 0).getDate()))
}
