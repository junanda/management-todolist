import { useMemo, useState } from 'react'
import { Card } from '@/components/ui/card'
import type { Task } from '@/types'
import { useTasks } from '@/features/tasks/hooks'
import { TaskModal } from '@/features/tasks/components/TaskModal'
import { TaskCalendar } from './TaskCalendar'
import { SelectedDateTasks } from './SelectedDateTasks'
import { toISODate } from './utils'

export function CalendarView() {
  const { data: tasks = [] } = useTasks({})
  const [selected, setSelected] = useState<Date>(() => new Date())
  const [modalOpen, setModalOpen] = useState(false)
  const [editing, setEditing] = useState<Task | null>(null)

  const isoDate = toISODate(selected)
  const taskDates = useMemo(() => tasks.map((t) => t.date), [tasks])

  const openAdd = () => {
    setEditing(null)
    setModalOpen(true)
  }
  const openEdit = (task: Task) => {
    setEditing(task)
    setModalOpen(true)
  }

  return (
    <div className="grid gap-6 lg:grid-cols-[auto_1fr]">
      <Card className="p-3">
        <TaskCalendar selected={selected} onSelect={setSelected} taskDates={taskDates} />
      </Card>

      <SelectedDateTasks isoDate={isoDate} tasks={tasks} onAdd={openAdd} onEdit={openEdit} />

      <TaskModal
        open={modalOpen}
        onClose={() => setModalOpen(false)}
        task={editing}
        initialDate={isoDate}
      />
    </div>
  )
}
