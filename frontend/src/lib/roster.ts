export type Student = { id: string; name: string; className: string }
export type Roster = { students: Student[]; invalid: number; duplicates: number }

const header = ['学号', '姓名', '性别', '班级', '专业号', '专业名', '学院', '年级', '学籍状态', '选课状态', '课程类别']
const studentID = /^[L\d]\d{9}$/i

function readRows(rows: string[][]): Roster {
  const students = new Map<string, Student>()
  let invalid = 0
  let duplicates = 0

  function add(value: string, name = '', className = '') {
    const id = value.replace(/^'/, '').replace(/^="(.+)"$/, '$1').toUpperCase()
    if (!studentID.test(id)) {
      invalid++
      return
    }
    const previous = students.get(id)
    if (previous) {
      duplicates++
      previous.name ||= name
      previous.className ||= className
    } else {
      students.set(id, { id, name, className })
    }
  }

  const start = rows.findIndex(row => row.some(cell => cell.replace(/\s/g, '') === '学号'))
  const columns = rows[start]?.map(cell => cell.replace(/\s/g, ''))
  const id = columns?.indexOf('学号') ?? 0
  const name = columns?.indexOf('姓名') ?? 1
  const group = columns?.indexOf('班级')
  for (const row of rows.slice(start + 1)) {
    if (!row.some(Boolean)) continue
    if (!columns && row.slice(1).some(cell => studentID.test(cell))) {
      for (const cell of row) if (cell) add(cell)
    } else {
      // 无表头时兼容精简的「学号 姓名 班级」和学校导出的原始列顺序。
      add(row[id] ?? '', row[name], row[group ?? (row.length >= 4 ? 3 : 2)])
    }
  }
  return { students: [...students.values()], invalid, duplicates }
}

export function parseText(text: string): Roster {
  const rows = text.split(/\r\n?|\n/).map(line => {
    // 保留表格中的空单元格，防止缺失姓名时后续列左移。
    if (line.includes('\t')) return line.split('\t').map(cell => cell.trim())
    const parts = line.trim().split(/[\s,，、;；]+/)
    if (!/[,，、;；]/.test(line) || parts.every(cell => studentID.test(cell))) return parts
    // CSV 粘贴时，带引号的姓名中也可能包含逗号。
    const cells = (',' + line).matchAll(/[,，、;；]\s*(?:"((?:""|[^"])*)"|([^,，、;；]*))/g)
    return Array.from(cells, ([, quoted, plain]) => (quoted ?? plain).trim().replace(/""/g, '"'))
  })
  return readRows(rows)
}

export function toText(students: Student[]): string {
  return students.map(({ id, name, className }) =>
    [id, name, className].map(cell => cell.replace(/[\t\r\n]+/g, ' ')).join('\t').trimEnd()
  ).join('\n')
}

function decodeText(bytes: Uint8Array) {
  try {
    return new TextDecoder('utf-8', { fatal: true }).decode(bytes)
  } catch {
    return new TextDecoder('gb18030').decode(bytes)
  }
}

export async function parseFile(file: File): Promise<Roster> {
  if (!/\.(xlsx?|csv)$/i.test(file.name)) throw new Error('请选择 XLSX、XLS 或 CSV 文件')
  if (file.size > 5 * 1024 * 1024) throw new Error('文件超过 5 MB，请拆分后导入')
  if (!file.size) throw new Error('文件为空，请检查名单')

  const { read, utils } = await import('@e965/xlsx')
  const bytes = new Uint8Array(await file.arrayBuffer())
  // 按文件内容区分 ZIP 工作簿、OLE / BIFF 工作簿和文本，包括 HTML 格式的 XLS。
  const binary = (bytes[0] === 0x50 && bytes[1] === 0x4b) ||
    (bytes[0] === 0xd0 && bytes[1] === 0xcf) || (bytes[0] === 9 && [0, 2, 4, 8].includes(bytes[1]))
  let book
  try {
    book = read(binary ? bytes : decodeText(bytes), {
      type: binary ? 'array' : 'string', sheets: 0, sheetRows: 20001,
      raw: true, cellFormula: false, cellHTML: false,
    })
  } catch {
    throw new Error('无法读取名单，请检查文件格式或移除工作簿密码')
  }
  const sheet = book.Sheets[book.SheetNames[0]]
  if (!sheet?.['!ref']) throw new Error('第一张工作表为空，请检查名单')
  const range = utils.decode_range(sheet['!fullref'] ?? sheet['!ref'])
  if (range.e.r >= 20000 || range.e.c >= 100) throw new Error('工作表超过 2 万行或 100 列，请精简后导入')

  // Excel 可能用科学计数法显示学号，也可能用数字格式补齐前导零。
  for (const cell of Object.values(sheet)) {
    if (cell?.t === 'n' && studentID.test(String(cell.v))) cell.w = String(cell.v)
  }
  const rows = utils.sheet_to_json<string[]>(sheet, { header: 1, raw: false, blankrows: false, defval: '' })
  const roster = readRows(rows.map(row => row.map(cell => cell.trim())))
  if (!roster.students.length) throw new Error('未找到有效学号，请检查第一张表中的“学号”列和 10 位学号格式')
  return roster
}

export async function downloadTemplate() {
  const { utils, writeFile } = await import('@e965/xlsx')
  const sheet = utils.aoa_to_sheet([header])
  sheet['!cols'] = [16,14,8,14,12,28,28,10,14,14,14].map(wch => ({ wch }))
  // 为常用的录入行预设文本格式，保留学号前导零。
  for (let row = 2; row <= 501; row++) sheet['A' + row] = { t: 's', v: '', z: '@' }
  sheet['!ref'] = 'A1:K501'
  const book = utils.book_new()
  utils.book_append_sheet(book, sheet, '学生名单')
  writeFile(book, '学生名单模板.xlsx', { compression: true })
}
