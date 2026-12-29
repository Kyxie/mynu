import { useRef } from 'react'
import { ChevronLeft, ChevronRight, Minus, Plus } from 'lucide-react'
import { Button } from './ui/button'
import { dateKey, monthGrid, moveMonth, type WeekStart } from '@/lib/dates'
import { messages, type Locale } from '@/lib/locale'
import { photoUrl, slots, type Menu, type Slot, type Meal } from '@/lib/menu'

type Props = {
  locale: Locale
  weekStart: WeekStart
  day: Date
  today: Date
  select: (date: Date) => void
  expanded: boolean
  toggle: () => void
  menu: Menu
  add: (slot: Slot) => void
  remove: (meal: Meal) => void
  busy: boolean
}
export function Calendar({
  locale,
  weekStart,
  day,
  today,
  select,
  expanded,
  toggle,
  menu,
  add,
  remove,
  busy,
}: Props) {
  const t = messages[locale]
  const selected = dateKey(day)
  const dates = new Set(menu.meals.map((meal) => meal.date))
  const dishes = new Map(menu.dishes.map((d) => [d.id, d]))
  const grid = expanded ? monthGrid(day, weekStart) : []
  const weekday = new Intl.DateTimeFormat(locale, { weekday: locale === 'en' ? 'narrow' : 'short' })
  const fullDate = new Intl.DateTimeFormat(locale, { dateStyle: 'long' })
  const start = useRef(0)
  return (
    <div className={expanded ? 'calendar' : 'calendar collapsed'}>
      {expanded && (
        <div
          className="month"
          onTouchStart={(event) => {
            start.current = event.touches[0].clientX
          }}
          onTouchEnd={(event) => {
            const dx = event.changedTouches[0].clientX - start.current
            if (Math.abs(dx) > 70) select(moveMonth(day, dx > 0 ? -1 : 1))
          }}
        >
          <div className="weekdays" aria-hidden>
            {grid.slice(0, 7).map((date) => (
              <span key={date.getDay()}>{weekday.format(date)}</span>
            ))}
          </div>
          <div className="days">
            {grid.map((date) => {
              const key = dateKey(date)
              const hasMeals = dates.has(key)
              const label = fullDate.format(date)
              return (
                <button
                  key={key}
                  aria-label={hasMeals ? `${label} · ${t.mealsRecorded}` : label}
                  aria-pressed={key === selected}
                  aria-current={dateKey(today) === key ? 'date' : undefined}
                  data-other={date.getMonth() !== day.getMonth()}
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
          <div className="month-tools">
            <Button
              size="icon"
              variant="ghost"
              aria-label={t.previousMonth}
              onClick={() => select(moveMonth(day, -1))}
            >
              <ChevronLeft size={18} />
            </Button>
            <button className="handle" aria-label={t.collapseCalendar} onClick={toggle}>
              <span />
            </button>
            <Button
              size="icon"
              variant="ghost"
              aria-label={t.nextMonth}
              onClick={() => select(moveMonth(day, 1))}
            >
              <ChevronRight size={18} />
            </Button>
          </div>
        </div>
      )}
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
            {menu.meals
              .filter((m) => m.date === selected && m.slot === slot)
              .map((meal) => {
                const dish = dishes.get(meal.dish)!
                return (
                  <div className="meal" key={meal.dish}>
                    <img src={photoUrl(dish)} alt="" />
                    <span>{dish.name}</span>
                    <Button
                      variant="ghost"
                      size="icon"
                      disabled={busy}
                      aria-label={t.removeFromSlot(dish.name, t.slots[slot])}
                      onClick={() => remove(meal)}
                    >
                      <Minus size={18} />
                    </Button>
                  </div>
                )
              })}
          </section>
        ))}
      </div>
    </div>
  )
}
