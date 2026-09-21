package main

import (
	"log"
	"net/http"
	"os"

	"github.com/iosif/ms-backend/internal/adapter/handler"
	"github.com/iosif/ms-backend/internal/adapter/mlbapi"
	"github.com/iosif/ms-backend/internal/infrastructure/cache"
	"github.com/iosif/ms-backend/internal/infrastructure/server"
	"github.com/iosif/ms-backend/internal/usecase"
)

func main() {
	cliente := mlbapi.NewClient(mlbapi.BaseURL)
	repositorios := cache.Envolver(cliente)

	posiciones := usecase.NuevoObtenerPosiciones(repositorios, repositorios)
	handlerPosiciones := handler.NuevoPosicionesHandler(posiciones)

	partidos := usecase.NuevoObtenerPartidosDelDia(repositorios, repositorios, repositorios)
	handlerPartidos := handler.NuevoPartidosDelDiaHandler(partidos)
	handlerDetalle := handler.NuevoDetallePartidoHandler(partidos)

	// WEB_DIR apunta a la web compilada. En producción el mismo servidor sirve la web
	// y la API; en desarrollo va vacío y la web la sirve el servidor de Vite.
	dirWeb := os.Getenv("WEB_DIR")
	router := server.NuevoRouter(handlerPosiciones, handlerPartidos, handlerDetalle, dirWeb)

	addr := ":" + puerto()
	log.Printf("Servidor escuchando en http://localhost%s\n", addr)
	if dirWeb != "" {
		log.Printf("Sirviendo la web desde %s\n", dirWeb)
	}
	if err := http.ListenAndServe(addr, router); err != nil {
		log.Fatalf("Error al iniciar el servidor: %v", err)
	}
}

// puerto devuelve el puerto de escucha: el que asigna el alojamiento en la variable
// PORT, o el 8080 del entorno de desarrollo.
func puerto() string {
	if puerto := os.Getenv("PORT"); puerto != "" {
		return puerto
	}
	return "8080"
}
