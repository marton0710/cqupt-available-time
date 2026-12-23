import { useEffect, useState } from 'react'
import { CalendarCheck2, Check, CircleHelp, Monitor, Moon, Sun } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle, DialogTrigger } from '@/components/ui/dialog'
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuTrigger } from '@/components/ui/dropdown-menu'

const themes = [
  { key: 'light', text: '浅色', Icon: Sun },
  { key: 'dark', text: '深色', Icon: Moon },
  { key: 'system', text: '跟随系统', Icon: Monitor },
]

function ThemeMenu() {
  const [mode, setMode] = useState(() => localStorage.getItem('theme') || 'system')
  useEffect(() => {
    const scheme = matchMedia('(prefers-color-scheme: dark)')
    const update = () => document.documentElement.classList.toggle('dark', mode === 'dark' || (mode === 'system' && scheme.matches))
    update()
    localStorage.setItem('theme', mode)
    scheme.addEventListener('change', update)
    return () => scheme.removeEventListener('change', update)
  }, [mode])

  return <DropdownMenu>
    <DropdownMenuTrigger asChild>
      <Button variant="outline" size="icon" aria-label="切换主题"><Sun className="dark:hidden"/><Moon className="hidden dark:block"/></Button>
    </DropdownMenuTrigger>
    <DropdownMenuContent align="end" className="min-w-32">
      {themes.map(({ key, text, Icon }) => <DropdownMenuItem key={key} onSelect={() => setMode(key)}>
        <Icon/>{text}{mode === key && <Check className="ml-auto"/>}
      </DropdownMenuItem>)}
    </DropdownMenuContent>
  </DropdownMenu>
}

export function Header() {
  return <header className="topbar">
    <div className="wrap flex items-center justify-between">
      <div className="flex items-center gap-3">
        <span className="logo"><CalendarCheck2 size={21}/></span>
        <strong className="text-[18px]">没课约</strong>
        <span className="university">重庆邮电大学</span>
      </div>
      <div className="flex items-center gap-2">
        <Dialog>
          <DialogTrigger asChild><Button variant="ghost"><CircleHelp/>使用说明</Button></DialogTrigger>
          <DialogContent>
            <DialogHeader><DialogTitle>使用说明</DialogTitle>
              <DialogDescription>按重邮校历查询本学期的空闲时间。</DialogDescription>
            </DialogHeader>
            <div className="help">
              <h3>1. 准备名单</h3>
              <p>输入 10 位学号或 L 加 9 位数字，可在学号后附上姓名。也能直接粘贴或导入学校导出的名单。仅读取首张表，学号必填，相同学号会合并。</p>
              <h3>2. 选择日期并查询</h3>
              <p>切换到目标周，点击「查询空闲时间」。课程、自修、考试和补考都算占用，调停课及节假日按调整后的安排计算。无法获取课表的学生单列为「未查到」。</p>
              <p>同一份名单切回查过的周时，5 分钟内只重试未查到的学号。再次点击「查询空闲时间」可重新查询整份名单。修改名单或刷新页面会清空缓存。</p>
              <h3>3. 找到共同空闲的人</h3>
              <p>默认只推荐周一至周五尚未开始、空闲人数最多的三个时段，时间以北京时间为准。关闭「排除周末」可把周六、周日也算上。周末和已开始的时段仍可在课表中选择。</p>
              <p>点击推荐或课表格子选择时段，多选时只列出这些时段都空闲的人。再次点击即可取消选择。</p>
              <p className="mt-4">请仅查询经授权的名单。服务使用教务在线课表缓存，结果仅表示没有已知排课。</p>
            </div>
          </DialogContent>
        </Dialog>
        <ThemeMenu/>
      </div>
    </div>
  </header>
}
