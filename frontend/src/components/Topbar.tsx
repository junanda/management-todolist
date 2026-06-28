import { Search } from 'lucide-react'
import { ThemeToggle } from '@/components/theme-toggle'
import { useAuth } from '@/features/auth/AuthContext'

export function Topbar() {
  const { user } = useAuth()
  const initial = user?.name?.charAt(0).toUpperCase() ?? '?'

  return (
    <header className="flex h-16 shrink-0 items-center justify-between gap-4 border-b border-border bg-card px-6">
      <div className="relative w-full max-w-sm">
        <Search className="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground" />
        <input
          type="search"
          placeholder="Search for tasks..."
          className="h-10 w-full rounded-md border border-input bg-background pl-9 pr-3 text-sm text-foreground placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
        />
      </div>

      <div className="flex items-center gap-3">
        <ThemeToggle />
        <div className="flex items-center gap-2">
          <div className="flex h-9 w-9 items-center justify-center rounded-full bg-primary text-sm font-semibold text-primary-foreground">
            {initial}
          </div>
          <div className="hidden text-right sm:block">
            <p className="text-sm font-medium leading-tight text-foreground">{user?.name}</p>
            <p className="text-xs leading-tight text-muted-foreground">{user?.email}</p>
          </div>
        </div>
      </div>
    </header>
  )
}
