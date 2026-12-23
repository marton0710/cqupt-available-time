import { CalendarDays, Check, ChevronLeft, ChevronRight, MousePointerClick } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Tabs, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { type Slot, type Person, chinaToday, isFree, offset, slotLabel, times, weekdays, weekOf } from '@/lib/availability'

type Props = {
  monday: string
  people: Person[]
  common?: number
  single: boolean
  selected: Slot[]
  loading: boolean
  onWeek: (date: string) => void
  onSize: (single: boolean) => void
  onSelect: (slots: Slot[]) => void
}

const short = (date: string) => date.slice(5).replace('-', '/')

export function WeekGrid({monday, people, common, single, selected, loading, onWeek, onSize, onSelect}: Props) {
  const today = chinaToday()
  const valid = people.filter(p => !p.error)
  const step = single ? 1 : 2
  const dates = weekdays.map((_, i) => offset(monday, i))
  return <section className="panel week">
    <div className="heading">
      <h2><CalendarDays/>空闲分布</h2>
      <Tabs value={single ? '1' : '2'} onValueChange={v => onSize(v === '1')}>
        <TabsList aria-label="节次显示">
          <TabsTrigger value="2">按大节</TabsTrigger><TabsTrigger value="1">按小节</TabsTrigger>
        </TabsList>
      </Tabs>
    </div>
    <div className="week-toolbar">
      <label className="range">
        {monday.slice(0,4)} 年 {short(monday)} – {short(dates[6])}
        <input aria-label="选择周内日期" type="date" value={monday} disabled={loading}
          onClick={e => e.currentTarget.showPicker?.()} onChange={e => e.target.value && onWeek(weekOf(e.target.value))}/>
      </label>
      <div className="flex gap-1">
        <Button size="icon-sm" variant="outline" disabled={loading} aria-label="上一周" onClick={() => onWeek(offset(monday,-7))}><ChevronLeft/></Button>
        <Button size="sm" variant="outline" disabled={loading} onClick={() => onWeek(weekOf(today))}>本周</Button>
        <Button size="icon-sm" variant="outline" disabled={loading} aria-label="下一周" onClick={() => onWeek(offset(monday,7))}><ChevronRight/></Button>
      </div>
    </div>
    <div className="grid-wrap">
      <div className="week-row days">
        <span>节次</span>
        {dates.map((date, i) => <span key={date} className={date === today ? 'today' : ''}>
          <b>{weekdays[i]}</b><small>{short(date)}</small>
        </span>)}
      </div>
      {Array.from({length: 12 / step}, (_, row) => {
        const first = row * step + 1
        const last = first + step - 1
        return <div className="week-row" key={first}>
          <div className="period">
            <b>{slotLabel({day: 0, first, last})}</b>
            <small>{times[first-1][0]}<span>–{times[last-1][1]}</span></small>
          </div>
          {weekdays.map((day, index) => {
            const slot = { day: index, first, last }
            const checked = selected.find(s => s.first === first && s.day === index)
            const count = valid.filter(p => isFree(p, slot)).length
            const level = valid.length ? Math.ceil(count / valid.length * 4) : 0
            const text = valid.length ? `${count} 人空闲` : '暂无数据'
            return <button key={day} className="cell" aria-pressed={!!checked} data-level={level}
              title={`${day} ${slotLabel(slot)} · ${text}`} aria-label={`${day} ${slotLabel(slot)} ${text}`}
              onClick={() => onSelect(checked ? selected.filter(s => s !== checked) : [...selected,slot])}>
              {valid.length ? count : <span>–</span>}
              {checked && <Check size={12} strokeWidth={3}/>}
            </button>
          })}
        </div>
      })}
    </div>
    <div className="week-footer">
      <span><MousePointerClick size={15}/>{selected.length ?
        (valid.length ? `${common} 人同时空闲` : `已选 ${selected.length} 个时段`) : '点击时段查看名单，可多选'}
        {selected.length > 0 && <button className="reset" onClick={() => onSelect([])}>取消选择</button>}
      </span>
      <span className="legend">空闲少{[0,1,2,3,4].map(n => <i key={n} data-level={n}/>)}多</span>
    </div>
  </section>
}
