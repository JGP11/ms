import { useQuery } from '@tanstack/react-query'
import type { DetallePartido, PartidosResponse } from '../types'
import { hoy } from '../utils/fecha'
import { pedirJson } from './cliente'

const API_BASE = '/api'
const INTERVALO_EN_VIVO = 20_000

// Lista compacta de los partidos de una fecha. Mientras haya algún partido en
// juego se vuelve a pedir cada 20 segundos; si no, no se consulta nada.
export function usePartidosDelDia(fecha: string, temporada: number) {
  const esHoy = fecha === hoy()
  return useQuery<PartidosResponse>({
    queryKey: ['partidos', fecha, temporada],
    // Los partidos de una fecha pasada están cerrados: se conservan sin volver a pedirlos.
    staleTime: esHoy ? 0 : Infinity,
    refetchOnWindowFocus: esHoy,
    refetchInterval: (query) => {
      const hayEnVivo = query.state.data?.partidos.some((p) => p.estado === 'EnProgreso')
      return hayEnVivo ? INTERVALO_EN_VIVO : false
    },
    queryFn: async () => {
      const params = new URLSearchParams({ fecha, temporada: String(temporada) })
      return pedirJson<PartidosResponse>(`${API_BASE}/partidos?${params}`)
    },
  })
}

// Detalle estadístico de un partido. Solo se pide cuando la tarjeta se abre, y se
// vuelve a pedir por sí solo si cambia el lanzador vigente: los identificadores
// forman parte de la clave de la consulta.
export function useDetallePartido(
  partidoID: number,
  fecha: string,
  temporada: number,
  habilitado: boolean,
  pitcherLocalID: number,
  pitcherVisitanteID: number,
) {
  return useQuery<DetallePartido>({
    queryKey: ['partido-detalle', partidoID, fecha, temporada, pitcherLocalID, pitcherVisitanteID],
    enabled: habilitado,
    queryFn: async () => {
      const params = new URLSearchParams({ fecha, temporada: String(temporada) })
      return pedirJson<DetallePartido>(`${API_BASE}/partidos/${partidoID}/detalle?${params}`)
    },
  })
}
