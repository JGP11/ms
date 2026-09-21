package domain

type Liga string

const (
	LigaAL Liga = "AL"
	LigaNL Liga = "NL"
)

type Division string

const (
	DivisionEste    Division = "Este"
	DivisionCentral Division = "Central"
	DivisionOeste   Division = "Oeste"
)

type VentanaTemporal string

const (
	VentanaTemporada VentanaTemporal = "temporada"
	Ventana7Dias     VentanaTemporal = "7"
	Ventana5Dias     VentanaTemporal = "5"
	Ventana3Dias     VentanaTemporal = "3"
)

type EstadoPartido string

const (
	EstadoProgramado EstadoPartido = "Programado"
	EstadoEnProgreso EstadoPartido = "EnProgreso"
	EstadoFinal      EstadoPartido = "Final"
	EstadoSuspendido EstadoPartido = "Suspendido"
	EstadoPospuesto  EstadoPartido = "Pospuesto"
)

type TipoRacha string

const (
	RachaGanada  TipoRacha = "G"
	RachaPerdida TipoRacha = "P"
)
