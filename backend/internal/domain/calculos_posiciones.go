package domain

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// CalcularGanadosPerdidos cuenta ganados y perdidos de un equipo en una lista de partidos finalizados.
func CalcularGanadosPerdidos(partidos []Partido, equipoID int) (int, int) {
	g, p := 0, 0
	for _, partido := range partidos {
		if partido.Estado != EstadoFinal {
			continue
		}
		if partido.Ganado(equipoID) {
			g++
		} else {
			p++
		}
	}
	return g, p
}

// CalcularPCT calcula el porcentaje de ganados. 3 decimales, sin el cero inicial.
// Si no hay partidos, devuelve "—".
func CalcularPCT(ganados, perdidos int) string {
	total := ganados + perdidos
	if total == 0 {
		return "—"
	}
	pct := float64(ganados) / float64(total)
	return FormatearPromedio(pct)
}

// CalcularPA calcula los partidos atrás respecto al líder divisional. 1 decimal.
// Si el equipo es el líder, devuelve "—".
func CalcularPA(ganadosEquipo, perdidosEquipo, ganadosLider, perdidosLider int) string {
	if ganadosEquipo == ganadosLider && perdidosEquipo == perdidosLider {
		return "—"
	}
	if ganadosLider == 0 && perdidosLider == 0 {
		return "—"
	}
	pa := (float64(ganadosLider-ganadosEquipo) + float64(perdidosEquipo-perdidosLider)) / 2
	return formatDecimal(pa, 1)
}

// CalcularRacha calcula la racha actual a partir de una secuencia de resultados.
// Los resultados se ordenan de más antiguo a más reciente.
// Devuelve "G3", "P2", etc. Si no hay partidos, devuelve "—".
func CalcularRacha(resultados []TipoRacha) string {
	if len(resultados) == 0 {
		return "—"
	}
	reciente := resultados[len(resultados)-1]
	count := 1
	for i := len(resultados) - 2; i >= 0; i-- {
		if resultados[i] == reciente {
			count++
		} else {
			break
		}
	}
	return string(reciente) + strconv.Itoa(count)
}

// CalcularCasaVis calcula los récords de local y visitante de un equipo.
// Devuelve dos strings en formato "G-P".
func CalcularCasaVis(partidos []Partido, equipoID int) (string, string) {
	gLocal, pLocal := 0, 0
	gVis, pVis := 0, 0
	for _, partido := range partidos {
		if partido.Estado != EstadoFinal {
			continue
		}
		if partido.EsLocal(equipoID) {
			if partido.Ganado(equipoID) {
				gLocal++
			} else {
				pLocal++
			}
		} else {
			if partido.Ganado(equipoID) {
				gVis++
			} else {
				pVis++
			}
		}
	}
	return fmt.Sprintf("%d-%d", gLocal, pLocal), fmt.Sprintf("%d-%d", gVis, pVis)
}

// FormatearPromedio escribe un promedio con tres decimales y sin el cero inicial,
// como se anotan los promedios en béisbol: 0.630 se escribe .630. Un promedio de
// 1.000 o mayor conserva su cifra entera.
func FormatearPromedio(valor float64) string {
	texto := formatDecimal(valor, 3)
	if strings.HasPrefix(texto, "0.") {
		return texto[1:]
	}
	return texto
}

// formatDecimal redondea con half-up y formatea a N decimales.
func formatDecimal(val float64, decimals int) string {
	multiplier := math.Pow(10, float64(decimals))
	rounded := math.Round(val*multiplier) / multiplier
	return fmt.Sprintf(fmt.Sprintf("%%.%df", decimals), rounded)
}
