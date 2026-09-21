// Package server expone el servidor HTTP: rutas, CORS, estáticos y límites.
package server

import (
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// conEstaticos sirve la web compilada desde dir, con reserva a index.html para las
// rutas del SPA. Con dir vacío no sirve nada: en desarrollo la web la sirve Vite y
// este servidor atiende solo la API.
func conEstaticos(dir string, api http.Handler) http.Handler {
	if dir == "" {
		return api
	}

	archivos := http.FileServer(http.Dir(dir))
	indice := filepath.Join(dir, "index.html")

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if esRutaDeAPI(r.URL.Path) {
			api.ServeHTTP(w, r)
			return
		}
		if existeArchivo(dir, r.URL.Path) {
			archivos.ServeHTTP(w, r)
			return
		}
		// Ruta del SPA, por ejemplo /posiciones: se entrega la página y el enrutador
		// del navegador resuelve el resto.
		http.ServeFile(w, r, indice)
	})
}

// esRutaDeAPI indica si la ruta pertenece al servidor y no a la web. Una ruta de la
// API que no existe debe responder 404, no la página del SPA.
func esRutaDeAPI(ruta string) bool {
	return ruta == "/health" || ruta == "/api" || strings.HasPrefix(ruta, "/api/")
}

// existeArchivo comprueba si la ruta corresponde a un archivo de la web compilada.
// La ruta se limpia antes de unirla al directorio, de modo que no pueda salir de él.
func existeArchivo(dir, ruta string) bool {
	limpia := path.Clean("/" + ruta)
	info, err := os.Stat(filepath.Join(dir, filepath.FromSlash(limpia)))
	return err == nil && !info.IsDir()
}
