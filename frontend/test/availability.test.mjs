import test from 'node:test'
import assert from 'node:assert/strict'
import { offset, weekOf, status, isFree, queryWeek } from '../src/lib/availability.ts'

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
  const response = await queryWeek(roster, '2026-12-21', new AbortController().signal, n => progress.push(n))
  assert.deepEqual(progress, [12, 14])
  assert.equal(response.filter(p => p.error).length, 2)
  assert.equal(response[1].className, '测试班')
})
