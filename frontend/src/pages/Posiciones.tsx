import { useSearchParams } from 'react-router-dom'
import { usePosiciones } from '../api'
import { BarraFiltros } from '../components/BarraFiltros'
import { BotonReintentar } from '../components/BotonReintentar'
import { LeyendaAcceso } from '../components/LeyendaAcceso'
import { TablaPosiciones } from '../components/TablaPosiciones'
import { COLUMNAS_DIVISION } from '../components/columnasPosiciones'
import type { EquipoPosicion } from '../types'
import { hoy } from '../utils/fecha'
import { mensajeDeError } from '../utils/error'

const NOMBRE_LIGA: Record<string, string> = {
  AL: 'Liga Americana',
  NL: 'Liga Nacional',
}

export function PosicionesPage() {
  const [parametros, setParametros] = useSearchParams()

  const liga = parametros.get('liga') ?? 'AL'
  const ventana = parametros.get('ventana') ?? 'temporada'
  const fecha = parametros.get('fecha') ?? hoy()
  // La temporada sale de la fecha elegida: al mirar un día de 2025 se ven los datos de
  // 2025 hasta ese día, no los de la temporada en curso.
  const temporada = Number(fecha.slice(0, 4))

  const { data, isPending, isError, error, refetch } = usePosiciones(
    liga,
    temporada,
    fecha,
    ventana,
  )

  function actualizar(cambios: Record<string, string>) {
    const siguientes = new URLSearchParams(parametros)
    siguientes.delete('temporada')
    for (const [clave, valor] of Object.entries(cambios)) {
      siguientes.set(clave, valor)
    }
    setParametros(siguientes)
  }

  return (
    <main className="mx-auto flex max-w-7xl flex-col gap-6 px-4 py-6 sm:px-6">
      <BarraFiltros
        liga={liga}
        ventana={ventana}
        fecha={fecha}
        fechaMaxima={hoy()}
        onLiga={(valor) => actualizar({ liga: valor })}
        onVentana={(valor) => actualizar({ ventana: valor })}
        onFecha={(valor) => actualizar({ fecha: valor })}
      />

      <h1 className="text-lg font-semibold text-mlb-navy">{NOMBRE_LIGA[liga] ?? liga}</h1>

      {isPending && <EsqueletoTabla />}

      {isError && (
        <p className="rounded-lg border border-border bg-surface px-4 py-6 text-center text-text-secondary">
          No se pudieron cargar las posiciones.
          <span className="mt-1 block text-sm text-text-disabled">{mensajeDeError(error)}</span>
          <BotonReintentar onClick={() => refetch()} />
        </p>
      )}

      {data && (
        <div className="flex flex-col gap-6">
          <div className="flex flex-col gap-2">
            <TablaPosiciones equipos={data.tabla_general} desplazable />
            <LeyendaAcceso equipos={data.tabla_general} />
          </div>
          <div className="grid grid-cols-1 items-stretch gap-6 lg:grid-cols-3">
            <SeccionDivision titulo="Este" equipos={data.divisiones.este} />
            <SeccionDivision titulo="Central" equipos={data.divisiones.central} />
            <SeccionDivision titulo="Oeste" equipos={data.divisiones.oeste} />
          </div>
        </div>
      )}
    </main>
  )
}

interface SeccionProps {
  titulo: string
  equipos: EquipoPosicion[]
}

function SeccionDivision({ titulo, equipos }: SeccionProps) {
  return (
    <section className="flex h-full min-w-0 flex-col gap-2">
      <h2 className="text-sm font-semibold text-text-secondary">{titulo}</h2>
      <TablaPosiciones
        equipos={equipos}
        columnas={COLUMNAS_DIVISION}
        mostrarNombreCompleto={false}
      />
    </section>
  )
}

function EsqueletoTabla() {
  return <div className="h-64 animate-pulse rounded-lg border border-border bg-surface" />
}
