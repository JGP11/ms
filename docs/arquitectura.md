# Arquitectura

Estructura del proyecto y dependencias entre sus partes. Los diagramas usan Mermaid y se dibujan al abrir el documento en GitHub.

## 1. El principio

Las dependencias apuntan **hacia dentro**: el dominio no conoce a nadie, los casos de uso conocen el dominio, y los adaptadores y la infraestructura conocen a los dos. `main.go` es la única pieza que conoce a todas.

De ahí se sigue lo importante: las reglas del béisbol se pueden leer, probar y cambiar sin levantar un servidor, y la fuente de datos puede sustituirse sin tocar las reglas.

## 2. El backend

```mermaid
flowchart TD
    main["cmd/server"]
    server["infrastructure/server"]
    handler["adapter/handler"]
    dto["adapter/dto"]
    mlbapi["adapter/mlbapi"]
    cache["infrastructure/cache"]
    usecase["usecase"]
    domain["domain"]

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

| Paquete | Contiene |
|---|---|
| `cmd/server` | El punto de entrada: arma las piezas y escucha |
| `internal/domain` | Entidades, objetos de valor y cálculos |
| `internal/usecase` | Casos de uso y puertos |
| `internal/adapter/handler` | Adaptación de HTTP |
| `internal/adapter/dto` | Forma de las respuestas en JSON |
| `internal/adapter/mlbapi` | Cliente de la MLB Stats API y traducción de sus datos |
| `internal/infrastructure/cache` | Caché en memoria, como decorador de los puertos |
| `internal/infrastructure/server` | Rutas, CORS, plazos y archivos estáticos |

El backend no declara ninguna dependencia externa: usa solo la biblioteca estándar de Go.

## 3. El frontend

```mermaid
flowchart TD
    html["index.html"] --> main["main.tsx"]
    main --> app["App.tsx"]
    main --> css["index.css"]

    app --> pages["pages/"]
    app --> navbar["components/NavBar.tsx"]

    pages --> api["api/"]
    pages --> components["components/"]
    pages --> types["types/"]
    pages --> utils["utils/"]

    api --> types
    api --> utils
    components --> types
    components --> utils
```

| Carpeta | Contiene |
|---|---|
| `src/pages/` | Las pantallas |
| `src/components/` | Piezas reutilizables: tablas, tarjetas, filtros |
| `src/api/` | Cliente HTTP y hooks de datos |
| `src/types/` | Tipos que espejan las respuestas del backend |
| `src/utils/` | Fechas y mensajes de error |

## 4. Reglas al escribir código

- **Nada de fuera entra en el dominio.** Si un cálculo necesita red, fechas del sistema o formato, no es un cálculo del dominio.
- **Los adaptadores traducen, no deciden.** Un handler no calcula; un mapeador no interpreta reglas.
- **Los casos de uso no conocen HTTP.** Piden datos por los puertos y devuelven resultados.
- **Una fuente de datos nueva se añade implementando los puertos**, sin tocar casos de uso ni dominio.