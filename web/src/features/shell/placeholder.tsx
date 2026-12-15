import { SparklesIcon } from "lucide-react"

import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"

// What a page shows until its feature is built.
export function Placeholder({ title, description }: { title: string; description: string }) {
  return (
    <Card className="mx-auto max-w-2xl text-center">
      <CardHeader className="items-center">
        <span className="mx-auto flex size-12 items-center justify-center rounded-full bg-muted">
          <SparklesIcon className="size-5 text-muted-foreground" />
        </span>
        <CardTitle className="text-xl">{title}</CardTitle>
        <CardDescription>{description}</CardDescription>
      </CardHeader>
      <CardContent className="text-sm text-muted-foreground">Sắp ra mắt.</CardContent>
    </Card>
  )
}
