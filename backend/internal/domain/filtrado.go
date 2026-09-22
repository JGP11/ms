package domain

import (
	"sort"
	"time"
)

// FiltrarPorBacktesting devuelve los partidos anteriores a la fecha seleccionada. La
// fecha marca el inicio del periodo, no su final: al mirar un día se ven los datos con
// los que se llegó a él, sin los partidos de ese mismo día.
func FiltrarPorBacktesting(partidos []Partido, fechaSeleccionada time.Time) []Partido {
	inicio := obtenerFechaDia(fechaSeleccionada)
	var result []Partido
	for _, p := range partidos {
		if p.Fecha.Before(inicio) {
			result = append(result, p)
		}
	}
	return result
}

// FiltrarPorVentanaTemporal filtra partidos según la ventana temporal activa.
// Temporada: todos los partidos anteriores a la fecha seleccionada.
// 7/5/3 días: los partidos de los N días anteriores, contando hacia atrás desde el día
// previo a la fecha (7 días = de D−7 a D−1).
func FiltrarPorVentanaTemporal(partidos []Partido, ventana VentanaTemporal, fechaSeleccionada time.Time) []Partido {
	switch ventana {
	case VentanaTemporada:
		return FiltrarPorBacktesting(partidos, fechaSeleccionada)
	default:
		days := diasVentana(ventana)
		if days == 0 {
			return FiltrarPorBacktesting(partidos, fechaSeleccionada)
		}
		fin := obtenerFechaDia(fechaSeleccionada)
		inicio := fin.AddDate(0, 0, -days)
		var result []Partido
		for _, p := range partidos {
			if !p.Fecha.Before(inicio) && p.Fecha.Before(fin) {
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

// FiltrarResultadosPorBacktesting devuelve los resultados anteriores a la fecha seleccionada.
func FiltrarResultadosPorBacktesting(resultados []ResultadoEquipo, fechaSeleccionada time.Time) []ResultadoEquipo {
	inicio := obtenerFechaDia(fechaSeleccionada)
	var filtrados []ResultadoEquipo
	for _, r := range resultados {
		if r.Fecha.Before(inicio) {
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

// FiltrarSalidasPorBacktesting devuelve las salidas anteriores a la fecha seleccionada.
func FiltrarSalidasPorBacktesting(salidas []SalidaPitcher, fechaSeleccionada time.Time) []SalidaPitcher {
	inicio := obtenerFechaDia(fechaSeleccionada)
	var filtradas []SalidaPitcher
	for _, s := range salidas {
		if s.Fecha.Before(inicio) {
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
