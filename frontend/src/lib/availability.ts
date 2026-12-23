import type { Student } from './roster.ts'

export type Person = Student & { busy: number[][]; error?: string }
export type Slot = { day: number; first: number; last: number }

export const weekdays = ['周一', '周二', '周三', '周四', '周五', '周六', '周日']
export const times = [
  ['08:00', '08:45'], ['08:55', '09:40'], ['10:15', '11:00'], ['11:10', '11:55'],
  ['14:00', '14:45'], ['14:55', '15:40'], ['16:15', '17:00'], ['17:10', '17:55'],
  ['19:00', '19:45'], ['19:55', '20:40'], ['20:50', '21:35'], ['21:45', '22:30'],
]

const chinaDate = new Intl.DateTimeFormat('sv-SE', { timeZone: 'Asia/Shanghai' })

export function chinaToday(now = Date.now()) {
  return chinaDate.format(now)
}

// 北京时间的上课铃和午夜才会改变时段状态。
export function scheduleClock(now = Date.now()) {
  const today = chinaToday(now)
  for (const [index, [start]] of times.entries()) {
    const nextChange = Date.parse(`${today}T${start}:00+08:00`)
    if (nextChange > now) return { today, startedPeriods: index, nextChange }
  }
  return { today, startedPeriods: times.length, nextChange: Date.parse(`${offset(today, 1)}T00:00:00+08:00`) }
}

export function offset(date: string, days: number) {
  const d = new Date(date)
  d.setUTCDate(d.getUTCDate() + days)
  return d.toISOString().slice(0, 10)
}

export function weekOf(date: string) {
  return offset(date, -(new Date(date).getUTCDay() + 6) % 7)
}

export function slotLabel(slot: Slot) {
  return (slot.first === slot.last ? slot.first : `${slot.first}–${slot.last}`) + ' 节'
}

export function isFree(person: Person, slot: Slot) {
  return !person.error && !person.busy[slot.day].some(p => p >= slot.first && p <= slot.last)
}

export function weekAvailability(people: Person[], single: boolean, monday: string, clock: ReturnType<typeof scheduleClock>) {
  const valid = people.filter(person => !person.error)
  const dates = weekdays.map((_, i) => offset(monday, i))
  const step = single ? 1 : 2
  const rows = Array.from({ length: times.length / step }, (_, row) => {
    const first = row * step + 1
    return dates.map((date, day) => {
      const slot = { day, first, last: first + step - 1 }
      const started = date < clock.today || (date === clock.today && first <= clock.startedPeriods)
      let count = 0
      for (const person of valid) if (isFree(person, slot)) count++
      return { slot, count, started }
    })
  })
  const ranked = rows.flat().filter(cell => !cell.started && cell.count > 0)
    .sort((a, b) => b.count - a.count || a.slot.day - b.slot.day || a.slot.first - b.slot.first)
  const best = ranked.slice(0, 3)
  const weekdayBest = ranked.filter(cell => cell.slot.day < 5).slice(0, 3)
  return { validCount: valid.length, dates, rows, best, weekdayBest }
}

export function status(person: Person, selected: Slot[]) {
  if (person.error) return '未查到'
  if (!selected.length) return '已查询'
  return selected.every(slot => isFree(person, slot)) ? '空闲' : '有课'
}

export function groupPeople(people: Person[], selected: Slot[]) {
  const groups: Record<string, Person[]> = selected.length
    ? { 空闲: [], 有课: [], 未查到: [] }
    : { 已查询: [], 未查到: [] }
  for (const person of people) groups[status(person, selected)].push(person)
  return groups
}

type Row = { student_id: string; busy: number[][]; error?: string }

const weekTTL = 5 * 60 * 1000
export type WeekCache = Map<string, { expiresAt: number; busy: Map<string, number[][]> }>

export async function queryWeek(students: Student[], monday: string, signal: AbortSignal, progress: (n: number) => void, cache: WeekCache) {
  signal.throwIfAborted()
  const now = Date.now()
  for (const [date, entry] of cache) {
    if (entry.expiresAt <= now) cache.delete(date)
  }
  const cached = cache.get(monday)
  const pending = cached ? students.filter(s => !cached.busy.has(s.id)) : students
  const busy = new Map(cached?.busy)
  const errors = new Map<string, string>()
  const size = 12
  for (let i = 0; i < pending.length; i += size) {
    const batch = pending.slice(i, i + size)
    let rows = new Map<string, Row>()
    try {
      const response = await fetch('/api/availability', {
        method: 'POST', headers: { 'Content-Type': 'application/json' }, signal,
        body: JSON.stringify({ monday, student_ids: batch.map(s => s.id) }),
      })
      if (!response.ok) throw new Error()
      const body: { results: Row[] } = await response.json()
      rows = new Map(body.results.map(r => [r.student_id, r]))
    } catch {
      if (signal.aborted) throw signal.reason
      if (i === 0 && !cached) throw new Error('暂时无法连接课表服务，请稍后重试')
    }
    for (const student of batch) {
      const r = rows.get(student.id)
      if (!r?.error && r?.busy?.length === 7 && r.busy.every(Array.isArray)) {
        busy.set(student.id, r.busy)
      } else {
        errors.set(student.id, r?.error || '请求失败')
      }
    }
    progress(students.length - pending.length + i + batch.length)
  }
  // 整轮完成后才写入成功项，重试失败学号不延长原缓存的有效期。
  signal.throwIfAborted()
  if (busy.size > (cached?.busy.size ?? 0)) {
    cache.set(monday, { busy, expiresAt: cached?.expiresAt ?? Date.now() + weekTTL })
  }
  return students.map(s => ({ ...s, busy: busy.get(s.id) ?? [], error: errors.get(s.id) }))
}
