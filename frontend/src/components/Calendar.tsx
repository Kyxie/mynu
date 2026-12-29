import { useId, useRef, useState, type CSSProperties, type PointerEvent } from 'react'
import { CalendarClock, ChevronLeft, ChevronRight, Plus, Utensils } from 'lucide-react'
import { Button } from './ui/button'
import { dateKey, monthGrid, moveMonth, type WeekStart } from '@/lib/dates'
import { messages, type Locale } from '@/lib/locale'
import { mealEaten, photoUrl, slots, type Menu, type Slot, type Meal } from '@/lib/menu'

type MealProps = {
  locale: Locale
  day: Date
  menu: Menu
  add: (slot: Slot) => void
  edit: (meal: Meal) => void
  busy: boolean
}

type Props = MealProps & {
  weekStart: WeekStart
  today: Date
  select: (date: Date) => void
  todayView: boolean
}

type GridProps = Pick<Props, 'locale' | 'weekStart' | 'day' | 'today' | 'select' | 'menu'>

type HandleDrag = {
  pointer: number
  x: number
  y: number
  travel: number
  progress: number
}

export function Calendar({ todayView, weekStart, today, select, ...meals }: Props) {
  return (
    <div className="calendar-flip" data-today={todayView}>
      <div className="calendar-face calendar" inert={todayView}>
        <CalendarGrid {...meals} weekStart={weekStart} today={today} select={select} />
        <Meals {...meals} today={today} />
      </div>
      <div className="calendar-face today-face" inert={!todayView}>
        <Meals {...meals} day={today} today={today} todayView />
      </div>
    </div>
  )
}

function CalendarGrid({ locale, weekStart, day, today, select, menu }: GridProps) {
  const t = messages[locale]
  const [week, setWeek] = useState(false)
  const daysId = useId()
  const month = useRef<HTMLDivElement>(null)
  const viewport = useRef<HTMLDivElement>(null)
  const days = useRef<HTMLDivElement>(null)
  const drag = useRef<HandleDrag | null>(null)
  const skipClick = useRef(false)
  const swipe = useRef<{ x: number; y: number } | null>(null)

  const selected = dateKey(day)
  const todayKey = dateKey(today)
  const dates = new Set(menu.meals.map((meal) => meal.date))
  const grid = monthGrid(day, weekStart)
  const selectedRow = Math.floor(grid.findIndex((date) => dateKey(date) === selected) / 7)
  const weekdays = new Intl.DateTimeFormat(locale, {
    weekday: locale === 'en' ? 'narrow' : 'short',
  })
  const fullDate = new Intl.DateTimeFormat(locale, { dateStyle: 'long' })

  function navigate(by: number) {
    if (week) {
      select(new Date(day.getFullYear(), day.getMonth(), day.getDate() + by * 7))
    } else {
      select(moveMonth(day, by))
    }
  }

  function startDrag(event: PointerEvent<HTMLButtonElement>) {
    if (!event.isPrimary || event.button !== 0 || !days.current || !viewport.current) return
    const monthHeight = days.current.offsetHeight
    const travel = (monthHeight * 5) / 6
    if (!travel) return

    skipClick.current = false
    drag.current = {
      pointer: event.pointerId,
      x: event.clientX,
      y: event.clientY,
      travel,
      progress: (monthHeight - viewport.current.offsetHeight) / travel,
    }
    event.currentTarget.setPointerCapture(event.pointerId)
  }

  function moveDrag(event: PointerEvent<HTMLButtonElement>) {
    const start = drag.current
    const element = month.current
    if (!start || start.pointer !== event.pointerId || !element) return
    const dy = event.clientY - start.y
    const dx = event.clientX - start.x
    if (Math.hypot(dx, dy) < 6 && !skipClick.current) return
    skipClick.current = true
    if (Math.abs(dx) > Math.abs(dy) && !element.hasAttribute('data-dragging')) return

    const progress = Math.max(0, Math.min(1, start.progress - dy / start.travel))
    element.dataset.dragging = ''
    element.style.setProperty('--week-progress', String(progress))
  }

  function endDrag(event: PointerEvent<HTMLButtonElement>, commit: boolean) {
    const start = drag.current
    if (!start || start.pointer !== event.pointerId) return
    drag.current = null
    month.current?.removeAttribute('data-dragging')
    month.current?.style.removeProperty('--week-progress')
    if (!commit) return
    const dy = event.clientY - start.y
    const dx = event.clientX - start.x
    if (Math.hypot(dx, dy) >= 6) skipClick.current = true
    if (Math.abs(dy) >= 28 && Math.abs(dy) > Math.abs(dx)) setWeek(dy < 0)
  }

  return (
    <div
      className="month"
      ref={month}
      data-week={week}
      style={{ '--selected-row': selectedRow } as CSSProperties}
    >
      <div
        onTouchStart={(event) => {
          const touch = event.touches[0]
          swipe.current = event.touches.length === 1 ? { x: touch.clientX, y: touch.clientY } : null
        }}
        onTouchEnd={(event) => {
          const start = swipe.current
          swipe.current = null
          if (!start) return
          const touch = event.changedTouches[0]
          const dx = touch.clientX - start.x
          const dy = touch.clientY - start.y
          if (Math.abs(dx) > 70 && Math.abs(dx) > Math.abs(dy)) navigate(dx > 0 ? -1 : 1)
        }}
        onTouchCancel={() => {
          swipe.current = null
        }}
      >
        <div className="weekdays" aria-hidden>
          {grid.slice(0, 7).map((date) => (
            <span key={date.getDay()}>{weekdays.format(date)}</span>
          ))}
        </div>
        <div className="days-viewport" id={daysId} ref={viewport}>
          <div className="days" ref={days}>
            {grid.map((date, index) => {
              const key = dateKey(date)
              const hasMeals = dates.has(key)
              const label = fullDate.format(date)
              return (
                <button
                  key={key}
                  aria-label={hasMeals ? `${label} · ${t.mealsRecorded}` : label}
                  aria-pressed={key === selected}
                  aria-current={todayKey === key ? 'date' : undefined}
                  data-other={date.getMonth() !== day.getMonth()}
                  inert={week && Math.floor(index / 7) !== selectedRow}
                  onClick={() => select(date)}
                >
                  <span>
                    {date.getDate()}
                    {hasMeals && <i aria-hidden />}
                  </span>
                </button>
              )
            })}
          </div>
        </div>
      </div>
      <div className="month-tools">
        <Button
          size="icon"
          variant="ghost"
          aria-label={week ? t.previousWeek : t.previousMonth}
          onClick={() => navigate(-1)}
        >
          <ChevronLeft size={18} />
        </Button>
        <button
          className="handle"
          aria-label={week ? t.expandCalendar : t.collapseCalendar}
          aria-expanded={!week}
          aria-controls={daysId}
          onPointerDown={startDrag}
          onPointerMove={moveDrag}
          onPointerUp={(event) => endDrag(event, true)}
          onPointerCancel={(event) => endDrag(event, false)}
          onLostPointerCapture={(event) => endDrag(event, false)}
          onClick={(event) => {
            if (event.detail === 0 || !skipClick.current) setWeek((previous) => !previous)
          }}
        >
          <span />
        </button>
        <Button
          size="icon"
          variant="ghost"
          aria-label={week ? t.nextWeek : t.nextMonth}
          onClick={() => navigate(1)}
        >
          <ChevronRight size={18} />
        </Button>
      </div>
    </div>
  )
}

function Meals({
  locale,
  day,
  today,
  menu,
  add,
  edit,
  busy,
  todayView,
}: MealProps & { today: Date; todayView?: boolean }) {
  const t = messages[locale]
  const selected = dateKey(day)
  const todayKey = dateKey(today)
  const meals = menu.meals.filter((meal) => meal.date === selected)
  if (todayView && !meals.length) {
    return (
      <div className="today-empty">
        <img className="artwork" src="/empty-bowl.webp" width="160" height="160" alt="" />
        <p>{t.noMealsToday}</p>
      </div>
    )
  }

  const dishes = new Map(menu.dishes.map((dish) => [dish.id, dish]))
  return (
    <div className="meals">
      {slots.map((slot) => (
        <section key={slot}>
          <div className="flex min-h-16 items-center justify-between">
            <h2>{t.slots[slot]}</h2>
            <Button
              variant="ghost"
              size="icon"
              className="meal-add"
              aria-label={t.addToSlot(t.slots[slot])}
              onClick={() => add(slot)}
            >
              <Plus size={20} strokeWidth={2.5} />
            </Button>
          </div>
          {meals
            .filter((meal) => meal.slot === slot)
            .map((meal) => {
              const dish = dishes.get(meal.dish)
              if (!dish) return null
              const eaten = mealEaten(meal, todayKey)
              return (
                <button
                  type="button"
                  className="meal"
                  key={meal.dish}
                  disabled={busy}
                  onClick={() => edit(meal)}
                >
                  {meal.photo && eaten ? (
                    <img src={photoUrl(meal.photo)} alt="" />
                  ) : (
                    <span className="meal-placeholder">
                      {eaten ? <Utensils size={20} /> : <CalendarClock size={20} />}
                    </span>
                  )}
                  <span className="meal-label">
                    <strong>{dish.name}</strong>
                    <small>{eaten ? t.eatenMeal : t.plannedMeal}</small>
                  </span>
                </button>
              )
            })}
        </section>
      ))}
    </div>
  )
}
