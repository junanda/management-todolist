import { Flag } from 'lucide-react'
import { cn } from '@/lib/utils'
import type { TaskPriority } from '@/types'
import { priorityMeta, tagClass } from '../meta'

export function PriorityBadge({ priority }: { priority: TaskPriority }) {
  const meta = priorityMeta[priority]
  return (
    <span
      className={cn(
        'inline-flex items-center gap-1 rounded-md px-2 py-0.5 text-xs font-medium',
        meta.className,
      )}
    >
      <Flag className="h-3 w-3" />
      {meta.label}
    </span>
  )
}

export function TagBadge({ tag }: { tag: string }) {
  return (
    <span className={cn('inline-flex rounded-md px-2 py-0.5 text-xs font-medium', tagClass(tag))}>
      {tag}
    </span>
  )
}
