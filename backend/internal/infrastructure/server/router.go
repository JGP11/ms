package server

import (
	"context"
	"net/http"
	"time"

	"github.com/iosif/ms-backend/internal/adapter/handler"
)

// limitePeticion acota lo que puede durar una petición antes de rendirse. La MLB Stats
// API responde en uno o dos segundos; este margen existe para que una petición atascada
// falle con un mensaje, en lugar de dejar al usuario esperando sin fin.
const limitePeticion = 12 * time.Second

// NuevoRouter construye el enrutador con las rutas del sistema, CORS habilitado y,
// si dirWeb no está vacío, la web compilada servida desde el mismo origen que la API.
func NuevoRouter(
	posiciones *handler.PosicionesHandler,
	partidos *handler.PartidosDelDiaHandler,
	detalle *handler.DetallePartidoHandler,
	dirWeb string,
) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", salud)
	mux.Handle("/api/posiciones", posiciones)
	mux.Handle("/api/partidos", partidos)
	mux.Handle("/api/partidos/{id}/detalle", detalle)
	return conCORS(conLimiteDeTiempo(conEstaticos(dirWeb, mux)))
}

// conLimiteDeTiempo da a cada petición un plazo máximo de duración.
func conLimiteDeTiempo(siguiente http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx, cancelar := context.WithTimeout(r.Context(), limitePeticion)
		defer cancelar()
		siguiente.ServeHTTP(w, r.WithContext(ctx))
	})
}

func salud(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"status":"ok"}`))
}

// conCORS permite que el frontend en desarrollo consuma la API.
func conCORS(siguiente http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		siguiente.ServeHTTP(w, r)
	})
}
