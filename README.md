# TimeFlow

TimeFlow 是一款仅供个人本地使用的轻量级跨平台 PC 桌面应用，用于个人计划管理、时间记录、重要日期追踪和分类时长统计。

项目采用 Wails + Go + Svelte + SQLite。数据完全保存在本机，不需要注册、登录、网络连接、云端同步或第三方服务。本项目不使用 MySQL。

## 当前功能

- 今日工作台：查看今日计划、逾期计划、重要日期和当日时长。
- 计划管理：新增、完成、删除计划，支持分类、优先级、截止时间和提醒时间字段。
- 分类计时：按学习、工作、生活等分类开始计时，结束后自动保存时间记录。
- 手动补录：补录已有时间段，纳入统计。
- 重要日期：记录一次性或每年重复的日期，并显示剩余天数。
- 分类统计：查看今日、本周、本月总时长、近 7 天趋势和本月分类占比。
- 本地存储：默认使用 SQLite 单文件数据库。

## 技术栈

- 桌面壳：Wails v2
- 后端：Go
- 数据库：SQLite，驱动为 `modernc.org/sqlite`
- 前端：Svelte + TypeScript + Vite
- 系统 WebView：Windows 使用 WebView2

## 本机开发环境

已验证的本机环境：

- Windows 10/11 家庭中文版，amd64
- Wails `v2.12.0`
- Go `1.26.2`
- Node.js `22.17.0`
- npm `11.4.2`
- WebView2 `149.0.4022.69`
- Git `2.47.0.windows.2`

当前机器上 `wails.exe` 位于：

```powershell
D:\Golang\gopath\bin\wails.exe
```

建议将下面目录加入用户 PATH，之后即可直接使用 `wails`：

```text
D:\Golang\gopath\bin
```

## 数据位置

默认数据库路径：

```text
Windows: %APPDATA%\TimeFlow\timeflow.db
```

可以通过环境变量覆盖数据目录：

```powershell
$env:TIMEFLOW_DATA_DIR="D:\TimeFlowData"
```

SQLite 会启用：

- `WAL` 日志模式
- 外键约束
- 5 秒 busy timeout

## 开发命令

安装前端依赖：

```powershell
cd D:\code\TimeFlow\frontend
npm.cmd install
```

返回项目根目录：

```powershell
cd D:\code\TimeFlow
```

生成 Wails 绑定：

```powershell
D:\Golang\gopath\bin\wails.exe generate module
```

启动桌面开发模式：

```powershell
D:\Golang\gopath\bin\wails.exe dev
```

构建 Windows 可执行文件：

```powershell
D:\Golang\gopath\bin\wails.exe build
```

构建产物位置：

```text
D:\code\TimeFlow\build\bin\TimeFlow.exe
```

前端单独检查：

```powershell
cd D:\code\TimeFlow\frontend
npm.cmd run check
npm.cmd run build
```

Go 检查：

```powershell
cd D:\code\TimeFlow
go test ./...
```

## 项目结构

```text
.
├─ app.go                 Wails 绑定方法
├─ main.go                Wails 应用入口
├─ store.go               SQLite 模型、迁移、查询和统计逻辑
├─ wails.json             Wails 配置
├─ frontend/
│  ├─ src/App.svelte      主界面
│  ├─ src/TaskList.svelte 计划列表组件
│  ├─ src/style.css       全局样式
│  └─ wailsjs/            Wails 自动生成绑定
└─ build/                 图标、平台配置和构建输出
```

## GitHub 上传命令

第一次提交：

```powershell
cd D:\code\TimeFlow
git add .
git commit -m "Initial TimeFlow desktop app"
git branch -M main
```

在 GitHub 创建一个空仓库，例如：

```text
https://github.com/<your-username>/TimeFlow
```

使用 HTTPS remote：

```powershell
git remote add origin https://github.com/<your-username>/TimeFlow.git
git push -u origin main
```

或使用 SSH remote：

```powershell
git remote add origin git@github.com:<your-username>/TimeFlow.git
git push -u origin main
```

如果之后已经存在 remote，先查看：

```powershell
git remote -v
```

需要替换 remote 时：

```powershell
git remote set-url origin https://github.com/<your-username>/TimeFlow.git
```

## 后续开发建议

- 增加应用内提醒调度和系统通知。
- 增加系统托盘、关闭到托盘和开机自启。
- 增加数据库自动备份、JSON 导入导出和 CSV 导出。
- 增加任务搜索、日历视图和重复计划。
- 增加跨平台打包验证：macOS 和 Linux 需要在对应系统上分别构建测试。

## 验证记录

当前已通过：

```powershell
npm.cmd run check
npm.cmd run build
go test ./...
D:\Golang\gopath\bin\wails.exe build
```

说明：`npm audit --omit=dev` 结果为 0 个运行时漏洞。Wails 模板自带的旧版 Svelte/Vite 开发依赖仍有 dev audit 提示，非强制修复无法完全清除；强制修复会升级到新一代 Svelte/Vite，属于破坏性升级，当前版本暂不执行。
