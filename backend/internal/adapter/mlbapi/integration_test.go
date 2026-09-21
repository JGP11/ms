//go:build integration

// Tests de integración contra la MLB Stats API real.
// Se ejecutan con: go test -tags integration ./internal/adapter/mlbapi/...
package mlbapi

import (
	"context"
	"testing"
	"time"

	"github.com/iosif/ms-backend/internal/domain"
)

func clienteReal() *Client {
	return NewClient(BaseURL)
}

func TestIntegracionObtenerEquiposLiga(t *testing.T) {
	equipos, err := clienteReal().ObtenerEquiposLiga(context.Background(), domain.LigaAL, 2025)
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	if len(equipos) != 15 {
		t.Errorf("esperaba 15 equipos en AL, got %d", len(equipos))
	}
	for _, e := range equipos {
		if e.Liga != domain.LigaAL {
			t.Errorf("equipo %d no es de AL", e.ID)
		}
		if e.Division == "" {
			t.Errorf("equipo %d sin división", e.ID)
		}
		if e.Color == "" || e.LogoURL == "" || e.Abreviatura == "" {
			t.Errorf("equipo %d con datos incompletos: %+v", e.ID, e)
		}
	}
}

func TestIntegracionObtenerPartidosPorFecha(t *testing.T) {
	fecha := time.Date(2025, 7, 4, 0, 0, 0, 0, time.UTC)
	partidos, err := clienteReal().ObtenerPartidosPorFecha(context.Background(), 2025, fecha)
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	if len(partidos) == 0 {
		t.Fatal("esperaba al menos un partido el 2025-07-04")
	}
	for _, p := range partidos {
		if p.Local.ID == 0 || p.Visitante.ID == 0 {
			t.Errorf("partido %d sin equipos", p.ID)
		}
	}
}

func TestIntegracionObtenerGameLogEquipo(t *testing.T) {
	resultados, err := clienteReal().ObtenerGameLogEquipo(context.Background(), 141, 2025)
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	if len(resultados) == 0 {
		t.Fatal("esperaba registros de gameLog")
	}
	if resultados[0].AB == 0 {
		t.Errorf("registro sin turnos al bate: %+v", resultados[0])
	}
}

func TestIntegracionObtenerSalidasPitcher(t *testing.T) {
	salidas, err := clienteReal().ObtenerSalidasPitcher(context.Background(), 608337, 2025)
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	if len(salidas) == 0 {
		t.Fatal("esperaba salidas")
	}
	if salidas[0].Fecha.IsZero() {
		t.Error("la salida debería tener fecha para poder aplicar backtesting")
	}
	if salidas[0].RivalID == 0 {
		t.Error("la salida debería tener rival")
	}
}

func TestIntegracionObtenerTemporadasCarrera(t *testing.T) {
	temporadas, err := clienteReal().ObtenerTemporadasCarrera(context.Background(), 608337)
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	if len(temporadas) < 2 {
		t.Errorf("esperaba varias temporadas de carrera, got %v", temporadas)
	}
}
