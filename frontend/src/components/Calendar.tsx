import {
  useId,
  useLayoutEffect,
  useRef,
  useState,
  type CSSProperties,
  type PointerEvent,
  type Ref,
} from 'react'
import {
  CalendarCheck,
  CalendarDays,
  ChevronLeft,
  ChevronRight,
  Plus,
  Utensils,
  X,
} from 'lucide-react'
import { DishArtwork } from './DishArtwork'
import { Button } from './ui/button'
import { calendarDate, dateKey, monthGrid, moveMonth, type WeekStart } from '@/lib/dates'
import { messages, type Locale } from '@/lib/locale'
import {
  dishCover,
  mealEaten,
  photoUrl,
  slots,
  type Dish,
  type DishOrder,
  type Menu,
  type Slot,
  type Meal,
} from '@/lib/menu'

type MealProps = {
  locale: Locale
  day: Date
  menu: Menu
  add?: (slot: Slot) => void
  order?: (slot: Slot) => void
  cancelOrder: (order: DishOrder) => void
  viewDish: (dish: Dish) => void
  userId: string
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
  const recordedDates = new Set(menu.meals.map((meal) => meal.date))
  const orderedDates = new Set(menu.orders.map((order) => order.date))
  const grid = monthGrid(day, weekStart)
  const selectedRow = Math.floor(grid.findIndex((date) => dateKey(date) === selected) / 7)

  function navigate(by: number) {
    if (week) {
      select(moveDay(day, by * 7))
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
        <Weekdays grid={grid} locale={locale} />
        <div className="days-viewport" id={daysId} ref={viewport}>
          <MonthDays
            ref={days}
            grid={grid}
            month={day}
            day={day}
            today={today}
            locale={locale}
            select={select}
            recordedDates={recordedDates}
            orderedDates={orderedDates}
            visibleRow={week ? selectedRow : undefined}
          />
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

function moveDay(day: Date, by: number) {
  return new Date(day.getFullYear(), day.getMonth(), day.getDate() + by)
}

function Weekdays({ grid, locale }: { grid: Date[]; locale: Locale }) {
  const weekdays = new Intl.DateTimeFormat(locale, {
    weekday: locale === 'en' ? 'narrow' : 'short',
  })
  return (
    <div className="weekdays" aria-hidden>
      {grid.slice(0, 7).map((date) => (
        <span key={date.getDay()}>{weekdays.format(date)}</span>
      ))}
    </div>
  )
}

function MonthDays({
  ref,
  grid,
  month,
  day,
  today,
  locale,
  select,
  recordedDates,
  orderedDates,
  visibleRow,
}: Pick<GridProps, 'day' | 'today' | 'locale' | 'select'> & {
  ref?: Ref<HTMLDivElement>
  grid: Date[]
  month: Date
  recordedDates: ReadonlySet<string>
  orderedDates?: ReadonlySet<string>
  visibleRow?: number
}) {
  const t = messages[locale]
  const selected = dateKey(day)
  const todayKey = dateKey(today)
  const fullDate = new Intl.DateTimeFormat(locale, { dateStyle: 'long' })
  return (
    <div className="days" ref={ref}>
      {grid.map((date, index) => {
        const key = dateKey(date)
        const hasMeals = recordedDates.has(key)
        const hasOrders = orderedDates?.has(key)
        const label = [
          fullDate.format(date),
          hasMeals ? t.mealsRecorded : '',
          hasOrders ? t.dishOrders : '',
        ]
          .filter(Boolean)
          .join(' · ')
        return (
          <button
            key={key}
            type="button"
            aria-label={label}
            aria-pressed={key === selected}
            aria-current={todayKey === key ? 'date' : undefined}
            data-other={date.getMonth() !== month.getMonth()}
            inert={visibleRow !== undefined && Math.floor(index / 7) !== visibleRow}
            onClick={() => select(date)}
          >
            <span>
              {date.getDate()}
              {(hasMeals || hasOrders) && (
                <span className="meal-dots" aria-hidden>
                  {hasMeals && <i className="meal-dot" />}
                  {hasOrders && <i className="meal-dot order-dot" />}
                </span>
              )}
            </span>
          </button>
        )
      })}
    </div>
  )
}

export function MealDatePicker({
  day,
  today,
  locale,
  weekStart,
  meals,
  select,
}: Omit<GridProps, 'menu'> & { meals: Meal[] }) {
  const t = messages[locale]
  const [month, setMonth] = useState<Date | null>(null)
  const datesId = useId()
  const picker = useRef<HTMLDivElement>(null)
  const trigger = useRef<HTMLButtonElement>(null)
  const selected = dateKey(day)
  const todayKey = dateKey(today)
  const weekday = new Intl.DateTimeFormat(locale, { weekday: 'short' })
  const fullDate = new Intl.DateTimeFormat(locale, { dateStyle: 'long' })
  const grid = month ? monthGrid(month, weekStart) : []
  const monthTitle = month
    ? new Intl.DateTimeFormat(locale, { month: 'long', year: 'numeric' }).format(month)
    : ''

  useLayoutEffect(() => {
    if (month) picker.current?.scrollIntoView({ block: 'nearest' })
  }, [month])

  function navigate(by: number) {
    if (month) setMonth(moveMonth(month, by))
    else select(moveDay(day, by * 7))
  }

  function pick(date: Date) {
    select(date)
    setMonth(null)
    trigger.current?.focus()
  }

  return (
    <div className="dish-date" data-expanded={Boolean(month)} ref={picker}>
      <div className="dish-date-controls">
        <Button
          variant="ghost"
          size="icon"
          aria-label={month ? t.previousMonth : t.previousWeek}
          onClick={() => navigate(-1)}
        >
          <ChevronLeft size={19} />
        </Button>
        <Button
          ref={trigger}
          className="dish-date-picker"
          variant="ghost"
          size="custom"
          aria-label={`${t.selectMealDate} · ${monthTitle || fullDate.format(day)}`}
          aria-expanded={Boolean(month)}
          aria-controls={datesId}
          onClick={() => setMonth(month ? null : day)}
        >
          <CalendarDays size={18} aria-hidden />
          <span aria-live="polite">{monthTitle || calendarDate(day, locale)}</span>
        </Button>
        <Button
          variant="ghost"
          size="icon"
          aria-label={month ? t.nextMonth : t.nextWeek}
          onClick={() => navigate(1)}
        >
          <ChevronRight size={19} />
        </Button>
      </div>
      <div id={datesId}>
        {month ? (
          <>
            <Weekdays grid={grid} locale={locale} />
            <MonthDays
              grid={grid}
              month={month}
              day={day}
              today={today}
              locale={locale}
              select={pick}
              recordedDates={new Set(meals.map((meal) => meal.date))}
            />
            {!grid.some((date) => dateKey(date) === todayKey) && (
              <Button
                className="dish-date-today"
                variant="ghost"
                size="icon"
                aria-label={t.today}
                onClick={() => pick(today)}
              >
                <CalendarCheck size={19} />
              </Button>
            )}
          </>
        ) : (
          <div className="dish-days">
            {Array.from({ length: 7 }, (_, index) => {
              const date = moveDay(day, index - 3)
              const key = dateKey(date)
              return (
                <button
                  key={key}
                  type="button"
                  aria-label={fullDate.format(date)}
                  aria-pressed={key === selected}
                  aria-current={key === todayKey ? 'date' : undefined}
                  onClick={() => select(date)}
                >
                  <span>{weekday.format(date)}</span>
                  <strong>{date.getDate()}</strong>
                </button>
              )
            })}
          </div>
        )}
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
  order,
  cancelOrder,
  viewDish,
  userId,
  edit,
  busy,
  todayView,
}: MealProps & { today: Date; todayView?: boolean }) {
  const t = messages[locale]
  const selected = dateKey(day)
  const todayKey = dateKey(today)
  const meals = menu.meals.filter((meal) => meal.date === selected)
  const orders = menu.orders.filter((entry) => entry.date === selected)
  const future = selected > todayKey
  if (todayView && !meals.length && !orders.length) {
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
      {slots.map((slot) => {
        const entries = meals.filter((meal) => meal.slot === slot)
        const requests = orders.filter((entry) => entry.slot === slot)
        return (
          <section key={slot}>
            <div className="flex min-h-16 items-center justify-between">
              <h2>{t.slots[slot]}</h2>
              <div className="flex items-center">
                {future && order && (
                  <Button
                    variant="ghost"
                    size="icon"
                    className="meal-add order-add"
                    aria-label={t.orderForSlot(t.slots[slot])}
                    disabled={busy}
                    onClick={() => order(slot)}
                  >
                    <Utensils size={17} />
                  </Button>
                )}
                {add && (
                  <Button
                    variant="ghost"
                    size="icon"
                    className="meal-add"
                    aria-label={t.addToSlot(t.slots[slot])}
                    onClick={() => add(slot)}
                  >
                    <Plus size={20} strokeWidth={2.5} />
                  </Button>
                )}
              </div>
            </div>
            {(entries.length > 0 || requests.length > 0) && (
              <div className="dish-grid">
                {entries.map((meal) => {
                  const dish = dishes.get(meal.dish)
                  if (!dish) return null
                  const eaten = mealEaten(meal, todayKey)
                  const cover = dishCover(dish)
                  const mealPhoto = meal.photo && eaten ? photoUrl(meal.photo) : undefined
                  return (
                    <button
                      type="button"
                      key={meal.dish}
                      aria-label={`${dish.name} · ${eaten ? t.eatenMeal : t.plannedMeal}`}
                      disabled={busy}
                      onClick={() => edit(meal)}
                    >
                      <DishArtwork
                        cover={cover ?? mealPhoto}
                        shape={dish.shape}
                        plate={dish.plate}
                        crop={cover ? dish.crop : undefined}
                      />
                      <span>{dish.name}</span>
                      {!eaten && <small className="meal-plan">{t.plannedMeal}</small>}
                    </button>
                  )
                })}
                {requests.map((entry) => {
                  const dish = dishes.get(entry.dish)
                  if (!dish) return null
                  const label = t.orderedBy(entry.name)
                  return (
                    <div className="order-card" key={`order-${entry.userId}-${entry.dish}`}>
                      <button
                        type="button"
                        aria-label={`${dish.name} · ${label}`}
                        disabled={busy}
                        onClick={() => viewDish(dish)}
                      >
                        <DishArtwork
                          cover={dishCover(dish)}
                          shape={dish.shape}
                          plate={dish.plate}
                          crop={dish.crop}
                        />
                        <span>{dish.name}</span>
                        <small className="meal-plan order-label">{label}</small>
                      </button>
                      {future && entry.userId === userId && (
                        <Button
                          variant="ghost"
                          size="icon"
                          className="order-cancel"
                          aria-label={t.cancelOrder(dish.name)}
                          disabled={busy}
                          onClick={() => cancelOrder(entry)}
                        >
                          <X size={16} />
                        </Button>
                      )}
                    </div>
                  )
                })}
              </div>
            )}
          </section>
        )
      })}
    </div>
  )
}
