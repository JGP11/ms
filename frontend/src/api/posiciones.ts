import { useQuery } from '@tanstack/react-query'
import type { PosicionesResponse } from '../types'
import { hoy } from '../utils/fecha'
import { pedirJson } from './cliente'

const API_BASE = '/api'

export function usePosiciones(liga: string, temporada: number, fecha: string, ventana: string) {
  return useQuery<PosicionesResponse>({
    queryKey: ['posiciones', liga, temporada, fecha, ventana],
    // Las posiciones de una fecha pasada ya no cambian: se conservan sin volver a pedirlas.
    staleTime: fecha === hoy() ? 60_000 : Infinity,
    queryFn: async () => {
      const params = new URLSearchParams({ liga, temporada: String(temporada), fecha, ventana })
      return pedirJson<PosicionesResponse>(`${API_BASE}/posiciones?${params}`)
    },
  })
}
