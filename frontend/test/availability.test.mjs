import test from 'node:test'
import assert from 'node:assert/strict'
import { offset, weekOf, status, isFree, queryWeek, scheduleClock, weekAvailability } from '../src/lib/availability.ts'

const monday = '2026-12-21'
const beforeWeek = scheduleClock(Date.parse('2026-12-20T12:00:00Z'))

test('周日起算与跨年日期', () => {
  assert.equal(weekOf('2027-01-03'), '2026-12-28')
  assert.equal(offset('2026-12-28', 7), '2027-01-04')
})

test('按大节及多选时段取交集，失败不会计入空闲', () => {
  const person = { busy: [[2], [], [], [], [], [], []] }
  const first = { day: 0, first: 1, last: 1 }
  const pair = { day: 0, first: 1, last: 2 }
  assert.equal(isFree(person, first), true)
  assert.equal(status(person, [first, pair]), '有课')
  assert.equal(status(person, [first, { ...pair, day: 1 }]), '空闲')
  assert.equal(status({ error: '无数据' }, [first]), '未查到')
})

test('推荐复用网格人数，优先空闲人数多的时段，并列时按星期和节次取前三', () => {
  const all = Array.from({ length: 12 }, (_, i) => i + 1)
  const people = [
    { busy: [[2, ...all.slice(6)], all.slice(2), all.slice(2), all, all, all, all] },
    { busy: [[3, 5, ...all.slice(6)], all.slice(2), all, all, all, all, all] },
    { busy: [], error: '未查到' },
  ]
  const { validCount, rows, best } = weekAvailability(people, false, monday, beforeWeek)
  assert.equal(validCount, 2)
  assert.equal(rows.length, 6)
  assert.deepEqual(rows[0].map(cell => cell.count), [1, 2, 1, 0, 0, 0, 0])
  assert.deepEqual(best, [rows[0][1], rows[0][0], rows[1][0]])
  assert.equal(best[0], rows[0][1])
  assert.deepEqual(best[0].slot, { day: 1, first: 1, last: 2 })

  const single = weekAvailability(people, true, monday, beforeWeek)
  assert.equal(single.rows.length, 12)
  assert.deepEqual(single.best[0], { slot: { day: 0, first: 1, last: 1 }, count: 2, started: false })
})

test('无查询结果、全部失败或无人空闲时不推荐，少于三个时段时不补位', () => {
  for (const people of [[], [{ error: '查询失败' }]]) {
    const week = weekAvailability(people, false, monday, beforeWeek)
    assert.equal(week.validCount, 0)
    assert.deepEqual(week.best, [])
  }
  const all = Array.from({ length: 12 }, (_, i) => i + 1)
  const people = [{ busy: [all, all, all, all, all, all, all.slice(0, 11)] }]
  assert.deepEqual(weekAvailability(people, false, monday, beforeWeek).best, [])
  assert.deepEqual(weekAvailability(people, true, monday, beforeWeek).best, [{ slot: { day: 6, first: 12, last: 12 }, count: 1, started: false }])
})

test('排除周末后从完整排名补足工作日，保留周末格子和手动选择', () => {
  const all = Array.from({ length: 12 }, (_, i) => i + 1)
  const people = [
    { busy: [all, all, all, all, [], [], []] },
    { busy: [all, all, all, all, all, [], []] },
  ]
  for (const single of [false, true]) {
    const { best, weekdayBest, rows } = weekAvailability(people, single, monday, beforeWeek)
    assert.ok(best.every(cell => cell.slot.day === 5))
    assert.deepEqual(weekdayBest, rows.slice(0, 3).map(row => row[4]))
    assert.equal(rows[0][6].count, 2)
    assert.equal(status(people[0], [rows[0][6].slot]), '空闲')
  }
  const saturday = scheduleClock(Date.parse('2026-12-26T09:00:00+08:00'))
  const week = weekAvailability(people, false, monday, saturday)
  assert.equal(week.best.length, 3)
  assert.deepEqual(week.weekdayBest, [])
})

test('按北京时间在开课时刻移除推荐，已开始的时段保留人数和名单', () => {
  const people = [{ busy: [[], [], [], [], [], [], []] }]
  const at = (time, single = false) => weekAvailability(people, single, monday, scheduleClock(Date.parse('2026-12-23T' + time + 'Z')))
  const before = at('05:59:59')
  assert.equal(before.best[0], before.rows[2][2])
  const current = at('06:00:00')
  assert.equal(current.best[0], current.rows[3][2])
  const past = current.rows[2][2]
  assert.equal(past.started, true)
  assert.equal(past.count, 1)
  assert.equal(status(people[0], [past.slot]), '空闲')
  assert.ok(current.best.every(cell => !cell.started && cell.slot.day >= 2))
  assert.equal(at('06:20:00', true).best[0].slot.first, 6)
  assert.equal(at('06:55:00', true).best[0].slot.first, 7)
})

test('历史周整周置灰，跨年后的未来周正常推荐，午夜更新日期', () => {
  const people = [{ busy: [[], [], [], [], [], [], []] }]
  const clock = scheduleClock(Date.parse('2027-01-03T15:59:59Z'))
  assert.equal(clock.today, '2027-01-03')
  assert.equal(clock.nextChange, Date.parse('2027-01-03T16:00:00Z'))
  for (const date of ['2026-12-21', '2026-12-28']) {
    const week = weekAvailability(people, false, date, clock)
    assert.deepEqual(week.best, [])
    assert.ok(week.rows.flat().every(cell => cell.started && cell.count === 1))
  }
  const next = weekAvailability(people, false, '2027-01-04', clock)
  assert.ok(next.rows.flat().every(cell => !cell.started))
  assert.equal(next.best.length, 3)
  const midnight = scheduleClock(clock.nextChange)
  assert.equal(midnight.today, '2027-01-04')
  assert.equal(midnight.startedPeriods, 0)
  assert.equal(midnight.nextChange, Date.parse('2027-01-04T00:00:00Z'))
})

test('分批仅发送学号和日期，缺失的返回值无法被当成有效空表', async t => {
  const roster = Array.from({ length: 14 }, (_, i) => ({ id: String(i).padStart(10, '0'), name: '测试', className: '测试班' }))
  const progress = []
  t.mock.method(globalThis, 'fetch', async (_, request) => {
    const body = JSON.parse(request.body)
    assert.deepEqual(Object.keys(body).sort(), ['monday', 'student_ids'])
    assert.equal(request.body.includes('测试'), false)
    const results = body.student_ids.slice(1).map(student_id => ({student_id, busy: [[],[],[],[],[],[],[]]}))
    return Response.json({ results })
  })
  const response = await queryWeek(roster, '2026-12-21', new AbortController().signal, n => progress.push(n), new Map())
  assert.deepEqual(progress, [12, 14])
  assert.equal(response.filter(p => p.error).length, 2)
  assert.equal(response[1].className, '测试班')
})

test('切周复用五分钟内的结果，命中不续期，各周独立过期', async t => {
  let now = 0
  t.mock.method(Date, 'now', () => now)
  const cache = new Map()
  const calls = []
  const roster = [{ id: '0000000001', name: '甲' }]
  t.mock.method(globalThis, 'fetch', async (_, req) => {
    calls.push(JSON.parse(req.body).monday)
    return Response.json({ results: [{ student_id: roster[0].id, busy: [[calls.length], [], [], [], [], [], []] }] })
  })
  const load = date => queryWeek(roster, date, new AbortController().signal, () => {}, cache)
  const next = offset(monday, 7)
  await load(monday)
  now = 1000
  await load(next)
  now = 299999
  assert.deepEqual((await load(monday))[0].busy[0], [1])
  now = 300000
  assert.deepEqual((await load(monday))[0].busy[0], [3])
  assert.deepEqual((await load(next))[0].busy[0], [2])
  assert.deepEqual(calls, [monday, next, monday])
})

test('只重试未查到的学号，合并结果时保留名单顺序', async t => {
  const cache = new Map()
  const calls = []
  const roster = [{ id: '0000000001' }, { id: '0000000002' }]
  t.mock.method(globalThis, 'fetch', async (_, req) => {
    const ids = JSON.parse(req.body).student_ids
    calls.push(ids)
    const results = ids.map(student_id => calls.length === 1 && student_id === roster[0].id
      ? { student_id, error: '未查到' }
      : { student_id, busy: [[], [], [], [], [], [], []] })
    return Response.json({ results })
  })
  const load = () => queryWeek(roster, monday, new AbortController().signal, () => {}, cache)
  assert.equal((await load())[0].error, '未查到')
  const retry = await load()
  assert.deepEqual(retry.map(p => p.id), roster.map(p => p.id))
  assert.ok(retry.every(p => !p.error))
  assert.deepEqual(await load(), retry)
  assert.deepEqual(calls, [['0000000001', '0000000002'], ['0000000001']])
})

test('停止查询时不写入缓存', async t => {
  const cache = new Map()
  const controller = new AbortController()
  const id = '0000000001'
  t.mock.method(globalThis, 'fetch', async () =>
    Response.json({ results: [{ student_id: id, busy: [[], [], [], [], [], [], []] }] }))
  await assert.rejects(queryWeek([{ id }], monday, controller.signal, () => controller.abort(), cache), { name: 'AbortError' })
  assert.equal(cache.size, 0)
})
