import { useEffect, useState } from 'react'
import { useForm } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import { z } from 'zod'

import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Select } from '@/components/ui/select'
import { Textarea } from '@/components/ui/textarea'
import { Dialog } from '@/components/ui/dialog'
import { apiErrorMessage } from '@/lib/axios'
import type { Task } from '@/types'
import { useCreateTask, useUpdateTask } from '../hooks'

const schema = z.object({
  title: z.string().min(1, 'Title is required').max(200),
  description: z.string().max(5000).optional(),
  date: z.string().min(1, 'Date is required'),
  status: z.enum(['not_started', 'in_progress', 'done']),
  priority: z.enum(['low', 'mid', 'high']),
  tags: z.string().optional(),
})
type FormValues = z.infer<typeof schema>

interface TaskModalProps {
  open: boolean
  onClose: () => void
  task?: Task | null
  initialDate?: string
}

export function TaskModal({ open, onClose, task, initialDate }: TaskModalProps) {
  const createTask = useCreateTask()
  const updateTask = useUpdateTask()
  const [formError, setFormError] = useState<string | null>(null)

  const {
    register,
    handleSubmit,
    reset,
    formState: { errors, isSubmitting },
  } = useForm<FormValues>({ resolver: zodResolver(schema) })

  useEffect(() => {
    if (!open) return
    setFormError(null)
    reset({
      title: task?.title ?? '',
      description: task?.description ?? '',
      date: task?.date ?? initialDate ?? new Date().toISOString().slice(0, 10),
      status: task?.status ?? 'not_started',
      priority: task?.priority ?? 'mid',
      tags: task?.tags?.join(', ') ?? '',
    })
  }, [open, task, initialDate, reset])

  const onSubmit = async (values: FormValues) => {
    setFormError(null)
    const body = {
      title: values.title,
      description: values.description ?? '',
      date: values.date,
      status: values.status,
      priority: values.priority,
      tags: (values.tags ?? '')
        .split(',')
        .map((t) => t.trim())
        .filter(Boolean),
    }
    try {
      if (task) {
        await updateTask.mutateAsync({ id: task.id, body })
      } else {
        await createTask.mutateAsync(body)
      }
      onClose()
    } catch (err) {
      setFormError(apiErrorMessage(err, 'Could not save task'))
    }
  }

  return (
    <Dialog open={open} onClose={onClose}>
      <h2 className="mb-4 text-lg font-semibold text-foreground">
        {task ? 'Edit Task' : 'New Task'}
      </h2>
      <form onSubmit={handleSubmit(onSubmit)} className="space-y-4" noValidate>
        <div className="space-y-1.5">
          <Label htmlFor="title">Title</Label>
          <Input id="title" {...register('title')} />
          {errors.title && <p className="text-xs text-destructive">{errors.title.message}</p>}
        </div>

        <div className="space-y-1.5">
          <Label htmlFor="description">Description</Label>
          <Textarea id="description" {...register('description')} />
        </div>

        <div className="grid grid-cols-2 gap-4">
          <div className="space-y-1.5">
            <Label htmlFor="date">Date</Label>
            <Input id="date" type="date" {...register('date')} />
            {errors.date && <p className="text-xs text-destructive">{errors.date.message}</p>}
          </div>
          <div className="space-y-1.5">
            <Label htmlFor="priority">Priority</Label>
            <Select id="priority" {...register('priority')}>
              <option value="high">High</option>
              <option value="mid">Mid</option>
              <option value="low">Low</option>
            </Select>
          </div>
        </div>

        <div className="grid grid-cols-2 gap-4">
          <div className="space-y-1.5">
            <Label htmlFor="status">Status</Label>
            <Select id="status" {...register('status')}>
              <option value="not_started">To Do</option>
              <option value="in_progress">In Progress</option>
              <option value="done">Done</option>
            </Select>
          </div>
          <div className="space-y-1.5">
            <Label htmlFor="tags">Tags</Label>
            <Input id="tags" placeholder="Work, Health" {...register('tags')} />
          </div>
        </div>

        {formError && <p className="text-sm text-destructive">{formError}</p>}

        <div className="flex justify-end gap-2 pt-2">
          <Button type="button" variant="outline" onClick={onClose}>
            Cancel
          </Button>
          <Button type="submit" disabled={isSubmitting}>
            {isSubmitting ? 'Saving…' : task ? 'Save changes' : 'Create task'}
          </Button>
        </div>
      </form>
    </Dialog>
  )
}
