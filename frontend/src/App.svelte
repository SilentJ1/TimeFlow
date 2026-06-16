<script lang="ts">
  import { onMount } from 'svelte'
  import TaskList from './TaskList.svelte'
  import {
    Bootstrap,
    CreateCategory,
    CreateImportantDate,
    CreateTask,
    CreateTimeEntry,
    DeleteImportantDate,
    DeleteTask,
    DeleteTimeEntry,
    StartTimer,
    StopTimer,
    ToggleTask
  } from '../wailsjs/go/main/App'

  type Category = {
    id: number
    name: string
    color: string
    createdAt: string
  }

  type Task = {
    id: number
    title: string
    notes: string
    categoryId: number
    categoryName: string
    categoryColor: string
    priority: number
    status: string
    dueAt: string
    reminderAt: string
    createdAt: string
    updatedAt: string
    completedAt: string
  }

  type ImportantDate = {
    id: number
    title: string
    date: string
    notes: string
    repeatYearly: boolean
    categoryId: number
    categoryName: string
    categoryColor: string
    daysUntil: number
    createdAt: string
  }

  type TimerState = {
    categoryId: number
    categoryName: string
    categoryColor: string
    title: string
    notes: string
    startAt: string
    accumulatedSeconds: number
    elapsedSeconds: number
    running: boolean
  }

  type TimeEntry = {
    id: number
    categoryId: number
    categoryName: string
    categoryColor: string
    title: string
    notes: string
    startAt: string
    endAt: string
    durationSeconds: number
    createdAt: string
  }

  type Stats = {
    todaySeconds: number
    weekSeconds: number
    monthSeconds: number
    openTasks: number
    dueToday: number
    overdue: number
    upcoming: number
    byCategory: Array<{
      categoryId: number
      categoryName: string
      categoryColor: string
      seconds: number
    }>
    recentDays: Array<{ date: string; seconds: number }>
  }

  type BootstrapData = {
    categories: Category[]
    tasks: Task[]
    importantDates: ImportantDate[]
    timeEntries: TimeEntry[]
    timer?: TimerState | null
    stats?: Stats
    dataPath: string
  }

  const emptyStats: Stats = {
    todaySeconds: 0,
    weekSeconds: 0,
    monthSeconds: 0,
    openTasks: 0,
    dueToday: 0,
    overdue: 0,
    upcoming: 0,
    byCategory: [],
    recentDays: []
  }

  const mockData: BootstrapData = {
    categories: [
      { id: 1, name: '学习', color: '#2563eb', createdAt: new Date().toISOString() },
      { id: 2, name: '工作', color: '#0f766e', createdAt: new Date().toISOString() },
      { id: 3, name: '生活', color: '#d97706', createdAt: new Date().toISOString() }
    ],
    tasks: [
      {
        id: 1,
        title: '整理第一版计划清单',
        notes: '拆成可执行的小任务',
        categoryId: 1,
        categoryName: '学习',
        categoryColor: '#2563eb',
        priority: 2,
        status: 'todo',
        dueAt: new Date().toISOString(),
        reminderAt: '',
        createdAt: new Date().toISOString(),
        updatedAt: new Date().toISOString(),
        completedAt: ''
      }
    ],
    importantDates: [
      {
        id: 1,
        title: '项目复盘',
        date: new Date().toISOString().slice(0, 10),
        notes: '',
        repeatYearly: false,
        categoryId: 2,
        categoryName: '工作',
        categoryColor: '#0f766e',
        daysUntil: 0,
        createdAt: new Date().toISOString()
      }
    ],
    timeEntries: [],
    timer: null,
    stats: {
      ...emptyStats,
      todaySeconds: 3600,
      weekSeconds: 14400,
      monthSeconds: 28800,
      openTasks: 1,
      dueToday: 1,
      byCategory: [
        { categoryId: 1, categoryName: '学习', categoryColor: '#2563eb', seconds: 18000 },
        { categoryId: 2, categoryName: '工作', categoryColor: '#0f766e', seconds: 10800 }
      ],
      recentDays: [
        { date: '2026-06-10', seconds: 2400 },
        { date: '2026-06-11', seconds: 4800 },
        { date: '2026-06-12', seconds: 1800 },
        { date: '2026-06-13', seconds: 7200 },
        { date: '2026-06-14', seconds: 3600 },
        { date: '2026-06-15', seconds: 5400 },
        { date: '2026-06-16', seconds: 3600 }
      ]
    },
    dataPath: '%APPDATA%\\TimeFlow\\timeflow.db'
  }

  const views = [
    { id: 'today', label: '今日' },
    { id: 'tasks', label: '计划' },
    { id: 'timer', label: '计时' },
    { id: 'dates', label: '日期' },
    { id: 'stats', label: '统计' },
    { id: 'settings', label: '设置' }
  ]

  let activeView = 'today'
  let categories: Category[] = []
  let tasks: Task[] = []
  let importantDates: ImportantDate[] = []
  let timeEntries: TimeEntry[] = []
  let timer: TimerState | null = null
  let stats: Stats = emptyStats
  let dataPath = ''
  let loading = true
  let errorMessage = ''
  let tick = 0

  let taskForm = {
    title: '',
    notes: '',
    categoryId: 0,
    priority: 1,
    dueAt: '',
    reminderAt: ''
  }

  let categoryForm = {
    name: '',
    color: '#2563eb'
  }

  let dateForm = {
    title: '',
    date: '',
    notes: '',
    repeatYearly: false,
    categoryId: 0
  }

  let timerForm = {
    categoryId: 0,
    title: '',
    notes: ''
  }

  let manualForm = {
    categoryId: 0,
    title: '',
    notes: '',
    startAt: '',
    endAt: ''
  }

  $: openTasks = tasks.filter((task) => task.status === 'todo')
  $: doneTasks = tasks.filter((task) => task.status === 'done')
  $: todayTasks = openTasks.filter((task) => isToday(task.dueAt))
  $: overdueTasks = openTasks.filter((task) => isOverdue(task.dueAt))
  $: upcomingDates = importantDates.slice(0, 5)
  $: timerElapsed = timer ? timer.elapsedSeconds + tick : 0
  $: maxDaySeconds = Math.max(1, ...stats.recentDays.map((day) => day.seconds))
  $: monthSeconds = Math.max(1, stats.monthSeconds)

  onMount(() => {
    loadData()
    const interval = window.setInterval(() => {
      if (timer?.running) {
        tick += 1
      }
    }, 1000)
    return () => window.clearInterval(interval)
  })

  function hasWails(): boolean {
    return Boolean((window as any).go?.main?.App)
  }

  async function call<T>(action: () => Promise<T>, fallback: T): Promise<T> {
    if (!hasWails()) {
      return JSON.parse(JSON.stringify(fallback)) as T
    }
    return action()
  }

  async function loadData() {
    loading = true
    errorMessage = ''
    try {
      const data = await call<BootstrapData>(() => Bootstrap(), mockData)
      applyData(data)
    } catch (error) {
      errorMessage = formatError(error)
    } finally {
      loading = false
    }
  }

  function applyData(data: BootstrapData) {
    categories = data.categories ?? []
    tasks = data.tasks ?? []
    importantDates = data.importantDates ?? []
    timeEntries = data.timeEntries ?? []
    timer = data.timer
    stats = data.stats ?? emptyStats
    dataPath = data.dataPath
    ensureDefaultSelections()
    tick = 0
  }

  function ensureDefaultSelections() {
    const firstCategory = categories[0]?.id ?? 0
    if (!taskForm.categoryId) taskForm.categoryId = firstCategory
    if (!dateForm.categoryId) dateForm.categoryId = firstCategory
    if (!timerForm.categoryId) timerForm.categoryId = firstCategory
    if (!manualForm.categoryId) manualForm.categoryId = firstCategory
  }

  async function submitTask() {
    if (!taskForm.title.trim()) return
    errorMessage = ''
    try {
      if (hasWails()) {
        await CreateTask({ ...taskForm, categoryId: Number(taskForm.categoryId), priority: Number(taskForm.priority) })
        await loadData()
      } else {
        const category = categories.find((item) => item.id === Number(taskForm.categoryId))
        tasks = [
          {
            id: Date.now(),
            title: taskForm.title,
            notes: taskForm.notes,
            categoryId: category?.id ?? 0,
            categoryName: category?.name ?? '',
            categoryColor: category?.color ?? '#64748b',
            priority: Number(taskForm.priority),
            status: 'todo',
            dueAt: taskForm.dueAt ? new Date(taskForm.dueAt).toISOString() : '',
            reminderAt: taskForm.reminderAt ? new Date(taskForm.reminderAt).toISOString() : '',
            createdAt: new Date().toISOString(),
            updatedAt: new Date().toISOString(),
            completedAt: ''
          },
          ...tasks
        ]
      }
      taskForm = { ...taskForm, title: '', notes: '', dueAt: '', reminderAt: '' }
    } catch (error) {
      errorMessage = formatError(error)
    }
  }

  async function toggleTask(task: Task) {
    errorMessage = ''
    try {
      if (hasWails()) {
        await ToggleTask(task.id, task.status !== 'done')
        await loadData()
      } else {
        tasks = tasks.map((item) =>
          item.id === task.id
            ? { ...item, status: item.status === 'done' ? 'todo' : 'done', completedAt: new Date().toISOString() }
            : item
        )
      }
    } catch (error) {
      errorMessage = formatError(error)
    }
  }

  async function removeTask(id: number) {
    errorMessage = ''
    try {
      if (hasWails()) {
        await DeleteTask(id)
        await loadData()
      } else {
        tasks = tasks.filter((task) => task.id !== id)
      }
    } catch (error) {
      errorMessage = formatError(error)
    }
  }

  async function submitCategory() {
    if (!categoryForm.name.trim()) return
    errorMessage = ''
    try {
      if (hasWails()) {
        await CreateCategory(categoryForm)
        await loadData()
      } else {
        categories = [...categories, { id: Date.now(), ...categoryForm, createdAt: new Date().toISOString() }]
      }
      categoryForm = { name: '', color: '#2563eb' }
    } catch (error) {
      errorMessage = formatError(error)
    }
  }

  async function submitImportantDate() {
    if (!dateForm.title.trim() || !dateForm.date) return
    errorMessage = ''
    try {
      if (hasWails()) {
        await CreateImportantDate({ ...dateForm, categoryId: Number(dateForm.categoryId) })
        await loadData()
      } else {
        const category = categories.find((item) => item.id === Number(dateForm.categoryId))
        importantDates = [
          ...importantDates,
          {
            id: Date.now(),
            ...dateForm,
            categoryId: category?.id ?? 0,
            categoryName: category?.name ?? '',
            categoryColor: category?.color ?? '#64748b',
            daysUntil: localDaysUntil(dateForm.date, dateForm.repeatYearly),
            createdAt: new Date().toISOString()
          }
        ].sort((a, b) => a.daysUntil - b.daysUntil)
      }
      dateForm = { ...dateForm, title: '', date: '', notes: '', repeatYearly: false }
    } catch (error) {
      errorMessage = formatError(error)
    }
  }

  async function removeImportantDate(id: number) {
    errorMessage = ''
    try {
      if (hasWails()) {
        await DeleteImportantDate(id)
        await loadData()
      } else {
        importantDates = importantDates.filter((item) => item.id !== id)
      }
    } catch (error) {
      errorMessage = formatError(error)
    }
  }

  async function startTimer() {
    if (!timerForm.categoryId) return
    errorMessage = ''
    try {
      if (hasWails()) {
        await StartTimer({ ...timerForm, categoryId: Number(timerForm.categoryId) })
        await loadData()
      } else {
        const category = categories.find((item) => item.id === Number(timerForm.categoryId))
        timer = {
          categoryId: category?.id ?? 0,
          categoryName: category?.name ?? '',
          categoryColor: category?.color ?? '#64748b',
          title: timerForm.title || category?.name || '计时',
          notes: timerForm.notes,
          startAt: new Date().toISOString(),
          accumulatedSeconds: 0,
          elapsedSeconds: 0,
          running: true
        }
      }
      timerForm = { ...timerForm, title: '', notes: '' }
      tick = 0
    } catch (error) {
      errorMessage = formatError(error)
    }
  }

  async function stopTimer() {
    errorMessage = ''
    try {
      if (hasWails()) {
        await StopTimer()
        await loadData()
      } else if (timer) {
        const now = new Date().toISOString()
        timeEntries = [
          {
            id: Date.now(),
            categoryId: timer.categoryId,
            categoryName: timer.categoryName,
            categoryColor: timer.categoryColor,
            title: timer.title,
            notes: timer.notes,
            startAt: timer.startAt,
            endAt: now,
            durationSeconds: timerElapsed,
            createdAt: now
          },
          ...timeEntries
        ]
        timer = null
      }
      tick = 0
    } catch (error) {
      errorMessage = formatError(error)
    }
  }

  async function submitManualEntry() {
    if (!manualForm.categoryId || !manualForm.startAt || !manualForm.endAt) return
    errorMessage = ''
    try {
      if (hasWails()) {
        await CreateTimeEntry({ ...manualForm, categoryId: Number(manualForm.categoryId) })
        await loadData()
      } else {
        const category = categories.find((item) => item.id === Number(manualForm.categoryId))
        const start = new Date(manualForm.startAt)
        const end = new Date(manualForm.endAt)
        timeEntries = [
          {
            id: Date.now(),
            categoryId: category?.id ?? 0,
            categoryName: category?.name ?? '',
            categoryColor: category?.color ?? '#64748b',
            title: manualForm.title || category?.name || '补录',
            notes: manualForm.notes,
            startAt: start.toISOString(),
            endAt: end.toISOString(),
            durationSeconds: Math.max(1, Math.floor((end.getTime() - start.getTime()) / 1000)),
            createdAt: new Date().toISOString()
          },
          ...timeEntries
        ]
      }
      manualForm = { ...manualForm, title: '', notes: '', startAt: '', endAt: '' }
    } catch (error) {
      errorMessage = formatError(error)
    }
  }

  async function removeTimeEntry(id: number) {
    errorMessage = ''
    try {
      if (hasWails()) {
        await DeleteTimeEntry(id)
        await loadData()
      } else {
        timeEntries = timeEntries.filter((entry) => entry.id !== id)
      }
    } catch (error) {
      errorMessage = formatError(error)
    }
  }

  function isToday(value: string): boolean {
    if (!value) return false
    return new Date(value).toDateString() === new Date().toDateString()
  }

  function isOverdue(value: string): boolean {
    if (!value) return false
    const due = new Date(value)
    const today = new Date()
    today.setHours(0, 0, 0, 0)
    return due < today
  }

  function localDaysUntil(value: string, repeatYearly: boolean): number {
    const today = new Date()
    today.setHours(0, 0, 0, 0)
    const source = new Date(`${value}T00:00:00`)
    let target = new Date(source)
    if (repeatYearly) {
      target = new Date(today.getFullYear(), source.getMonth(), source.getDate())
      if (target < today) target = new Date(today.getFullYear() + 1, source.getMonth(), source.getDate())
    }
    return Math.floor((target.getTime() - today.getTime()) / 86400000)
  }

  function formatDateTime(value: string): string {
    if (!value) return '未设置'
    return new Intl.DateTimeFormat('zh-CN', {
      month: '2-digit',
      day: '2-digit',
      hour: '2-digit',
      minute: '2-digit'
    }).format(new Date(value))
  }

  function formatDate(value: string): string {
    if (!value) return '未设置'
    return new Intl.DateTimeFormat('zh-CN', { month: '2-digit', day: '2-digit' }).format(new Date(`${value}T00:00:00`))
  }

  function formatDuration(seconds: number): string {
    const safeSeconds = Math.max(0, Math.floor(seconds || 0))
    const hours = Math.floor(safeSeconds / 3600)
    const minutes = Math.floor((safeSeconds % 3600) / 60)
    const secs = safeSeconds % 60
    if (hours > 0) return `${hours}h ${minutes}m`
    if (minutes > 0) return `${minutes}m ${secs}s`
    return `${secs}s`
  }

  function dayLabel(value: string): string {
    return value.slice(5).replace('-', '/')
  }

  function formatError(error: unknown): string {
    if (error instanceof Error) return error.message
    return String(error)
  }
</script>

<main class="shell">
  <aside class="sidebar">
    <div class="brand">
      <div class="brand-mark">TF</div>
      <div>
        <h1>TimeFlow</h1>
        <p>本地计划与时间记录</p>
      </div>
    </div>

    <nav class="nav">
      {#each views as view}
        <button class:active={activeView === view.id} on:click={() => (activeView = view.id)}>
          {view.label}
        </button>
      {/each}
    </nav>

    <div class="timer-strip">
      <span class="muted">当前计时</span>
      <strong>{timer ? timer.title : '未开始'}</strong>
      <span>{timer ? formatDuration(timerElapsed) : '00:00'}</span>
    </div>
  </aside>

  <section class="workspace">
    <header class="topbar">
      <div>
        <p class="eyebrow">{new Intl.DateTimeFormat('zh-CN', { dateStyle: 'full' }).format(new Date())}</p>
        <h2>
          {#if activeView === 'today'}今日工作台{/if}
          {#if activeView === 'tasks'}计划管理{/if}
          {#if activeView === 'timer'}时间记录{/if}
          {#if activeView === 'dates'}重要日期{/if}
          {#if activeView === 'stats'}分类统计{/if}
          {#if activeView === 'settings'}本地设置{/if}
        </h2>
      </div>
      <button class="ghost" on:click={loadData} disabled={loading}>刷新</button>
    </header>

    {#if errorMessage}
      <div class="alert">{errorMessage}</div>
    {/if}

    {#if loading}
      <div class="empty">正在读取本地数据</div>
    {:else if activeView === 'today'}
      <div class="metrics">
        <div class="metric">
          <span>今日时长</span>
          <strong>{formatDuration(stats.todaySeconds)}</strong>
        </div>
        <div class="metric">
          <span>本周时长</span>
          <strong>{formatDuration(stats.weekSeconds)}</strong>
        </div>
        <div class="metric">
          <span>待办计划</span>
          <strong>{stats.openTasks}</strong>
        </div>
        <div class="metric warn">
          <span>临近日期</span>
          <strong>{stats.upcoming}</strong>
        </div>
      </div>

      <div class="columns">
        <section class="panel">
          <div class="panel-head">
            <h3>今天</h3>
            <span>{todayTasks.length} 项</span>
          </div>
          <TaskList items={todayTasks} onToggle={toggleTask} onRemove={removeTask} />
          {#if overdueTasks.length > 0}
            <div class="panel-head subtle">
              <h3>已逾期</h3>
              <span>{overdueTasks.length} 项</span>
            </div>
            <TaskList items={overdueTasks} onToggle={toggleTask} onRemove={removeTask} />
          {/if}
        </section>

        <section class="panel">
          <div class="panel-head">
            <h3>快速新增</h3>
          </div>
          <form class="stack" on:submit|preventDefault={submitTask}>
            <input bind:value={taskForm.title} placeholder="计划标题" />
            <div class="inline">
              <select bind:value={taskForm.categoryId}>
                {#each categories as category}
                  <option value={category.id}>{category.name}</option>
                {/each}
              </select>
              <select bind:value={taskForm.priority}>
                <option value={0}>低</option>
                <option value={1}>普通</option>
                <option value={2}>高</option>
                <option value={3}>紧急</option>
              </select>
            </div>
            <input type="datetime-local" bind:value={taskForm.dueAt} />
            <textarea bind:value={taskForm.notes} placeholder="备注"></textarea>
            <button class="primary" type="submit">添加计划</button>
          </form>
        </section>

        <section class="panel">
          <div class="panel-head">
            <h3>重要日期</h3>
            <span>{importantDates.length} 个</span>
          </div>
          <div class="date-list">
            {#each upcomingDates as item}
              <article class="date-item">
                <span class="swatch" style={`background:${item.categoryColor || '#64748b'}`}></span>
                <div>
                  <strong>{item.title}</strong>
                  <p>{formatDate(item.date)} · {item.daysUntil === 0 ? '今天' : `${item.daysUntil} 天`}</p>
                </div>
              </article>
            {:else}
              <div class="empty compact">暂无日期</div>
            {/each}
          </div>
        </section>
      </div>
    {:else if activeView === 'tasks'}
      <div class="split">
        <section class="panel">
          <div class="panel-head">
            <h3>待办</h3>
            <span>{openTasks.length} 项</span>
          </div>
          <TaskList items={openTasks} onToggle={toggleTask} onRemove={removeTask} />
          <div class="panel-head subtle">
            <h3>已完成</h3>
            <span>{doneTasks.length} 项</span>
          </div>
          <TaskList items={doneTasks.slice(0, 12)} onToggle={toggleTask} onRemove={removeTask} />
        </section>

        <section class="panel side-panel">
          <div class="panel-head">
            <h3>新增计划</h3>
          </div>
          <form class="stack" on:submit|preventDefault={submitTask}>
            <input bind:value={taskForm.title} placeholder="计划标题" />
            <textarea bind:value={taskForm.notes} placeholder="备注"></textarea>
            <label>
              分类
              <select bind:value={taskForm.categoryId}>
                {#each categories as category}
                  <option value={category.id}>{category.name}</option>
                {/each}
              </select>
            </label>
            <label>
              优先级
              <select bind:value={taskForm.priority}>
                <option value={0}>低</option>
                <option value={1}>普通</option>
                <option value={2}>高</option>
                <option value={3}>紧急</option>
              </select>
            </label>
            <label>
              截止时间
              <input type="datetime-local" bind:value={taskForm.dueAt} />
            </label>
            <label>
              提醒时间
              <input type="datetime-local" bind:value={taskForm.reminderAt} />
            </label>
            <button class="primary" type="submit">保存计划</button>
          </form>
        </section>
      </div>
    {:else if activeView === 'timer'}
      <div class="split">
        <section class="focus-panel">
          <span class="muted">当前记录</span>
          <h3>{timer ? timer.title : '未开始计时'}</h3>
          <div class="clock">{formatDuration(timerElapsed)}</div>
          {#if timer}
            <p class="muted">{timer.categoryName} · {formatDateTime(timer.startAt)} 开始</p>
            <button class="danger" on:click={stopTimer}>结束并保存</button>
          {:else}
            <form class="stack timer-form" on:submit|preventDefault={startTimer}>
              <select bind:value={timerForm.categoryId}>
                {#each categories as category}
                  <option value={category.id}>{category.name}</option>
                {/each}
              </select>
              <input bind:value={timerForm.title} placeholder="记录标题" />
              <textarea bind:value={timerForm.notes} placeholder="备注"></textarea>
              <button class="primary" type="submit">开始计时</button>
            </form>
          {/if}
        </section>

        <section class="panel side-panel">
          <div class="panel-head">
            <h3>手动补录</h3>
          </div>
          <form class="stack" on:submit|preventDefault={submitManualEntry}>
            <select bind:value={manualForm.categoryId}>
              {#each categories as category}
                <option value={category.id}>{category.name}</option>
              {/each}
            </select>
            <input bind:value={manualForm.title} placeholder="记录标题" />
            <input type="datetime-local" bind:value={manualForm.startAt} />
            <input type="datetime-local" bind:value={manualForm.endAt} />
            <textarea bind:value={manualForm.notes} placeholder="备注"></textarea>
            <button class="secondary" type="submit">补录时间</button>
          </form>
        </section>
      </div>

      <section class="panel">
        <div class="panel-head">
          <h3>最近记录</h3>
          <span>{timeEntries.length} 条</span>
        </div>
        <div class="entry-list">
          {#each timeEntries as entry}
            <article class="entry">
              <span class="swatch" style={`background:${entry.categoryColor}`}></span>
              <div>
                <strong>{entry.title}</strong>
                <p>{entry.categoryName} · {formatDateTime(entry.startAt)} · {formatDuration(entry.durationSeconds)}</p>
              </div>
              <button class="icon-button" aria-label="删除时间记录" on:click={() => removeTimeEntry(entry.id)}>×</button>
            </article>
          {:else}
            <div class="empty compact">暂无时间记录</div>
          {/each}
        </div>
      </section>
    {:else if activeView === 'dates'}
      <div class="split">
        <section class="panel">
          <div class="panel-head">
            <h3>日期追踪</h3>
            <span>{importantDates.length} 个</span>
          </div>
          <div class="date-list large">
            {#each importantDates as item}
              <article class="date-item">
                <span class="swatch" style={`background:${item.categoryColor || '#64748b'}`}></span>
                <div>
                  <strong>{item.title}</strong>
                  <p>{formatDate(item.date)} · {item.repeatYearly ? '每年重复' : '一次性'} · {item.daysUntil === 0 ? '今天' : `${item.daysUntil} 天`}</p>
                </div>
                <button class="icon-button" aria-label="删除重要日期" on:click={() => removeImportantDate(item.id)}>×</button>
              </article>
            {:else}
              <div class="empty compact">暂无重要日期</div>
            {/each}
          </div>
        </section>

        <section class="panel side-panel">
          <div class="panel-head">
            <h3>新增日期</h3>
          </div>
          <form class="stack" on:submit|preventDefault={submitImportantDate}>
            <input bind:value={dateForm.title} placeholder="日期标题" />
            <input type="date" bind:value={dateForm.date} />
            <select bind:value={dateForm.categoryId}>
              {#each categories as category}
                <option value={category.id}>{category.name}</option>
              {/each}
            </select>
            <label class="check">
              <input type="checkbox" bind:checked={dateForm.repeatYearly} />
              每年重复
            </label>
            <textarea bind:value={dateForm.notes} placeholder="备注"></textarea>
            <button class="primary" type="submit">保存日期</button>
          </form>
        </section>
      </div>
    {:else if activeView === 'stats'}
      <div class="metrics">
        <div class="metric">
          <span>今日</span>
          <strong>{formatDuration(stats.todaySeconds)}</strong>
        </div>
        <div class="metric">
          <span>本周</span>
          <strong>{formatDuration(stats.weekSeconds)}</strong>
        </div>
        <div class="metric">
          <span>本月</span>
          <strong>{formatDuration(stats.monthSeconds)}</strong>
        </div>
        <div class="metric">
          <span>已逾期</span>
          <strong>{stats.overdue}</strong>
        </div>
      </div>

      <div class="split">
        <section class="panel">
          <div class="panel-head">
            <h3>近 7 天</h3>
          </div>
          <div class="bars">
            {#each stats.recentDays as day}
              <div class="bar-col">
                <div class="bar-track">
                  <span style={`height:${Math.max(4, (day.seconds / maxDaySeconds) * 100)}%`}></span>
                </div>
                <small>{dayLabel(day.date)}</small>
              </div>
            {/each}
          </div>
        </section>

        <section class="panel">
          <div class="panel-head">
            <h3>本月分类</h3>
          </div>
          <div class="category-stats">
            {#each stats.byCategory as item}
              <article>
                <div>
                  <span class="swatch" style={`background:${item.categoryColor}`}></span>
                  <strong>{item.categoryName}</strong>
                </div>
                <span>{formatDuration(item.seconds)}</span>
                <div class="progress">
                  <span style={`width:${(item.seconds / monthSeconds) * 100}% ; background:${item.categoryColor}`}></span>
                </div>
              </article>
            {:else}
              <div class="empty compact">暂无统计</div>
            {/each}
          </div>
        </section>
      </div>
    {:else}
      <div class="split">
        <section class="panel">
          <div class="panel-head">
            <h3>分类</h3>
            <span>{categories.length} 个</span>
          </div>
          <div class="category-list">
            {#each categories as category}
              <article>
                <span class="swatch" style={`background:${category.color}`}></span>
                <strong>{category.name}</strong>
              </article>
            {/each}
          </div>
          <form class="inline category-form" on:submit|preventDefault={submitCategory}>
            <input bind:value={categoryForm.name} placeholder="分类名称" />
            <input class="color-input" type="color" bind:value={categoryForm.color} />
            <button class="secondary" type="submit">添加</button>
          </form>
        </section>

        <section class="panel">
          <div class="panel-head">
            <h3>本地数据</h3>
          </div>
          <dl class="settings">
            <dt>数据库</dt>
            <dd>{dataPath}</dd>
            <dt>网络依赖</dt>
            <dd>无</dd>
            <dt>默认存储</dt>
            <dd>SQLite 单文件</dd>
          </dl>
        </section>
      </div>
    {/if}
  </section>
</main>
