import { useState } from 'react'
import { Check, Copy, UsersRound, X } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Tabs, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { type Person, type Slot, slotLabel, weekdays } from '@/lib/availability'
import { toText } from '@/lib/roster'

export function Results({groups, selected, onSelect}: {
  groups: Record<string, Person[]>; selected: Slot[]; onSelect: (slots: Slot[]) => void
}) {
  const [filter, setFilter] = useState('')
  const [copy, setCopy] = useState('')
  const labels = Object.keys(groups)
  const hasData = labels.some(key => key !== '未查到' && groups[key].length)
  const active = groups[filter] ? filter : hasData ? labels[0] : '未查到'
  const list = groups[active]

  async function copyList() {
    try {
      await navigator.clipboard.writeText(toText(list))
      setCopy('已复制')
    } catch {
      setCopy('无法复制，请手动选择')
    }
    setTimeout(() => setCopy(''), 2000)
  }

  return <section className="panel results" id="results" tabIndex={-1}>
    <div className="heading">
      <h2><UsersRound/>筛查结果</h2>
      <Button variant="outline" size="sm" disabled={!list.length} onClick={copyList}>
        {copy === '已复制' ? <Check/> : <Copy/>}{copy || '复制名单'}
      </Button>
    </div>
    {selected.length ? <div className="chips">
      {selected.map(s => <button key={s.day+'-'+s.first} onClick={() => onSelect(selected.filter(x => x !== s))}>
        {weekdays[s.day]} {slotLabel(s)} <X size={13}/></button>)}
      <span>需同时空闲</span>
    </div> : <p className="hint">选择上方时段，筛选共同空闲的学生。</p>}
    <Tabs value={active} onValueChange={setFilter}>
      <TabsList variant="line" aria-label="查询状态">{labels.map(label => <TabsTrigger value={label} key={label}>
        {label} {groups[label].length}
      </TabsTrigger>)}</TabsList>
    </Tabs>
    <div className="table-wrap">
      <table>
        <thead><tr><th>学号</th><th>姓名</th><th>班级</th><th>查询状态</th></tr></thead>
        <tbody>
          {list.map(person => <tr key={person.id}>
            <td>{person.id}</td><td>{person.name || '—'}</td><td>{person.className || '—'}</td>
            <td>{person.error || active}</td>
          </tr>)}
          {!list.length && <tr><td colSpan={4} className="text-center text-muted-foreground">暂无符合条件的学生</td></tr>}
        </tbody>
      </table>
    </div>
  </section>
}
