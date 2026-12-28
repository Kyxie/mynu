import { useRef } from 'react'
import { ChevronLeft, ChevronRight, Minus, Plus } from 'lucide-react'
import { Button } from './ui/button'
import { dateKey, monthGrid, moveMonth } from '@/lib/dates'
import { photoUrl, slots, type Menu, type Slot, type Meal } from '@/lib/menu'

type Props = {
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
export function Calendar({ day, today, select, expanded, toggle, menu, add, remove, busy }: Props) {
  const selected = dateKey(day)
  const dates = new Set(menu.meals.map((meal) => meal.date))
  const dishes = new Map(menu.dishes.map((d) => [d.id, d]))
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
            {[...'MTWTFSS'].map((name, i) => (
              <span key={i}>{name}</span>
            ))}
          </div>
          <div className="days">
            {monthGrid(day).map((date) => {
              const key = dateKey(date)
              return (
                <button
                  key={key}
                  aria-label={date.toLocaleDateString('en-US', { dateStyle: 'long' })}
                  aria-pressed={key === selected}
                  aria-current={dateKey(today) === key ? 'date' : undefined}
                  data-other={date.getMonth() !== day.getMonth()}
                  onClick={() => select(date)}
                >
                  <span>
                    {date.getDate()}
                    {dates.has(key) && <i aria-label="Meals recorded" />}
                  </span>
                </button>
              )
            })}
          </div>
          <div className="month-tools">
            <Button
              size="icon"
              variant="ghost"
              aria-label="Previous month"
              onClick={() => select(moveMonth(day, -1))}
            >
              <ChevronLeft size={18} />
            </Button>
            <button className="handle" aria-label="Collapse calendar" onClick={toggle}>
              <span />
            </button>
            <Button
              size="icon"
              variant="ghost"
              aria-label="Next month"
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
              <h2>{slot}</h2>
              <Button
                variant="ghost"
                size="icon"
                className="meal-add"
                aria-label={'Add ' + slot}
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
                      aria-label={'Remove ' + dish.name + ' from ' + slot}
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
