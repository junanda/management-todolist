import type { TaskPriority, TaskStatus } from '@/types'

export const STATUS_ORDER: TaskStatus[] = ['not_started', 'in_progress', 'done']

export const statusMeta: Record<TaskStatus, { label: string; dotClass: string }> = {
  not_started: { label: 'To Do', dotClass: 'bg-slate-400' },
  in_progress: { label: 'In Progress', dotClass: 'bg-amber-500' },
  done: { label: 'Done', dotClass: 'bg-emerald-500' },
}

export const PRIORITY_ORDER: TaskPriority[] = ['high', 'mid', 'low']

export const priorityMeta: Record<TaskPriority, { label: string; className: string }> = {
  high: { label: 'High', className: 'bg-red-100 text-red-700 dark:bg-red-500/15 dark:text-red-300' },
  mid: { label: 'Mid', className: 'bg-amber-100 text-amber-700 dark:bg-amber-500/15 dark:text-amber-300' },
  low: { label: 'Low', className: 'bg-emerald-100 text-emerald-700 dark:bg-emerald-500/15 dark:text-emerald-300' },
}

const tagPalette = [
  'bg-blue-100 text-blue-700 dark:bg-blue-500/15 dark:text-blue-300',
  'bg-teal-100 text-teal-700 dark:bg-teal-500/15 dark:text-teal-300',
  'bg-violet-100 text-violet-700 dark:bg-violet-500/15 dark:text-violet-300',
  'bg-pink-100 text-pink-700 dark:bg-pink-500/15 dark:text-pink-300',
]

/** Deterministically pick a chip color for a tag string. */
export function tagClass(tag: string): string {
  let hash = 0
  for (let i = 0; i < tag.length; i++) hash = (hash * 31 + tag.charCodeAt(i)) >>> 0
  return tagPalette[hash % tagPalette.length]
}

/** Format an ISO date (YYYY-MM-DD) as e.g. "Nov 17". */
export function formatDate(iso: string): string {
  const [y, m, d] = iso.split('-').map(Number)
  if (!y || !m || !d) return iso
  const date = new Date(Date.UTC(y, m - 1, d))
  return date.toLocaleDateString('en-US', { month: 'short', day: 'numeric', timeZone: 'UTC' })
}
