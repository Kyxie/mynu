import type { Menu, Slot } from './menu'

export type SummaryData = {
  dishes: Pick<Menu['dishes'][number], 'createdAt'>[]
  meals: Pick<Menu['meals'][number], 'date' | 'slot'>[]
}

type SummaryCounts = { dishes: number; meals: number; days: number }

export function summarizeYear(menu: SummaryData, year: number) {
  const totals: SummaryCounts = { dishes: 0, meals: 0, days: 0 }
  const months = Array.from({ length: 12 }, () => ({ ...totals }))
  const slotsByDay = new Map<string, Set<Slot>>()
  const mealsByDay = new Map<string, number>()

  for (const { createdAt } of menu.dishes) {
    if (createdAt === undefined) continue
    const date = new Date(createdAt * 1000)
    if (date.getFullYear() !== year) continue
    months[date.getMonth()].dishes++
    totals.dishes++
  }
  for (const { date, slot } of menu.meals) {
    if (!date.startsWith(`${year}-`)) continue
    const slots = slotsByDay.get(date) ?? new Set<Slot>()
    slots.add(slot)
    slotsByDay.set(date, slots)
  }
  for (const [date, slots] of slotsByDay) {
    const month = months[Number(date.slice(5, 7)) - 1]
    mealsByDay.set(date, slots.size)
    month.meals += slots.size
    month.days++
    totals.meals += slots.size
    totals.days++
  }
  return { totals, months, mealsByDay }
}
