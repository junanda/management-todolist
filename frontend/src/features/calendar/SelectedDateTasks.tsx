import { Check, Plus } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import { cn } from '@/lib/utils'
import type { Task } from '@/types'
import { PriorityBadge, TagBadge } from '@/features/tasks/components/badges'
import { TaskActions } from '@/features/tasks/components/TaskActions'
import { useDeleteTask, useUpdateTask } from '@/features/tasks/hooks'
import { formatLongDate } from './utils'

interface SelectedDateTasksProps {
  isoDate: string
  tasks: Task[]
  onAdd: () => void
  onEdit: (task: Task) => void
}

export function SelectedDateTasks({ isoDate, tasks, onAdd, onEdit }: SelectedDateTasksProps) {
  const dayTasks = tasks.filter((t) => t.date === isoDate)

  return (
    <div className="space-y-3">
      <div className="flex items-center justify-between">
        <h2 className="text-sm font-semibold text-foreground">{formatLongDate(isoDate)}</h2>
        <Button size="sm" onClick={onAdd}>
          <Plus className="h-4 w-4" /> Add task
        </Button>
      </div>

      {dayTasks.length === 0 ? (
        <Card className="p-8 text-center text-sm text-muted-foreground">
          No tasks for this date.
        </Card>
      ) : (
        <div className="space-y-2">
          {dayTasks.map((task) => (
            <TaskItem key={task.id} task={task} onEdit={onEdit} />
          ))}
        </div>
      )}
    </div>
  )
}

function TaskItem({ task, onEdit }: { task: Task; onEdit: (task: Task) => void }) {
  const update = useUpdateTask()
  const remove = useDeleteTask()
  const done = task.status === 'done'

  return (
    <Card className="flex items-center gap-3 p-3">
      <button
        type="button"
        aria-label={done ? 'Mark as not done' : 'Mark as done'}
        onClick={() => update.mutate({ id: task.id, body: { status: done ? 'not_started' : 'done' } })}
        className={cn(
          'flex h-5 w-5 shrink-0 items-center justify-center rounded-md border transition-colors',
          done ? 'border-primary bg-primary text-primary-foreground' : 'border-input',
        )}
      >
        {done && <Check className="h-3.5 w-3.5" />}
      </button>

      <span
        className={cn(
          'flex-1 truncate text-sm font-medium text-foreground',
          done && 'text-muted-foreground line-through',
        )}
      >
        {task.title}
      </span>

      <div className="flex items-center gap-1">
        {task.tags.map((tag) => (
          <TagBadge key={tag} tag={tag} />
        ))}
      </div>
      <PriorityBadge priority={task.priority} />
      <TaskActions
        onEdit={() => onEdit(task)}
        onDelete={() => {
          if (window.confirm(`Delete "${task.title}"?`)) remove.mutate(task.id)
        }}
      />
    </Card>
  )
}
