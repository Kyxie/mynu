import assert from 'node:assert/strict'
import { test } from 'node:test'
import type { Menu } from '../src/lib/menu.ts'
import { summarizeYear } from '../src/lib/summary.ts'

test('counts menu activity by local month and groups dishes in the same meal slot', () => {
  const menu: Pick<Menu, 'dishes' | 'meals'> = {
    dishes: [
      { id: 'a', name: 'Soup', createdAt: new Date(2026, 0, 1, 0, 1).getTime() / 1000 },
      { id: 'b', name: 'Salad', createdAt: new Date(2026, 11, 31, 23, 59).getTime() / 1000 },
      { id: 'c', name: 'Bread' },
      { id: 'd', name: 'Cake', createdAt: new Date(2027, 0, 1, 0, 1).getTime() / 1000 },
    ],
    meals: [
      { date: '2026-01-01', slot: 'lunch', dish: 'a' },
      { date: '2026-01-01', slot: 'lunch', dish: 'b' },
      { date: '2026-01-01', slot: 'dinner', dish: 'a' },
      { date: '2026-12-31', slot: 'dinner', dish: 'c' },
      { date: '2027-01-01', slot: 'lunch', dish: 'd' },
    ],
  }

  const { totals, months, mealsByDay } = summarizeYear(menu, 2026)
  assert.deepEqual(totals, { dishes: 2, meals: 3, days: 2 })
  assert.deepEqual(months[0], { dishes: 1, meals: 2, days: 1 })
  assert.deepEqual(months[1], { dishes: 0, meals: 0, days: 0 })
  assert.deepEqual(months[11], { dishes: 1, meals: 1, days: 1 })
  assert.deepEqual(
    mealsByDay,
    new Map([
      ['2026-01-01', 2],
      ['2026-12-31', 1],
    ]),
  )
})
