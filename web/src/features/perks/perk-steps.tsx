// "Cách nhận": the prototype's numbered steps (docs/prototype.html:179-181), a muted round number before each line.
export function PerkSteps({ steps }: { steps: string[] }) {
  return (
    <ol className="flex flex-col gap-2.5">
      {steps.map((step, i) => (
        <li key={i} className="flex items-start gap-2.5">
          <span className="grid size-5.5 flex-none place-items-center rounded-full bg-muted text-xs font-semibold tabular-nums">
            {i + 1}
          </span>
          <span className="pt-0.5">{step}</span>
        </li>
      ))}
    </ol>
  )
}
