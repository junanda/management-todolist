export type TaskStatus = 'not_started' | 'in_progress' | 'done'
export type TaskPriority = 'low' | 'mid' | 'high'

export interface User {
  id: string
  email: string
  name: string
  email_verified: boolean
  created_at: string
  updated_at: string
}

export interface Task {
  id: string
  title: string
  description: string
  date: string // YYYY-MM-DD
  status: TaskStatus
  priority: TaskPriority
  tags: string[]
  created_at: string
  updated_at: string
}

export interface StatusSummary {
  not_started: number
  in_progress: number
  done: number
  total: number
}

export interface AuthResponse {
  user: User
  access_token: string
  token_type: string
  expires_at: string
}

export interface ApiError {
  error: {
    code: string
    message: string
    details?: Record<string, string>
  }
}
