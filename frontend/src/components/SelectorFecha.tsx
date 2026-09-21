import { CalendarDaysIcon } from '@heroicons/react/24/outline'

interface Props {
  fecha: string
  fechaMaxima: string
  onFecha: (fecha: string) => void
}

export function SelectorFecha({ fecha, fechaMaxima, onFecha }: Props) {
  return (
    <label className="flex items-center gap-2 rounded-lg border border-border bg-surface px-3 py-1.5">
      <CalendarDaysIcon className="h-5 w-5 text-text-secondary" aria-hidden="true" />
      <input
        type="date"
        value={fecha}
        max={fechaMaxima}
        onChange={(evento) => onFecha(evento.target.value)}
        className="bg-transparent text-sm text-text-main outline-none"
        aria-label="Fecha"
      />
    </label>
  )
}
