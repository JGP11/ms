# MS — Estadísticas MLB

Aplicación web para consultar, en español, las posiciones y los partidos del día de las Grandes Ligas.

## Descripción

Dos pantallas:

- **Posiciones**: tabla general y por división, con récord, porcentaje, partidos atrás, racha y balance como local y como visitante. La ventana temporal puede ser la temporada completa o los últimos 7, 5 o 3 días.
- **Partidos del día**: una tarjeta por partido, con equipos, estado, hora y marcador. Al expandirla se muestran las estadísticas de cada equipo y las de su lanzador. Mientras hay algún partido en juego, la información se actualiza cada 20 segundos.

Los datos proceden de la MLB Stats API, de acceso público y sin claves.

## Tecnología

| Parte | Tecnología |
|---|---|
| Backend | Go 1.23 con Clean Architecture. Sin dependencias externas |
| Frontend | React 19, Vite, TypeScript, Tailwind 4 y TanStack Query |

## Puesta en marcha

Backend (puerto 8080):

```bash
cd backend
go run ./cmd/server/
```

Frontend (puerto 5173):

```bash
cd frontend
npm install
npm run dev
```

La aplicación queda disponible en <http://localhost:5173>.

## Pruebas

```bash
cd backend  && go test ./...
cd frontend && npx tsc --noEmit && npx eslint src
```

## Despliegue

Se publica como un único servicio en Render: el propio servidor entrega la web compilada y la API. La configuración está en `render.yaml`.

## Aviso

Los datos y las marcas de Major League Baseball pertenecen a sus titulares. Proyecto de carácter personal y sin ánimo de lucro.