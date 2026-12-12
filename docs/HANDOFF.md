# Dakoku 项目交接与开发日志

## 2026-12-12 · 从空仓库到模拟打卡

用户希望在公司内部用 Sony RC-S300 读取 IC 卡，通过网页打卡。第一阶段先交付日文模拟版，再用实机验证。公司规模、卡种、现场操作系统、部署位置、夜班和加班规则均待确认。用户希望其他 AI 可从仓库了解进展，本文件为项目记录摘要。

### 已实现

- 初始远端无提交。当前采用 Next.js 16、TypeScript、普通 CSS、Lucide 图标和 Node 24 内置 SQLite，方便单机试用。最初讨论的 PostgreSQL、Prisma、Docker 尚未采用。
- app/page.tsx 管理日文终端、三张虚拟卡、提示音、时钟、记录和 scan(id)。app/Scenery.tsx 与 app/style.css 提供插画和响应式布局。app/model.ts 定义测试卡、动作和 JST 时间。
- app/api/route.ts 提供 GET /api，返回服务器毫秒时间 now 和日本当日倒序 records。POST /api 接受 JSON，例如 {"card":"DEMO-001","action":0}。出勤 0 → 可重复的休憩開始 2、休憩終了 3 → 退勤 1。允许跳过休息，允许退勤后再出勤。服务端事务按卡检查最后状态，跨日延续。非法输入返回 400，状态冲突返回 409。
- demo.sqlite 仅用于模拟，可通过 DAKOKU_DB 更换路径。日期按 JST，页面每 10 秒刷新。没有管理员权限控制、离线同步、真实员工注册或工时计算。请勿用于正式考勤。

### 环境和预览

- 在仓库根目录执行 npm ci、npm test、npm run build、npm start -- -H 0.0.0.0 -p 3000。开发时使用 npm run dev。检查首页标题 Dakoku 和 /api 返回内容。云机器恢复后服务可能需要重启。安装和启动说明曾写入云配置草稿，未确认发布。
- 当前环境只报告 SSH 22，尚无 HTTP 3000，工具不支持添加该端口。用户已尝试配置。下次先重新查询当前环境 portals，若有 HTTP 3000，检查监听和首页后返回平台提供的 URL。不要把云端 localhost 当作用户链接。
- npm run preview 生成可下载的 Dakoku.html，无需服务器，使用设备时间和浏览器 localStorage，记录与 SQLite 分离。生成文件不入库。scripts/preview.cjs 复用页面并按源码片段提取校验逻辑。修改路由或 fetch 调用时需复测，后续宜提取共享状态函数。

### 验证记录

- npm ci、生产构建、TypeScript 检查通过。tests/punch.mjs 两项测试通过，覆盖日本午夜、卡片隔离、错误顺序、重复刷卡与持久化。
- Chromium 检查 1360 和 390 像素宽度，模拟完整打卡，刷新后保留四条记录。单文件版在禁用网络的 Chromium 中通过拦截请求加载 HTML，验证四种动作、重复拒绝及刷新。云浏览器策略禁止直接打开 file URL，尚未在用户电脑实测双击打开。

### 后续候选工作

1. 实机确认 Windows 驱动、PC/SC 读卡器识别及卡种兼容性。拟使用 Python pyscard 和本地 WebSocket 对接 scan，限制来源、验证终端、防止持续贴卡重复触发。尚未连接硬件。不能仅凭 IDm 认定身份。
2. 上线前隔离模拟入口，增加员工绑定、终端认证、权限、审计和备份，避免公共终端展示全员记录。
3. 后续与用户确认管理员后台、修正流程、月报与 Excel/CSV、断网重试和跨日班次。均未实现。
