import type { ReactNode } from 'react'
import { LIGAS, VENTANAS, urlLogoLiga } from './opcionesFiltros'
import { SelectorFecha } from './SelectorFecha'

interface Props {
  liga: string
  ventana: string
  fecha: string
  fechaMaxima: string
  onLiga: (liga: string) => void
  onVentana: (ventana: string) => void
  onFecha: (fecha: string) => void
}

export function BarraFiltros({
  liga,
  ventana,
  fecha,
  fechaMaxima,
  onLiga,
  onVentana,
  onFecha,
}: Props) {
  return (
    <div className="flex flex-col-reverse gap-3 lg:flex-row lg:items-center lg:justify-between">
      <div className="flex flex-nowrap gap-1.5 sm:gap-2">
        {VENTANAS.map((opcion) => (
          <BotonPildora
            key={opcion.valor}
            activo={ventana === opcion.valor}
            onClick={() => onVentana(opcion.valor)}
          >
            <span className="sm:hidden">{opcion.corta}</span>
            <span className="hidden sm:inline">{opcion.etiqueta}</span>
          </BotonPildora>
        ))}
      </div>

      <div className="flex items-center justify-between gap-2">
        <div className="flex items-center gap-1 sm:gap-2">
          {LIGAS.map((opcion) => (
            <BotonLiga
              key={opcion.valor}
              valor={opcion.valor}
              etiqueta={opcion.etiqueta}
              activo={liga === opcion.valor}
              onClick={() => onLiga(opcion.valor)}
            />
          ))}
        </div>

        <SelectorFecha fecha={fecha} fechaMaxima={fechaMaxima} onFecha={onFecha} />
      </div>
    </div>
  )
}

interface BotonPildoraProps {
  activo: boolean
  onClick: () => void
  children: ReactNode
}

function BotonPildora({ activo, onClick, children }: BotonPildoraProps) {
  return (
    <button
      type="button"
      onClick={onClick}
      aria-pressed={activo}
      className={[
        'rounded-lg border-2 px-2 py-1 text-xs font-medium transition-colors sm:px-3 sm:py-1.5 sm:text-sm',
        activo
          ? 'border-transparent bg-mlb-navy text-white'
          : 'border-mlb-red bg-surface text-text-main hover:bg-surface-secondary',
      ].join(' ')}
    >
      {children}
    </button>
  )
}

interface BotonLigaProps {
  valor: string
  etiqueta: string
  activo: boolean
  onClick: () => void
}

function BotonLiga({ valor, etiqueta, activo, onClick }: BotonLigaProps) {
  return (
    <button
      type="button"
      onClick={onClick}
      aria-pressed={activo}
      aria-label={etiqueta}
      title={etiqueta}
      className={[
        'transition-opacity',
        activo ? 'opacity-100' : 'opacity-40 hover:opacity-70',
      ].join(' ')}
    >
      <img src={urlLogoLiga(valor)} alt="" className="h-7 w-7" />
    </button>
  )
}
