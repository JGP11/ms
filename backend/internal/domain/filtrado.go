package domain

import (
	"sort"
	"time"
)

// FiltrarPorBacktesting devuelve solo los partidos con fecha ≤ fechaSeleccionada (inclusive).
func FiltrarPorBacktesting(partidos []Partido, fechaSeleccionada time.Time) []Partido {
	finDia := obtenerFechaDia(fechaSeleccionada).Add(24 * time.Hour)
	var result []Partido
	for _, p := range partidos {
		if p.Fecha.Before(finDia) {
			result = append(result, p)
		}
	}
	return result
}

// FiltrarPorVentanaTemporal filtra partidos según la ventana temporal activa.
// Temporada: todos los partidos hasta la fecha seleccionada.
// 7/5/3 días: partidos dentro del rango [fecha - (N-1), fecha].
func FiltrarPorVentanaTemporal(partidos []Partido, ventana VentanaTemporal, fechaSeleccionada time.Time) []Partido {
	switch ventana {
	case VentanaTemporada:
		return FiltrarPorBacktesting(partidos, fechaSeleccionada)
	default:
		days := diasVentana(ventana)
		if days == 0 {
			return FiltrarPorBacktesting(partidos, fechaSeleccionada)
		}
		inicio := obtenerFechaDia(fechaSeleccionada).AddDate(0, 0, -(days - 1))
		finDia := obtenerFechaDia(fechaSeleccionada).Add(24 * time.Hour)
		var result []Partido
		for _, p := range partidos {
			if !p.Fecha.Before(inicio) && p.Fecha.Before(finDia) {
				result = append(result, p)
			}
		}
		return result
	}
}

// ObtenerUltimosNPartidos devuelve los N partidos más recientes de un equipo
// hasta la fecha seleccionada. Por cantidad de juegos, no por días.
func ObtenerUltimosNPartidos(partidos []Partido, equipoID int, n int, fechaSeleccionada time.Time) []Partido {
	filtrados := FiltrarPorBacktesting(partidos, fechaSeleccionada)
	var delEquipo []Partido
	for _, p := range filtrados {
		if p.Local.ID == equipoID || p.Visitante.ID == equipoID {
			delEquipo = append(delEquipo, p)
		}
	}
	ordenados := ordenarPorFechaDesc(delEquipo)
	if len(ordenados) > n {
		ordenados = ordenados[:n]
	}
	return ordenados
}

// FiltrarResultadosPorBacktesting devuelve los resultados con fecha ≤ fechaSeleccionada.
func FiltrarResultadosPorBacktesting(resultados []ResultadoEquipo, fechaSeleccionada time.Time) []ResultadoEquipo {
	finDia := obtenerFechaDia(fechaSeleccionada).Add(24 * time.Hour)
	var filtrados []ResultadoEquipo
	for _, r := range resultados {
		if r.Fecha.Before(finDia) {
			filtrados = append(filtrados, r)
		}
	}
	return filtrados
}

// OrdenarResultadosPorFecha ordena los resultados de más antiguo a más reciente.
func OrdenarResultadosPorFecha(resultados []ResultadoEquipo) {
	sort.SliceStable(resultados, func(i, j int) bool {
		return resultados[i].Fecha.Before(resultados[j].Fecha)
	})
}

// UltimosResultados devuelve los N resultados más recientes de una serie ordenada.
func UltimosResultados(resultados []ResultadoEquipo, n int) []ResultadoEquipo {
	if len(resultados) <= n {
		return resultados
	}
	return resultados[len(resultados)-n:]
}

// SecuenciaRacha convierte una serie ordenada de resultados en una secuencia G/P.
func SecuenciaRacha(resultados []ResultadoEquipo) []TipoRacha {
	secuencia := make([]TipoRacha, 0, len(resultados))
	for _, r := range resultados {
		if r.Ganado {
			secuencia = append(secuencia, RachaGanada)
		} else {
			secuencia = append(secuencia, RachaPerdida)
		}
	}
	return secuencia
}

// ExtraerCarrerasDeResultados devuelve las carreras anotadas de cada resultado.
func ExtraerCarrerasDeResultados(resultados []ResultadoEquipo) []int {
	carreras := make([]int, 0, len(resultados))
	for _, r := range resultados {
		carreras = append(carreras, r.Carreras)
	}
	return carreras
}

// FiltrarSalidasPorBacktesting devuelve las salidas con fecha ≤ fechaSeleccionada.
func FiltrarSalidasPorBacktesting(salidas []SalidaPitcher, fechaSeleccionada time.Time) []SalidaPitcher {
	finDia := obtenerFechaDia(fechaSeleccionada).Add(24 * time.Hour)
	var filtradas []SalidaPitcher
	for _, s := range salidas {
		if s.Fecha.Before(finDia) {
			filtradas = append(filtradas, s)
		}
	}
	return filtradas
}

// OrdenarSalidasPorFecha ordena las salidas de más antigua a más reciente.
func OrdenarSalidasPorFecha(salidas []SalidaPitcher) {
	sort.SliceStable(salidas, func(i, j int) bool {
		return salidas[i].Fecha.Before(salidas[j].Fecha)
	})
}

// UltimasSalidas devuelve las N salidas más recientes de una serie ordenada.
func UltimasSalidas(salidas []SalidaPitcher, n int) []SalidaPitcher {
	if len(salidas) <= n {
		return salidas
	}
	return salidas[len(salidas)-n:]
}

func diasVentana(v VentanaTemporal) int {
	switch v {
	case Ventana7Dias:
		return 7
	case Ventana5Dias:
		return 5
	case Ventana3Dias:
		return 3
	default:
		return 0
	}
}
