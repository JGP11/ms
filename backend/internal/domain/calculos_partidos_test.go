package domain

import "testing"

func TestObtenerBadges(t *testing.T) {
	t.Run("B1: 5 partidos, toma 5", func(t *testing.T) {
		input := []TipoRacha{RachaGanada, RachaGanada, RachaGanada, RachaPerdida, RachaPerdida}
		got := ObtenerBadges(input, 5)
		want := []TipoRacha{RachaPerdida, RachaPerdida, RachaGanada, RachaGanada, RachaGanada}
		if len(got) != len(want) {
			t.Fatalf("len = %d, want %d", len(got), len(want))
		}
		for i, v := range got {
			if v != want[i] {
				t.Errorf("pos %d = %s, want %s", i, v, want[i])
			}
		}
	})
	t.Run("B2: 2 partidos, toma 5", func(t *testing.T) {
		input := []TipoRacha{RachaGanada, RachaPerdida}
		got := ObtenerBadges(input, 5)
		want := []TipoRacha{RachaPerdida, RachaGanada}
		if len(got) != len(want) {
			t.Fatalf("len = %d, want %d", len(got), len(want))
		}
		for i, v := range got {
			if v != want[i] {
				t.Errorf("pos %d = %s, want %s", i, v, want[i])
			}
		}
	})
	t.Run("B3: sin partidos", func(t *testing.T) {
		got := ObtenerBadges(nil, 5)
		if got != nil {
			t.Errorf("expected nil, got %v", got)
		}
	})
}

func TestCalcularPromedioCarreras(t *testing.T) {
	tests := []struct {
		name     string
		carreras []int
		want     string
	}{
		{"C1: 5,3,4", []int{5, 3, 4}, "4.0"},
		{"C2: 0,0,0", []int{0, 0, 0}, "0.0"},
		{"C3: solo 7", []int{7}, "7.0"},
		{"C4: vacio", nil, "—"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := CalcularPromedioCarreras(tt.carreras)
			if got != tt.want {
				t.Errorf("CalcularPromedioCarreras() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestCalcularOPS(t *testing.T) {
	t.Run("O1: datos normales", func(t *testing.T) {
		// H=30, BB=10, HBP=2, AB=100, SF=3, TB=45
		// OBP = (30+10+2)/(100+10+2+3) = 42/115 = 0.3652...
		// SLG = 45/100 = 0.450
		// OPS = 0.8152... → 0.815
		got := CalcularOPS(30, 10, 2, 100, 3, 45)
		want := ".815"
		if got != want {
			t.Errorf("CalcularOPS() = %q, want %q", got, want)
		}
	})
	t.Run("O2: sin turnos", func(t *testing.T) {
		got := CalcularOPS(0, 0, 0, 0, 0, 0)
		want := "—"
		if got != want {
			t.Errorf("CalcularOPS() = %q, want %q", got, want)
		}
	})
	t.Run("O3: un partido", func(t *testing.T) {
		got := CalcularOPS(5, 2, 1, 20, 1, 8)
		// OBP = (5+2+1)/(20+2+1+1) = 8/24 = 0.3333...
		// SLG = 8/20 = 0.400
		// OPS = 0.7333... → 0.733
		want := ".733"
		if got != want {
			t.Errorf("CalcularOPS() = %q, want %q", got, want)
		}
	})
}

func TestAcumularResultados(t *testing.T) {
	resultados := []ResultadoEquipo{
		{Hits: 10, BB: 3, HBP: 1, AB: 35, TB: 15, SF: 1, Carreras: 5},
		{Hits: 8, BB: 4, HBP: 0, AB: 30, TB: 12, SF: 0, Carreras: 3},
	}
	hits, bb, hbp, ab, tb, sf, carreras := AcumularResultados(resultados)
	if hits != 18 || bb != 7 || hbp != 1 || ab != 65 || tb != 27 || sf != 1 || carreras != 8 {
		t.Errorf("AcumularResultados() = hits=%d bb=%d hbp=%d ab=%d tb=%d sf=%d carreras=%d", hits, bb, hbp, ab, tb, sf, carreras)
	}
}

func TestExtraerResultadosRacha(t *testing.T) {
	equipoID := 1
	partidos := []Partido{
		{ID: 1, Fecha: mustFecha(t, "2026-09-01"), Local: Equipo{ID: equipoID}, Visitante: Equipo{ID: 2}, Estado: EstadoFinal, CarrerasLocal: 5, CarrerasVisitante: 3},
		{ID: 2, Fecha: mustFecha(t, "2026-09-02"), Local: Equipo{ID: 2}, Visitante: Equipo{ID: equipoID}, Estado: EstadoFinal, CarrerasLocal: 6, CarrerasVisitante: 2},
		{ID: 3, Fecha: mustFecha(t, "2026-09-03"), Local: Equipo{ID: equipoID}, Visitante: Equipo{ID: 2}, Estado: EstadoProgramado},
	}
	got := ExtraerResultadosRacha(partidos, equipoID)
	if len(got) != 2 {
		t.Fatalf("esperaba 2 (programado excluido), got %d", len(got))
	}
	if got[0] != RachaGanada || got[1] != RachaPerdida {
		t.Errorf("esperaba [G, P], got %v", got)
	}
}

func TestExtraerCarreras(t *testing.T) {
	equipoID := 1
	partidos := []Partido{
		{ID: 1, Fecha: mustFecha(t, "2026-09-01"), Local: Equipo{ID: equipoID}, Visitante: Equipo{ID: 2}, Estado: EstadoFinal, CarrerasLocal: 5, CarrerasVisitante: 3},
		{ID: 2, Fecha: mustFecha(t, "2026-09-02"), Local: Equipo{ID: 2}, Visitante: Equipo{ID: equipoID}, Estado: EstadoFinal, CarrerasLocal: 6, CarrerasVisitante: 2},
	}
	got := ExtraerCarreras(partidos, equipoID)
	if len(got) != 2 {
		t.Fatalf("esperaba 2, got %d", len(got))
	}
	if got[0] != 5 || got[1] != 2 {
		t.Errorf("esperaba [5, 2], got %v", got)
	}
}
