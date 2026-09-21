// Opciones de la barra de filtros de Posiciones.

export const VENTANAS = [
  { valor: 'temporada', etiqueta: 'Temporada', corta: 'Temp' },
  { valor: '7', etiqueta: '7 días', corta: '7d' },
  { valor: '5', etiqueta: '5 días', corta: '5d' },
  { valor: '3', etiqueta: '3 días', corta: '3d' },
] as const

export const LIGAS = [
  { valor: 'AL', etiqueta: 'Liga Americana' },
  { valor: 'NL', etiqueta: 'Liga Nacional' },
] as const

const ID_LIGA: Record<string, string> = { AL: '103', NL: '104' }

// Logo oficial de la liga (sobre fondo claro).
export function urlLogoLiga(liga: string): string {
  return `https://www.mlbstatic.com/team-logos/league-on-light/${ID_LIGA[liga] ?? ID_LIGA.AL}.svg`
}
