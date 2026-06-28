import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { useAuth } from '@/features/auth/AuthContext'
import { useTaskSummary } from '@/features/tasks/hooks'
import { CalendarView } from '@/features/calendar/CalendarView'

export function DashboardPage() {
  const { user } = useAuth()
  const { data: summary } = useTaskSummary()

  const cards = [
    { label: 'Not Started', value: summary?.not_started ?? 0, tone: 'text-slate-500' },
    { label: 'In Progress', value: summary?.in_progress ?? 0, tone: 'text-amber-500' },
    { label: 'Done', value: summary?.done ?? 0, tone: 'text-emerald-500' },
  ]

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-bold text-foreground">My Dashboard</h1>
        <p className="text-sm text-muted-foreground">
          Welcome back, {user?.name?.split(' ')[0] ?? 'there'} 👋
        </p>
      </div>

      <div className="grid gap-4 sm:grid-cols-3">
        {cards.map((s) => (
          <Card key={s.label}>
            <CardHeader>
              <CardTitle className="text-sm font-medium text-muted-foreground">{s.label}</CardTitle>
            </CardHeader>
            <CardContent>
              <p className={`text-3xl font-bold ${s.tone}`}>{s.value}</p>
            </CardContent>
          </Card>
        ))}
      </div>

      <CalendarView />
    </div>
  )
}
