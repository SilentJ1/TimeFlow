<script lang="ts">
  type TaskListItem = {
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

  export let items: TaskListItem[] = []
  export let onToggle: (task: TaskListItem) => void = () => undefined
  export let onRemove: (id: number) => void = () => undefined

  const priorityLabels = ['低', '普通', '高', '紧急']

  function formatDateTime(value: string): string {
    if (!value) return '未设置'
    return new Intl.DateTimeFormat('zh-CN', {
      month: '2-digit',
      day: '2-digit',
      hour: '2-digit',
      minute: '2-digit'
    }).format(new Date(value))
  }
</script>

<div class="task-list">
  {#each items as task}
    <article class:done={task.status === 'done'} class="task">
      <button class="task-check" aria-label="切换计划状态" on:click={() => onToggle(task)}>
        {task.status === 'done' ? '✓' : ''}
      </button>
      <div class="task-body">
        <strong>{task.title}</strong>
        {#if task.notes}
          <span class="muted">{task.notes}</span>
        {/if}
        <div class="task-meta">
          {#if task.categoryName}
            <span class="pill"><span class="swatch" style={`background:${task.categoryColor || '#64748b'}`}></span>{task.categoryName}</span>
          {/if}
          <span class="pill">{priorityLabels[task.priority] ?? '普通'}</span>
          <span class="pill">{formatDateTime(task.dueAt)}</span>
        </div>
      </div>
      <button class="icon-button" aria-label="删除计划" on:click={() => onRemove(task.id)}>×</button>
    </article>
  {:else}
    <div class="empty compact">暂无计划</div>
  {/each}
</div>
