import { useEffect, useId, useLayoutEffect, useRef, useState, type CSSProperties } from 'react'
import { ChevronLeft, RefreshCw } from 'lucide-react'
import { Alert } from './ui/alert'
import { Button } from './ui/button'
import { dateKey, monthGrid, type WeekStart } from '@/lib/dates'
import { messages, type Locale } from '@/lib/locale'
import { RequestError, request } from '@/lib/api'
import { summarizeYear, type SummaryData } from '@/lib/summary'

type Props = {
  locale: Locale
  endpoint: string
  weekStart: WeekStart
  today: Date
  slide?: 'forward' | 'back'
  expired: () => void
  back: () => void
}

export function Summary({ locale, endpoint, weekStart, today, slide, expired, back }: Props) {
  const t = messages[locale]
  const heading = useRef<HTMLHeadingElement>(null)
  const [yearly, setYearly] = useState(false)
  const [month, setMonth] = useState<number>()
  const [data, setData] = useState<SummaryData>()
  const [loadError, setLoadError] = useState(false)
  const [retry, setRetry] = useState(0)
  const year = today.getFullYear()
  const currentMonth = today.getMonth()
  const monthIndex = month ?? currentMonth
  const first = new Date(year, monthIndex, 1)
  const monthLabel = new Intl.DateTimeFormat(locale, { year: 'numeric', month: 'long' }).format(
    first,
  )
  const summary = data && summarizeYear(data, year)
  const counts = yearly ? summary?.totals : summary?.months[monthIndex]

  useLayoutEffect(() => {
    window.scrollTo(0, 0)
    heading.current?.focus({ preventScroll: true })
  }, [])

  useEffect(() => {
    let loading: AbortController | undefined
    function load() {
      if (document.hidden) return
      loading?.abort()
      const controller = new AbortController()
      loading = controller
      void request<SummaryData>(endpoint + '/summary', 'GET', undefined, controller.signal)
        .then((result) => {
          if (controller.signal.aborted) return
          setData(result)
          setLoadError(false)
        })
        .catch((error: unknown) => {
          if (controller.signal.aborted) return
          if (error instanceof RequestError && error.status === 401) expired()
          else {
            setData(undefined)
            setLoadError(true)
          }
        })
    }
    load()
    document.addEventListener('visibilitychange', load)
    window.addEventListener('online', load)
    return () => {
      loading?.abort()
      document.removeEventListener('visibilitychange', load)
      window.removeEventListener('online', load)
    }
  }, [endpoint, expired, retry])

  function openMonth(index: number) {
    setMonth(index)
    setYearly(false)
    window.scrollTo(0, 0)
    heading.current?.focus({ preventScroll: true })
  }

  return (
    <main className="settings summary" aria-labelledby="summary-title" data-page-slide={slide}>
      <header className="settings-header summary-header">
        <Button size="icon" variant="glass" aria-label={t.back} onClick={back}>
          <ChevronLeft size={23} aria-hidden />
        </Button>
        <h1 id="summary-title" ref={heading} tabIndex={-1}>
          <span className="sr-only">{t.summary} · </span>
          {yearly ? year : monthLabel}
        </h1>
        <div className="summary-period" role="group" aria-label={t.summaryPeriod}>
          <button
            type="button"
            aria-label={t.monthlySummary}
            aria-pressed={!yearly}
            onClick={() => setYearly(false)}
          >
            M
          </button>
          <button
            type="button"
            aria-label={t.yearlySummary}
            aria-pressed={yearly}
            onClick={() => setYearly(true)}
          >
            Y
          </button>
        </div>
      </header>
      {loadError && (
        <Alert
          variant="error"
          action={
            <Button
              size="icon"
              variant="ghost"
              aria-label={t.retry}
              onClick={() => {
                setLoadError(false)
                setRetry((value) => value + 1)
              }}
            >
              <RefreshCw size={18} aria-hidden />
            </Button>
          }
        >
          {t.menuUnavailable}
        </Alert>
      )}
      {summary && counts ? (
        <>
          <dl className="summary-totals">
            {[
              { count: counts.dishes, label: t.newDishes(counts.dishes) },
              { count: counts.meals, label: t.scheduledMeals(counts.meals) },
              { count: counts.days, label: t.recordedDays(counts.days) },
            ].map(({ count, label }) => (
              <div className="summary-card" key={label}>
                <dt>{label}</dt>
                <dd>{count}</dd>
              </div>
            ))}
          </dl>
          {yearly ? (
            <>
              <MonthlyChart
                title={t.monthlyDishes}
                counts={summary.months.map(({ dishes }) => dishes)}
                unit={t.newDishes}
                {...{ year, locale, currentMonth, openMonth }}
              />
              <MonthlyChart
                title={t.monthlyMeals}
                counts={summary.months.map(({ meals }) => meals)}
                unit={t.scheduledMeals}
                {...{ year, locale, currentMonth, openMonth }}
              />
              {counts.dishes === 0 && counts.meals === 0 && <EmptyPeriod locale={locale} />}
            </>
          ) : (
            <MonthActivity
              key={dateKey(first)}
              {...{ first, today, weekStart, locale }}
              mealsByDay={summary.mealsByDay}
              empty={counts.dishes === 0 && counts.meals === 0}
            />
          )}
        </>
      ) : (
        !loadError && <Alert>{t.working}</Alert>
      )}
    </main>
  )
}

function EmptyPeriod({ locale }: { locale: Locale }) {
  return <p className="summary-card summary-status">{messages[locale].noSummaryRecords}</p>
}

function MonthActivity({
  first,
  today,
  weekStart,
  locale,
  mealsByDay,
  empty,
}: {
  first: Date
  today: Date
  weekStart: WeekStart
  locale: Locale
  mealsByDay: ReadonlyMap<string, number>
  empty: boolean
}) {
  const t = messages[locale]
  const [selected, setSelected] = useState<string>()
  const grid = monthGrid(first, weekStart)
  const last = new Date(first.getFullYear(), first.getMonth() + 1, 0)
  const weekdays = new Intl.DateTimeFormat(locale, { weekday: 'narrow' })
  const fullDate = new Intl.DateTimeFormat(locale, { dateStyle: 'long' })
  const todayKey = dateKey(today)
  const selectedDate = grid.find((day) => dateKey(day) === selected)
  const selectedCount = selected ? (mealsByDay.get(selected) ?? 0) : 0
  const mealCount = (count: number) => `${count} ${t.scheduledMeals(count)}`

  return (
    <>
      <section className="summary-card summary-activity" aria-label={t.mealActivity}>
        <div className="summary-grid summary-weekdays" aria-hidden>
          {grid.slice(0, 7).map((day) => (
            <span key={day.getDay()}>{weekdays.format(day)}</span>
          ))}
        </div>
        <div className="summary-grid">
          {grid
            .filter((day) => day <= last)
            .map((day) => {
              const date = dateKey(day)
              if (day < first) return <span key={date} aria-hidden />
              const count = mealsByDay.get(date) ?? 0
              return (
                <button
                  key={date}
                  type="button"
                  className="summary-day"
                  data-level={count}
                  aria-label={`${fullDate.format(day)} · ${mealCount(count)}`}
                  aria-current={date === todayKey ? 'date' : undefined}
                  aria-pressed={date === selected}
                  onClick={() => setSelected(date === selected ? undefined : date)}
                >
                  <time dateTime={date}>{day.getDate()}</time>
                </button>
              )
            })}
        </div>
      </section>
      {selectedDate ? (
        <p className="summary-card summary-status" role="status">
          {fullDate.format(selectedDate)} · {mealCount(selectedCount)}
        </p>
      ) : (
        empty && <EmptyPeriod locale={locale} />
      )}
    </>
  )
}

function MonthlyChart({
  title,
  counts,
  unit,
  year,
  locale,
  currentMonth,
  openMonth,
}: {
  title: string
  counts: number[]
  unit: (count: number) => string
  year: number
  locale: Locale
  currentMonth: number
  openMonth: (index: number) => void
}) {
  const heading = useId()
  const label = new Intl.DateTimeFormat(locale, { month: 'long', year: 'numeric' })
  const max = Math.max(1, ...counts)

  return (
    <section className="summary-card summary-chart" aria-labelledby={heading}>
      <h2 id={heading}>{title}</h2>
      <div className="summary-bars">
        {counts.map((count, index) => (
          <button
            key={index}
            type="button"
            aria-label={`${label.format(new Date(year, index, 1))} · ${count} ${unit(count)}`}
            aria-current={index === currentMonth ? 'date' : undefined}
            onClick={() => openMonth(index)}
          >
            <span className="summary-bar-track" aria-hidden>
              <span
                className="summary-bar"
                data-filled={count > 0}
                style={{ '--bar-height': `${(count / max) * 100}%` } as CSSProperties}
              >
                {count > 0 && <span>{count}</span>}
              </span>
            </span>
            <span aria-hidden>{index + 1}</span>
          </button>
        ))}
      </div>
    </section>
  )
}
