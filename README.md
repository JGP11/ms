<p align="center">
  <img src="frontend/public/apple-touch-icon.png" alt="MS" width="96">
</p>

<h1 align="center">MS — Estadísticas MLB</h1>

<p align="center">
  Consulta de posiciones y partidos del día de las Grandes Ligas, en español,
  con las estadísticas calculadas hasta la fecha que elijas.
</p>

Proyecto personal, para compartir con amigos. Sin registro, sin login y sin ánimo de lucro.

---

## Qué hace

| Pantalla | Qué ofrece |
|---|---|
| **Posiciones** | Tabla general y por división, con ventana de temporada completa o de 7, 5 o 3 días: récord, porcentaje, partidos atrás, racha y balance en casa y de visita. Las insignias **z / y / e** marcan quién ya ganó su división, quién está clasificado y quién está eliminado. |
| **Partidos del día** | Una tarjeta por partido, con equipos, marcador y hora. En los que están en juego, además el **diamante de bases**, el conteo, los outs y quién batea y lanza. Al expandir la tarjeta: racha, promedio de carreras, OPS y los datos del lanzador —récord, ERA y WHIP, de la temporada y de por vida contra ese rival. |

Mientras hay un partido en juego, la pantalla se refresca sola cada 20 segundos.

## Reglas del producto

- **Solo temporada regular.** No entran postemporada ni juegos de exhibición.
- **La temporada sale de la fecha elegida:** al mirar un día de 2025 se ven los datos de 2025 hasta ese día.
- **Backtesting:** la fecha elegida marca el **inicio** del periodo. Toda estadística se calcula con los partidos **anteriores** a ese día, sin incluir el propio día: así se ve con qué se llegó a esa fecha. Los partidos listados en la pantalla del día sí son los de esa fecha.
- **Ventanas de 7, 5 y 3 días** anteriores a la fecha (7 = de D−7 a D−1), y recalculan todas las columnas.
- En los partidos del día, los "últimos 3/5" son por **cantidad de juegos**, no por días.
- Promedios como se anotan en béisbol: PCT y OPS con 3 decimales y **sin el cero inicial** (`.568`), ERA y WHIP con 2.

## Cómo está hecho

| Parte | Tecnología |
|---|---|
| Backend | **Go 1.23** con Clean Architecture y **sin ninguna dependencia externa** (solo la biblioteca estándar) |
| Frontend | **React 19 + Vite + TypeScript + Tailwind 4 + TanStack Query** |
| Datos | **MLB Stats API**, pública y sin claves ni registro |
| Caché | En memoria, con tiempos de vida distintos según el dato |

El backend es el único que habla con la MLB; el frontend solo consume sus endpoints. El mapa completo de dependencias y la explicación de cada archivo están en [ARQUITECTURA.md](ARQUITECTURA.md).

## Ejecutarlo en local

```bash
# Terminal 1 — backend (queda en el puerto 8080)
cd backend
go run ./cmd/server/

# Terminal 2 — frontend (queda en el 5173, con proxy a /api)
cd frontend
npm install
npm run dev
```

Abrir <http://localhost:5173>.

Si aparece `address already in use`: `pkill -f "cmd/server"`.

## Desplegarlo gratis

El repositorio trae todo lo necesario para publicarlo en **Render** como un solo servicio: el mismo servidor entrega la web compilada y la API.

1. Crear una cuenta en [render.com](https://render.com) (no pide tarjeta).
2. **New → Blueprint** y elegir este repositorio. Render lee `render.yaml`.
3. Esperar el primer build —unos minutos— y abrir la URL.

| Límite del plan gratuito | Valor |
|---|---|
| Inactividad | Se duerme a los 15 minutos; la primera visita puede tardar cerca de un minuto |
| Horas de instancia | 750 al mes |
| Memoria y CPU | 512 MB y menos de 1 CPU |

El servidor lee dos variables de entorno: `PORT` (la asigna Render) y `WEB_DIR`, la carpeta donde está la web compilada. Con `WEB_DIR` vacío atiende **solo** la API, que es el modo de desarrollo.

## Estructura

| Carpeta | Qué contiene |
|---|---|
| `backend/` | Servidor Go: dominio, casos de uso, adaptadores (MLB Stats API y HTTP) e infraestructura (servidor y caché) |
| `frontend/` | Aplicación React: páginas, componentes, hooks de datos, tipos y utilidades |

## Pruebas y verificación

```bash
cd backend  && go test ./... && go vet ./...
cd frontend && npx tsc --noEmit && npx eslint src && npm run build
```

## Aviso

Proyecto personal y sin ánimo de lucro. Los datos provienen de la MLB Stats API; las marcas y los datos de MLB pertenecen a Major League Baseball.