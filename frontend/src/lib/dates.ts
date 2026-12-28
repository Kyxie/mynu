export function dateKey(day: Date) {
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${day.getFullYear()}-${pad(day.getMonth() + 1)}-${pad(day.getDate())}`
}

export function monthGrid(day: Date) {
  const year = day.getFullYear(),
    month = day.getMonth()
  const offset = (new Date(year, month, 1).getDay() + 6) % 7
  return Array.from({ length: 42 }, (_, i) => new Date(year, month, i + 1 - offset))
}

export function moveMonth(day: Date, by: number) {
  const month = day.getMonth() + by,
    year = day.getFullYear()
  return new Date(year, month, Math.min(day.getDate(), new Date(year, month + 1, 0).getDate()))
}
