# Reglas de funcionamiento

Documento de comportamiento: describe qué hace la aplicación y qué se puede esperar de ella.

## 1. Alcance de los datos

- La información procede de la MLB Stats API, de acceso público y sin claves.
- Solo se emplean partidos de temporada regular. No se incluyen postemporada ni partidos de exhibición.
- La temporada corresponde al año de la fecha consultada.

## 2. La fecha marca el inicio

La fecha seleccionada es el inicio del periodo, no su final: las estadísticas se calculan con los partidos anteriores a ese día.

- Un día muestra con qué se llegó a ese día, sin los partidos del propio día.
- El primer día de una temporada aparece vacío: no existe nada anterior que contar. La tabla presenta todos los equipos con 0-0 y un guion en el porcentaje.
- En consecuencia, la tabla de una fecha coincide con la clasificación oficial del día anterior.
- Una tarjeta de partido muestra el mismo tipo de cifras tanto si el partido está programado, como si está en juego o ha terminado: siempre las de llegada.

**Excepción:** la pantalla del día lista los partidos de esa fecha, con su estado y su marcador real. Lo que queda fuera de las estadísticas es el día, no el calendario.

## 3. Ventanas temporales

| Ventana | Partidos que comprende |
|---|---|
| Temporada | Todos los anteriores a la fecha |
| 7 días | Los 7 días anteriores (de D−7 a D−1) |
| 5 días | Los 5 días anteriores |
| 3 días | Los 3 días anteriores |

Cambiar de ventana recalcula todas las columnas. Las insignias de playoffs solo aparecen con la ventana Temporada.

## 4. Tabla de posiciones

| Columna | Contenido |
|---|---|
| G-P | Ganados y perdidos |
| PCT | Porcentaje de ganados. Sin partidos: guion |
| PA | Partidos atrás respecto al líder de la división. El líder muestra un guion |
| Racha | Victorias o derrotas consecutivas, en formato G3 o P2. Sin partidos: guion |
| Casa | Balance como local, en formato 12-5 |
| Visita | Balance como visitante |

Situación en la carrera por los playoffs, junto a la abreviatura:

| Letra | Significado |
|---|---|
| z | Campeón de división asegurado |
| y | Clasificado a playoffs sin ganar la división |
| e | Eliminado |

Las insignias se toman de la clasificación oficial del día anterior, para que concuerden con la tabla. Cada tabla se ordena por ganados, después por menos perdidos y, por último, por porcentaje.

## 5. Tarjeta de partido

**Cerrada.** Estado del partido, los dos equipos con su logo y el marcador. Si el partido está en juego, añade quién batea y quién lanza, y en pantallas anchas el diamante de bases con el conteo y los outs.

**Expandida.** Cuatro datos por equipo, todos anteriores a ese partido:

| Dato | Contenido |
|---|---|
| Racha | La racha con la que llegaba el equipo |
| Desglose | Hasta cinco partidos, del más reciente al más antiguo |
| Carreras | Promedio de carreras de sus últimos 3 partidos |
| OPS | OPS de sus últimos 3 partidos |

Los últimos 3 se cuentan por partidos, no por días. Cuando no hay partidos anteriores, el valor se muestra atenuado.

## 6. Lanzadores

Lanzador que se muestra:

| Estado del partido | Lanzador |
|---|---|
| En juego | El que ocupa el montículo en cada equipo. Si la API no lo publica, el abridor |
| Programado, Final, Suspendido, Pospuesto | El abridor anunciado. Sin anunciar: «Por anunciar» |

Datos de cada lanzador, también anteriores a ese partido:

| Métrica | Lecturas |
|---|---|
| Récord | Temp: ganados-perdidos de la temporada. Vs R: de toda la carrera contra ese rival |
| ERA | Últ 3: sus últimas 3 salidas. Vs R: de por vida contra ese rival |
| WHIP | Las mismas dos lecturas que la ERA |

La carrera contra el rival comprende todas las temporadas del lanzador, sin truncar. Sin salidas registradas, el récord es 0-0 y las demás métricas aparecen como N/A. Si nunca ha enfrentado al rival, las lecturas contra el rival aparecen como N/A. Con menos de 3 salidas, se calcula con las disponibles.

## 7. Casos especiales de partidos

| Situación | Comportamiento |
|---|---|
| Doblete, dos partidos el mismo día | Cuentan como dos partidos separados |
| Pospuesto | No cuenta |
| Suspendido y terminado antes de la fecha | Cuenta |
| Suspendido sin terminar | No cuenta |
| Partido listado dos veces por la API | Cuenta una sola vez |

## 8. Actualización y tiempos

- Mientras hay algún partido en juego, la aplicación consulta de nuevo cada 20 segundos. Sin partidos en juego, no consulta.
- Con la pestaña en segundo plano no se consulta; al volver a ella, se actualiza.
- El detalle de una tarjeta abierta se consulta de nuevo solo cuando cambia el lanzador vigente.
- Una consulta sin respuesta se interrumpe a los 15 segundos y muestra el motivo junto a un botón para repetirla. El servidor se rinde antes, a los 12 segundos.
- El navegador conserva lo ya consultado durante un minuto.

## 9. Redondeos

Los promedios se calculan con los datos crudos y se redondean al final, con el medio hacia arriba.

| Dato | Decimales |
|---|---|
| PCT y OPS | 3, sin el cero inicial: .568 |
| ERA y WHIP | 2 |
| Carreras y PA | 1 |
| G-P y racha | Enteros |