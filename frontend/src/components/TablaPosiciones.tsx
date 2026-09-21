import type { EquipoPosicion } from '../types'
import { BadgeRacha } from './BadgeRacha'
import { COLUMNAS_COMPLETAS, type Columna } from './columnasPosiciones'

const ETIQUETAS: Record<Columna, string> = {
  equipo: 'Equipo',
  gp: 'G-P',
  pct: 'PCT',
  pa: 'PA',
  racha: 'Racha',
  casa: 'Casa',
  vis: 'Visita',
}

interface Props {
  equipos: EquipoPosicion[]
  columnas?: Columna[]
  // En tablas estrechas conviene mostrar solo la abreviatura del equipo.
  mostrarNombreCompleto?: boolean
  // Habilita scroll horizontal y fija la columna Equipo mientras se desplaza.
  desplazable?: boolean
}

export function TablaPosiciones({
  equipos,
  columnas = COLUMNAS_COMPLETAS,
  mostrarNombreCompleto = true,
  desplazable = false,
}: Props) {
  return (
    <div
      className={[
        'h-full rounded-lg border border-border bg-surface',
        desplazable ? 'overflow-x-auto' : '',
      ].join(' ')}
    >
      <table
        className={[
          'w-full border-collapse text-xs sm:text-sm',
          desplazable ? 'min-w-[560px]' : '',
        ].join(' ')}
      >
        <thead>
          <tr className="border-b border-border text-text-secondary">
            {columnas.map((columna) => (
              <th key={columna} className={cabeceraClase(columna, desplazable)}>
                {ETIQUETAS[columna]}
              </th>
            ))}
          </tr>
        </thead>
        <tbody>
          {equipos.map((equipo) => (
            <tr key={equipo.abreviatura} className="border-b border-border/60 last:border-0">
              {columnas.map((columna) => (
                <td key={columna} className={celdaClase(columna, desplazable)}>
                  <ContenidoCelda
                    columna={columna}
                    equipo={equipo}
                    mostrarNombreCompleto={mostrarNombreCompleto}
                  />
                </td>
              ))}
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  )
}

function claseEquipoFija(desplazable: boolean): string {
  return desplazable ? 'sticky left-0 z-10 bg-surface ' : ''
}

function cabeceraClase(columna: Columna, desplazable: boolean): string {
  const base = 'whitespace-nowrap px-1.5 py-2 font-medium sm:px-3'
  if (columna === 'equipo') {
    return `${claseEquipoFija(desplazable)}text-left ${base}`
  }
  return `text-right ${base}`
}

function celdaClase(columna: Columna, desplazable: boolean): string {
  const base = 'whitespace-nowrap px-1.5 py-1.5 sm:px-3'
  if (columna === 'equipo') {
    return `${claseEquipoFija(desplazable)}${base}`
  }
  return `text-right tabular-nums ${base}`
}

interface CeldaProps {
  columna: Columna
  equipo: EquipoPosicion
  mostrarNombreCompleto: boolean
}

function ContenidoCelda({ columna, equipo, mostrarNombreCompleto }: CeldaProps) {
  switch (columna) {
    case 'equipo':
      return (
        <div className="flex items-center gap-2">
          <img src={equipo.logo_url} alt="" className="h-5 w-5 shrink-0" loading="lazy" />
          <span className="hidden sm:inline">
            {mostrarNombreCompleto ? equipo.equipo : equipo.abreviatura}
          </span>
          <span className="sm:hidden">{equipo.abreviatura}</span>
          {equipo.acceso !== '' && <InsigniaAcceso acceso={equipo.acceso} />}
        </div>
      )
    case 'gp':
      return (
        <>
          {equipo.g}-{equipo.p}
        </>
      )
    case 'racha':
      return <BadgeRacha racha={equipo.racha} />
    case 'pct':
      return equipo.pct
    case 'pa':
      return equipo.pa
    case 'casa':
      return equipo.casa
    case 'vis':
      return equipo.vis
  }
}
const ACCESO: Record<string, { etiqueta: string; clase: string }> = {
  z: { etiqueta: 'Campeón de división', clase: 'bg-mlb-navy text-white' },
  y: { etiqueta: 'Clasificado a playoffs', clase: 'bg-win/15 text-win' },
  e: { etiqueta: 'Eliminado', clase: 'bg-surface-secondary text-text-disabled' },
}

// Insignia con la situación del equipo en la carrera por los playoffs, como las
// letras de la tabla oficial.
function InsigniaAcceso({ acceso }: { acceso: string }) {
  const dato = ACCESO[acceso]
  if (!dato) {
    return null
  }
  return (
    <span
      title={dato.etiqueta}
      className={['shrink-0 rounded px-1 text-[10px] font-bold uppercase', dato.clase].join(' ')}
    >
      {acceso}
    </span>
  )
}
