// Cliente HTTP único del frontend. Traduce las respuestas del backend a errores
// con el mensaje que este devuelve.

// Tiempo máximo de espera de una petición. El backend se rinde a los 12 s, así que
// este margen deja que su mensaje llegue antes que nuestro propio corte.
const TIEMPO_LIMITE = 15_000

export async function pedirJson<T>(url: string): Promise<T> {
  // La petición se corta sola si tarda demasiado: sin esto, una consulta atascada
  // dejaría la pantalla esperando sin fin.
  const corte = new AbortController()
  const temporizador = setTimeout(() => corte.abort(), TIEMPO_LIMITE)

  let res: Response
  try {
    res = await fetch(url, { signal: corte.signal })
  } catch (error) {
    throw new Error(mensajeDeConexion(error))
  } finally {
    clearTimeout(temporizador)
  }

  if (!res.ok) {
    let detalle = `Error ${res.status}`
    try {
      const cuerpo = (await res.json()) as { error?: string }
      if (cuerpo?.error) {
        detalle = cuerpo.error
      }
    } catch {
      // La respuesta no era JSON; se conserva el código.
    }
    throw new Error(detalle)
  }
  return (await res.json()) as T
}

// Distingue una petición que se agotó de una que no llegó a salir.
function mensajeDeConexion(error: unknown): string {
  if (error instanceof Error && (error.name === 'TimeoutError' || error.name === 'AbortError')) {
    return 'La consulta tardó demasiado. Vuelve a intentarlo.'
  }
  return 'No se pudo contactar con el servidor.'
}
