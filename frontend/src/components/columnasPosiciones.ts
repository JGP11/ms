// Columnas que puede mostrar una tabla de posiciones.
export type Columna = 'equipo' | 'gp' | 'pct' | 'pa' | 'racha' | 'casa' | 'vis'

// Tabla general: todas las columnas.
export const COLUMNAS_COMPLETAS: Columna[] = ['equipo', 'gp', 'pct', 'pa', 'racha', 'casa', 'vis']

// Tablas de división: solo equipo, G-P y racha.
export const COLUMNAS_DIVISION: Columna[] = ['equipo', 'gp', 'racha']
