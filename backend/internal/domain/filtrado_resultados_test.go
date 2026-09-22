package domain

import "testing"

func TestFiltrarResultadosPorBacktesting(t *testing.T) {
	fecha := mustFecha(t, "2026-09-11")
	resultados := []ResultadoEquipo{
		{Fecha: mustFecha(t, "2026-09-10"), Ganado: true, Carreras: 5},
		{Fecha: mustFecha(t, "2026-09-11"), Ganado: false, Carreras: 3},
		{Fecha: mustFecha(t, "2026-09-12"), Ganado: true, Carreras: 7},
	}
	got := FiltrarResultadosPorBacktesting(resultados, fecha)
	if len(got) != 1 {
		t.Fatalf("esperaba 1 resultado (el anterior a la fecha), got %d", len(got))
	}
	if got[0].Fecha.Day() != 10 {
		t.Errorf("el resultado conservado es el día %d, want 10", got[0].Fecha.Day())
	}
}

func TestOrdenarResultadosYUltimos(t *testing.T) {
	resultados := []ResultadoEquipo{
		{Fecha: mustFecha(t, "2026-09-11"), Ganado: false},
		{Fecha: mustFecha(t, "2026-09-01"), Ganado: true},
		{Fecha: mustFecha(t, "2026-09-06"), Ganado: true},
	}
	OrdenarResultadosPorFecha(resultados)
	if resultados[0].Fecha.Day() != 1 || resultados[2].Fecha.Day() != 11 {
		t.Fatalf("orden inesperado: %v", resultados)
	}

	ultimos := UltimosResultados(resultados, 2)
	if len(ultimos) != 2 || ultimos[0].Fecha.Day() != 6 || ultimos[1].Fecha.Day() != 11 {
		t.Errorf("últimos 2 inesperados: %v", ultimos)
	}
	if len(UltimosResultados(resultados, 10)) != 3 {
		t.Error("pedir más de los disponibles debe devolver todos")
	}
}

func TestSecuenciaRachaYCarreras(t *testing.T) {
	resultados := []ResultadoEquipo{
		{Ganado: true, Carreras: 5},
		{Ganado: false, Carreras: 2},
		{Ganado: true, Carreras: 4},
	}

	secuencia := SecuenciaRacha(resultados)
	if got := CalcularRacha(secuencia); got != "G1" {
		t.Errorf("racha = %q, want G1", got)
	}

	carreras := ExtraerCarrerasDeResultados(resultados)
	if len(carreras) != 3 || carreras[0] != 5 || carreras[2] != 4 {
		t.Errorf("carreras inesperadas: %v", carreras)
	}

	badges := ObtenerBadges(secuencia, 5)
	if len(badges) != 3 || badges[0] != RachaGanada || badges[2] != RachaGanada {
		t.Errorf("badges inesperados: %v", badges)
	}
}

func TestFiltrarSalidasPorBacktesting(t *testing.T) {
	fecha := mustFecha(t, "2026-09-11")
	salidas := []SalidaPitcher{
		{Fecha: mustFecha(t, "2026-09-05"), IP: 6},
		{Fecha: mustFecha(t, "2026-09-11"), IP: 5},
		{Fecha: mustFecha(t, "2026-09-12"), IP: 7},
	}
	got := FiltrarSalidasPorBacktesting(salidas, fecha)
	if len(got) != 1 {
		t.Fatalf("esperaba 1 salida (la anterior a la fecha), got %d", len(got))
	}
	if got[0].Fecha.Day() != 5 {
		t.Errorf("la salida conservada es el día %d, want 5", got[0].Fecha.Day())
	}
}

func TestOrdenarSalidasYUltimas(t *testing.T) {
	salidas := []SalidaPitcher{
		{Fecha: mustFecha(t, "2026-09-11"), IP: 3},
		{Fecha: mustFecha(t, "2026-09-01"), IP: 1},
		{Fecha: mustFecha(t, "2026-09-06"), IP: 2},
	}
	OrdenarSalidasPorFecha(salidas)
	if salidas[0].IP != 1 || salidas[2].IP != 3 {
		t.Fatalf("orden inesperado: %v", salidas)
	}

	ultimas := UltimasSalidas(salidas, 2)
	if len(ultimas) != 2 || ultimas[0].IP != 2 || ultimas[1].IP != 3 {
		t.Errorf("últimas 2 inesperadas: %v", ultimas)
	}
	if len(UltimasSalidas(salidas, 10)) != 3 {
		t.Error("pedir más de las disponibles debe devolver todas")
	}
}
