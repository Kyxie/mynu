import { defaultWeekStart, type WeekStart } from './dates'
import { defaultLocale, type Locale } from './locale'

export const themes = ['cream', 'brown', 'white', 'black', 'tomato', 'dijon'] as const
export type Theme = (typeof themes)[number] | 'system' | 'monochrome'

export type Preferences = {
  locale: Locale
  theme: Theme
  weekStart: WeekStart
  notifications: boolean
}

export const defaultPreferences: Preferences = {
  locale: defaultLocale,
  theme: 'brown',
  weekStart: defaultWeekStart,
  notifications: false,
}

export function legacyPreferences(): Partial<Preferences> {
  const preferences: Partial<Preferences> = {}
  try {
    const locale = localStorage.getItem('mynu.locale')
    if (locale === 'en' || locale === 'zh-CN') preferences.locale = locale

    const theme = localStorage.getItem('mynu.theme')
    if (theme === 'blue') preferences.theme = 'tomato'
    else if (theme === 'green') preferences.theme = 'dijon'
    else if (theme === 'system' || theme === 'monochrome') preferences.theme = theme
    else {
      const saved = themes.find((option) => option === theme)
      if (saved) preferences.theme = saved
    }

    const weekStart = localStorage.getItem('mynu.weekStart')
    if (weekStart === '0' || weekStart === '1') preferences.weekStart = weekStart === '0' ? 0 : 1

    const notifications = localStorage.getItem('mynu.notifications')
    if (notifications === 'true' || notifications === 'false') {
      preferences.notifications = notifications === 'true'
    }
  } catch {
    // Storage can be unavailable in private browsing.
  }
  return preferences
}

export function clearLegacyPreferences() {
  try {
    for (const key of Object.keys(defaultPreferences)) localStorage.removeItem(`mynu.${key}`)
  } catch {
    // The account already has its saved preferences.
  }
}

export function cacheShellTheme(theme: Theme) {
  try {
    localStorage.setItem('mynu.shellTheme', theme)
  } catch {
    // The account theme is available after sign-in.
  }
}
