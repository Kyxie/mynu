import { test } from 'node:test'
import assert from 'node:assert/strict'
import { calendarDate, dateKey, monthGrid, moveMonth } from '../src/lib/dates.ts'
import { mealEaten, type Meal } from '../src/lib/menu.ts'

test('a planned meal becomes eaten on its local date or when marked early', () => {
  const meal: Meal = { date: '2027-01-01', slot: 'dinner', dish: 'soup' }
  assert.equal(mealEaten(meal, '2026-12-31'), false)
  assert.equal(mealEaten(meal, '2027-01-01'), true)
  assert.equal(mealEaten(meal, '2027-01-02'), true)
  assert.equal(mealEaten({ ...meal, eaten: true }, '2026-12-31'), true)
})

test('December 2026 includes Mondays first and the next January', () => {
  const days = monthGrid(new Date(2026, 11, 27), 1).map(dateKey)
  assert.equal(days[0], '2026-11-30')
  assert.equal(days[27], '2026-12-27')
  assert.equal(days[41], '2027-01-10')
})
test('the same month starts each week on Sunday by default', () => {
  const days = monthGrid(new Date(2026, 11, 27)).map(dateKey)
  assert.equal(days[0], '2026-11-29')
  assert.equal(days[28], '2026-12-27')
  assert.equal(days[41], '2027-01-09')
})
test('month movement clamps leap days and crosses years', () => {
  assert.equal(dateKey(moveMonth(new Date(2024, 0, 31), 1)), '2024-02-29')
  assert.equal(dateKey(moveMonth(new Date(2025, 0, 1), -1)), '2024-12-01')
})
test('date keys follow the local day, including near midnight', () => {
  assert.equal(dateKey(new Date(2026, 2, 8, 23, 59)), '2026-03-08')
  assert.equal(dateKey(new Date(2026, 2, 8, 0, 1)), '2026-03-08')
})
test('calendar headings always include the year and use short English months', () => {
  const day = new Date(2026, 8, 3)
  assert.equal(calendarDate(day, 'en'), 'Sep 03, 2026')
  assert.equal(calendarDate(day, 'zh-CN'), '2026年09月03日')
})
