import { useQuery } from '@tanstack/react-query'
import type { PosicionesResponse } from '../types'
import { pedirJson } from './cliente'

const API_BASE = '/api'

export function usePosiciones(liga: string, temporada: number, fecha: string, ventana: string) {
  return useQuery<PosicionesResponse>({
    queryKey: ['posiciones', liga, temporada, fecha, ventana],
    queryFn: async () => {
      const params = new URLSearchParams({ liga, temporada: String(temporada), fecha, ventana })
      return pedirJson<PosicionesResponse>(`${API_BASE}/posiciones?${params}`)
    },
  })
}
