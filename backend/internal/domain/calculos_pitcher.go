package domain

// CalcularERA calcula Earned Run Average: (ER × 9) / IP. 2 decimales.
// Si IP es 0, devuelve "N/A".
func CalcularERA(er int, ip float64) string {
	if ip == 0 {
		return "N/A"
	}
	era := float64(er) * 9 / ip
	return formatDecimal(era, 2)
}

// CalcularWHIP calcula Walks + Hits per Inning Pitched: (BB + H) / IP. 2 decimales.
// Si IP es 0, devuelve "N/A".
func CalcularWHIP(bb, h int, ip float64) string {
	if ip == 0 {
		return "N/A"
	}
	whip := float64(bb+h) / ip
	return formatDecimal(whip, 2)
}

// FormatearRecord devuelve un récord en formato "G-P".
func FormatearRecord(ganados, perdidos int) string {
	return formatInt(ganados) + "-" + formatInt(perdidos)
}

// AcumularSalidas suma las estadísticas de varias salidas de un pitcher.
func AcumularSalidas(salidas []SalidaPitcher) StatsPitcher {
	var s StatsPitcher
	for _, salida := range salidas {
		if salida.Ganado {
			s.Ganados++
		}
		if salida.Perdido {
			s.Perdidos++
		}
		s.ER += salida.ER
		s.BB += salida.BB
		s.H += salida.H
		s.IP += salida.IP
	}
	return s
}

func formatInt(n int) string {
	if n == 0 {
		return "0"
	}
	abs := n
	if n < 0 {
		abs = -n
	}
	digits := []byte{}
	for abs > 0 {
		digits = append([]byte{byte('0' + abs%10)}, digits...)
		abs /= 10
	}
	if n < 0 {
		return "-" + string(digits)
	}
	return string(digits)
}
