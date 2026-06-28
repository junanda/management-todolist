import {
  DndContext,
  PointerSensor,
  useDraggable,
  useDroppable,
  useSensor,
  useSensors,
  type DragEndEvent,
} from '@dnd-kit/core'
import { Calendar } from 'lucide-react'
import { cn } from '@/lib/utils'
import type { Task, TaskStatus } from '@/types'
import { STATUS_ORDER, formatDate, statusMeta } from '../meta'
import { useDeleteTask, useUpdateTask } from '../hooks'
import { PriorityBadge, TagBadge } from './badges'
import { TaskActions } from './TaskActions'

interface TaskBoardViewProps {
  tasks: Task[]
  onEdit: (task: Task) => void
}

export function TaskBoardView({ tasks, onEdit }: TaskBoardViewProps) {
  const update = useUpdateTask()
  const sensors = useSensors(useSensor(PointerSensor, { activationConstraint: { distance: 6 } }))

  const onDragEnd = (event: DragEndEvent) => {
    const taskId = String(event.active.id)
    const target = event.over?.id as TaskStatus | undefined
    if (!target) return
    const task = tasks.find((t) => t.id === taskId)
    if (task && task.status !== target) {
      update.mutate({ id: taskId, body: { status: target } })
    }
  }

  return (
    <DndContext sensors={sensors} onDragEnd={onDragEnd}>
      <div className="grid gap-4 md:grid-cols-3">
        {STATUS_ORDER.map((status) => (
          <Column
            key={status}
            status={status}
            tasks={tasks.filter((t) => t.status === status)}
            onEdit={onEdit}
          />
        ))}
      </div>
    </DndContext>
  )
}

function Column({
  status,
  tasks,
  onEdit,
}: {
  status: TaskStatus
  tasks: Task[]
  onEdit: (task: Task) => void
}) {
  const { setNodeRef, isOver } = useDroppable({ id: status })
  const meta = statusMeta[status]

  return (
    <div
      ref={setNodeRef}
      className={cn(
        'flex flex-col gap-3 rounded-lg border border-border bg-muted/40 p-3 transition-colors',
        isOver && 'ring-2 ring-primary',
      )}
    >
      <div className="flex items-center gap-2 px-1 text-sm font-semibold text-foreground">
        <span className={cn('h-2 w-2 rounded-full', meta.dotClass)} />
        {meta.label}
        <span className="text-muted-foreground">({tasks.length})</span>
      </div>

      <div className="flex flex-col gap-3">
        {tasks.map((task) => (
          <DraggableCard key={task.id} task={task} onEdit={onEdit} />
        ))}
        {tasks.length === 0 && (
          <p className="rounded-md border border-dashed border-border py-6 text-center text-xs text-muted-foreground">
            Drop tasks here
          </p>
        )}
      </div>
    </div>
  )
}

function DraggableCard({ task, onEdit }: { task: Task; onEdit: (task: Task) => void }) {
  const { attributes, listeners, setNodeRef, transform, isDragging } = useDraggable({ id: task.id })
  const remove = useDeleteTask()

  const style = transform
    ? { transform: `translate(${transform.x}px, ${transform.y}px)` }
    : undefined

  return (
    <div
      ref={setNodeRef}
      style={style}
      className={cn(
        'rounded-lg border border-border bg-card p-3 shadow-sm',
        isDragging && 'opacity-50',
      )}
    >
      <div className="flex items-start justify-between gap-2">
        <button
          type="button"
          {...listeners}
          {...attributes}
          className="flex-1 cursor-grab text-left text-sm font-medium text-foreground active:cursor-grabbing"
        >
          {task.title}
        </button>
        <TaskActions
          onEdit={() => onEdit(task)}
          onDelete={() => {
            if (window.confirm(`Delete "${task.title}"?`)) remove.mutate(task.id)
          }}
        />
      </div>

      <div className="mt-2 flex flex-wrap items-center gap-1">
        {task.tags.map((tag) => (
          <TagBadge key={tag} tag={tag} />
        ))}
        <PriorityBadge priority={task.priority} />
      </div>

      <div className="mt-3 flex items-center gap-1.5 text-xs text-muted-foreground">
        <Calendar className="h-3.5 w-3.5" />
        {formatDate(task.date)}
      </div>
    </div>
  )
}
