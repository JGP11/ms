package mlbapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/iosif/ms-backend/internal/domain"
)

// responderMinimo devuelve JSON válido y vacío para cada endpoint.
func responderMinimo(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	switch {
	case r.URL.Path == "/teams":
		_, _ = w.Write([]byte(`{"teams":[]}`))
	case r.URL.Path == "/schedule":
		_, _ = w.Write([]byte(`{"dates":[]}`))
	case strings.HasPrefix(r.URL.Path, "/teams/"), strings.HasPrefix(r.URL.Path, "/people/"):
		_, _ = w.Write([]byte(`{"stats":[]}`))
	default:
		_, _ = w.Write([]byte(`{}`))
	}
}

func TestConstruccionDeURLs(t *testing.T) {
	var mu sync.Mutex
	var urls []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		urls = append(urls, r.URL.String())
		mu.Unlock()
		responderMinimo(w, r)
	}))
	defer srv.Close()

	c := NewClient(srv.URL)
	c.backoff = time.Millisecond
	ctx := context.Background()
	fecha := time.Date(2026, 9, 11, 0, 0, 0, 0, time.UTC)

	if _, err := c.ObtenerEquiposLiga(ctx, domain.LigaAL, 2026); err != nil {
		t.Fatal(err)
	}
	if _, err := c.ObtenerPartidosPorFecha(ctx, 2026, fecha); err != nil {
		t.Fatal(err)
	}
	if _, err := c.ObtenerPartidosLiga(ctx, domain.LigaAL, 2026); err != nil {
		t.Fatal(err)
	}
	if _, err := c.ObtenerGameLogEquipo(ctx, 141, 2025); err != nil {
		t.Fatal(err)
	}
	if _, err := c.ObtenerSalidasPitcher(ctx, 608337, 2025); err != nil {
		t.Fatal(err)
	}

	todas := strings.Join(urls, "\n")
	casos := []struct {
		nombre string
		sub    string
	}{
		{"U1: equipos con temporada", "season=2026"},
		{"U1: partidos por fecha", "date=2026-09-11"},
		{"U1: partidos por liga", "leagueId=103"},
		{"U3: gameLog de equipo", "stats=gameLog"},
		{"U3: grupo bateo", "group=hitting"},
		{"U4: stats de pitcher", "group=pitching"},
		{"U4: temporada de pitcher", "season=2025"},
	}
	for _, c := range casos {
		if !strings.Contains(todas, c.sub) {
			t.Errorf("%s: no se encontró %q en las URLs:\n%s", c.nombre, c.sub, todas)
		}
	}
}

func TestObtenerTemporadasCarrera(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Query().Get("stats") == "yearByYear" {
			_, _ = w.Write([]byte(`{"stats":[{"splits":[{"season":"2024"},{"season":"2025"},{"season":"2025"}]}]}`))
			return
		}
		_, _ = w.Write([]byte(`{"stats":[]}`))
	}))
	defer srv.Close()

	c := NewClient(srv.URL)
	c.backoff = time.Millisecond

	temporadas, err := c.ObtenerTemporadasCarrera(context.Background(), 608337)
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if len(temporadas) != 2 {
		t.Fatalf("temporadas = %v, want 2 únicas", temporadas)
	}
}

func TestManejoDeErroresYReintentos(t *testing.T) {
	ctx := context.Background()

	t.Run("E1: 404 no reintenta", func(t *testing.T) {
		intentos := 0
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			intentos++
			w.WriteHeader(http.StatusNotFound)
		}))
		defer srv.Close()
		c := NewClient(srv.URL)
		c.backoff = time.Millisecond

		if _, err := c.ObtenerEquiposLiga(ctx, domain.LigaAL, 2026); err == nil {
			t.Error("esperaba error con 404")
		}
		if intentos != 1 {
			t.Errorf("intentos = %d, want 1 (404 no debe reintentar)", intentos)
		}
	})

	t.Run("E2/R2: 500 reintenta hasta agotar", func(t *testing.T) {
		intentos := 0
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			intentos++
			w.WriteHeader(http.StatusInternalServerError)
		}))
		defer srv.Close()
		c := NewClient(srv.URL)
		c.backoff = time.Millisecond

		if _, err := c.ObtenerEquiposLiga(ctx, domain.LigaAL, 2026); err == nil {
			t.Error("esperaba error tras agotar reintentos")
		}
		if intentos != c.maxRetries+1 {
			t.Errorf("intentos = %d, want %d", intentos, c.maxRetries+1)
		}
	})

	t.Run("R1: falla una vez y luego responde 200", func(t *testing.T) {
		intentos := 0
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			intentos++
			if intentos == 1 {
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			responderMinimo(w, r)
		}))
		defer srv.Close()
		c := NewClient(srv.URL)
		c.backoff = time.Millisecond

		if _, err := c.ObtenerEquiposLiga(ctx, domain.LigaAL, 2026); err != nil {
			t.Fatalf("esperaba éxito tras reintento: %v", err)
		}
		if intentos != 2 {
			t.Errorf("intentos = %d, want 2", intentos)
		}
	})

	t.Run("E4: JSON malformado devuelve error", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte("{no json"))
		}))
		defer srv.Close()
		c := NewClient(srv.URL)
		c.backoff = time.Millisecond

		if _, err := c.ObtenerEquiposLiga(ctx, domain.LigaAL, 2026); err == nil {
			t.Error("esperaba error de parsing")
		}
	})

	t.Run("E5: respuesta vacía no rompe", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(responderMinimo))
		defer srv.Close()
		c := NewClient(srv.URL)
		c.backoff = time.Millisecond

		equipos, err := c.ObtenerEquiposLiga(ctx, domain.LigaAL, 2026)
		if err != nil {
			t.Fatalf("error inesperado: %v", err)
		}
		if len(equipos) != 0 {
			t.Errorf("esperaba 0 equipos, got %d", len(equipos))
		}
	})

	t.Run("E3: timeout devuelve error", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			time.Sleep(200 * time.Millisecond)
			responderMinimo(w, r)
		}))
		defer srv.Close()
		c := NewClient(srv.URL)
		c.backoff = time.Millisecond
		c.httpClient.Timeout = 30 * time.Millisecond

		if _, err := c.ObtenerEquiposLiga(ctx, domain.LigaAL, 2026); err == nil {
			t.Error("esperaba error por timeout")
		}
	})
}
