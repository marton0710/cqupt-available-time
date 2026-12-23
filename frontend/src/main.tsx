import { useMemo, useRef, useState } from 'react'
import { createRoot } from 'react-dom/client'
import { Github } from 'lucide-react'
import { Header } from '@/components/Header'
import { WeekGrid } from '@/components/WeekGrid'
import { RosterPanel } from '@/components/RosterPanel'
import { Results } from '@/components/Results'
import { chinaToday, groupPeople, queryWeek, weekOf, type Person, type Slot, type WeekCache } from '@/lib/availability'
import { parseText } from '@/lib/roster'
import '@fontsource-variable/geist'
import './style.css'

function App() {
  const [monday, setMonday] = useState(() => weekOf(chinaToday()))
  const [text, setText] = useState('')
  const [single, setSingle] = useState(false)
  const [selected, setSelected] = useState<Slot[]>([])
  const [results, setResults] = useState<Person[]>([])
  const [error, setError] = useState('')
  const [progress, setProgress] = useState<number | null>(null)
  const request = useRef<AbortController | null>(null)
  const weekCache = useRef<WeekCache>(new Map())
  const roster = useMemo(() => parseText(text), [text])
  const groups = groupPeople(results, selected)
  const missing = groups.未查到.length

  function changeText(value: string) {
    request.current?.abort()
    weekCache.current.clear()
    setText(value)
    setSelected([])
    setResults([])
    setError('')
  }

  async function query(date: string, refresh = false) {
    if (!roster.students.length) {
      setError('请先输入有效学号或导入名单')
      document.querySelector<HTMLTextAreaElement>('#ids')?.focus()
      return
    }
    if (refresh) weekCache.current.delete(date)
    const controller = new AbortController()
    request.current = controller
    setError('')
    setProgress(0)
    setResults([])
    try {
      const result = await queryWeek(roster.students, date, controller.signal, setProgress, weekCache.current)
      if (!controller.signal.aborted) setResults(result)
    } catch (e) {
      if (!controller.signal.aborted) setError(e instanceof Error ? e.message : '查询失败，请重试')
    } finally {
      setProgress(null)
      request.current = null
    }
  }

  function changeWeek(date: string) {
    if (monday === date) return
    setSelected([])
    setMonday(date)
    if (results.length || weekCache.current.has(date)) void query(date)
  }

  return <>
    <Header/>
    <main className="wrap">
      <div className="intro">
        <h1>空闲时间筛查</h1>
        <p>添加学生名单，查看各时段空闲人数。</p>
      </div>
      <div className="workspace">
        <RosterPanel text={text} roster={roster} progress={progress} error={error} onChange={changeText}
          onStop={() => request.current?.abort()} onQuery={() => void query(monday, true)}/>
        <WeekGrid monday={monday} people={results} common={groups.空闲?.length} selected={selected} single={single} loading={progress !== null}
          onWeek={changeWeek} onSize={value => { setSingle(value); setSelected([]) }} onSelect={setSelected}/>
      </div>
      {missing > 0 && <p className="warning" role="alert">有 {missing} 人未查到课表，未计入空闲人数。可在下方查看原因。</p>}
      {results.length > 0 && <Results groups={groups} selected={selected} onSelect={setSelected}/>}
    </main>
    <footer className="site-footer">
      <span>Deployed by <a href="https://fireguo.com/" target="_blank" rel="noopener noreferrer">FireGuo</a></span>
      <span aria-hidden="true">·</span>
      <a href="https://github.com/marton0710/cqupt-available-time" target="_blank" rel="noopener noreferrer" title="GitHub 项目仓库">
        <Github size={16} aria-hidden="true"/>跳转仓库
      </a>
    </footer>
  </>
}

createRoot(document.getElementById('root')!).render(<App/>)
