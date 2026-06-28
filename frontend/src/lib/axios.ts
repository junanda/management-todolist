import axios, { AxiosError, type InternalAxiosRequestConfig } from 'axios'

const baseURL = import.meta.env.VITE_API_BASE_URL ?? 'http://localhost:8080/api/v1'

// Access token is kept in memory only; the refresh token lives in an httpOnly
// cookie that the browser sends automatically (withCredentials).
let accessToken: string | null = null
export const setAccessToken = (token: string | null) => {
  accessToken = token
}
export const getAccessToken = () => accessToken

// Called when refresh ultimately fails, so the app can clear auth state.
let onAuthFailure: (() => void) | null = null
export const setOnAuthFailure = (cb: (() => void) | null) => {
  onAuthFailure = cb
}

export const api = axios.create({ baseURL, withCredentials: true })

api.interceptors.request.use((config) => {
  if (accessToken) {
    config.headers.Authorization = `Bearer ${accessToken}`
  }
  return config
})

/** Attempt to refresh the access token using the refresh cookie. */
async function refreshAccessToken(): Promise<string | null> {
  try {
    const res = await axios.post<{ access_token: string }>(
      `${baseURL}/auth/refresh`,
      null,
      { withCredentials: true },
    )
    setAccessToken(res.data.access_token)
    return res.data.access_token
  } catch {
    setAccessToken(null)
    return null
  }
}

// Share a single in-flight refresh across concurrent 401s.
let refreshing: Promise<string | null> | null = null

api.interceptors.response.use(
  (response) => response,
  async (error: AxiosError) => {
    const original = error.config as (InternalAxiosRequestConfig & { _retry?: boolean }) | undefined

    const isAuthRoute = original?.url?.includes('/auth/')
    if (error.response?.status === 401 && original && !original._retry && !isAuthRoute) {
      original._retry = true
      refreshing ??= refreshAccessToken().finally(() => {
        refreshing = null
      })
      const token = await refreshing
      if (token) {
        original.headers.Authorization = `Bearer ${token}`
        return api(original)
      }
      onAuthFailure?.()
    }
    return Promise.reject(error)
  },
)

/** Extract a human-friendly message from an Axios error. */
export function apiErrorMessage(error: unknown, fallback = 'Something went wrong'): string {
  if (axios.isAxiosError(error)) {
    const data = error.response?.data as { error?: { message?: string } } | undefined
    return data?.error?.message ?? error.message ?? fallback
  }
  return fallback
}

export { refreshAccessToken }
