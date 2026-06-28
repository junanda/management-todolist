import { api } from '@/lib/axios'
import type { StatusSummary, Task, TaskPriority, TaskStatus } from '@/types'

export interface TaskListParams {
  date?: string
  from?: string
  to?: string
  status?: TaskStatus
  q?: string
}

export interface TaskInput {
  title: string
  description?: string
  date: string
  status?: TaskStatus
  priority?: TaskPriority
  tags?: string[]
}

export type TaskUpdate = Partial<TaskInput>

export const tasksApi = {
  list: (params: TaskListParams = {}) =>
    api.get<{ tasks: Task[]; count: number }>('/tasks', { params }).then((r) => r.data.tasks),

  get: (id: string) => api.get<Task>(`/tasks/${id}`).then((r) => r.data),

  create: (body: TaskInput) => api.post<Task>('/tasks', body).then((r) => r.data),

  update: (id: string, body: TaskUpdate) => api.patch<Task>(`/tasks/${id}`, body).then((r) => r.data),

  remove: (id: string) => api.delete(`/tasks/${id}`).then(() => undefined),

  summary: (params: { from?: string; to?: string } = {}) =>
    api.get<StatusSummary>('/tasks/summary', { params }).then((r) => r.data),
}
