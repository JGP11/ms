# Arquitectura

**Versión:** 1.0

Este documento tiene dos partes: **el mapa completo de dependencias** de cada archivo y la **explicación de qué hace cada uno**.

Las flechas significan «depende de» (lo importa). En Go la unidad de dependencia es el **paquete**, porque los archivos de un mismo paquete comparten todo entre sí; en TypeScript la unidad es el **archivo**.

---

## 1. La regla que gobierna todo

Las dependencias apuntan **siempre hacia dentro**:

```
cmd/server  →  adaptadores  →  casos de uso  →  dominio
                infraestructura  ↗
```

- El **dominio** no depende de nadie: ni de HTTP, ni de la MLB, ni de la caché. Son entidades y funciones puras.
- Los **casos de uso** dependen solo del dominio. Piden lo que necesitan a través de **puertos** (interfaces), sin saber quién los implementa.
- Los **adaptadores** y la **infraestructura** dependen de los casos de uso y del dominio. Ahí viven HTTP, el cliente de MLB y la caché.
- **`main.go`** conoce a todos y los conecta. Es el único que sabe qué implementación concreta usa cada puerto.

Por eso el cliente de MLB se puede cambiar por otra fuente de datos, o la caché quitarse, sin tocar el dominio ni los casos de uso.

---

## 2. Dependencias del backend

Todas las dependencias internas entre los 8 paquetes y los 25 archivos:

```mermaid
flowchart TD
    main["cmd/server<br/>main.go"]

    subgraph anillo4["Infraestructura (anillo 4)"]
        server["infrastructure/server<br/>router.go · estaticos.go"]
        cache["infrastructure/cache<br/>cache.go · repositorios.go"]
    end

    subgraph anillo3["Adaptadores (anillo 3)"]
        handler["adapter/handler<br/>posiciones.go · partidos_del_dia.go · respuesta.go"]
        dto["adapter/dto<br/>posiciones.go · partidos.go"]
        mlbapi["adapter/mlbapi<br/>client.go · mapper.go · colors.go"]
    end

    subgraph anillo2["Casos de uso (anillo 2)"]
        usecase["usecase<br/>ports.go · posiciones.go · partidos_del_dia.go"]
    end

    subgraph anillo1["Dominio (anillo 1)"]
        domain["domain<br/>equipo.go · partido.go · pitcher.go · playoffs.go<br/>value_objects.go · filtrado.go<br/>calculos_posiciones.go · calculos_partidos.go · calculos_pitcher.go"]
    end

    main --> server
    main --> handler
    main --> mlbapi
    main --> cache
    main --> usecase

    server --> handler

    handler --> dto
    handler --> usecase
    handler --> domain

    dto --> usecase
    dto --> domain

    mlbapi --> usecase
    mlbapi --> domain

    cache --> usecase
    cache --> domain

    usecase --> domain
```

**No hay ninguna dependencia externa:** el backend usa solo la biblioteca estándar de Go (`net/http`, `encoding/json`, `time`, `sort`, `sync`…). Eso se ve en `backend/go.mod`, que no declara ninguna librería de terceros.

---

## 3. Dependencias del frontend

Todas las dependencias entre los 26 archivos, más las librerías externas:

```mermaid
flowchart TD
    indexhtml["index.html"]
    main["src/main.tsx"]
    app["src/App.tsx"]
    css["src/index.css"]

    subgraph paginas["Páginas"]
        pPos["pages/Posiciones.tsx"]
        pPar["pages/PartidosDelDia.tsx"]
    end

    subgraph componentes["Componentes"]
        cNav["NavBar.tsx"]
        cBarra["BarraFiltros.tsx"]
        cSel["SelectorFecha.tsx"]
        cTabla["TablaPosiciones.tsx"]
        cTarj["TarjetaPartido.tsx"]
        cBadge["BadgeRacha.tsx"]
        cDiam["Diamante.tsx"]
        cLey["LeyendaAcceso.tsx"]
        cBtn["BotonReintentar.tsx"]
        cCols["columnasPosiciones.ts"]
        cOpc["opcionesFiltros.ts"]
    end

    subgraph datos["Datos, tipos y utilidades"]
        aIdx["api/index.ts"]
        aPar["api/partidos.ts"]
        aPos["api/posiciones.ts"]
        aCli["api/cliente.ts"]
        tIdx["types/index.ts"]
        tPar["types/partidos.ts"]
        tPos["types/posiciones.ts"]
        uFec["utils/fecha.ts"]
        uErr["utils/error.ts"]
    end

    subgraph libs["Librerías externas"]
        react["react"]
        reactdom["react-dom"]
        router["react-router-dom"]
        query["@tanstack/react-query"]
        icons["@heroicons/react"]
        tw["tailwindcss"]
    end

    indexhtml --> main
    main --> app
    main --> css
    main --> react
    main --> reactdom
    main --> router
    main --> query
    css --> tw

    app --> cNav
    app --> pPos
    app --> pPar
    app --> router

    pPos --> aIdx
    pPos --> cBarra
    pPos --> cBtn
    pPos --> cLey
    pPos --> cTabla
    pPos --> cCols
    pPos --> tIdx
    pPos --> uFec
    pPos --> uErr
    pPos --> router

    pPar --> aIdx
    pPar --> cBtn
    pPar --> cSel
    pPar --> cTarj
    pPar --> uFec
    pPar --> uErr
    pPar --> router

    cTarj --> aIdx
    cTarj --> tIdx
    cTarj --> uFec
    cTarj --> cBadge
    cTarj --> cBtn
    cTarj --> cDiam
    cTarj --> react
    cTarj --> icons

    cTabla --> tIdx
    cTabla --> cBadge
    cTabla --> cCols

    cBarra --> cOpc
    cBarra --> cSel
    cBarra --> react

    cNav --> router
    cNav --> icons

    cSel --> icons
    cDiam --> tIdx
    cLey --> tIdx

    aIdx --> aPar
    aIdx --> aPos

    aPar --> aCli
    aPar --> tIdx
    aPar --> uFec
    aPar --> query

    aPos --> aCli
    aPos --> tIdx
    aPos --> uFec
    aPos --> query

    tIdx --> tPar
    tIdx --> tPos
```

**Sin dependencias internas:** `BadgeRacha.tsx`, `BotonReintentar.tsx`, `columnasPosiciones.ts`, `opcionesFiltros.ts`, `api/cliente.ts`, `types/partidos.ts`, `types/posiciones.ts`, `utils/fecha.ts` y `utils/error.ts` no importan ningún otro archivo del proyecto.

---

## 4. Qué hace cada archivo del backend

### `cmd/server/`

| Archivo | Qué hace |
|---|---|
| `main.go` | Punto de entrada. Crea el cliente de MLB, lo envuelve con la caché, arma los casos de uso, monta el enrutador y escucha en el puerto de `PORT`. |

### `internal/domain/` — reglas del béisbol, sin depender de nada

| Archivo | Qué hace |
|---|---|
| `equipo.go` | Entidad `Equipo`: identificador, nombre, abreviatura, liga, división, logo y color. |
| `partido.go` | Entidad `Partido` con su estado, marcador, pitchers y el `EstadoEnVivo` (bases, conteo, outs, inning). Incluye `ResultadoEquipo`, el bateo de un equipo en un partido. |
| `pitcher.go` | Entidades del lanzador: `Pitcher`, `SalidaPitcher` (una apertura concreta) y `StatsPitcher` (su agregado). |
| `playoffs.go` | Situación en la carrera por los playoffs: campeón de división (`z`), clasificado (`y`) y eliminado (`e`). |
| `value_objects.go` | Tipos con significado propio y validación: liga, división, estado del partido, ventana temporal y tipo de racha. |
| `filtrado.go` | Filtros de partidos: por ventana temporal (temporada / 7 / 5 / 3 días), por backtesting (nada posterior a la fecha) y «últimos N juegos». |
| `calculos_posiciones.go` | Cálculos de la tabla: ganados y perdidos, porcentaje, partidos atrás, racha, balance casa/visita y el formato de los promedios. |
| `calculos_partidos.go` | Cálculos del detalle de un partido: racha, promedio de carreras, OPS y sus agregados por ventana. |
| `calculos_pitcher.go` | Cálculos del lanzador: ERA y WHIP a partir de sus salidas. |

### `internal/usecase/` — qué hace el sistema, sin saber cómo

| Archivo | Qué hace |
|---|---|
| `ports.go` | Los **puertos**: las interfaces que los casos de uso exigen a la infraestructura (equipos, partidos, estadísticas de equipo y de lanzador). |
| `posiciones.go` | Caso de uso de posiciones: pide el calendario de la liga de una sola vez, lo reparte por equipo, aplica la fecha y la ventana, calcula cada fila, los partidos atrás y las divisiones. |
| `partidos_del_dia.go` | Casos de uso de un día: la **lista** compacta (rápida) y el **detalle** de una tarjeta, con estadísticas de equipos y de lanzadores, incluido el agregado «Vs R» de toda la carrera. |

### `internal/adapter/` — la frontera con el mundo exterior

| Archivo | Qué hace |
|---|---|
| `handler/posiciones.go` | Adaptador HTTP de `GET /api/posiciones`: valida los parámetros, llama al caso de uso y responde JSON. |
| `handler/partidos_del_dia.go` | Adaptador HTTP de `GET /api/partidos` y de `GET /api/partidos/{id}/detalle`. |
| `handler/respuesta.go` | Utilidades de respuesta: escribir JSON y traducir los errores, con un mensaje propio cuando se agota el plazo de la consulta. |
| `dto/posiciones.go` | DTOs de salida de la tabla de posiciones. |
| `dto/partidos.go` | DTOs de salida de la lista de partidos y de su detalle. |
| `mlbapi/client.go` | Cliente de la MLB Stats API: construye las URLs, aplica tiempo máximo y reintentos con espera creciente. |
| `mlbapi/mapper.go` | Traduce el JSON de la MLB a entidades del dominio. Aquí se descartan los partidos repetidos que la API lista dos veces. |
| `mlbapi/colors.go` | Los colores de los 30 equipos y las URLs de logos y fotos de jugador (la API no los expone). |

### `internal/infrastructure/` — detalles técnicos

| Archivo | Qué hace |
|---|---|
| `cache/cache.go` | Caché en memoria con tiempo de vida por entrada y **vuelo único**: si varias peticiones coinciden en el mismo cálculo, solo una va al origen y las demás esperan ese resultado. |
| `cache/repositorios.go` | Decorador de los puertos: decide el tiempo de vida de cada dato (30 segundos para los partidos de hoy, 24 horas para una temporada cerrada, y así). |
| `server/router.go` | Las rutas, el CORS y el plazo máximo de cada petición. |
| `server/estaticos.go` | Sirve la web compilada desde el mismo servidor, con reserva a `index.html` para las rutas del SPA. Las rutas de la API quedan excluidas para que un endpoint inexistente responda 404. |

---

## 5. Qué hace cada archivo del frontend

### Raíz de `frontend/`

| Archivo | Qué hace |
|---|---|
| `index.html` | Página base: título, iconos, tipografía y el punto donde monta React. |
| `vite.config.ts` | Configuración de Vite, con el proxy de `/api` hacia el backend en desarrollo. |
| `package.json` / `package-lock.json` | Dependencias del frontend y sus versiones fijadas. |
| `tsconfig.json`, `tsconfig.app.json`, `tsconfig.node.json` | Configuración de TypeScript. |
| `eslint.config.js` / `.prettierrc` | Reglas del linter y del formato del código. |

### `src/`

| Archivo | Qué hace |
|---|---|
| `main.tsx` | Arranca React, configura TanStack Query (una sola reintento, media hora de caché) y monta el enrutador. |
| `App.tsx` | Las rutas de la aplicación y la barra de navegación. |
| `index.css` | Paleta y tipografía: los tokens de Tailwind 4. |

### `src/pages/`

| Archivo | Qué hace |
|---|---|
| `Posiciones.tsx` | Pantalla de posiciones: barra de filtros, tabla general con su leyenda, las tres divisiones y los estados de carga y error. |
| `PartidosDelDia.tsx` | Pantalla de partidos: calendario, lista de tarjetas y estados de carga y error. |

### `src/components/`

| Archivo | Qué hace |
|---|---|
| `NavBar.tsx` | Barra de navegación: el logo del proyecto y los iconos de las dos pantallas. |
| `BarraFiltros.tsx` | Filtros de ventana temporal, liga y fecha. |
| `SelectorFecha.tsx` | Selector de fecha, que no permite elegir días futuros. |
| `TablaPosiciones.tsx` | Tabla de posiciones; sirve tanto para la general como para las de división según las columnas que reciba. |
| `TarjetaPartido.tsx` | La tarjeta de un partido: cerrada (marcador y, si está en juego, diamante y conteo) y expandida (racha, OPS y lanzadores). |
| `Diamante.tsx` | Diamante de bases en SVG; las bases ocupadas se rellenan con el color del equipo que batea. |
| `BadgeRacha.tsx` | La píldora de la racha (`G3`, `P2`). |
| `LeyendaAcceso.tsx` | Leyenda que explica las insignias `z`, `y` y `e`. |
| `BotonReintentar.tsx` | Botón para repetir una consulta que falló. |
| `columnasPosiciones.ts` | Qué columnas usa la tabla general (G-P, PCT, PA, racha, casa, visita) y cuáles las de división. |
| `opcionesFiltros.ts` | Las opciones de ventana y de liga que muestra la barra de filtros. |

### `src/api/`

| Archivo | Qué hace |
|---|---|
| `index.ts` | Reexporta los hooks de datos para importarlos desde un solo sitio. |
| `cliente.ts` | Cliente HTTP único: corta la petición a los 15 segundos y traduce los errores a mensajes entendibles. |
| `posiciones.ts` | Hook de posiciones. Guarda el resultado según la fecha: una fecha pasada no se vuelve a pedir. |
| `partidos.ts` | Hooks de la lista y del detalle de un partido, con el refresco automático cada 20 segundos mientras haya algo en juego. |

### `src/types/` y `src/utils/`

| Archivo | Qué hace |
|---|---|
| `types/index.ts` | Reexporta los tipos. |
| `types/posiciones.ts` | Tipos de la respuesta de posiciones (espeja los DTO del backend). |
| `types/partidos.ts` | Tipos de la lista y del detalle de partidos, incluido el estado en vivo. |
| `utils/fecha.ts` | Fecha de hoy, texto del estado de un partido y detección de valores sin dato. |
| `utils/error.ts` | Extrae el mensaje de un error para mostrarlo. |

---

## 6. Qué hace cada archivo de la raíz

| Archivo | Qué hace |
|---|---|
| `README.md` | Presentación del proyecto: qué hace, cómo se ejecuta y cómo se despliega. |
| `ARQUITECTURA.md` | Este documento. |
| `Dockerfile` | Construye la imagen completa: compila la web con Node, compila el servidor con Go y los junta en una imagen mínima. |
| `.dockerignore` | Lo que no entra en la imagen (dependencias, artefactos y el historial de git). |
| `.gitignore` | Lo que no se versiona. |
| `render.yaml` | Describe el servicio para Render: Docker, plan gratuito, comprobación de salud en `/health`. |
| `backend/go.mod` | Módulo de Go y versión del lenguaje. No declara dependencias externas. |

---

## 7. Cómo se comporta en ejecución

Una petición de la pantalla de partidos, de principio a fin:

```mermaid
sequenceDiagram
    participant N as Navegador
    participant S as Servidor (router)
    participant H as Handler
    participant U as Caso de uso
    participant C as Caché
    participant M as Cliente MLB
    participant A as MLB Stats API

    N->>S: GET /api/partidos?fecha=…&temporada=…
    S->>H: ruta y plazo máximo de 12 s
    H->>U: ObtenerPartidosDelDia
    U->>C: partidos de esa fecha
    alt está en caché
        C-->>U: los datos guardados (0,03 s)
    else no está
        C->>M: consulta a la MLB
        M->>A: /schedule?date=…
        A-->>M: JSON
        M-->>C: entidades del dominio
        C-->>U: y se guarda con su tiempo de vida
    end
    U-->>H: partidos calculados
    H-->>S: DTO en JSON
    S-->>N: 200 OK
```