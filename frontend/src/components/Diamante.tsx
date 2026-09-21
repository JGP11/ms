import type { Bases } from '../types'

interface Props {
  bases: Bases
  color: string
  className?: string
}

// Diamante de bases: tres círculos en formación y home marcado abajo. La base con
// corredor se rellena con el color del equipo que está al bate.
export function Diamante({ bases, color, className = 'h-7 w-7' }: Props) {
  return (
    <svg
      viewBox="0 0 20 20"
      className={['shrink-0', className].join(' ')}
      role="img"
      aria-label={descripcion(bases)}
    >
      <Base cx={10} cy={4.6} ocupada={bases.segunda} color={color} />
      <Base cx={15.4} cy={10} ocupada={bases.primera} color={color} />
      <Base cx={4.6} cy={10} ocupada={bases.tercera} color={color} />
      <rect
        x={9.1}
        y={15.1}
        width={2}
        height={2}
        transform="rotate(45 10.1 16.1)"
        className="fill-border"
      />
    </svg>
  )
}

interface BaseProps {
  cx: number
  cy: number
  ocupada: boolean
  color: string
}

function Base({ cx, cy, ocupada, color }: BaseProps) {
  return (
    <circle
      cx={cx}
      cy={cy}
      r={2.6}
      fill={ocupada ? color : 'none'}
      className={ocupada ? '' : 'stroke-border'}
      strokeWidth={1.3}
    />
  )
}

function descripcion(bases: Bases): string {
  const ocupadas: string[] = []
  if (bases.primera) ocupadas.push('primera')
  if (bases.segunda) ocupadas.push('segunda')
  if (bases.tercera) ocupadas.push('tercera')
  if (ocupadas.length === 0) {
    return 'Bases vacías'
  }
  return `Corredor en ${ocupadas.join(', ')}`
}
