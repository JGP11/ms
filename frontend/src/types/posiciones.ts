// Tipos que espejan los DTOs del backend.

export interface EquipoPosicion {
  equipo: string
  abreviatura: string
  logo_url: string
  color: string
  g: number
  p: number
  pct: string
  pa: string
  racha: string
  casa: string
  vis: string
  // Situación en la carrera por los playoffs: z, y, e, o vacío.
  acceso: string
}

export interface Divisiones {
  este: EquipoPosicion[]
  central: EquipoPosicion[]
  oeste: EquipoPosicion[]
}

export interface PosicionesResponse {
  tabla_general: EquipoPosicion[]
  divisiones: Divisiones
}
