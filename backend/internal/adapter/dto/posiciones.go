package dto

import "github.com/iosif/ms-backend/internal/usecase"

// EquipoPosicionDTO es la fila de una tabla de posiciones en la respuesta JSON.
type EquipoPosicionDTO struct {
	Equipo      string `json:"equipo"`
	Abreviatura string `json:"abreviatura"`
	LogoURL     string `json:"logo_url"`
	Color       string `json:"color"`
	Ganados     int    `json:"g"`
	Perdidos    int    `json:"p"`
	PCT         string `json:"pct"`
	PA          string `json:"pa"`
	Racha       string `json:"racha"`
	Casa        string `json:"casa"`
	Vis         string `json:"vis"`
	// Situación en la carrera por los playoffs: z, y, e, o vacío.
	Acceso string `json:"acceso"`
}

// DivisionesDTO agrupa las tres divisiones de una liga.
type DivisionesDTO struct {
	Este    []EquipoPosicionDTO `json:"este"`
	Central []EquipoPosicionDTO `json:"central"`
	Oeste   []EquipoPosicionDTO `json:"oeste"`
}

// PosicionesResponse es la respuesta de GET /api/posiciones.
type PosicionesResponse struct {
	TablaGeneral []EquipoPosicionDTO `json:"tabla_general"`
	Divisiones   DivisionesDTO       `json:"divisiones"`
}

// PosicionesDesdeDominio convierte el resultado del caso de uso en la respuesta JSON.
func PosicionesDesdeDominio(pos usecase.Posiciones) PosicionesResponse {
	return PosicionesResponse{
		TablaGeneral: equiposDesdeDominio(pos.TablaGeneral),
		Divisiones: DivisionesDTO{
			Este:    equiposDesdeDominio(pos.Divisiones[0].Equipos),
			Central: equiposDesdeDominio(pos.Divisiones[1].Equipos),
			Oeste:   equiposDesdeDominio(pos.Divisiones[2].Equipos),
		},
	}
}

func equiposDesdeDominio(filas []usecase.EquipoPosicion) []EquipoPosicionDTO {
	equipos := make([]EquipoPosicionDTO, 0, len(filas))
	for _, fila := range filas {
		equipos = append(equipos, EquipoPosicionDTO{
			Equipo:      fila.Equipo.Nombre,
			Abreviatura: fila.Equipo.Abreviatura,
			LogoURL:     fila.Equipo.LogoURL,
			Color:       fila.Equipo.Color,
			Ganados:     fila.Ganados,
			Perdidos:    fila.Perdidos,
			PCT:         fila.PCT,
			PA:          fila.PA,
			Racha:       fila.Racha,
			Casa:        fila.Casa,
			Vis:         fila.Vis,
			Acceso:      string(fila.Acceso),
		})
	}
	return equipos
}
