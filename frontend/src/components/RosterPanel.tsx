import { useState } from 'react'
import { CircleAlert, Download, FileUp, Loader2, Search, ShieldCheck, Trash2, UsersRound } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Textarea } from '@/components/ui/textarea'
import { type Roster, downloadTemplate, parseFile, toText } from '@/lib/roster'

type Props = {
  text: string
  roster: Roster
  progress: number | null
  error: string
  onChange: (text: string) => void
  onQuery: () => void
  onStop: () => void
}

function skipped({ duplicates, invalid }: Pick<Roster, 'duplicates' | 'invalid'>) {
  return [duplicates && `已去重 ${duplicates} 条`, invalid && `忽略无效记录 ${invalid} 条`].filter(Boolean).join('，')
}

export function RosterPanel({text, roster, progress, error, onChange, onQuery, onStop}: Props) {
  const [loading, setLoading] = useState(false)
  const [notice, setNotice] = useState('')
  const [problem, setProblem] = useState('')
  const busy = progress !== null
  function edit(value: string) {
    setProblem('')
    setNotice('')
    onChange(value)
  }
  async function load(file: File) {
    setLoading(true)
    setProblem('')
    try {
      const imported = await parseFile(file)
      onChange(toText([...roster.students, ...imported.students]))
      setNotice([`已导入 ${imported.students.length} 人`, skipped(imported)].filter(Boolean).join('，'))
    } catch (e) {
      setProblem(e instanceof Error ? e.message : '无法读取文件')
    } finally { setLoading(false) }
  }

  return <section className="panel roster">
    <div className="heading">
      <h2><UsersRound/>学生名单 <span className="counter">{roster.students.length} 人</span></h2>
      <Button variant="ghost" size="sm" disabled={!text || busy || loading} onClick={() => edit('')}><Trash2/>清空</Button>
    </div>
    <div className="entry">
      <label htmlFor="ids">在线输入</label>
      <Textarea id="ids" value={text} onChange={e => edit(e.target.value)} disabled={busy || loading}
        spellCheck={false} placeholder={'每行一个学号，姓名选填\n例如\n2025000001  张三\n2025000002  李四'}/>
    </div>
    <div className="entry">
      <div className="flex items-center justify-between">
        <span>批量导入</span>
        <Button variant="link" size="sm" className="template" onClick={() => downloadTemplate().catch(() => setProblem('模板生成失败，请刷新后重试'))}><Download/>下载 XLSX 模板</Button>
      </div>
      <label className="dropzone">
        <input type="file" accept=".xlsx,.xls,.csv" aria-label="导入学生名单" disabled={busy || loading} onChange={e => {
          const file = e.currentTarget.files?.[0]
          e.currentTarget.value = ''
          if (file) void load(file)
        }}/>
        <FileUp size={25}/>
        <span>{loading ? '正在解析名单…' : <><b>点击上传</b> 或拖拽文件到此处</>}</span>
        <small>自动识别 CSV、XLSX、XLS · 最大 5 MB</small>
      </label>
    </div>
    <div className="roster-actions">
      {(problem || error) && <p role="alert"><CircleAlert size={15}/>{problem || error}</p>}
      {(notice || skipped(roster)) && <p role="status">{[notice, skipped(roster)].filter(Boolean).join('，')}</p>}
      {busy ? <Button className="w-full" size="lg" onClick={onStop}><Loader2 className="animate-spin"/>
        已查询 {progress}/{roster.students.length} · 停止</Button>
        : <Button className="w-full" size="lg" disabled={loading} onClick={onQuery}><Search/>查询空闲时间</Button>}
      <small><ShieldCheck size={14}/>文件在本地解析，仅提交学号</small>
    </div>
  </section>
}
