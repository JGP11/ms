package domain

import (
	"testing"
	"time"
)

func mustFecha(t *testing.T, s string) time.Time {
	t.Helper()
	fecha, err := time.Parse("2006-01-02", s)
	if err != nil {
		t.Fatalf("Error parseando fecha %q: %v", s, err)
	}
	return fecha
}

// La ventana cuenta hacia atrás desde el día anterior a la fecha elegida: 7 días son
// de D−7 a D−1, y el día elegido nunca entra.
func TestFiltrarPorVentanaTemporal(t *testing.T) {
	fechaSel := mustFecha(t, "2026-09-11")
	partidos := []Partido{
		{Fecha: mustFecha(t, "2026-09-01")},
		{Fecha: mustFecha(t, "2026-09-04")},
		{Fecha: mustFecha(t, "2026-09-05")},
		{Fecha: mustFecha(t, "2026-09-06")},
		{Fecha: mustFecha(t, "2026-09-07")},
		{Fecha: mustFecha(t, "2026-09-08")},
		{Fecha: mustFecha(t, "2026-09-09")},
		{Fecha: mustFecha(t, "2026-09-11")},
		{Fecha: mustFecha(t, "2026-09-12")},
	}

	tiene := func(filtrados []Partido, dia string) bool {
		for _, p := range filtrados {
			if p.Fecha.Equal(mustFecha(t, dia)) {
				return true
			}
		}
		return false
	}

	casos := []struct {
		nombre   string
		ventana  VentanaTemporal
		dia      string
		incluido bool
	}{
		{"V1: 7 días incluye 09-04 (primer día de la ventana)", Ventana7Dias, "2026-09-04", true},
		{"V2: 7 días excluye 09-01 (anterior a la ventana)", Ventana7Dias, "2026-09-01", false},
		{"V3: 7 días excluye 09-11 (el día elegido)", Ventana7Dias, "2026-09-11", false},
		{"V4: 5 días excluye 09-05", Ventana5Dias, "2026-09-05", false},
		{"V5: 3 días excluye 09-07", Ventana3Dias, "2026-09-07", false},
		{"V6: temporada excluye 09-12 (posterior)", VentanaTemporada, "2026-09-12", false},
		{"V7: temporada excluye 09-11 (el día elegido)", VentanaTemporada, "2026-09-11", false},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			got := FiltrarPorVentanaTemporal(partidos, c.ventana, fechaSel)
			if tiene(got, c.dia) != c.incluido {
				t.Errorf("día %s: incluido = %v, want %v", c.dia, tiene(got, c.dia), c.incluido)
			}
		})
	}
}

func TestFiltrarPorBacktesting(t *testing.T) {
	fechaSel := mustFecha(t, "2026-09-11")
	partidos := []Partido{
		{Fecha: mustFecha(t, "2026-09-10")},
		{Fecha: mustFecha(t, "2026-09-11")},
		{Fecha: mustFecha(t, "2026-09-12")},
	}
	got := FiltrarPorBacktesting(partidos, fechaSel)
	if len(got) != 1 {
		t.Fatalf("esperaba 1 partido (el anterior a la fecha), got %d", len(got))
	}
	if dia := got[0].Fecha.Day(); dia != 10 {
		t.Errorf("el partido conservado es el día %d, want 10", dia)
	}
}

func TestObtenerUltimosNPartidos(t *testing.T) {
	fechaSel := mustFecha(t, "2026-09-09")
	equipoID := 1
	partidos := []Partido{
		{ID: 1, Fecha: mustFecha(t, "2026-09-01"), Local: Equipo{ID: equipoID}, Visitante: Equipo{ID: 2}, Estado: EstadoFinal},
		{ID: 2, Fecha: mustFecha(t, "2026-09-03"), Local: Equipo{ID: 2}, Visitante: Equipo{ID: equipoID}, Estado: EstadoFinal},
		{ID: 3, Fecha: mustFecha(t, "2026-09-05"), Local: Equipo{ID: equipoID}, Visitante: Equipo{ID: 3}, Estado: EstadoFinal},
		{ID: 4, Fecha: mustFecha(t, "2026-09-07"), Local: Equipo{ID: 3}, Visitante: Equipo{ID: equipoID}, Estado: EstadoFinal},
		{ID: 5, Fecha: mustFecha(t, "2026-09-09"), Local: Equipo{ID: equipoID}, Visitante: Equipo{ID: 2}, Estado: EstadoFinal},
		{ID: 6, Fecha: mustFecha(t, "2026-09-12"), Local: Equipo{ID: equipoID}, Visitante: Equipo{ID: 2}, Estado: EstadoFinal},
	}

	t.Run("N1: ultimos 3", func(t *testing.T) {
		got := ObtenerUltimosNPartidos(partidos, equipoID, 3, fechaSel)
		if len(got) != 3 {
			t.Fatalf("esperaba 3, got %d", len(got))
		}
		want := []int{4, 3, 2}
		for i, p := range got {
			if p.ID != want[i] {
				t.Errorf("pos %d: ID = %d, want %d", i, p.ID, want[i])
			}
		}
	})

	t.Run("N2: ultimos 5, solo hay 4 anteriores a la fecha", func(t *testing.T) {
		got := ObtenerUltimosNPartidos(partidos, equipoID, 5, fechaSel)
		if len(got) != 4 {
			t.Fatalf("esperaba 4, got %d", len(got))
		}
		want := []int{4, 3, 2, 1}
		for i, p := range got {
			if p.ID != want[i] {
				t.Errorf("pos %d: ID = %d, want %d", i, p.ID, want[i])
			}
		}
	})

	t.Run("N3: pedir 10, solo 4 disponibles", func(t *testing.T) {
		got := ObtenerUltimosNPartidos(partidos, equipoID, 10, fechaSel)
		if len(got) != 4 {
			t.Fatalf("esperaba 4, got %d", len(got))
		}
	})
}
