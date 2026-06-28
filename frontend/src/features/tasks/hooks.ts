import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import type { Task } from '@/types'
import { tasksApi, type TaskInput, type TaskListParams, type TaskUpdate } from './api'

export const taskKeys = {
  all: ['tasks'] as const,
  list: (filters: TaskListParams) => ['tasks', filters] as const,
  summary: (range: { from?: string; to?: string }) => ['tasks', 'summary', range] as const,
}

export function useTasks(filters: TaskListParams) {
  return useQuery({
    queryKey: taskKeys.list(filters),
    queryFn: () => tasksApi.list(filters),
  })
}

export function useTaskSummary(range: { from?: string; to?: string } = {}) {
  return useQuery({
    queryKey: taskKeys.summary(range),
    queryFn: () => tasksApi.summary(range),
  })
}

export function useCreateTask() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (body: TaskInput) => tasksApi.create(body),
    onSuccess: () => qc.invalidateQueries({ queryKey: taskKeys.all }),
  })
}

export function useUpdateTask() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: ({ id, body }: { id: string; body: TaskUpdate }) => tasksApi.update(id, body),
    // Optimistically patch any cached task list so drag-and-drop feels instant.
    onMutate: async ({ id, body }) => {
      await qc.cancelQueries({ queryKey: taskKeys.all })
      const previous = qc.getQueriesData({ queryKey: taskKeys.all })
      qc.setQueriesData({ queryKey: taskKeys.all }, (old: unknown) =>
        Array.isArray(old) ? (old as Task[]).map((t) => (t.id === id ? { ...t, ...body } : t)) : old,
      )
      return { previous }
    },
    onError: (_err, _vars, ctx) => {
      ctx?.previous?.forEach(([key, data]) => qc.setQueryData(key, data))
    },
    onSettled: () => qc.invalidateQueries({ queryKey: taskKeys.all }),
  })
}

export function useDeleteTask() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (id: string) => tasksApi.remove(id),
    onSuccess: () => qc.invalidateQueries({ queryKey: taskKeys.all }),
  })
}
