import assert from 'node:assert/strict'
import test from 'node:test'
import { utils, write } from '@e965/xlsx'
import { parseFile, parseText, toText } from '../src/lib/roster.ts'

const header = ['学号', '姓名', '性别', '班级', '专业号', '专业名', '学院', '年级', '学籍状态', '选课状态', '课程类别']
const first = { id: '0000000001', name: '测试甲', className: 'A01' }
const second = { id: 'L000000002', name: '测试乙', className: 'B02' }

test('多个学号、可选姓名、合并重复项和错误计数', () => {
  const text = '0000000001 l000000002\n0000000001 测试甲 A01\nL000000002，测试乙，B02\n123\n\n'
  assert.deepEqual(parseText(text), { students: [first, second], invalid: 1, duplicates: 2 })
  assert.deepEqual(parseText('0000000001、L000000002 0000000001').students.map(s => s.id), [first.id, second.id])
  assert.deepEqual(parseText(' \n'), { students: [], invalid: 0, duplicates: 0 })
})

test('粘贴学校表格，空姓名不影响其他列', () => {
  const rows = [header, [first.id, '', '男', 'A01', '01', '测试专业'], ['', '缺失学号'], ['l000000002', '测试乙', '', 'B02']]
  for (const delimiter of ['\t', ',']) {
    const text = rows.map(row => row.join(delimiter)).join('\r\n')
    const roster = parseText(text)
    assert.deepEqual(roster, { students: [{ ...first, name: '' }, second], invalid: 1, duplicates: 0 })
    assert.deepEqual(parseText(toText(roster.students)).students, roster.students)
  }
})

test('CSV 识别 UTF-8 BOM、标题、列顺序、引号和失效数据', async () => {
  const csv = '\uFEFF学生名单\r\n班级,学号,姓名\r\nA01,"0000000001","Foo, Bar"\r\nB02,="l000000002",测试乙\r\nB02,L000000002,测试乙\r\nA02,123,测试丙\r\n'
  const roster = await parseFile(new File([csv], 'list.CSV'))
  assert.deepEqual(roster, { students: [{ ...first, name: 'Foo, Bar' }, second], duplicates: 1, invalid: 1 })
  assert.deepEqual(parseText(csv), roster)
})

test('GBK 编码 CSV 与 HTML 伪 XLS', async () => {
  const gbk = Buffer.from('d1a7bac52cd0d5c3fb0a303030303030303030312cb2e2cad4', 'hex')
  const { students } = await parseFile(new File([gbk], '中文.csv'))
  assert.deepEqual(students, [{ id: first.id, name: '测试', className: '' }])
  const html = '<html><table><tr><th>姓 名</th><th>班级</th><th>学 号</th></tr><tr><td>测试甲</td><td>A01</td><td>0000000001</td></tr></table></html>'
  assert.deepEqual((await parseFile(new File([html], '名单.xls'))).students, [first])
})

test('教务系统的 11 列名单，换行表头和标题行不会造成列错位', async () => {
  const columns = ['学号','姓名','性\n别','班级','专业\n号','专业名','学院','年级','学籍状\n态','选课状\n态','课程类\n别']
  const row = [first.id,first.name,'女',first.className,'0101','专业甲','学院甲','2026','在籍','已选','必修']
  const sheet = utils.aoa_to_sheet([['选课学生名单'],columns,row])
  const book = utils.book_new()
  utils.book_append_sheet(book, sheet, '名单')
  for (const bookType of ['xls','xlsx','csv']) {
    const data = write(book, { type: 'array', bookType })
    assert.deepEqual((await parseFile(new File([data], '名单.' + bookType))).students, [first])
  }
})

for (const bookType of ['xls', 'xlsx']) {
  test(bookType + ' 读取二进制表格中的前导零、科学计数法、重复和缺失学号', async () => {
    const sheet = utils.aoa_to_sheet([
      ['选课名单'], header, [1, '测试甲', '', 'A01'], [second.id, '测试乙', '', 'B02'],
      [1234567890, '测试丙'], ['l000000002'], [null, '缺失学号'],
    ])
    sheet.A3.z = '0000000000'
    sheet.A5.z = '0.00E+00'
    const book = utils.book_new()
    utils.book_append_sheet(book, sheet, '学生')
    const data = write(book, { type: 'array', bookType })
    assert.deepEqual(await parseFile(new File([data], '名单.' + bookType)), {
      students: [first, second, { id: '1234567890', name: '测试丙', className: '' }],
      duplicates: 1,
      invalid: 1,
    })
  })
}

test('空文件、错误格式、缺少有效学号和超大文件提供可读提示', async () => {
  await assert.rejects(parseFile(new File([], '空.csv')), /文件为空/)
  await assert.rejects(parseFile(new File(['abc'], '名单.pdf')), /请选择/)
  await assert.rejects(parseFile(new File(['学号,姓名\n无,测试'], '名单.csv')), /未找到有效学号/)
  await assert.rejects(parseFile(new File([new Uint8Array(5 * 1024 * 1024 + 1)], '大表.xls')), /5 MB/)
})
