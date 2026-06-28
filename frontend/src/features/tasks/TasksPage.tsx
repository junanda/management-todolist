import { useEffect, useState, type ReactNode } from 'react'
import { LayoutGrid, List, Plus, Search } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Select } from '@/components/ui/select'
import { cn } from '@/lib/utils'
import type { Task, TaskStatus } from '@/types'
import { useTasks } from './hooks'
import { TaskListView } from './components/TaskListView'
import { TaskBoardView } from './components/TaskBoardView'
import { TaskModal } from './components/TaskModal'

type ViewMode = 'list' | 'board'

export function TasksPage() {
  const [view, setView] = useState<ViewMode>('list')
  const [search, setSearch] = useState('')
  const [debouncedSearch, setDebouncedSearch] = useState('')
  const [status, setStatus] = useState<TaskStatus | ''>('')
  const [modalOpen, setModalOpen] = useState(false)
  const [editing, setEditing] = useState<Task | null>(null)

  useEffect(() => {
    const id = setTimeout(() => setDebouncedSearch(search), 300)
    return () => clearTimeout(id)
  }, [search])

  const filters = {
    q: debouncedSearch || undefined,
    status: status || undefined,
  }
  const { data: tasks = [], isLoading, isError } = useTasks(filters)

  const openCreate = () => {
    setEditing(null)
    setModalOpen(true)
  }
  const openEdit = (task: Task) => {
    setEditing(task)
    setModalOpen(true)
  }

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <h1 className="text-2xl font-bold text-foreground">My Tasks</h1>

        <div className="flex flex-wrap items-center gap-2">
          <div className="relative">
            <Search className="pointer-events-none absolute left-2.5 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground" />
            <input
              type="search"
              value={search}
              onChange={(e) => setSearch(e.target.value)}
              placeholder="Search tasks..."
              className="h-9 w-44 rounded-md border border-input bg-card pl-8 pr-3 text-sm text-foreground placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
            />
          </div>

          <Select
            value={status}
            onChange={(e) => setStatus(e.target.value as TaskStatus | '')}
            className="h-9 w-36"
          >
            <option value="">All statuses</option>
            <option value="not_started">To Do</option>
            <option value="in_progress">In Progress</option>
            <option value="done">Done</option>
          </Select>

          <div className="flex rounded-md border border-input p-0.5">
            <ViewButton active={view === 'list'} onClick={() => setView('list')}>
              <List className="h-4 w-4" /> List
            </ViewButton>
            <ViewButton active={view === 'board'} onClick={() => setView('board')}>
              <LayoutGrid className="h-4 w-4" /> Board
            </ViewButton>
          </div>

          <Button size="sm" onClick={openCreate}>
            <Plus className="h-4 w-4" /> Add
          </Button>
        </div>
      </div>

      {isLoading ? (
        <p className="py-12 text-center text-sm text-muted-foreground">Loading tasks…</p>
      ) : isError ? (
        <p className="py-12 text-center text-sm text-destructive">Failed to load tasks.</p>
      ) : tasks.length === 0 ? (
        <div className="rounded-lg border border-dashed border-border py-16 text-center">
          <p className="text-sm text-muted-foreground">No tasks yet.</p>
          <Button className="mt-3" size="sm" onClick={openCreate}>
            <Plus className="h-4 w-4" /> Create your first task
          </Button>
        </div>
      ) : view === 'list' ? (
        <TaskListView tasks={tasks} onEdit={openEdit} />
      ) : (
        <TaskBoardView tasks={tasks} onEdit={openEdit} />
      )}

      <TaskModal open={modalOpen} onClose={() => setModalOpen(false)} task={editing} />
    </div>
  )
}

function ViewButton({
  active,
  onClick,
  children,
}: {
  active: boolean
  onClick: () => void
  children: ReactNode
}) {
  return (
    <button
      type="button"
      onClick={onClick}
      className={cn(
        'flex items-center gap-1.5 rounded px-3 py-1.5 text-sm font-medium transition-colors',
        active ? 'bg-primary text-primary-foreground' : 'text-muted-foreground hover:text-foreground',
      )}
    >
      {children}
    </button>
  )
}
