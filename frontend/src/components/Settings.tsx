import { useLayoutEffect, useRef, type ReactNode } from 'react'
import {
  Bell,
  BookOpen,
  ChartBar,
  Check,
  ChevronLeft,
  ChevronRight,
  FileDown,
  Link2,
  SunMoon,
  UserRound,
  type LucideIcon,
} from 'lucide-react'
import { Button } from './ui/button'
import { Drawer, DrawerClose, DrawerContent, DrawerTitle, DrawerTrigger } from './ui/drawer'
import type { WeekStart } from '@/lib/dates'
import { languages, messages, type Locale } from '@/lib/locale'
import { themes, type Theme } from '@/lib/preferences'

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

type PersonalizationProps = {
  theme: Theme
  weekStart: WeekStart
  changeTheme: (theme: Theme) => void
  changeWeekStart: (day: WeekStart) => void
  changeLocale: (locale: Locale) => void
}

function Personalization({
  locale,
  theme,
  weekStart,
  changeTheme,
  changeWeekStart,
  changeLocale,
}: PersonalizationProps & { locale: Locale }) {
  const t = messages[locale]
  return (
    <div className="settings-group personalization">
      <div className="appearance">
        <h2 id="appearance-title">{t.appearance}</h2>
        <fieldset className="theme-options" aria-labelledby="appearance-title">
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
          <button type="button" className="preference-row language-trigger">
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
  slide,
  personalization,
  openPersonalization,
  manageMenu,
  back,
}: {
  locale: Locale
  dishCount: number
  slide?: 'forward' | 'back'
  personalization?: PersonalizationProps
  openPersonalization: () => void
  manageMenu: () => void
  back: () => void
}) {
  const t = messages[locale]
  const heading = useRef<HTMLHeadingElement>(null)
  const isPersonalization = Boolean(personalization)

  useLayoutEffect(() => {
    window.scrollTo(0, 0)
    heading.current?.focus({ preventScroll: true })
  }, [isPersonalization])

  return (
    <main className="settings" aria-labelledby="settings-title" data-page-slide={slide}>
      <header className="settings-header" data-centered={isPersonalization}>
        <Button size="icon" variant="glass" aria-label={t.back} onClick={back}>
          <ChevronLeft size={23} aria-hidden />
        </Button>
        <h1
          id="settings-title"
          tabIndex={-1}
          ref={heading}
          className={isPersonalization ? undefined : 'sr-only'}
        >
          {personalization ? t.personalization : t.settings}
        </h1>
      </header>
      {personalization ? (
        <Personalization locale={locale} {...personalization} />
      ) : (
        <>
          <div className="settings-profile">
            <span className="settings-avatar" aria-hidden>
              <UserRound size={32} />
            </span>
            <div>
              <p>{t.user}</p>
              <p>{t.menuStats(dishCount)}</p>
            </div>
          </div>
          <div className="settings-group">
            <Row icon={BookOpen} label={t.manageMenu} value={t.myMenu} action={manageMenu} />
            <Row icon={Link2} label={t.joinSharedMenu} />
            <Row icon={ChartBar} label={t.summary} />
          </div>
          <div className="settings-group">
            <Row icon={Bell} label={t.notifications} />
            <Row icon={SunMoon} label={t.personalization} action={openPersonalization} />
          </div>
          <div className="settings-group">
            <Row icon={FileDown} label={t.backupRestore} />
          </div>
        </>
      )}
    </main>
  )
}
