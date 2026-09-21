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

	t.Run("V1: 7 dias incluye 09-05", func(t *testing.T) {
		got := FiltrarPorVentanaTemporal(partidos, Ventana7Dias, fechaSel)
		encontrado := false
		for _, p := range got {
			if p.Fecha.Equal(mustFecha(t, "2026-09-05")) {
				encontrado = true
			}
		}
		if !encontrado {
			t.Error("09-05 deberia estar incluido en ventana de 7 dias")
		}
	})

	t.Run("V2: 7 dias excluye 09-04", func(t *testing.T) {
		got := FiltrarPorVentanaTemporal(partidos, Ventana7Dias, fechaSel)
		for _, p := range got {
			if p.Fecha.Equal(mustFecha(t, "2026-09-04")) {
				t.Error("09-04 no deberia estar incluido en ventana de 7 dias")
			}
		}
	})

	t.Run("V3: 7 dias incluye 09-11", func(t *testing.T) {
		got := FiltrarPorVentanaTemporal(partidos, Ventana7Dias, fechaSel)
		encontrado := false
		for _, p := range got {
			if p.Fecha.Equal(mustFecha(t, "2026-09-11")) {
				encontrado = true
			}
		}
		if !encontrado {
			t.Error("09-11 deberia estar incluido en ventana de 7 dias")
		}
	})

	t.Run("V4: 5 dias excluye 09-06", func(t *testing.T) {
		got := FiltrarPorVentanaTemporal(partidos, Ventana5Dias, fechaSel)
		for _, p := range got {
			if p.Fecha.Equal(mustFecha(t, "2026-09-06")) {
				t.Error("09-06 no deberia estar incluido en ventana de 5 dias")
			}
		}
	})

	t.Run("V5: 3 dias excluye 09-08", func(t *testing.T) {
		got := FiltrarPorVentanaTemporal(partidos, Ventana3Dias, fechaSel)
		for _, p := range got {
			if p.Fecha.Equal(mustFecha(t, "2026-09-08")) {
				t.Error("09-08 no deberia estar incluido en ventana de 3 dias")
			}
		}
	})

	t.Run("V6: temporada excluye 09-12", func(t *testing.T) {
		got := FiltrarPorVentanaTemporal(partidos, VentanaTemporada, fechaSel)
		for _, p := range got {
			if p.Fecha.Equal(mustFecha(t, "2026-09-12")) {
				t.Error("09-12 no deberia estar incluido (posterior a fecha seleccionada)")
			}
		}
	})
}

func TestFiltrarPorBacktesting(t *testing.T) {
	fechaSel := mustFecha(t, "2026-09-11")
	partidos := []Partido{
		{Fecha: mustFecha(t, "2026-09-10")},
		{Fecha: mustFecha(t, "2026-09-11")},
		{Fecha: mustFecha(t, "2026-09-12")},
	}
	got := FiltrarPorBacktesting(partidos, fechaSel)
	if len(got) != 2 {
		t.Fatalf("esperaba 2 partidos, got %d", len(got))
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
		want := []int{5, 4, 3}
		for i, p := range got {
			if p.ID != want[i] {
				t.Errorf("pos %d: ID = %d, want %d", i, p.ID, want[i])
			}
		}
	})

	t.Run("N2: ultimos 5", func(t *testing.T) {
		got := ObtenerUltimosNPartidos(partidos, equipoID, 5, fechaSel)
		if len(got) != 5 {
			t.Fatalf("esperaba 5, got %d", len(got))
		}
		want := []int{5, 4, 3, 2, 1}
		for i, p := range got {
			if p.ID != want[i] {
				t.Errorf("pos %d: ID = %d, want %d", i, p.ID, want[i])
			}
		}
	})

	t.Run("N3: pedir 10, solo 5 disponibles", func(t *testing.T) {
		got := ObtenerUltimosNPartidos(partidos, equipoID, 10, fechaSel)
		if len(got) != 5 {
			t.Fatalf("esperaba 5, got %d", len(got))
		}
	})
}
