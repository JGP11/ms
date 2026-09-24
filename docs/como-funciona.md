# Cómo funciona

Recorrido de la información: por dónde pasa, qué hace cada pieza y de dónde sale cada número.

## 1. Dos procesos

| Proceso | Qué es | Qué hace |
|---|---|---|
| Backend | Un binario de Go | Contiene las reglas y es el único que consulta la MLB Stats API |
| Frontend | Archivos estáticos de React | Solo consume los endpoints del backend |

En desarrollo son dos procesos: el servidor en el puerto 8080 y el entorno de Vite en el 5173, con un proxy que redirige `/api` al servidor. En producción hay uno solo: el servidor entrega también la web compilada, y así la web y la API comparten origen.

## 2. Las cuatro capas del backend

| Capa | Carpeta | Responsabilidad |
|---|---|---|
| Dominio | `internal/domain` | Entidades y cálculos. Funciones puras, sin acceso a datos ni a red |
| Casos de uso | `internal/usecase` | Orquestan: piden datos, aplican las reglas y devuelven el resultado |
| Adaptadores | `internal/adapter` | Traducen entre el exterior y el interior: HTTP en `handler` y `dto`, MLB Stats API en `mlbapi` |
| Infraestructura | `internal/infrastructure` | Servidor HTTP, caché y entrega de archivos estáticos |

La dependencia apunta siempre hacia dentro: el dominio no conoce ninguna otra capa, y los casos de uso no conocen ni HTTP ni la MLB. El mapa de dependencias entre archivos está en [arquitectura](arquitectura.md).

## 3. Los puertos

En `usecase/ports.go` hay cuatro interfaces: equipos, partidos, estadísticas de equipo y estadísticas de lanzador.

- Las implementa el cliente de la MLB.
- Las envuelve la caché, que es un decorador: recibe las mismas llamadas, responde desde memoria cuando puede y deja pasar el resto.
- Los casos de uso piden «los equipos de la liga» o «las salidas de este lanzador» sin saber de dónde vienen. Por eso cambiar la fuente de datos no obliga a tocar las reglas.

## 4. El viaje de un dato

Ejemplo: la pantalla de posiciones, para una fecha de la temporada 2025.

1. El frontend llama a `/api/posiciones` con la liga, la fecha, la ventana y la temporada, que deduce de la fecha.
2. El handler valida los parámetros y llama al caso de uso.
3. El caso de uso pide los equipos de la liga y el calendario completo de la temporada. La caché responde de memoria si ya los tiene; si no, el cliente consulta la MLB y el mapeador convierte la respuesta en entidades del dominio.
4. El caso de uso reparte los partidos por equipo, descarta los posteriores a la fecha elegida y aplica la ventana temporal.
5. Las funciones del dominio calculan cada columna: ganados y perdidos, porcentaje, partidos atrás, racha y balance como local y visitante.
6. Si la ventana es la temporada, se consulta además la clasificación oficial para las insignias.
7. El handler convierte el resultado en JSON y lo devuelve.

El detalle de una tarjeta de partido sigue el mismo camino, pero se pide solo al abrirla, porque es la parte costosa: lee el registro de partidos de ambos equipos y las salidas de ambos lanzadores.

## 5. La caché

Vive en memoria del proceso y se apoya en dos mecanismos:

- **Tiempo de vida por tipo de dato.** Los partidos de hoy cambian a cada momento; los de una fecha pasada, no.
- **Vuelo único.** Si varias peticiones coinciden en el mismo cálculo, solo una consulta a la MLB y las demás esperan ese mismo resultado.

| Dato | Tiempo de vida |
|---|---|
| Equipos de la liga | 24 horas |
| Partidos de la fecha de hoy | 30 segundos |
| Partidos de una fecha pasada | 10 minutos |
| Calendario de la liga en la temporada en curso | 15 minutos |
| Registro de partidos de un equipo | 30 minutos |
| Salidas de un lanzador | 30 minutos |
| Clasificación oficial para las insignias | 30 minutos |
| Temporadas de la carrera de un lanzador | 24 horas |
| Cualquier dato de una temporada ya terminada | 24 horas |

Los datos de una temporada cerrada nunca cambian, así que se conservan un día entero. El calendario de la liga se guarda entero de una sola consulta: cambiar de fecha o de ventana no vuelve a consultar la MLB.

## 6. El frontend

Cada pantalla tiene su propio hook de datos, construido sobre TanStack Query.

- La clave de la consulta incluye liga, temporada, fecha y ventana: cambiar cualquiera de ellos pide datos nuevos.
- Mientras existe algún partido en juego, la lista de partidos se vuelve a pedir cada 20 segundos. Sin partidos en juego, no se consulta.
- La consulta se corta a los 15 segundos y muestra el motivo junto a un botón para repetirla.
- Si la fecha no tiene partidos, la pantalla lo indica.
- El detalle de una tarjeta se pide al abrirla, y solo se vuelve a pedir cuando cambia el lanzador vigente.
- El navegador conserva durante un minuto lo que ya consultó.

## 7. Los dos modos del servidor

| `WEB_DIR` | Comportamiento |
|---|---|
| Vacío | Atiende solo la API. Es el modo de desarrollo, donde la web la sirve Vite |
| Con una carpeta | Entrega la web compilada y la API. Es el modo de producción |

En el segundo modo, las rutas de la API tienen prioridad sobre los archivos: una dirección de la API que no existe responde un error, no la página de la aplicación. Las rutas del navegador, en cambio, reciben siempre la página principal, y es el propio navegador quien resuelve qué mostrar.