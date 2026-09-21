package domain

import "testing"

// TestCasosEspeciales verifica los casos especiales definidos en
// 04-reglas-de-negocio.md#6-casos-especiales que afectan al conteo de partidos.
func TestCasosEspeciales(t *testing.T) {
	fechaSel := mustFecha(t, "2026-09-11")

	t.Run("CE1: doble carta - ambos partidos cuentan como separados en ultimos N", func(t *testing.T) {
		equipoID := 1
		// Dos partidos el mismo día (doble carta) + uno el día anterior
		partidos := []Partido{
			{ID: 1, Fecha: mustFecha(t, "2026-09-10"), Local: Equipo{ID: equipoID}, Visitante: Equipo{ID: 2}, Estado: EstadoFinal, CarrerasLocal: 5, CarrerasVisitante: 3},
			{ID: 2, Fecha: mustFecha(t, "2026-09-11"), Local: Equipo{ID: equipoID}, Visitante: Equipo{ID: 2}, Estado: EstadoFinal, CarrerasLocal: 7, CarrerasVisitante: 2},
			{ID: 3, Fecha: mustFecha(t, "2026-09-11"), Local: Equipo{ID: equipoID}, Visitante: Equipo{ID: 2}, Estado: EstadoFinal, CarrerasLocal: 1, CarrerasVisitante: 4},
		}
		got := ObtenerUltimosNPartidos(partidos, equipoID, 3, fechaSel)
		if len(got) != 3 {
			t.Fatalf("esperaba 3 partidos (incluyendo ambos del doble carta), got %d", len(got))
		}
		idsEncontrados := map[int]bool{}
		for _, p := range got {
			idsEncontrados[p.ID] = true
		}
		if !idsEncontrados[2] || !idsEncontrados[3] {
			t.Error("Ambos partidos del doble carta (ID 2 y 3) deben estar incluidos")
		}
	})

	t.Run("CE2: suspendido terminado antes de D cuenta como completado", func(t *testing.T) {
		equipoID := 1
		partidos := []Partido{
			{Fecha: mustFecha(t, "2026-09-10"), Local: Equipo{ID: equipoID}, Visitante: Equipo{ID: 2}, Estado: EstadoFinal, CarrerasLocal: 4, CarrerasVisitante: 2},
		}
		g, p := CalcularGanadosPerdidos(partidos, equipoID)
		if g != 1 || p != 0 {
			t.Errorf("suspendido terminado antes de D: esperaba 1-0, got %d-%d", g, p)
		}
	})

	t.Run("CE3: suspendido no terminado antes de D no cuenta", func(t *testing.T) {
		equipoID := 1
		partidos := []Partido{
			{Fecha: mustFecha(t, "2026-09-10"), Local: Equipo{ID: equipoID}, Visitante: Equipo{ID: 2}, Estado: EstadoSuspendido, CarrerasLocal: 4, CarrerasVisitante: 2},
		}
		g, p := CalcularGanadosPerdidos(partidos, equipoID)
		if g != 0 || p != 0 {
			t.Errorf("suspendido no terminado: esperaba 0-0, got %d-%d", g, p)
		}
	})

	t.Run("CE4: pospuesto no cuenta", func(t *testing.T) {
		equipoID := 1
		partidos := []Partido{
			{Fecha: mustFecha(t, "2026-09-10"), Local: Equipo{ID: equipoID}, Visitante: Equipo{ID: 2}, Estado: EstadoPospuesto},
		}
		g, p := CalcularGanadosPerdidos(partidos, equipoID)
		if g != 0 || p != 0 {
			t.Errorf("pospuesto: esperaba 0-0, got %d-%d", g, p)
		}
	})
}
