package domain

// EstadoAcceso describe la situación del equipo en la carrera por los playoffs.
// Se muestra como una letra junto a la abreviatura, igual que en el marcador
// oficial de la liga.
type EstadoAcceso string

const (
	AccesoCampeonDivision EstadoAcceso = "z"
	AccesoClasificado     EstadoAcceso = "y"
	AccesoEliminado       EstadoAcceso = "e"
)

// SituacionPlayoffs deduce la situación del equipo a partir de la clasificación
// oficial: si ya aseguró la división, si se clasificó sin ganarla o si quedó
// eliminado. Cuando la temporada está en curso y nada está decidido, devuelve
// vacío.
func SituacionPlayoffs(campeonDeDivision, clasificado, eliminado bool) EstadoAcceso {
	switch {
	case clasificado && campeonDeDivision:
		return AccesoCampeonDivision
	case clasificado:
		return AccesoClasificado
	case eliminado:
		return AccesoEliminado
	default:
		return ""
	}
}
