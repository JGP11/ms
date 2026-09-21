package domain

import "time"

// ObtenerBadges devuelve los últimos N resultados ordenados del más reciente al más antiguo.
func ObtenerBadges(resultados []TipoRacha, n int) []TipoRacha {
	if len(resultados) == 0 {
		return nil
	}
	start := len(resultados) - n
	if start < 0 {
		start = 0
	}
	ultimos := resultados[start:]
	badges := make([]TipoRacha, len(ultimos))
	for i, j := 0, len(ultimos)-1; j >= 0; i, j = i+1, j-1 {
		badges[i] = ultimos[j]
	}
	return badges
}

// CalcularPromedioCarreras calcula el promedio de carreras anotadas.
// 1 decimal. Si no hay partidos, devuelve "—".
func CalcularPromedioCarreras(carreras []int) string {
	if len(carreras) == 0 {
		return "—"
	}
	total := 0
	for _, c := range carreras {
		total += c
	}
	promedio := float64(total) / float64(len(carreras))
	return formatDecimal(promedio, 1)
}

// CalcularOPS calcula OPS = OBP + SLG a partir de stats acumuladas.
// 3 decimales, sin el cero inicial. Si no hay turnos al bate, devuelve "—".
func CalcularOPS(hits, bb, hbp, ab, sf, tb int) string {
	if ab == 0 {
		return "—"
	}
	obpDenom := ab + bb + hbp + sf
	if obpDenom == 0 {
		return "—"
	}
	obp := float64(hits+bb+hbp) / float64(obpDenom)
	slg := float64(tb) / float64(ab)
	ops := obp + slg
	return FormatearPromedio(ops)
}

// AcumularResultados suma las estadísticas de bateo de varios ResultadoEquipo.
func AcumularResultados(resultados []ResultadoEquipo) (hits, bb, hbp, ab, tb, sf, carreras int) {
	for _, r := range resultados {
		hits += r.Hits
		bb += r.BB
		hbp += r.HBP
		ab += r.AB
		tb += r.TB
		sf += r.SF
		carreras += r.Carreras
	}
	return
}

// ExtraerResultadosRacha convierte una lista de partidos en una secuencia de TipoRacha.
// Ordenados de más antiguo a más reciente. Solo partidos Final.
func ExtraerResultadosRacha(partidos []Partido, equipoID int) []TipoRacha {
	var resultados []TipoRacha
	for _, p := range partidos {
		if p.Estado != EstadoFinal {
			continue
		}
		if p.Ganado(equipoID) {
			resultados = append(resultados, RachaGanada)
		} else {
			resultados = append(resultados, RachaPerdida)
		}
	}
	return resultados
}

// ExtraerCarreras devuelve las carreras anotadas por un equipo en cada partido.
// Ordenadas de más antiguo a más reciente. Solo partidos Final.
func ExtraerCarreras(partidos []Partido, equipoID int) []int {
	var carreras []int
	for _, p := range partidos {
		if p.Estado != EstadoFinal {
			continue
		}
		carreras = append(carreras, p.CarrerasEquipo(equipoID))
	}
	return carreras
}

// ordenarPorFechaDesc ordena partidos de más reciente a más antiguo.
func ordenarPorFechaDesc(partidos []Partido) []Partido {
	copia := make([]Partido, len(partidos))
	copy(copia, partidos)
	for i := 0; i < len(copia); i++ {
		for j := i + 1; j < len(copia); j++ {
			if copia[j].Fecha.After(copia[i].Fecha) {
				copia[i], copia[j] = copia[j], copia[i]
			}
		}
	}
	return copia
}

// obtenerFechaDia trunca la hora, dejando solo el día.
func obtenerFechaDia(t time.Time) time.Time {
	return t.Truncate(24 * time.Hour)
}
