import { Card, CardContent } from '@/components/ui/card'

export function PlaceholderPage({ title }: { title: string }) {
  return (
    <div className="space-y-6">
      <h1 className="text-2xl font-bold text-foreground">{title}</h1>
      <Card>
        <CardContent className="p-10 text-center text-sm text-muted-foreground">
          {title} view is coming in an upcoming phase.
        </CardContent>
      </Card>
    </div>
  )
}
