import { useEffect, useMemo, useState } from 'react'
import { ArrowDown, CalendarDays, Check, ChevronLeft, ChevronRight, Clock3, MousePointerClick } from 'lucide-react'
import { Switch } from 'radix-ui'
import { Button } from '@/components/ui/button'
import { Tabs, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { type Slot, type Person, offset, scheduleClock, slotLabel, times, weekAvailability, weekdays, weekOf } from '@/lib/availability'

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
  const [clock, setClock] = useState(() => scheduleClock())
  const [excludeWeekends, setExcludeWeekends] = useState(true)
  useEffect(() => {
    const refresh = () => setClock(scheduleClock())
    const timer = window.setTimeout(refresh, clock.nextChange - Date.now())
    document.addEventListener('visibilitychange', refresh)
    return () => {
      window.clearTimeout(timer)
      document.removeEventListener('visibilitychange', refresh)
    }
  }, [clock.nextChange])
  const { today } = clock
  const { dates, rows, best, weekdayBest, validCount } = useMemo(
    () => weekAvailability(people, single, monday, clock), [people, single, monday, clock],
  )
  const recommendations = excludeWeekends ? weekdayBest : best
  const selectedSlot = (slot: Slot) => selected.find(s => s.day === slot.day && s.first === slot.first)
  function toggle(slot: Slot) {
    const checked = selectedSlot(slot)
    onSelect(checked ? selected.filter(s => s !== checked) : [...selected, slot])
  }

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
    {best.length > 0 && <section className="recommendations" aria-labelledby="recommend-title">
      <div className="recommend-heading">
        <h3 id="recommend-title"><Clock3 size={16}/>推荐时段</h3>
        <Switch.Root className="weekend-filter" checked={excludeWeekends} onCheckedChange={setExcludeWeekends}
          title="只推荐周一至周五的时段">
          <span><Switch.Thumb/></span>排除周末
        </Switch.Root>
        <span aria-live="polite">{selected.length
          ? <>{common} 人同时空闲<a className="view-list" href="#results">查看名单<ArrowDown size={13}/></a></>
          : <>已查到 {validCount} 人{people.length > validCount && ` · ${people.length - validCount} 人未查到`}</>}
        </span>
      </div>
      {recommendations.length === 0 && <p role="status" className="text-xs text-muted-foreground">周一至周五暂无可推荐时段，关闭「排除周末」可查看周末推荐。</p>}
      <div className="recommend-list">
        {recommendations.map(({slot, count}) => {
          const label = `${weekdays[slot.day]} · ${slotLabel(slot)}`
          const time = `${times[slot.first-1][0]}–${times[slot.last-1][1]}`
          const checked = !!selectedSlot(slot)
          return <button key={slot.day+'-'+slot.first} className="recommendation"
            aria-label={`${label} ${time}，${count} 人空闲`} aria-pressed={checked} onClick={() => toggle(slot)}>
            <b>{label}</b>
            <span className="recommend-time">{time}</span>
            <span className="recommend-count"><strong>{count}</strong> 人空闲</span>
            <span className="capacity" aria-hidden="true"><i style={{width: `${count / validCount * 100}%`}}/></span>
            {checked && <Check size={13}/>}
          </button>
        })}
      </div>
    </section>}
    <div className="grid-wrap">
      <div className="week-row days">
        <span>节次</span>
        {dates.map((date, i) => <span key={date} className={date === today ? 'today' : ''}>
          <b>{weekdays[i]}</b><small>{short(date)}</small>
        </span>)}
      </div>
      {rows.map(row => {
        const { first, last } = row[0].slot
        return <div className="week-row" key={first}>
          <div className="period">
            <b>{slotLabel(row[0].slot)}</b>
            <small>{times[first-1][0]}<span>–{times[last-1][1]}</span></small>
          </div>
          {row.map(({slot, count, started}) => {
            const day = weekdays[slot.day]
            const checked = !!selectedSlot(slot)
            const level = validCount ? Math.ceil(count / validCount * 4) : 0
            const text = validCount ? `${count} 人空闲` : '暂无数据'
            const label = `${day} ${slotLabel(slot)} · ${text}${started ? ' · 已开始' : ''}`
            return <button key={day} className="cell" aria-pressed={checked} data-level={started ? 'started' : level}
              title={label} aria-label={label}
              onClick={() => toggle(slot)}>
              {validCount ? count : <span>–</span>}
              {checked && <Check size={12} strokeWidth={3}/>}
            </button>
          })}
        </div>
      })}
    </div>
    <div className="week-footer">
      <span><MousePointerClick size={15}/>{selected.length ?
        (validCount ? `${common} 人同时空闲` : `已选 ${selected.length} 个时段`) : '点击时段查看名单，可多选'}
        {selected.length > 0 && <button className="reset" onClick={() => onSelect([])}>取消选择</button>}
      </span>
      <span className="legend">
        {rows[0][0].started && <span className="mr-2"><i data-level="started"/>已开始</span>}
        空闲少{[0,1,2,3,4].map(n => <i key={n} data-level={n}/>)}多
      </span>
    </div>
  </section>
}
