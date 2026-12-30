import { lazy, Suspense, useEffect, useLayoutEffect, useRef, useState, type ReactNode } from 'react'
import {
  Bell,
  BookOpen,
  ChartBar,
  Check,
  ChevronLeft,
  ChevronRight,
  RefreshCw,
  Shield,
  SunMoon,
  type LucideIcon,
} from 'lucide-react'
import { Alert } from './ui/alert'
import { Button } from './ui/button'
import { Drawer, DrawerClose, DrawerContent, DrawerTitle, DrawerTrigger } from './ui/drawer'
import { avatarUrl, type MenuInfo, type User } from '@/lib/account'
import { request, RequestError } from '@/lib/api'
import type { WeekStart } from '@/lib/dates'
import { languages, messages, type Locale } from '@/lib/locale'
import { themes, type Theme } from '@/lib/preferences'
import { enableDevicePush, hasPushKey, pushPermission, removeDevicePush } from '@/lib/push'

const BackupRestore = lazy(() => import('./BackupRestore'))
const appVersion = import.meta.env.VITE_APP_VERSION || 'dev'

function Row({
  icon: Icon,
  label,
  value,
  action,
}: {
  icon: LucideIcon
  label: string
  value?: ReactNode
  action?: () => void
}) {
  return (
    <button type="button" className="settings-row" onClick={action} disabled={!action}>
      <Icon className="settings-icon" aria-hidden />
      <span>{label}</span>
      {value && <span className="settings-value">{value}</span>}
      <ChevronRight className="settings-indicator" aria-hidden />
    </button>
  )
}

type NotificationsProps = {
  enabled: boolean
  change: (enabled: boolean) => void
}

type PushDevice = {
  registration: ServiceWorkerRegistration
  publicKey: string
  subscription: PushSubscription | null
}

function Notifications({
  locale,
  enabled,
  change,
  expired,
}: NotificationsProps & { locale: Locale; expired: () => void }) {
  const t = messages[locale]
  const [permission, setPermission] = useState(pushPermission)
  const [device, setDevice] = useState<PushDevice | null>()
  const [saving, setSaving] = useState(false)
  const [failed, setFailed] = useState(false)
  const checked = Boolean(
    enabled &&
    permission === 'granted' &&
    device &&
    hasPushKey(device.subscription, device.publicKey),
  )
  const disabled = !device || permission === 'denied' || permission === 'unavailable' || saving
  const status =
    permission === 'denied'
      ? t.notificationsBlocked
      : permission === 'unavailable' || device === null
        ? t.notificationsUnavailable
        : failed
          ? t.notificationPermissionFailed
          : undefined

  useEffect(() => {
    const refresh = () => setPermission(pushPermission())
    window.addEventListener('focus', refresh)
    document.addEventListener('visibilitychange', refresh)
    return () => {
      window.removeEventListener('focus', refresh)
      document.removeEventListener('visibilitychange', refresh)
    }
  }, [])

  useEffect(() => {
    if (pushPermission() === 'unavailable') return
    const controller = new AbortController()
    async function loadDevice() {
      try {
        const [{ publicKey }, registration] = await Promise.all([
          request<{ publicKey: string }>('account/push', 'GET', undefined, controller.signal),
          navigator.serviceWorker.getRegistration(),
        ])
        if (controller.signal.aborted) return
        if (!publicKey || !registration) {
          setDevice(null)
          return
        }
        const ready = registration.active ? registration : await navigator.serviceWorker.ready
        const subscription = await ready.pushManager.getSubscription()
        if (!controller.signal.aborted) setDevice({ registration: ready, publicKey, subscription })
      } catch (error) {
        if (controller.signal.aborted) return
        if (error instanceof RequestError && error.status === 401) expired()
        else setFailed(true)
      }
    }
    void loadDevice()
    return () => controller.abort()
  }, [expired])

  async function toggle() {
    if (!device || disabled) return
    setFailed(false)
    setSaving(true)
    try {
      if (checked) {
        const preferences = await removeDevicePush(device.subscription, true)
        setDevice({ ...device, subscription: null })
        change(preferences.notifications)
      } else {
        const { subscription, preferences } = await enableDevicePush(
          device.registration,
          device.publicKey,
          device.subscription,
        )
        setDevice({ ...device, subscription })
        change(preferences.notifications)
      }
    } catch (error) {
      if (error instanceof RequestError && error.status === 401) expired()
      else setFailed(true)
    } finally {
      setPermission(pushPermission())
      setSaving(false)
    }
  }

  return (
    <>
      <label className="settings-group notification-row" data-disabled={disabled}>
        <span className="notification-label" id="notification-label">
          {t.enableNotifications}
        </span>
        <input
          className="sr-only"
          type="checkbox"
          role="switch"
          aria-labelledby="notification-label"
          aria-describedby={status ? 'notification-status' : undefined}
          checked={checked}
          disabled={disabled}
          onChange={() => void toggle()}
        />
        <span className="notification-switch" aria-hidden />
      </label>
      {status && (
        <Alert id="notification-status" variant={failed ? 'error' : 'info'}>
          {status}
        </Alert>
      )}
    </>
  )
}

type PersonalizationProps = {
  theme: Theme
  weekStart: WeekStart
  saving: boolean
  changeTheme: (theme: Theme) => void
  changeWeekStart: (day: WeekStart) => void
  changeLocale: (locale: Locale) => void
}

function Personalization({
  locale,
  theme,
  weekStart,
  saving,
  changeTheme,
  changeWeekStart,
  changeLocale,
}: PersonalizationProps & { locale: Locale }) {
  const t = messages[locale]
  return (
    <div className="settings-group personalization">
      <div className="appearance">
        <h2 id="appearance-title">{t.appearance}</h2>
        <fieldset className="theme-options" aria-labelledby="appearance-title" disabled={saving}>
          {themes.map((option) => (
            <label key={option} className="theme-option" data-choice={option}>
              <input
                className="sr-only"
                type="radio"
                name="theme"
                checked={theme === option}
                onChange={() => changeTheme(option)}
              />
              <span className="theme-swatch" aria-hidden>
                <span className="theme-swatch-dot">{theme === option && <Check />}</span>
              </span>
              <span>{t.themes[option]}</span>
            </label>
          ))}
        </fieldset>
      </div>
      <div className="preference-row">
        <span id="week-start-title">{t.weekStartsOn}</span>
        <fieldset
          className="week-start"
          data-week-start={weekStart}
          aria-labelledby="week-start-title"
          disabled={saving}
        >
          <span className="week-start-highlight" aria-hidden />
          {([1, 0] as const).map((day) => (
            <label key={day}>
              <input
                className="sr-only"
                type="radio"
                name="week-start"
                checked={weekStart === day}
                onChange={() => changeWeekStart(day)}
              />
              <span>{day === 1 ? t.monday : t.sunday}</span>
            </label>
          ))}
        </fieldset>
      </div>
      <Drawer autoFocus>
        <DrawerTrigger asChild>
          <button type="button" className="preference-row language-trigger" disabled={saving}>
            <span>{t.language}</span>
            <span className="language-value">
              <span lang={locale}>{languages[locale]}</span>
              <ChevronRight size={18} aria-hidden />
            </span>
          </button>
        </DrawerTrigger>
        <DrawerContent>
          <div className="sheet-heading">
            <DrawerTitle>{t.language}</DrawerTitle>
          </div>
          <div className="settings-group">
            {Object.keys(languages).map((code) => {
              const language = code as Locale
              return (
                <DrawerClose asChild key={language}>
                  <button
                    type="button"
                    className="settings-row language-option"
                    lang={language}
                    aria-current={language === locale ? 'true' : undefined}
                    disabled={saving}
                    onClick={() => changeLocale(language)}
                  >
                    <span>{languages[language]}</span>
                    {language === locale && <Check className="settings-indicator" aria-hidden />}
                  </button>
                </DrawerClose>
              )
            })}
          </div>
        </DrawerContent>
      </Drawer>
    </div>
  )
}

export function Settings({
  locale,
  dishCount,
  menus,
  menuName,
  user,
  slide,
  subpage,
  children,
  openAccount,
  openAdmin,
  notifications,
  personalization,
  preferenceError,
  openNotifications,
  openPersonalization,
  manageMenu,
  openSummary,
  imported,
  expired,
  back,
}: {
  locale: Locale
  dishCount: number
  menus: MenuInfo[]
  menuName?: string
  user: User
  subpage?: string
  children?: ReactNode
  openAccount: () => void
  openAdmin: () => void
  slide?: 'forward' | 'back'
  notifications?: NotificationsProps
  personalization?: PersonalizationProps
  preferenceError: boolean
  openNotifications: () => void
  openPersonalization: () => void
  manageMenu: () => void
  openSummary?: () => void
  imported: (menus: MenuInfo[]) => void
  expired: () => void
  back: () => void
}) {
  const t = messages[locale]
  const heading = useRef<HTMLHeadingElement>(null)
  const title =
    subpage ?? (notifications ? t.notifications : personalization ? t.personalization : t.settings)
  const isSubpage = Boolean(subpage || notifications || personalization)

  useLayoutEffect(() => {
    window.scrollTo(0, 0)
    heading.current?.focus({ preventScroll: true })
  }, [isSubpage])

  return (
    <main
      className={isSubpage ? 'settings' : 'settings settings-home'}
      aria-labelledby="settings-title"
      data-page-slide={slide}
    >
      <header className="settings-header" data-centered={isSubpage}>
        <Button size="icon" variant="glass" aria-label={t.back} onClick={back}>
          <ChevronLeft size={23} aria-hidden />
        </Button>
        <h1
          id="settings-title"
          tabIndex={-1}
          ref={heading}
          className={isSubpage ? undefined : 'sr-only'}
        >
          {title}
        </h1>
        {!isSubpage && import.meta.env.PROD && (
          <Button
            size="icon"
            variant="glass"
            className="ml-auto"
            aria-label={t.reloadApp}
            onClick={() => window.location.reload()}
          >
            <RefreshCw size={20} aria-hidden />
          </Button>
        )}
      </header>
      {preferenceError && (notifications || personalization) && (
        <Alert variant="error">{t.preferencesSaveFailed}</Alert>
      )}
      {subpage ? (
        children
      ) : notifications ? (
        <Notifications locale={locale} expired={expired} {...notifications} />
      ) : personalization ? (
        <Personalization locale={locale} {...personalization} />
      ) : (
        <>
          <button
            type="button"
            className="settings-group settings-profile"
            aria-label={`${t.account} · ${user.name}`}
            onClick={openAccount}
          >
            <img className="settings-avatar" src={avatarUrl(user)} width="64" height="64" alt="" />
            <span>
              <span className="settings-profile-name">{user.name}</span>
              <span className="settings-profile-stats">{t.menuStats(menus.length, dishCount)}</span>
            </span>
            <ChevronRight size={18} className="settings-profile-indicator" aria-hidden />
          </button>
          <div className="settings-group">
            <Row icon={BookOpen} label={t.manageMenu} value={menuName} action={manageMenu} />
            {openSummary && <Row icon={ChartBar} label={t.summary} action={openSummary} />}
          </div>
          <div className="settings-group">
            <Row icon={Bell} label={t.notifications} action={openNotifications} />
            <Row icon={SunMoon} label={t.personalization} action={openPersonalization} />
          </div>
          <div className="settings-group">
            <Suspense>
              <BackupRestore locale={locale} menus={menus} imported={imported} expired={expired} />
            </Suspense>
          </div>
          {user.admin && (
            <div className="settings-group">
              <Row icon={Shield} label={t.admin} action={openAdmin} />
            </div>
          )}
          <small className="settings-version">{appVersion}</small>
        </>
      )}
    </main>
  )
}
