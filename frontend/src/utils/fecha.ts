// Utilidades de fecha y estado compartidas por las pantallas.

const ETIQUETAS_ESTADO: Record<string, string> = {
  EnProgreso: 'En progreso',
  Final: 'Final',
  Suspendido: 'Suspendido',
  Pospuesto: 'Pospuesto',
}

// Fecha de hoy en formato YYYY-MM-DD, con la fecha **local** del usuario. Se arma a mano
// en vez de usar toISOString(), que pasa a UTC: de noche devolvería el día siguiente y
// el calendario ofrecería una fecha que el backend todavía considera futura.
export function hoy(): string {
  const ahora = new Date()
  const mes = String(ahora.getMonth() + 1).padStart(2, '0')
  const dia = String(ahora.getDate()).padStart(2, '0')
  return `${ahora.getFullYear()}-${mes}-${dia}`
}

// Texto a mostrar para el estado de un partido: la hora si aún no ha empezado.
export function textoEstado(estado: string, inicio: string): string {
  if (estado === 'Programado') {
    if (!inicio) {
      return 'Programado'
    }
    return new Date(inicio).toLocaleTimeString('es', { hour: 'numeric', minute: '2-digit' })
  }
  return ETIQUETAS_ESTADO[estado] ?? estado
}

// Indica si un valor no está disponible y debe mostrarse atenuado.
export function sinDato(valor: string): boolean {
  return valor === 'N/A' || valor === '—'
}
