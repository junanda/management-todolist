import { useState } from 'react'
import { Calendar, Check, ChevronDown, ChevronRight } from 'lucide-react'
import { cn } from '@/lib/utils'
import type { Task, TaskStatus } from '@/types'
import { STATUS_ORDER, formatDate, statusMeta } from '../meta'
import { useDeleteTask, useUpdateTask } from '../hooks'
import { PriorityBadge, TagBadge } from './badges'
import { TaskActions } from './TaskActions'

interface TaskListViewProps {
  tasks: Task[]
  onEdit: (task: Task) => void
}

export function TaskListView({ tasks, onEdit }: TaskListViewProps) {
  const grouped = STATUS_ORDER.map((status) => ({
    status,
    items: tasks.filter((t) => t.status === status),
  }))

  return (
    <div className="space-y-6">
      {grouped.map(({ status, items }) => (
        <StatusSection key={status} status={status} tasks={items} onEdit={onEdit} />
      ))}
    </div>
  )
}

function StatusSection({
  status,
  tasks,
  onEdit,
}: {
  status: TaskStatus
  tasks: Task[]
  onEdit: (task: Task) => void
}) {
  const [open, setOpen] = useState(true)
  const meta = statusMeta[status]

  return (
    <section>
      <button
        type="button"
        onClick={() => setOpen((o) => !o)}
        className="mb-2 flex items-center gap-2 text-sm font-semibold text-foreground"
      >
        {open ? <ChevronDown className="h-4 w-4" /> : <ChevronRight className="h-4 w-4" />}
        {meta.label}
        <span className="text-muted-foreground">({tasks.length})</span>
      </button>

      {open && (
        <div className="overflow-hidden rounded-lg border border-border bg-card">
          <div className="hidden grid-cols-12 gap-4 border-b border-border px-4 py-2 text-xs font-medium text-muted-foreground md:grid">
            <span className="col-span-5">Task</span>
            <span className="col-span-3">Due Date</span>
            <span className="col-span-2">Task Tags</span>
            <span className="col-span-2">Priority</span>
          </div>
          {tasks.length === 0 ? (
            <p className="px-4 py-6 text-center text-sm text-muted-foreground">No tasks here.</p>
          ) : (
            tasks.map((task) => <TaskRow key={task.id} task={task} onEdit={onEdit} />)
          )}
        </div>
      )}
    </section>
  )
}

function TaskRow({ task, onEdit }: { task: Task; onEdit: (task: Task) => void }) {
  const update = useUpdateTask()
  const remove = useDeleteTask()
  const done = task.status === 'done'

  return (
    <div className="grid grid-cols-1 items-center gap-2 border-b border-border px-4 py-3 last:border-0 md:grid-cols-12 md:gap-4">
      <div className="col-span-5 flex items-center gap-3">
        <button
          type="button"
          aria-label={done ? 'Mark as not done' : 'Mark as done'}
          onClick={() =>
            update.mutate({ id: task.id, body: { status: done ? 'not_started' : 'done' } })
          }
          className={cn(
            'flex h-5 w-5 shrink-0 items-center justify-center rounded-md border transition-colors',
            done ? 'border-primary bg-primary text-primary-foreground' : 'border-input',
          )}
        >
          {done && <Check className="h-3.5 w-3.5" />}
        </button>
        <span className={cn('text-sm font-medium text-foreground', done && 'text-muted-foreground line-through')}>
          {task.title}
        </span>
      </div>

      <div className="col-span-3 flex items-center gap-1.5 text-sm text-muted-foreground">
        <Calendar className="h-4 w-4" />
        {formatDate(task.date)}
      </div>

      <div className="col-span-2 flex flex-wrap gap-1">
        {task.tags.map((tag) => (
          <TagBadge key={tag} tag={tag} />
        ))}
      </div>

      <div className="col-span-2 flex items-center justify-between gap-2">
        <PriorityBadge priority={task.priority} />
        <TaskActions
          onEdit={() => onEdit(task)}
          onDelete={() => {
            if (window.confirm(`Delete "${task.title}"?`)) remove.mutate(task.id)
          }}
        />
      </div>
    </div>
  )
}
