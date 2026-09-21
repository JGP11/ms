package domain

import "testing"

func TestCalcularPCT(t *testing.T) {
	tests := []struct {
		name              string
		ganados, perdidos int
		want              string
	}{
		{"P1: 10-5", 10, 5, ".667"},
		{"P2: 0-0", 0, 0, "—"},
		{"P3: 10-0", 10, 0, "1.000"},
		{"P4: 0-10", 0, 10, ".000"},
		{"P5: 1-2", 1, 2, ".333"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := CalcularPCT(tt.ganados, tt.perdidos)
			if got != tt.want {
				t.Errorf("CalcularPCT(%d, %d) = %q, want %q", tt.ganados, tt.perdidos, got, tt.want)
			}
		})
	}
}

func TestCalcularPA(t *testing.T) {
	tests := []struct {
		name                           string
		gEquip, pEquip, gLider, pLider int
		want                           string
	}{
		{"PA1: lider 10-5, equipo 8-7", 8, 7, 10, 5, "2.0"},
		{"PA2: equipo es lider", 10, 5, 10, 5, "—"},
		{"PA3: lider 10-5, equipo 0-0", 0, 0, 10, 5, "2.5"},
		{"PA4: lider sin partidos", 0, 0, 0, 0, "—"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := CalcularPA(tt.gEquip, tt.pEquip, tt.gLider, tt.pLider)
			if got != tt.want {
				t.Errorf("CalcularPA() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestCalcularRacha(t *testing.T) {
	tests := []struct {
		name       string
		resultados []TipoRacha
		want       string
	}{
		{"R1: GGGPP", []TipoRacha{RachaGanada, RachaGanada, RachaGanada, RachaPerdida, RachaPerdida}, "P2"},
		{"R2: PPGGG", []TipoRacha{RachaPerdida, RachaPerdida, RachaGanada, RachaGanada, RachaGanada}, "G3"},
		{"R3: GPGPG", []TipoRacha{RachaGanada, RachaPerdida, RachaGanada, RachaPerdida, RachaGanada}, "G1"},
		{"R4: vacio", nil, "—"},
		{"R5: GGGGG", []TipoRacha{RachaGanada, RachaGanada, RachaGanada, RachaGanada, RachaGanada}, "G5"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := CalcularRacha(tt.resultados)
			if got != tt.want {
				t.Errorf("CalcularRacha() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestCalcularGanadosPerdidos(t *testing.T) {
	equipoID := 1
	partidos := []Partido{
		{Fecha: mustFecha(t, "2026-09-01"), Local: Equipo{ID: equipoID}, Visitante: Equipo{ID: 2}, Estado: EstadoFinal, CarrerasLocal: 5, CarrerasVisitante: 3},
		{Fecha: mustFecha(t, "2026-09-02"), Local: Equipo{ID: 2}, Visitante: Equipo{ID: equipoID}, Estado: EstadoFinal, CarrerasLocal: 4, CarrerasVisitante: 2},
		{Fecha: mustFecha(t, "2026-09-03"), Local: Equipo{ID: equipoID}, Visitante: Equipo{ID: 2}, Estado: EstadoFinal, CarrerasLocal: 1, CarrerasVisitante: 6},
		{Fecha: mustFecha(t, "2026-09-04"), Local: Equipo{ID: equipoID}, Visitante: Equipo{ID: 2}, Estado: EstadoProgramado},
	}
	g, p := CalcularGanadosPerdidos(partidos, equipoID)
	// 09-01 ganó, 09-02 perdió, 09-03 perdió, 09-04 programado no cuenta
	if g != 1 || p != 2 {
		t.Errorf("esperaba 1-2, got %d-%d", g, p)
	}
}

func TestCalcularCasaVis(t *testing.T) {
	equipoID := 1
	partidos := []Partido{
		{Fecha: mustFecha(t, "2026-09-01"), Local: Equipo{ID: equipoID}, Visitante: Equipo{ID: 2}, Estado: EstadoFinal, CarrerasLocal: 5, CarrerasVisitante: 3},
		{Fecha: mustFecha(t, "2026-09-02"), Local: Equipo{ID: 2}, Visitante: Equipo{ID: equipoID}, Estado: EstadoFinal, CarrerasLocal: 6, CarrerasVisitante: 4},
		{Fecha: mustFecha(t, "2026-09-03"), Local: Equipo{ID: equipoID}, Visitante: Equipo{ID: 2}, Estado: EstadoFinal, CarrerasLocal: 1, CarrerasVisitante: 6},
		{Fecha: mustFecha(t, "2026-09-04"), Local: Equipo{ID: 2}, Visitante: Equipo{ID: equipoID}, Estado: EstadoFinal, CarrerasLocal: 3, CarrerasVisitante: 2},
	}
	casa, vis := CalcularCasaVis(partidos, equipoID)
	// Local: 09-01 ganó 5-3, 09-03 perdió 1-6 → 1-1
	// Visitante: 09-02 perdió 4-6, 09-04 perdió 2-3 → 0-2
	if casa != "1-1" {
		t.Errorf("casa: esperaba 1-1, got %s", casa)
	}
	if vis != "0-2" {
		t.Errorf("vis: esperaba 0-2, got %s", vis)
	}
}

func TestFormatDecimal(t *testing.T) {
	tests := []struct {
		name     string
		val      float64
		decimals int
		want     string
	}{
		{"half-up: 0.6665 → 0.667", 0.6665, 3, "0.667"},
		{"half-up: 9.645 → 9.65", 9.645, 2, "9.65"},
		{"trunca: 3.214 → 3.21", 3.2142857, 2, "3.21"},
		{"un decimal: 4.0", 4.0, 1, "4.0"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := formatDecimal(tt.val, tt.decimals)
			if got != tt.want {
				t.Errorf("formatDecimal(%v, %d) = %q, want %q", tt.val, tt.decimals, got, tt.want)
			}
		})
	}
}
