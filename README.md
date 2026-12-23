# CQUPT 课表查询与没课约

> **一个人查课表，一群人约时间。**
>
> 重庆邮电大学课表查询服务。个人课表可以直接导入手机日历，课前提醒自己定。开组会、排值班、约训练时，把教务在线导出的名单拖进「没课约」，一眼就能看出哪几节课空闲的人最多。

[没课约](#-没课约) · [快速开始](#-快速开始) · [配置说明](#-配置说明) · [接口文档](#-接口文档)

## ✨ 特性

- 📅 **查课表**　今天还有几节课、明天去哪间教室，课程总览里都能查。完整课表还会标出时间冲突，保留每门课的教师、地点和节次。
- 👥 **找共同空闲**　按大节看人数，按小节挑时间。连选几个时段，就能筛出全程没课的同学，一键复制名单。
- 🔔 **导入手机日历**　下载 `.ics` 文件，支持两次课前提醒。比如提前 30 分钟提醒出门，提前 10 分钟再提醒一次。
- 🗓️ **跟着校历走**　本学期课表合并调停课、考试和补考，按学校的调休安排调整上课日期。下学期课表公示后，也能提前查课和导出日历。
- 🔌 **接入自己的应用**　个人课表、近期课程和多人占用节次都有 JSON 接口。前端、API 和 Swagger UI 随同一个 Go 程序发布。

## 👥 没课约

社团每周训练两次，周一早上和周三下午各一场。用「没课约」筛一遍，就知道**哪些同学两个时段都没课**。

1. **导入名单。** 拖入学校导出的 XLSX、XLS 或 CSV，页面自动识别格式、去重并提示无效记录。也可以直接粘贴 Excel 表格，或者每行输入一个学号。
2. **选择活动周。** 在「空闲分布」里选活动当周的任意一天，点击「查询空闲时间」。每格的数字就是整个时段都没课的人数。
3. **选中两个时段。** 点选周一第 1–2 节和周三第 5–6 节，切到「空闲」分组，点击「复制名单」即可。

### 学校导出的表格可以直接用

```text
学号    姓名    性别    班级    专业号    专业名    学院    年级    学籍状态    选课状态    课程类别
```

只需填写**学号**，姓名和班级方便核对，其他列原样保留即可。自己整理名单时，可以在首页下载 XLSX 模板。手动输入时，每行一个学号，后面可以跟姓名。

```text
0000000001 张三
0000000002 李四
L000000003
```

- **学号格式**　10 位数字，或 `L` 加 9 位数字。小写 `l` 自动转为大写。Excel 学号列建议用文本格式，保留开头的 `0`。
- **文件限制**　单个文件最大 5 MB，仅读取第一张工作表，最多 2 万行、100 列。CSV 支持 UTF-8 和 GBK 编码。
- **名单隐私**　文件在浏览器中解析。前端分批提交学号和周一日期，原表、表中的姓名和班级都留在本地。服务端会缓存从教务在线获取的页面、学生姓名和抓取时间。

### 空闲人数怎么算

「空闲」表示所选时段内没有已知排课。课程、自修、补课、代课、考试和补考都算占用。考试还会按实际起止时间计算重叠节次。

筛查使用本学期课表，默认可查第 0 至 22 周。有更晚的课程或考试时，可查到最后一个有安排的教学周。**查询失败、日期超出范围的同学归入「未查到」，不计入空闲人数。**

## 🔧 环境要求

| 项目 | 要求 |
| --- | --- |
| 教务网络 | 服务端需能访问重邮教务在线。可在校园网内运行，或配置能访问教务在线的代理。 |
| 数据库 | 准备一个可连接的 PostgreSQL 数据库。首次启动需要建表权限，升级旧表还需改表权限。 |
| 容器部署 | Docker 和 Docker Compose。镜像构建已包含前后端编译步骤。 |
| 源码构建 | Go 1.26、Node.js 24 和 npm。编译完成后，运行服务无需 Node.js。 |

> 服务未内置账号鉴权。请限制在授权网络内使用，或在反向代理处控制访问。避免在访问日志中记录包含学号的完整路径。

## 🚀 快速开始

后端使用 **Go + Gin + GORM**，前端使用 **React + shadcn/ui**。没课约页面和 Swagger UI 通过 `go:embed` 嵌入程序，无需单独部署前端。以下命令均在项目根目录执行。

### 1. 准备配置

首次部署时，将 [`.env.example`](.env.example) 复制为 `.env`，把 `DATABASE_URL` 改为实际的 PostgreSQL 连接串。已有 `.env` 时直接编辑即可。

```sh
# Linux / macOS
cp .env.example .env
```

```powershell
# Windows PowerShell
Copy-Item .env.example .env
```

首次启动时，程序会创建 `student_curriculum_cache` 表，或将旧表的单学号主键升级为 `student_id + academic_year + semester` 联合主键。接入已有数据库前请先备份。

### 2. 选择一种启动方式

**使用 Docker Compose**

[`compose.yaml`](compose.yaml) 仅启动课表服务，使用已有 PostgreSQL。若数据库在宿主机上，连接串可写成 `postgresql://user:password@host.docker.internal:5432/cqupt_kebiao`。容器中的 `localhost` 指向容器自身，宿主机上的代理也需使用容器可访问的地址。

```sh
docker compose up -d --build
docker compose logs -f kebiao
```

**从源码运行**

Go 编译时会嵌入 `frontend/dist`，请先构建前端。

```sh
npm --prefix frontend ci
npm --prefix frontend run build
go run ./cmd/server
```

如需独立部署，在项目根目录执行 `go build -o kebiao ./cmd/server`，Windows 下使用 `go build -o kebiao.exe ./cmd/server`。把程序和三份配置放在同一目录，进入该目录后运行 `./kebiao` 或 `.\kebiao.exe`。

### 3. 检查服务

默认访问 [没课约首页](http://127.0.0.1:8080/)。打开 [调休配置接口](http://127.0.0.1:8080/api/curriculum/adjustments) 可以核对本次启动加载的校历，无需输入学号。

## 📝 配置说明

| 文件 | 用途 | 什么时候改 |
| --- | --- | --- |
| [`.env` 模板](.env.example) | 数据库、监听地址、代理、缓存和文档开关 | 首次部署或更换运行环境 |
| [`config.json`](config.json) | 下学期公示课表的开关和开学日期 | 教务在线公布下学期课表后 |
| [`adjustments.json`](adjustments.json) | 本学期节假日停课和补课日期 | 学校发布或更新调休通知时 |

**加载顺序**　程序先在当前工作目录查找 `config.json`，找不到时再到可执行文件所在目录查找。找到文件的目录也是读取 `.env` 和解析调休文件相对路径的基准。进程中已设置的环境变量优先于 `.env`。

**修改生效**　程序在启动时读取配置。直接运行时请重启程序。使用 Compose 时，修改 `.env` 后执行 `docker compose up -d`，仅修改挂载的 JSON 文件时执行 `docker compose restart kebiao`。

### 1. `.env` · 运行环境

直接运行时可以用系统环境变量代替 `.env`，通过 `LISTEN_ADDR` 设置监听地址和端口。使用 Docker Compose 时，必须提供 `DATABASE_URL`，宿主机端口由 `PORT` 控制。

```dotenv
DATABASE_URL=postgresql://postgres:postgres@localhost:5432/cqupt_kebiao
LISTEN_ADDR=:8080
# 仅用于 Docker Compose，设置宿主机映射端口
PORT=8080
DOCS_ENABLED=false
CACHE_MAX_AGE_SECONDS=5
# KEBIAO_REQUEST_PROXY=socks5://127.0.0.1:1080
# ADJUSTMENTS_PATH=adjustments.json
```

| 变量 | 默认值 | 含义 |
| --- | --- | --- |
| `DATABASE_URL` | 直接运行时使用上方示例值 | PostgreSQL 连接串，兼容 `postgresql+asyncpg://` 前缀。部署时请替换示例账号和密码。 |
| `LISTEN_ADDR` | `:8080` | 直接运行时监听所有网卡的 8080 端口。仅供本机使用可设为 `127.0.0.1:8080`。 |
| `PORT` | `8080` | 仅用于 Docker Compose。设为 `PORT=18081` 时，访问 `127.0.0.1:18081` 即可连接容器内的 8080 端口。直接运行 Go 服务时此变量无效。 |
| `DOCS_ENABLED` | `false` | 设为 `true` 同时开放 `/docs` 和 `/openapi.json`。关闭时两者均返回 `404`，业务接口照常可用。 |
| `CACHE_MAX_AGE_SECONDS` | `5` | 缓存有效期，单位为秒，接受非负整数。超过该时长后，下一次查询触发后台刷新。设为 `0` 仍保留缓存。 |
| `KEBIAO_REQUEST_PROXY` | 留空直连 | 服务访问教务在线时使用的代理，支持 `socks5://`、`socks5h://`、`http://` 和 `https://`。 |
| `ADJUSTMENTS_PATH` | `adjustments.json` | 指定调休文件的绝对路径或相对配置目录的路径。 |

仓库的 Compose 配置将两个 JSON 文件只读挂载到 `/app`，容器内固定监听 `:8080`。它不会将 `.env` 中的 `LISTEN_ADDR` 和 `ADJUSTMENTS_PATH` 传入容器。若要更换调休文件，可直接修改 `compose.yaml` 中对应挂载的宿主机路径。

### 2. `config.json` · 下学期公示课表

```json
{
  "next_curriculum": {
    "enabled": false,
    "week_1_monday": "2026-09-07"
  }
}
```

| 字段 | 含义 |
| --- | --- |
| `next_curriculum.enabled` | 是否开放下学期的 JSON 和 ICS 接口。仓库默认关闭，两个接口对有效学号均返回 `503`。 |
| `next_curriculum.week_1_monday` | 下学期第 1 教学周的周一，用于将公示页中的周次、星期换算为日期。开启后必须填写 `YYYY-MM-DD` 格式的周一，否则服务启动失败。 |

**只查本学期或使用没课约，保留默认配置即可。** 关闭下学期查询后，服务启动仍需读取有效的 `config.json`。开启前请按校历替换示例日期。学年和学期取自教务公示页，本学期的第一周周一由程序另行推算。

### 3. `adjustments.json` · 节假日停课与调休

按学校最新调休通知维护这份文件。每个节假日一组，日期使用 `YYYY-MM-DD` 格式。以仓库中的国庆节配置为例。

```json
{
  "2026  国庆节": {
    "days_suspend": [
      "2026-10-01", "2026-10-02", "2026-10-03", "2026-10-04",
      "2026-10-05", "2026-10-06", "2026-10-07"
    ],
    "days_mapping": {
      "2026-09-20": "2026-10-06",
      "2026-10-10": "2026-10-07"
    }
  }
}
```

- **`days_suspend`** 列出停课日期。示例中 10 月 1 日至 7 日原有的日程会被清空。
- **`days_mapping`** 按 **实际补课日 → 原上课日** 填写。上例表示 9 月 20 日上原定 10 月 6 日的课，10 月 10 日上原定 10 月 7 日的课。若只停课、不补课，填 `{}`。

**补课日原有的安排会被替换。** 程序复制的是停课前的日程，所以 10 月 6 日即使列在 `days_suspend` 里，9 月 20 日也能正常补课。若只写映射、不把原上课日列入停课列表，原上课日的安排也会保留。

这些规则会影响本学期课表、日历、课程总览和没课约。没有调休时，整个文件可写为 `{}`。文件缺失或解析失败时服务仍会启动，并在日志中提示，本学期课表将跳过这部分调整。

## 📖 接口文档

所有日期和节次按北京时间计算。下方学号均为虚构示例，调用时请将 `{student_id}` 替换为已获授权的学号。

在线文档默认关闭。将 `DOCS_ENABLED` 设为 `true`，按[配置说明](#-配置说明)应用更改后，即可访问 [Swagger UI](http://127.0.0.1:8080/docs) 和 [OpenAPI JSON](http://127.0.0.1:8080/openapi.json)。

### 1. 日历导出（iCalendar）

`GET /api/curriculum/{student_id}/curriculum.ics`

下载本学期日历。两个参数均可单独使用，不传参数时文件不包含提醒。

| 查询参数 | 类型 | 必填 | 含义 |
| --- | --- | --- | --- |
| `first` | 整数 | 否 | 第一次提醒提前的分钟数 |
| `second` | 整数 | 否 | 第二次提醒提前的分钟数。两者同时提供时须满足 `first > second` |

- 无提醒　`/api/curriculum/0000000001/curriculum.ics`
- 提前 30 分钟和 10 分钟提醒　`/api/curriculum/0000000001/curriculum.ics?first=30&second=10`

### 2. 本学期 JSON 课表

`GET /api/curriculum/{student_id}/curriculum.json`

返回学生信息、学年、学期、第一周周一（`week_1_monday`）和按日期及开始时间排序的日程（`instances`）。时间冲突时，`conflicts` 保留各项原始安排。

`updated_at` 记录上次成功抓取课表页面的时间，例如 `2026-09-06T11:30:00+08:00`。历史缓存缺少抓取时间时返回 `null`。

命中过期缓存时，服务先返回可用课表，再在后台刷新。刷新成功后，下次查询才会看到新的 `updated_at`。同一学号、同一类课表的并发查询共享一次抓取。

### 3. 下学期公示课表

- `GET /api/curriculum/{student_id}/curriculum-next.json`
- `GET /api/curriculum/{student_id}/curriculum-next.ics`

使用教务在线公示页和 `config.json` 中的第一周周一，处理公示页上的调停课与冲突，跳过本学期的考试、补考及调休规则。日历提醒参数与本学期相同。功能关闭时，合法学号的请求返回 HTTP `503`。

```json
{
  "enabled": false,
  "message": "下学期课表查询功能暂未开启"
}
```

### 4. 课程总览

`GET /api/curriculum/{student_id}/overview`

返回当前教学周 `nowWeek`、正在进行的课程 `currentCourses`、今天的课程 `todayCourses` 和明天的课程 `tomorrowCourses`。开学前一周记为第 0 周，周日查询时明天的课程取自下周一。

### 5. 节假日调休规则

`GET /api/curriculum/adjustments`

返回启动时加载的调休规则，格式与 `adjustments.json` 一致。文件不存在时返回 `404`，无法读取或解析时返回 `500`。

### 6. 批量查询一周占用节次

`POST /api/availability`　·　`Content-Type: application/json`

| 请求字段 | 类型 | 约束 |
| --- | --- | --- |
| `monday` | 字符串 | 必填，所选周的周一，格式为 `YYYY-MM-DD` |
| `student_ids` | 字符串数组 | 必填，每次 1 至 100 个学号，按去重前的数量校验 |

请求体上限为 16 KiB。下例重复提交第一个学号，响应按首次出现顺序保留两名学生。

```json
{
  "monday": "2026-12-21",
  "student_ids": ["0000000001", "0000000002", "0000000001"]
}
```

**响应示例**

```json
{
  "monday": "2026-12-21",
  "results": [
    { "student_id": "0000000001", "busy": [[1, 2], [], [], [], [], [], []] },
    { "student_id": "0000000002", "busy": [[3, 4], [], [], [], [], [], []] }
  ]
}
```

`busy` 按周一到周日排列，节次从 1 开始。示例中第一名同学周一第 1、2 节有课，第二名同学周一第 3、4 节有课，两人周一第 5、6 节均空闲。

**先检查每条结果的 `error`。** 即使 HTTP 状态为 `200`，也可能有学生查询失败。只有查询成功时，某天的 `[]` 才表示当天没有已知占用。请求体或日期无效返回 `400`，学号格式错误返回 `422`，查询中途取消时整批结果会被丢弃，接口返回 `408`。

## 致谢

感谢 [MeTerminator/cqupt-kebiao](https://github.com/MeTerminator/cqupt-kebiao)，本项目遵循原项目的 MIT 开源协议。
