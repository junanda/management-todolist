import { DayPicker } from 'react-day-picker'
import 'react-day-picker/style.css'
import { fromISODate } from './utils'

interface TaskCalendarProps {
  selected: Date
  onSelect: (date: Date) => void
  taskDates: string[]
}

export function TaskCalendar({ selected, onSelect, taskDates }: TaskCalendarProps) {
  const hasTasks = taskDates.map(fromISODate)

  return (
    <DayPicker
      mode="single"
      selected={selected}
      onSelect={(date) => date && onSelect(date)}
      modifiers={{ hasTasks }}
      modifiersClassNames={{ hasTasks: 'rdp-has-tasks' }}
      showOutsideDays
    />
  )
}
