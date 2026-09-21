import type { EquipoPosicion } from '../types'

interface Props {
  equipos: EquipoPosicion[]
}

// Leyenda de las letras de situación, que solo aparece cuando hay algo decidido.
export function LeyendaAcceso({ equipos }: Props) {
  if (!equipos.some((equipo) => equipo.acceso !== '')) {
    return null
  }
  return (
    <p className="flex flex-wrap gap-x-4 gap-y-1 text-xs text-text-secondary">
      <span className="flex items-center gap-1">
        <Insignia letra="z" clase="bg-mlb-navy text-white" /> Campeón de división
      </span>
      <span className="flex items-center gap-1">
        <Insignia letra="y" clase="bg-win/15 text-win" /> Clasificado
      </span>
      <span className="flex items-center gap-1">
        <Insignia letra="e" clase="bg-surface-secondary text-text-disabled" /> Eliminado
      </span>
    </p>
  )
}

function Insignia({ letra, clase }: { letra: string; clase: string }) {
  return (
    <span className={['rounded px-1 text-[10px] font-bold uppercase', clase].join(' ')}>
      {letra}
    </span>
  )
}
