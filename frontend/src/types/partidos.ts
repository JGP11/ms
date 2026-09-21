// Tipos que espejan los DTOs del backend para la pantalla de Partidos del día.

export interface EquipoPartido {
  nombre: string
  abreviatura: string
  logo_url: string
  color: string
}

export interface LineaEquipo {
  carreras: number
  hits: number
  errores: number
}

export interface Bases {
  primera: boolean
  segunda: boolean
  tercera: boolean
}

export interface EnVivo {
  bases: Bases
  balls: number
  strikes: number
  outs: number
  inning: number
  alta: boolean
  bateador: string
  lanzador: string
  bate_local: boolean
  pitcher_local_id: number
  pitcher_visitante_id: number
}

export interface PartidoResumen {
  id: number
  inicio: string
  estado: string
  local: EquipoPartido
  visitante: EquipoPartido
  linea_local: LineaEquipo
  linea_visitante: LineaEquipo
  en_vivo: EnVivo | null
}

export interface PartidosResponse {
  partidos: PartidoResumen[]
}

export interface StatsEquipoPartido {
  racha: string
  badges: string[]
  carreras: string
  ops: string
}

export interface RecordPitcher {
  temp: string
  vs_r: string
}

export interface ValorDoble {
  ult_3: string
  vs_r: string
}

export interface StatsPitcher {
  foto: string
  nombre: string
  record: RecordPitcher
  era: ValorDoble
  whip: ValorDoble
}

export interface DetallePartido {
  stats_local: StatsEquipoPartido
  stats_visitante: StatsEquipoPartido
  pitcher_local: StatsPitcher
  pitcher_visitante: StatsPitcher
}
