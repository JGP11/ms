# Guía de cambios

Recetas para los cambios habituales. Cada una indica los archivos que se tocan y en qué orden.

## Añadir una métrica a la tabla de posiciones

1. **El cálculo**, en el dominio: una función pura en `backend/internal/domain/calculos_posiciones.go`.
2. **Su prueba**, en el mismo paquete: un caso con datos conocidos y el resultado esperado.
3. **El campo en la fila**: se añade a `EquipoPosicion` en `backend/internal/usecase/posiciones.go` y se rellena al construir la fila.
4. **La salida**: el campo en `EquipoPosicionDTO`, en `backend/internal/adapter/dto/posiciones.go`, y su conversión.
5. **El tipo del frontend**: el mismo campo en `frontend/src/types/posiciones.ts`.
6. **La columna**: en `frontend/src/components/columnasPosiciones.ts` y su pintado en `TablaPosiciones.tsx`.
7. **La regla**: si la métrica tiene un significado discutible, se documenta en [reglas](reglas.md).

## Cambiar una fórmula

- Las fórmulas viven en `backend/internal/domain/`. Ninguna otra capa calcula.
- Se cambia la función junto con su prueba unitaria.
- Conviene comparar el resultado con la clasificación oficial de la MLB para la misma fecha: una discrepancia indica un error en la fórmula o en el filtrado por fecha.

## Añadir una pantalla

1. La página, en `frontend/src/pages/`.
2. La ruta, en `frontend/src/App.tsx`.
3. El enlace y el icono, en `frontend/src/components/NavBar.tsx`.
4. Los datos: un hook en `frontend/src/api/` y su tipo en `frontend/src/types/`.
5. Si hacen falta datos que el backend no ofrece, el recorrido va de dentro hacia fuera: el puerto en `backend/internal/usecase/ports.go`, el cliente en `backend/internal/adapter/mlbapi/client.go`, el caso de uso, el DTO y el handler.

## Cambiar un tiempo de caché

- La tabla de tiempos está en `backend/internal/infrastructure/cache/repositorios.go`.
- Los datos de una temporada cerrada se conservan 24 horas; los de la temporada en curso, minutos.
- Un tiempo más corto ofrece datos más frescos a cambio de más consultas a la MLB.

## Cambiar la frecuencia de actualización

- El intervalo está en `frontend/src/api/partidos.ts`.
- Debe ser menor o igual que el tiempo de caché de los partidos de hoy; en caso contrario, algunas consultas devuelven el mismo dato guardado.

## Tocar el diseño

- La paleta y la tipografía están en `frontend/src/index.css`.
- Los colores de los equipos no los publica la MLB: están en `backend/internal/adapter/mlbapi/colors.go`.

## Comprobar y publicar

```bash
cd backend  && go test ./... && go vet ./...
cd frontend && npx tsc --noEmit && npx eslint src && npm run build
```

- La publicación se describe en `render.yaml`: cada envío a la rama principal reconstruye el servicio.

## Regla general

Todo cambio de comportamiento lleva dos cosas: la prueba que lo fija y la actualización de [reglas](reglas.md) cuando cambia algo de lo que la aplicación promete.