package domain

import "time"

type Pitcher struct {
	ID     int
	Nombre string
	Foto   string
	Equipo Equipo
}

// SalidaPitcher representa una salida individual de un lanzador.
type SalidaPitcher struct {
	PitcherID int
	RivalID   int
	Fecha     time.Time
	Ganado    bool
	Perdido   bool
	ER        int
	BB        int
	H         int
	IP        float64
}

// StatsPitcher representa estadísticas acumuladas de un lanzador.
type StatsPitcher struct {
	Ganados  int
	Perdidos int
	ER       int
	BB       int
	H        int
	IP       float64
}
