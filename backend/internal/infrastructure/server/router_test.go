package server

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/iosif/ms-backend/internal/adapter/handler"
)

func TestRouterSalud(t *testing.T) {
	router := NuevoRouter(&handler.PosicionesHandler{}, &handler.PartidosDelDiaHandler{}, &handler.DetallePartidoHandler{}, "")
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("código = %d, want 200", rec.Code)
	}
	if rec.Body.String() != `{"status":"ok"}` {
		t.Errorf("cuerpo = %q", rec.Body.String())
	}
}

func TestRouterCORS(t *testing.T) {
	router := NuevoRouter(&handler.PosicionesHandler{}, &handler.PartidosDelDiaHandler{}, &handler.DetallePartidoHandler{}, "")

	t.Run("CA9: responde con cabecera CORS", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/health", nil)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if rec.Header().Get("Access-Control-Allow-Origin") != "*" {
			t.Errorf("Allow-Origin = %q, want *", rec.Header().Get("Access-Control-Allow-Origin"))
		}
	})

	t.Run("CA9: responde al preflight OPTIONS", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodOptions, "/api/posiciones", nil)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusNoContent {
			t.Errorf("código = %d, want 204", rec.Code)
		}
		if rec.Header().Get("Access-Control-Allow-Methods") == "" {
			t.Error("falta Access-Control-Allow-Methods")
		}
	})
}

// --- Web compilada servida desde el mismo servidor ---

func TestConEstaticos(t *testing.T) {
	dir := t.TempDir()
	escribirArchivo(t, filepath.Join(dir, "index.html"), "PAGINA")
	escribirArchivo(t, filepath.Join(dir, "assets", "app.js"), "APP")

	// Fuera del directorio de la web: no debe servirse nunca.
	escribirArchivo(t, filepath.Join(filepath.Dir(dir), "secreto.txt"), "SECRETO")

	api := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte("API"))
	})
	router := conEstaticos(dir, api)

	casos := []struct {
		nombre string
		ruta   string
		cuerpo string
		codigo int
	}{
		{"W1: la raíz entrega la página", "/", "PAGINA", http.StatusOK},
		{"W2: una ruta del SPA entrega la página", "/posiciones", "PAGINA", http.StatusOK},
		{"W3: un archivo real se entrega tal cual", "/assets/app.js", "APP", http.StatusOK},
		{"W4: la API no queda tapada", "/api/posiciones", "API", http.StatusNotFound},
		{"W5: la salud no queda tapada", "/health", "API", http.StatusNotFound},
		{"W6: una ruta de API inventada no devuelve la página", "/api/inventada", "API", http.StatusNotFound},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			rec := pedirRuta(router, c.ruta)
			if rec.Code != c.codigo {
				t.Errorf("código = %d, want %d", rec.Code, c.codigo)
			}
			if !strings.Contains(rec.Body.String(), c.cuerpo) {
				t.Errorf("cuerpo = %q, want que contenga %q", rec.Body.String(), c.cuerpo)
			}
		})
	}

	t.Run("W7: la ruta no puede salir del directorio de la web", func(t *testing.T) {
		cuerpo := pedirRuta(router, "/../secreto.txt").Body.String()
		if strings.Contains(cuerpo, "SECRETO") {
			t.Error("la ruta escapó del directorio de la web")
		}
	})
}

func TestConEstaticosSinWeb(t *testing.T) {
	api := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("API"))
	})

	rec := pedirRuta(conEstaticos("", api), "/posiciones")
	if rec.Body.String() != "API" {
		t.Errorf("cuerpo = %q, want API (sin web no se sirve nada)", rec.Body.String())
	}
}

func pedirRuta(h http.Handler, ruta string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, ruta, nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func escribirArchivo(t *testing.T, ruta, contenido string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(ruta), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(ruta, []byte(contenido), 0o644); err != nil {
		t.Fatal(err)
	}
}
