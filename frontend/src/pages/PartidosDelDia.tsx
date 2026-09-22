import { useSearchParams } from 'react-router-dom'
import { usePartidosDelDia } from '../api'
import { BotonReintentar } from '../components/BotonReintentar'
import { SelectorFecha } from '../components/SelectorFecha'
import { TarjetaPartido } from '../components/TarjetaPartido'
import { hoy } from '../utils/fecha'
import { mensajeDeError } from '../utils/error'

export function PartidosDelDiaPage() {
  const [parametros, setParametros] = useSearchParams()

  const fecha = parametros.get('fecha') ?? hoy()
  // La temporada sale de la fecha elegida: al mirar un día de 2025 se ven los datos de
  // 2025 hasta ese día, no los de la temporada en curso.
  const temporada = Number(fecha.slice(0, 4))

  const { data, isPending, isError, error, refetch } = usePartidosDelDia(fecha, temporada)

  function cambiarFecha(nueva: string) {
    const siguientes = new URLSearchParams(parametros)
    siguientes.delete('temporada')
    siguientes.set('fecha', nueva)
    setParametros(siguientes)
  }

  return (
    <main className="mx-auto flex max-w-4xl flex-col gap-5 px-4 py-6 sm:px-6">
      <div className="flex items-center justify-between gap-2">
        <h1 className="text-lg font-semibold text-mlb-navy">
          <span className="sm:hidden">Partidos</span>
          <span className="hidden sm:inline">Partidos del día</span>
        </h1>
        <SelectorFecha fecha={fecha} fechaMaxima={hoy()} onFecha={cambiarFecha} />
      </div>

      {isPending && <EsqueletoTarjetas />}

      {isError && (
        <p className="rounded-lg border border-border bg-surface px-4 py-6 text-center text-text-secondary">
          No se pudieron cargar los partidos.
          <span className="mt-1 block text-sm text-text-disabled">{mensajeDeError(error)}</span>
          <BotonReintentar onClick={() => refetch()} />
        </p>
      )}

      {data && data.partidos.length === 0 && (
        <p className="rounded-lg border border-border bg-surface px-4 py-6 text-center text-text-secondary">
          No hay partidos para esta fecha.
        </p>
      )}

      {data && data.partidos.length > 0 && (
        <div className="flex flex-col gap-3">
          {data.partidos.map((partido) => (
            <TarjetaPartido
              key={partido.id}
              partido={partido}
              fecha={fecha}
              temporada={temporada}
            />
          ))}
        </div>
      )}
    </main>
  )
}

function EsqueletoTarjetas() {
  return (
    <div className="flex flex-col gap-3">
      {[0, 1, 2, 3].map((clave) => (
        <div
          key={clave}
          className="h-16 animate-pulse rounded-lg border border-border bg-surface"
        />
      ))}
    </div>
  )
}
