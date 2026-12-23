import type { Student } from './roster.ts'

export type Person = Student & { busy: number[][]; error?: string }
export type Slot = { day: number; first: number; last: number }

export const weekdays = ['周一', '周二', '周三', '周四', '周五', '周六', '周日']
export const times = [
  ['08:00', '08:45'], ['08:55', '09:40'], ['10:15', '11:00'], ['11:10', '11:55'],
  ['14:00', '14:45'], ['14:55', '15:40'], ['16:15', '17:00'], ['17:10', '17:55'],
  ['19:00', '19:45'], ['19:55', '20:40'], ['20:50', '21:35'], ['21:45', '22:30'],
]

export function chinaToday() {
  return new Intl.DateTimeFormat('sv-SE', { timeZone: 'Asia/Shanghai' }).format(new Date())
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

export async function queryWeek(students: Student[], monday: string, signal: AbortSignal, progress: (n: number) => void) {
  const people: Person[] = []
  const size = 12
  for (let i = 0; i < students.length; i += size) {
    const batch = students.slice(i, i + size)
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
      if (i === 0) throw new Error('暂时无法连接课表服务，请稍后重试')
    }
    for (const student of batch) {
      const r = rows.get(student.id)
      const valid = r && r.busy?.length === 7 && r.busy.every(Array.isArray)
      people.push({ ...student, busy: valid ? r.busy : [], error: r?.error || (valid ? undefined : '请求失败') })
    }
    progress(people.length)
  }
  return people
}
