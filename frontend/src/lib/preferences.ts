import type { WeekStart } from './dates'

export const themes = ['cream', 'brown', 'white', 'black', 'tomato', 'dijon'] as const
export type Theme = (typeof themes)[number] | 'system' | 'monochrome'

export function initialTheme(): Theme {
  try {
    const saved = localStorage.getItem('mynu.theme')
    if (saved === 'blue') return 'tomato'
    if (saved === 'green') return 'dijon'
    if (saved === 'system' || saved === 'monochrome') return saved
    return themes.find((theme) => theme === saved) ?? 'brown'
  } catch {
    return 'brown'
  }
}

export function initialWeekStart(): WeekStart {
  try {
    return localStorage.getItem('mynu.weekStart') === '0' ? 0 : 1
  } catch {
    return 1
  }
}

export function initialNotifications(): boolean {
  try {
    return localStorage.getItem('mynu.notifications') === 'true'
  } catch {
    return false
  }
}

export function savePreference(
  ...[key, value]: ['theme', Theme] | ['weekStart', WeekStart] | ['notifications', boolean]
) {
  try {
    localStorage.setItem(`mynu.${key}`, String(value))
  } catch {
    // The preference is still available for the current session.
  }
}
